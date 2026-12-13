// Copyright (C) 2022,2023,2024,2025 dhowlett99.
// This is the dmxlights dmx interface (macOS native serial multi-OpenDMX driver).

package dmx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// macOS Darwin serial ioctl constants
const (
	darwinTIOCSBRK    = 0x2000747b // Assert serial BREAK
	darwinTIOCCBRK    = 0x2000747a // Clear serial BREAK
	darwinIOSSIOSPEED = 0x80085402 // Set arbitrary baud rate (speed_t = uint64 on 64-bit macOS)
	dmxBaudRate       = 250000     // Standard DMX512 baud rate (250 kbps)
	preferredPort     = "/dev/cu.usbserial-A50285BI"
)

// FindFTDIPorts returns all detected USB-serial ports on macOS, sorted deterministically.
// If preferredPort is present, it is placed first in the returned slice.
func FindFTDIPorts() ([]string, error) {
	patterns := []string{
		"/dev/cu.usbserial*",
		"/dev/cu.usbmodem*",
		"/dev/cu.FT*",
	}

	seen := make(map[string]struct{})
	var ports []string

	if _, err := os.Stat(preferredPort); err == nil {
		seen[preferredPort] = struct{}{}
		ports = append(ports, preferredPort)
	}

	var discovered []string
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, m := range matches {
			if _, exists := seen[m]; !exists {
				seen[m] = struct{}{}
				discovered = append(discovered, m)
			}
		}
	}

	sort.Strings(discovered)
	ports = append(ports, discovered...)

	if len(ports) == 0 {
		allPorts, _ := filepath.Glob("/dev/cu.*")
		return nil, fmt.Errorf("no FTDI serial devices found (available ports: %v)", allPorts)
	}

	return ports, nil
}

// findFTDIPort returns the preferred adapter if present, or the first available USB-serial port.
func findFTDIPort() (string, error) {
	ports, err := FindFTDIPorts()
	if err != nil {
		return "", err
	}
	return ports[0], nil
}

// DMXController manages a single FT232RL OpenDMX interface over macOS's native serial port.
type DMXController struct {
	mu             sync.Mutex
	file           *os.File
	targetPort     string // Optional fixed port path; if empty, auto-discovers
	portName       string // Currently active port path
	universe       [513]byte
	stopCh         chan struct{}
	stopOnce       sync.Once
	onStatusChange func(port string, connected bool)
}

// Connect opens the FTDI serial port in non-blocking mode for DMX512 (250000 baud, 8N2).
// If targetPort is set on the controller, it connects exclusively to that port.
func (c *DMXController) Connect() error {
	c.mu.Lock()
	target := c.targetPort
	c.mu.Unlock()

	var port string
	var err error
	if target != "" {
		if _, err := os.Stat(target); err != nil {
			return fmt.Errorf("target port %s not found: %w", target, err)
		}
		port = target
	} else {
		port, err = findFTDIPort()
		if err != nil {
			return err
		}
	}

	// Wait for macOS AppleUSBFTDI DriverKit to finish initializing the chip on hot-plug
	// so it does not overwrite our 250,000 baud setting back to 9600 baud.
	select {
	case <-c.stopCh:
		return errors.New("controller stopped")
	case <-time.After(400 * time.Millisecond):
	}

	// Keep O_NONBLOCK enabled so Write() and Close() never stall in the macOS tty driver
	f, err := os.OpenFile(port, os.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0666)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", port, err)
	}

	fd := f.Fd()

	var termios syscall.Termios
	if _, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, fd, syscall.TIOCGETA, uintptr(unsafe.Pointer(&termios)), 0, 0, 0); errno != 0 {
		f.Close()
		return fmt.Errorf("TIOCGETA failed on %s: %v", port, errno)
	}

	// Raw mode: 8 data bits, no parity, 2 stop bits (8N2), no flow control
	termios.Iflag = 0
	termios.Oflag = 0
	termios.Lflag = 0
	termios.Cflag = syscall.CS8 | syscall.CSTOPB | syscall.CLOCAL | syscall.CREAD

	if _, _, errno := syscall.Syscall6(syscall.SYS_IOCTL, fd, syscall.TIOCSETA, uintptr(unsafe.Pointer(&termios)), 0, 0, 0); errno != 0 {
		f.Close()
		return fmt.Errorf("TIOCSETA failed on %s: %v", port, errno)
	}

	// Set exact 250,000 baud using macOS IOSSIOSPEED ioctl
	speed := uint64(dmxBaudRate)
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, darwinIOSSIOSPEED, uintptr(unsafe.Pointer(&speed))); errno != 0 {
		f.Close()
		return fmt.Errorf("failed to set 250000 baud on %s: %v", port, errno)
	}

	c.mu.Lock()
	if c.file != nil {
		c.closeFileLocked()
	}
	c.file = f
	c.portName = port
	c.mu.Unlock()

	return nil
}

