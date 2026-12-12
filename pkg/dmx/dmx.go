// Copyright (C) 2022,2023 dhowlett99.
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

// DMXManager coordinates multiple FTDI OpenDMX interfaces mapped by universe number (1, 2, ...).
type DMXManager struct {
	mu             sync.RWMutex
	controllers    map[int]*DMXController
	activeUniverse int // Which card receives default SetChannel() output (defaults to 1)
	stopWatcher    chan struct{}
	watcherOnce    sync.Once
}

// NewDMXManager initializes an empty multi-universe DMX manager.
func NewDMXManager() *DMXManager {
	return &DMXManager{
		controllers:    make(map[int]*DMXController),
		activeUniverse: 1,
		stopWatcher:    make(chan struct{}),
	}
}

// SetActiveUniverse directs all default DMX output to the chosen card (1, 2, ...)
// and sends a blackout frame to the previously active card so lights don't freeze.
func (m *DMXManager) SetActiveUniverse(universe int) error {
	m.mu.Lock()
	if _, exists := m.controllers[universe]; !exists {
		m.mu.Unlock()
		return fmt.Errorf("universe %d not found", universe)
	}
	prevUniverse := m.activeUniverse
	prevCtrl := m.controllers[prevUniverse]
	m.activeUniverse = universe
	m.mu.Unlock()

	if prevUniverse != universe && prevCtrl != nil {
		var blackout [512]byte
		prevCtrl.SetUniverse(blackout)
	}
	return nil
}

// ActiveUniverse returns the currently selected output universe ID (1..N).
func (m *DMXManager) ActiveUniverse() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.activeUniverse < 1 {
		return 1
	}
	return m.activeUniverse
}

// AddUniverse binds a specific FTDI serial port path (e.g. "/dev/cu.usbserial-A50285BI")
// to a universe ID and starts its independent render loop.
func (m *DMXManager) AddUniverse(universe int, portPath string, onStatus func(port string, connected bool)) error {
	if universe < 1 {
		return fmt.Errorf("universe %d must be >= 1", universe)
	}
	if portPath == "" {
		return errors.New("portPath cannot be empty when adding a specific universe")
	}

	m.mu.Lock()
	for u, existing := range m.controllers {
		if u != universe && existing.targetPort == portPath {
			m.mu.Unlock()
			return fmt.Errorf("port %s is already assigned to universe %d", portPath, u)
		}
	}
	old := m.controllers[universe]
	m.mu.Unlock()

	if old != nil {
		old.Close()
	}

	// Create and connect outside m.mu.Lock() so onStatus callbacks can safely query DMXManager
	ctrl := NewDMXControllerForPort(portPath, onStatus)

	m.mu.Lock()
	m.controllers[universe] = ctrl
	m.mu.Unlock()

	return nil
}

// DiscoverAndBindAll scans for all connected FTDI interfaces and assigns them sequentially
// to universes 1..N (skipping any ports already bound). Returns the number of newly added universes.
func (m *DMXManager) DiscoverAndBindAll(onStatus func(universe int, port string, connected bool)) (int, error) {
	ports, err := FindFTDIPorts()
	if err != nil {
		return 0, err
	}

	m.mu.Lock()
	usedPorts := make(map[string]bool)
	nextUniverse := 1
	for u, ctrl := range m.controllers {
		usedPorts[ctrl.targetPort] = true
		if u >= nextUniverse {
			nextUniverse = u + 1
		}
	}

	type pendingBind struct {
		universe int
		port     string
	}
	var toBind []pendingBind
	for _, port := range ports {
		if usedPorts[port] {
			continue
		}
		toBind = append(toBind, pendingBind{
			universe: nextUniverse,
			port:     port,
		})
		usedPorts[port] = true
		nextUniverse++
	}
	m.mu.Unlock()

	// Start each controller outside m.mu.Lock() so initial status callbacks don't deadlock
	for _, item := range toBind {
		univ := item.universe
		port := item.port

		var cb func(string, bool)
		if onStatus != nil {
			cb = func(p string, conn bool) {
				onStatus(univ, p, conn)
			}
		}

		ctrl := NewDMXControllerForPort(port, cb)

		m.mu.Lock()
		m.controllers[univ] = ctrl
		m.mu.Unlock()
	}

	return len(toBind), nil
}

// StartHotPlugWatcher polls for newly connected FTDI adapters every interval
// and automatically binds them to the next available universe (1..N).
func (m *DMXManager) StartHotPlugWatcher(interval time.Duration, onStatus func(universe int, port string, connected bool)) {
	if interval <= 0 {
		interval = 1 * time.Second
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-m.stopWatcher:
				return
			case <-ticker.C:
				_, _ = m.DiscoverAndBindAll(onStatus)
			}
		}
	}()
}

// SetChannel sets a DMX channel (1-512) on the specified universe.
func (m *DMXManager) SetChannel(universe int, channel int16, value byte) error {
	m.mu.RLock()
	ctrl, exists := m.controllers[universe]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("universe %d not configured", universe)
	}
	return ctrl.SetChannel(channel, value)
}

// SetUniverse updates all 512 channels on the specified universe at once.
func (m *DMXManager) SetUniverse(universe int, channels [512]byte) error {
	m.mu.RLock()
	ctrl, exists := m.controllers[universe]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("universe %d not configured", universe)
	}
	ctrl.SetUniverse(channels)
	return nil
}

