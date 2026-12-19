//go:build darwin

package pad

/*
#cgo LDFLAGS: -framework CoreFoundation -framework CoreMIDI -framework IOKit
#include <CoreMIDI/CoreMIDI.h>

void startCoreMIDIRunLoop(void);
int isLaunchpadOnlineDarwin(void);
int openLaunchpadEndpoints(MIDIEndpointRef *outDest, MIDIEndpointRef *outSrc);
void closeLaunchpadEndpoints(MIDIEndpointRef src);
int sendCoreMIDISysex(MIDIEndpointRef dest, const unsigned char *data, int length);
*/
import "C"

import (
	"fmt"
	"runtime"
	"sync"
	"time"
	"unsafe"
)

type midiPacket struct {
	Data [3]byte
	Err  error
}

var (
	midiHubMu     sync.RWMutex
	activePacketC chan []midiPacket
	setupNotifyC  = make(chan struct{}, 1)
)

//export goMIDIPacketCallback
func goMIDIPacketCallback(status, note, velocity C.uchar) {
	midiHubMu.RLock()
	ch := activePacketC
	midiHubMu.RUnlock()

	if ch == nil {
		return
	}

	pkt := []midiPacket{{
		Data: [3]byte{byte(status), byte(note), byte(velocity)},
	}}

	select {
	case ch <- pkt:
	default:
		// Drop if consumer is momentarily full rather than blocking CoreMIDI's real-time thread.
	}
}

//export goMIDISetupChangedCallback
func goMIDISetupChangedCallback() {
	select {
	case setupNotifyC <- struct{}{}:
	default:
	}
}

func init() {
	// Anchor CoreMIDI's MIDIClientCreate and input/output ports to a dedicated OS thread running CFRunLoopRun().
	started := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		close(started)
		C.startCoreMIDIRunLoop()
	}()
	<-started
	time.Sleep(20 * time.Millisecond)
}

func checkHardwareOnline() bool {
	return C.isLaunchpadOnlineDarwin() == 1
}

type coreMIDITransport struct {
	mu      sync.Mutex
	dest    C.MIDIEndpointRef
	src     C.MIDIEndpointRef
	packets chan []midiPacket
	closed  bool
}

func discoverLaunchpad() (midiTransport, error) {
	var dest C.MIDIEndpointRef
	var src C.MIDIEndpointRef

	if C.openLaunchpadEndpoints(&dest, &src) != 1 {
		return nil, ErrNotConnected
	}

	pktCh := make(chan []midiPacket, 64)

	midiHubMu.Lock()
	if activePacketC != nil {
		close(activePacketC)
	}
	activePacketC = pktCh
	midiHubMu.Unlock()

	return &coreMIDITransport{
		dest:    dest,
		src:     src,
		packets: pktCh,
	}, nil
}

func (t *coreMIDITransport) Open() error {
	return nil
}

func (t *coreMIDITransport) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.closed {
		return nil
	}
	t.closed = true

	C.closeLaunchpadEndpoints(t.src)
	t.dest = 0
	t.src = 0

	midiHubMu.Lock()
	if activePacketC == t.packets {
		activePacketC = nil
	}
	midiHubMu.Unlock()

	close(t.packets)
	return nil
}

func (t *coreMIDITransport) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	t.mu.Lock()
	dest := t.dest
	closed := t.closed
	t.mu.Unlock()

	if closed || dest == 0 {
		return 0, ErrNotConnected
	}

	rc := C.sendCoreMIDISysex(dest, (*C.uchar)(unsafe.Pointer(&p[0])), C.int(len(p)))
	if rc != 0 {
		return 0, fmt.Errorf("coremidi: MIDISendSysex failed (status %d)", int(rc))
	}
	return len(p), nil
}

func (t *coreMIDITransport) Packets() (<-chan []midiPacket, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, ErrNotConnected
	}
	return t.packets, nil
}