// SetChannel sets a single DMX channel (1-512) to a value (0-255).
func (c *DMXController) SetChannel(index int16, data byte) error {
	if index < 1 || index > 512 {
		return fmt.Errorf("channel index %d out of range (1-512)", index)
	}
	c.mu.Lock()
	c.universe[index] = data
	c.mu.Unlock()
	return nil
}

// SetUniverse copies a full 512-channel frame into the controller buffer at once.
func (c *DMXController) SetUniverse(channels [512]byte) {
	c.mu.Lock()
	c.universe[0] = 0x00
	copy(c.universe[1:], channels[:])
	c.mu.Unlock()
}

// Render transmits one complete DMX512 frame (BREAK -> MAB -> Start Code + 512 channels).
func (c *DMXController) Render() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.file == nil {
		return errors.New("DMX controller not connected")
	}

	fd := c.file.Fd()

	// 1. DMX BREAK (>= 88 microseconds low)
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, darwinTIOCSBRK, 0); errno != 0 {
		return fmt.Errorf("TIOCSBRK failed: %v", errno)
	}
	time.Sleep(110 * time.Microsecond)

	// 2. Clear BREAK -> Mark After Break (MAB >= 8 microseconds high)
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, fd, darwinTIOCCBRK, 0); errno != 0 {
		return fmt.Errorf("TIOCCBRK failed: %v", errno)
	}
	time.Sleep(16 * time.Microsecond)

	// 3. Write Start Code (0x00) + all 512 channels
	_, err := c.file.Write(c.universe[:])
	if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) {
		return nil
	}
	return err
}

// IsConnected reports whether this controller's serial interface is currently active.
func (c *DMXController) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.file != nil
}

// PortName returns the currently connected serial port path (thread-safe).
func (c *DMXController) PortName() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.portName
}

// TargetPort returns the configured target port path (thread-safe).
func (c *DMXController) TargetPort() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.targetPort
}

// closeFileLocked flushes pending serial buffers and closes the fd immediately.
func (c *DMXController) closeFileLocked() error {
	if c.file == nil {
		return nil
	}
	// 3 = FREAD (1) | FWRITE (2): discard unread/unsent serial data so macOS does not hang in ttywait()
	rw := 3
	syscall.Syscall(syscall.SYS_IOCTL, c.file.Fd(), syscall.TIOCFLUSH, uintptr(unsafe.Pointer(&rw)))

	err := c.file.Close()
	c.file = nil
	c.portName = ""
	return err
}

// Close halts the render loop and closes the serial connection immediately.
func (c *DMXController) Close() error {
	c.stopOnce.Do(func() {
		if c.stopCh != nil {
			close(c.stopCh)
		}
	})

	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeFileLocked()
}