// Controller returns the underlying DMXController for a universe, if configured.
func (m *DMXManager) Controller(universe int) (*DMXController, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ctrl, ok := m.controllers[universe]
	return ctrl, ok
}

// ConnectedCount returns how many configured DMX universes currently have an active USB connection.
func (m *DMXManager) ConnectedCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	count := 0
	for _, ctrl := range m.controllers {
		if ctrl.IsConnected() {
			count++
		}
	}
	return count
}

// UniverseStatuses returns a sorted list of human-readable status strings for all configured universes.
func (m *DMXManager) UniverseStatuses() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.controllers) == 0 {
		return []string{"Not Found"}
	}

	ids := make([]int, 0, len(m.controllers))
	for id := range m.controllers {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	statuses := make([]string, 0, len(ids))
	for _, id := range ids {
		ctrl := m.controllers[id]
		if ctrl.IsConnected() {
			statuses = append(statuses, fmt.Sprintf("U%d: Connected (%s)", id, ctrl.PortName()))
		} else {
			statuses = append(statuses, fmt.Sprintf("U%d: Disconnected (%s)", id, ctrl.targetPort))
		}
	}
	return statuses
}

// CloseAll cleanly stops the hot-plug watcher, all render loops, and closes all serial ports.
func (m *DMXManager) CloseAll() {
	m.watcherOnce.Do(func() {
		if m.stopWatcher != nil {
			close(m.stopWatcher)
		}
	})

	m.mu.Lock()
	defer m.mu.Unlock()

	for id, ctrl := range m.controllers {
		ctrl.Close()
		delete(m.controllers, id)
	}
}

// --- Backwards-compatible wrapper ---

// ControllerConfig holds the active port/manager and forwards channel updates to the active controller.
type ControllerConfig struct {
	controller     *DMXController
	Manager        *DMXManager
	OnStatusChange func(connected bool)
}

// PortName safely returns the active serial port name.
func (cfg *ControllerConfig) PortName() string {
	if cfg == nil {
		return ""
	}
	if cfg.Manager != nil {
		if ctrl, ok := cfg.Manager.Controller(cfg.Manager.ActiveUniverse()); ok {
			return ctrl.PortName()
		}
		return ""
	}
	if cfg.controller == nil {
		return ""
	}
	return cfg.controller.PortName()
}

// SetChannel updates a DMX channel (1-512) on the currently active card.
func (cfg *ControllerConfig) SetChannel(index int16, data byte) error {
	if cfg == nil {
		return errors.New("DMX controller config not initialized")
	}
	if cfg.Manager != nil {
		return cfg.Manager.SetChannel(cfg.Manager.ActiveUniverse(), index, data)
	}
	if cfg.controller == nil {
		return errors.New("DMX controller config not initialized")
	}
	return cfg.controller.SetChannel(index, data)
}

// SetUniverseChannel lets callers address any specific universe (1..N).
func (cfg *ControllerConfig) SetUniverseChannel(universe int, index int16, data byte) error {
	if cfg == nil || cfg.Manager == nil {
		return errors.New("DMX manager not initialized")
	}
	if universe < 1 {
		universe = 1
	}
	return cfg.Manager.SetChannel(universe, index, data)
}

// SetActiveUniverse switches which connected DMX card receives all default output.
func (cfg *ControllerConfig) SetActiveUniverse(universe int) error {
	if cfg == nil || cfg.Manager == nil {
		return errors.New("DMX manager not initialized")
	}
	return cfg.Manager.SetActiveUniverse(universe)
}

// ActiveUniverse returns the currently selected output universe (1..N).
func (cfg *ControllerConfig) ActiveUniverse() int {
	if cfg == nil || cfg.Manager == nil {
		return 1
	}
	return cfg.Manager.ActiveUniverse()
}

// IsConnected reports whether at least one DMX serial interface is currently active.
func (cfg *ControllerConfig) IsConnected() bool {
	if cfg == nil {
		return false
	}
	if cfg.Manager != nil {
		return cfg.Manager.ConnectedCount() > 0
	}
	if cfg.controller == nil {
		return false
	}
	return cfg.controller.IsConnected()
}

// UniverseStatuses exposes the multi-universe status list through ControllerConfig.
func (cfg *ControllerConfig) UniverseStatuses() []string {
	if cfg == nil {
		return []string{"Not Found"}
	}
	if cfg.Manager != nil {
		return cfg.Manager.UniverseStatuses()
	}
	if cfg.controller != nil && cfg.controller.IsConnected() {
		return []string{"Connected:" + cfg.controller.PortName()}
	}
	return []string{"Not Found"}
}

// NewConfigForController wraps an existing DMXController in a legacy ControllerConfig.
func NewConfigForController(ctrl *DMXController) *ControllerConfig {
	return &ControllerConfig{
		controller: ctrl,
	}
}

// NewDmXController preserves the original single-interface constructor while delegating
// to the thread-safe DMXController implementation.
func NewDmXController() (*DMXController, *ControllerConfig, error) {
	cfg := &ControllerConfig{}
	ctrl := NewDMXControllerForPort("", func(_ string, connected bool) {
		if cfg.OnStatusChange != nil {
			cfg.OnStatusChange(connected)
		}
	})
	cfg.controller = ctrl
	return ctrl, cfg, nil
}