// startRenderLoop runs the continuous DMX512 refresh and auto-reconnect cycle for one card.
func (c *DMXController) startRenderLoop() {
	go func() {
		for {
			select {
			case <-c.stopCh:
				return
			default:
			}

			if !c.IsConnected() {
				if err := c.Connect(); err == nil {
					port := c.PortName()
					fmt.Printf("Connected to DMX interface on %s\n", port)
					c.notifyStatus(port, true)
				} else {
					select {
					case <-c.stopCh:
						return
					case <-time.After(500 * time.Millisecond):
						continue
					}
				}
			}

			if err := c.Render(); err != nil {
				c.mu.Lock()
				oldPort := c.portName
				c.closeFileLocked()
				c.mu.Unlock()

				fmt.Printf("DMX interface on %s disconnected (%v); waiting to reconnect...\n", oldPort, err)
				c.notifyStatus(oldPort, false)
				continue
			}

			// Wait for the 22.6ms frame + USB latency to clear before starting the next BREAK
			select {
			case <-c.stopCh:
				return
			case <-time.After(35 * time.Millisecond):
			}
		}
	}()
}

func (c *DMXController) notifyStatus(port string, connected bool) {
	c.mu.Lock()
	cb := c.onStatusChange
	c.mu.Unlock()
	if cb != nil {
		cb(port, connected)
	}
}

// NewDMXControllerForPort creates and starts a DMXController bound to a specific FTDI port path.
// If portPath is empty, it falls back to auto-discovering the preferred/first FTDI port.
func NewDMXControllerForPort(portPath string, onStatus func(port string, connected bool)) *DMXController {
	c := &DMXController{
		targetPort:     portPath,
		stopCh:         make(chan struct{}),
		onStatusChange: onStatus,
	}

	// Attempt immediate connection at startup without failing if unplugged
	if err := c.Connect(); err == nil {
		port := c.PortName()
		fmt.Printf("Connected to DMX interface on %s\n", port)
		c.notifyStatus(port, true)
	} else if portPath != "" {
		fmt.Printf("DMX interface %s not found at startup; waiting for USB connection...\n", portPath)
	} else {
		fmt.Printf("No DMX interface found at startup; waiting for USB connection...\n")
	}

	c.startRenderLoop()
	return c
}

// NewDMXController creates and starts a single auto-discovering DMXController.
func NewDMXController(onStatus func(connected bool)) *DMXController {
	return NewDMXControllerForPort("", func(port string, connected bool) {
		if onStatus != nil {
			onStatus(connected)
		}
	})
}

// DMXManager coordinates multiple FTDI OpenDMX interfaces mapped by universe number (1, 2, ...).
type DMXManager struct {
	mu               sync.RWMutex
	controllers      map[int]*DMXController
	activeUniverse   int // Primary universe selected in UI (1 or 2)
	stopWatcher      chan struct{}
	watcherOnce      sync.Once
	onStatusChange   func(connected bool)
	onUniverseStatus func(universe int, port string, connected bool)
}

// NewDMXManager creates an initialized DMXManager ready for port discovery.
func NewDMXManager() *DMXManager {
	return &DMXManager{
		controllers:    make(map[int]*DMXController),
		activeUniverse: 1,
		stopWatcher:    make(chan struct{}),
	}
}

// AddUniverse binds a specific FTDI port path to a universe number (1, 2, ...) and starts its render loop.
func (m *DMXManager) AddUniverse(universe int, port string, onStatus func(universe int, port string, connected bool)) {
	m.mu.Lock()
	if onStatus != nil {
		m.onUniverseStatus = onStatus
	}
	if old, exists := m.controllers[universe]; exists && old != nil {
		old.Close()
	}

	ctrl := NewDMXControllerForPort(port, func(p string, connected bool) {
		m.mu.RLock()
		uCb := m.onUniverseStatus
		sCb := m.onStatusChange
		m.mu.RUnlock()

		if uCb != nil {
			uCb(universe, p, connected)
		}
		if sCb != nil {
			sCb(m.IsConnected())
		}
	})

	m.controllers[universe] = ctrl
	m.mu.Unlock()
}

func (m *DMXManager) syncPorts() (int, error) {
	ports, err := FindFTDIPorts()
	if err != nil {
		return 0, err
	}

	m.mu.Lock()
	claimed := make(map[string]bool)
	for _, ctrl := range m.controllers {
		if ctrl != nil {
			if p := ctrl.TargetPort(); p != "" {
				claimed[p] = true
			}
			if p := ctrl.PortName(); p != "" {
				claimed[p] = true
			}
		}
	}

	for _, port := range ports {
		if claimed[port] {
			continue
		}

		// Find first free universe slot (1 or 2)
		slot := 0
		for u := 1; u <= 2; u++ {
			if m.controllers[u] == nil {
				slot = u
				break
			}
		}
		if slot == 0 {
			break
		}

		claimed[port] = true
		universeNum := slot

		// Create struct first and store it in m.controllers[universeNum] immediately
		// so subsequent iterations see slot 1 is taken and assign slot 2.
		c := &DMXController{
			targetPort: port,
			stopCh:     make(chan struct{}),
			onStatusChange: func(p string, connected bool) {
				m.mu.RLock()
				uCb := m.onUniverseStatus
				sCb := m.onStatusChange
				m.mu.RUnlock()

				if uCb != nil {
					uCb(universeNum, p, connected)
				}
				if sCb != nil {
					sCb(m.IsConnected())
				}
			},
		}
		m.controllers[universeNum] = c

		// Connect and start render loop asynchronously so UI startup never blocks
		go func(ctrl *DMXController) {
			if err := ctrl.Connect(); err == nil {
				p := ctrl.PortName()
				fmt.Printf("Connected to DMX interface on %s\n", p)
				ctrl.notifyStatus(p, true)
			}
			ctrl.startRenderLoop()
		}(c)
	}

	bound := len(m.controllers)
	m.mu.Unlock()
	return bound, nil
}

// DiscoverAndBindAll discovers connected FTDI adapters, binds them to Universes 1..2,
// and returns the number of bound interfaces.
func (m *DMXManager) DiscoverAndBindAll(onStatus func(universe int, port string, connected bool)) (int, error) {
	m.mu.Lock()
	if onStatus != nil {
		m.onUniverseStatus = onStatus
	}
	m.mu.Unlock()

	return m.syncPorts()
}

// StartHotPlugWatcher polls on the given interval for newly hot-plugged FTDI adapters.
func (m *DMXManager) StartHotPlugWatcher(interval time.Duration, onStatus func(universe int, port string, connected bool)) {
	if interval <= 0 {
		interval = time.Second
	}

	m.mu.Lock()
	if onStatus != nil {
		m.onUniverseStatus = onStatus
	}
	m.mu.Unlock()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-m.stopWatcher:
				return
			case <-ticker.C:
				_, _ = m.syncPorts()
			}
		}
	}()
}

// SetChannel sends a DMX value (0-255) directly to a specific universe (1 or 2) and channel (1-512).
func (m *DMXManager) SetChannel(universe int, address int16, value byte) error {
	if universe < 1 || universe > 2 {
		return fmt.Errorf("universe %d out of range (1-2)", universe)
	}

	m.mu.RLock()
	ctrl := m.controllers[universe]
	m.mu.RUnlock()

	if ctrl == nil {
		// Gracefully ignore if second card isn't connected so live shows never stall
		return nil
	}
	return ctrl.SetChannel(address, value)
}

// SetUniverse sets all 512 channels on a specific universe (1 or 2).
func (m *DMXManager) SetUniverse(universe int, channels [512]byte) {
	m.mu.RLock()
	ctrl := m.controllers[universe]
	m.mu.RUnlock()

	if ctrl != nil {
		ctrl.SetUniverse(channels)
	}
}

// Blackout zeros all 512 channels across all managed universes simultaneously.
func (m *DMXManager) Blackout() {
	var zero [512]byte
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, ctrl := range m.controllers {
		if ctrl != nil {
			ctrl.SetUniverse(zero)
		}
	}
}

// SwapUniverses swaps the physical controllers assigned to Universe 1 and Universe 2
// in memory without closing or resetting the USB serial ports.
func (m *DMXManager) SwapUniverses() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.controllers[1], m.controllers[2] = m.controllers[2], m.controllers[1]
}

// SetActiveUniverse updates the UI-selected primary universe and swaps Universe 1 and Universe 2
// mappings in memory so the chosen card outputs Universe 1 while both cards remain active.
func (m *DMXManager) SetActiveUniverse(universe int) error {
	if universe < 1 || universe > 2 {
		return fmt.Errorf("universe %d out of range (1-2)", universe)
	}

	m.mu.Lock()
	if m.activeUniverse != universe {
		m.controllers[1], m.controllers[2] = m.controllers[2], m.controllers[1]
		m.activeUniverse = universe
	}
	m.mu.Unlock()
	return nil
}

// GetActiveUniverse returns the currently selected primary universe number (1 or 2).
func (m *DMXManager) GetActiveUniverse() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeUniverse
}

// GetUniversePort returns the port path and connection status for a given universe (1 or 2).
func (m *DMXManager) GetUniversePort(universe int) (string, bool) {
	m.mu.RLock()
	ctrl := m.controllers[universe]
	m.mu.RUnlock()

	if ctrl == nil {
		return "", false
	}
	port := ctrl.PortName()
	if port == "" {
		port = ctrl.TargetPort()
	}
	return port, ctrl.IsConnected()
}

// ConnectedCount returns the number of currently connected DMX interfaces (0, 1, or 2).
func (m *DMXManager) ConnectedCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count := 0
	for _, ctrl := range m.controllers {
		if ctrl != nil && ctrl.IsConnected() {
			count++
		}
	}
	return count
}

// IsConnected returns true if at least one universe interface is currently connected.
func (m *DMXManager) IsConnected() bool {
	return m.ConnectedCount() > 0
}

// Close shuts down the port watcher and closes all active DMX controllers cleanly.
func (m *DMXManager) Close() error {
	m.watcherOnce.Do(func() {
		if m.stopWatcher != nil {
			close(m.stopWatcher)
		}
	})

	m.mu.Lock()
	defer m.mu.Unlock()

	var errs []error
	for u, ctrl := range m.controllers {
		if ctrl != nil {
			if err := ctrl.Close(); err != nil {
				errs = append(errs, err)
			}
			delete(m.controllers, u)
		}
	}
	return errors.Join(errs...)
}

// CloseAll shuts down the port watcher and closes all active DMX controllers cleanly.
func (m *DMXManager) CloseAll() error {
	return m.Close()
}

// ControllerConfig holds the DMXManager and routes universe + channel updates.
type ControllerConfig struct {
	Manager        *DMXManager
	OnStatusChange func(connected bool)
}

// NewControllerConfig creates a ControllerConfig backed by a dual-universe DMXManager.
func NewControllerConfig(onStatus func(connected bool)) *ControllerConfig {
	mgr := NewDMXManager()
	mgr.onStatusChange = onStatus
	return &ControllerConfig{
		Manager:        mgr,
		OnStatusChange: onStatus,
	}
}

// SetChannel routes a 1-512 DMX address directly to the specified universe (1 or 2).
func (cfg *ControllerConfig) SetChannel(universe int, address int16, value byte) error {
	if universe < 1 || universe > 2 {
		return fmt.Errorf("universe %d out of range (1-2)", universe)
	}
	if address < 1 || address > 512 {
		return fmt.Errorf("address %d out of range (1-512)", address)
	}
	if cfg.Manager == nil {
		return errors.New("DMX manager not initialized")
	}

	return cfg.Manager.SetChannel(universe, address, value)
}

// IsConnected reports whether any DMX interface in the manager is connected.
func (cfg *ControllerConfig) IsConnected() bool {
	if cfg == nil || cfg.Manager == nil {
		return false
	}
	return cfg.Manager.IsConnected()
}

// Close cleanly shuts down all universes managed by ControllerConfig.
func (cfg *ControllerConfig) Close() error {
	if cfg == nil || cfg.Manager == nil {
		return nil
	}
	return cfg.Manager.Close()
}

// UniverseStatus describes the port and connection state of a single DMX universe.
type UniverseStatus struct {
	Universe  int
	Port      string
	Connected bool
}

// / UniverseStatuses returns formatted status strings for Universes 1 and 2
// suitable for populating a Fyne widget.NewSelect dropdown.
func (m *DMXManager) UniverseStatuses() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	statuses := make([]string, 0, 2)
	for u := 1; u <= 2; u++ {
		ctrl := m.controllers[u]
		if ctrl == nil {
			statuses = append(statuses, fmt.Sprintf("U%d: Disconnected", u))
			continue
		}

		port := ctrl.PortName()
		if port == "" {
			port = ctrl.TargetPort()
		}

		if ctrl.IsConnected() {
			statuses = append(statuses, fmt.Sprintf("U%d: Connected (%s)", u, port))
		} else if port != "" {
			statuses = append(statuses, fmt.Sprintf("U%d: Waiting (%s)", u, port))
		} else {
			statuses = append(statuses, fmt.Sprintf("U%d: Disconnected", u))
		}
	}
	return statuses
}

// UniverseStatuses forwards the formatted universe status strings from the underlying DMXManager.
func (cfg *ControllerConfig) UniverseStatuses() []string {
	if cfg == nil || cfg.Manager == nil {
		return []string{"U1: Disconnected", "U2: Disconnected"}
	}
	return cfg.Manager.UniverseStatuses()
}

func (cfg *ControllerConfig) SetActiveUniverse(universe int) error {
	if cfg == nil || cfg.Manager == nil {
		return errors.New("DMX manager not initialized")
	}
	return cfg.Manager.SetActiveUniverse(universe)
}

// GetActiveUniverse returns the currently selected primary universe (1 or 2) from the underlying DMXManager.
func (cfg *ControllerConfig) GetActiveUniverse() int {
	if cfg == nil || cfg.Manager == nil {
		return 1
	}
	return cfg.Manager.GetActiveUniverse()
}

// ActiveUniverse returns the currently selected primary universe number (1 or 2).
func (m *DMXManager) ActiveUniverse() int {
	return m.GetActiveUniverse()
}

// ActiveUniverse returns the currently selected primary universe (1 or 2) from the underlying DMXManager.
func (cfg *ControllerConfig) ActiveUniverse() int {
	return cfg.GetActiveUniverse()
}

// ConnectedPorts returns a list of all currently bound/connected serial port paths.
func (m *DMXManager) ConnectedPorts() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var ports []string
	for u := 1; u <= 2; u++ {
		if ctrl := m.controllers[u]; ctrl != nil {
			p := ctrl.PortName()
			if p == "" {
				p = ctrl.TargetPort()
			}
			if p != "" {
				ports = append(ports, p)
			}
		}
	}
	return ports
}

// AssignUniverse1Port ensures the selected port path is mapped to Universe 1.
// If that port is currently on Universe 2, it swaps Universe 1 and Universe 2 in memory.
func (m *DMXManager) AssignUniverse1Port(port string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	c2 := m.controllers[2]
	if c2 != nil && (c2.PortName() == port || c2.TargetPort() == port) {
		m.controllers[1], m.controllers[2] = m.controllers[2], m.controllers[1]
		m.activeUniverse = 1
	}
}

// ConnectedPorts returns the list of active serial ports from DMXManager.
func (cfg *ControllerConfig) ConnectedPorts() []string {
	if cfg == nil || cfg.Manager == nil {
		return nil
	}
	return cfg.Manager.ConnectedPorts()
}

// AssignUniverse1Port assigns the chosen serial port to Universe 1 (and moves the other to Universe 2).
func (cfg *ControllerConfig) AssignUniverse1Port(port string) {
	if cfg == nil || cfg.Manager == nil {
		return
	}
	cfg.Manager.AssignUniverse1Port(port)
}

// GetUniversePort returns the port path and connection status for a given universe (1 or 2).
func (cfg *ControllerConfig) GetUniversePort(universe int) (string, bool) {
	if cfg == nil || cfg.Manager == nil {
		return "", false
	}
	return cfg.Manager.GetUniversePort(universe)
}
