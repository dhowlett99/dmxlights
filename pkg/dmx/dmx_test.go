package dmx

import (
	"os"
	"testing"
)

// newMockController creates an in-memory DMXController without opening a serial port.
// If markConnected is true, a dummy *os.File handle is attached so IsConnected() reports true.
func newMockController(port string, markConnected bool) *DMXController {
	c := &DMXController{
		targetPort: port,
		portName:   port,
		stopCh:     make(chan struct{}),
	}
	if markConnected {
		c.file = &os.File{}
	}
	return c
}

func TestDMXManager_UniverseIsolation(t *testing.T) {
	mgr := NewDMXManager()
	ctrl1 := newMockController("/dev/cu.usbserial-A50285BI", true)
	ctrl2 := newMockController("/dev/cu.usbserial-3", true)
	mgr.controllers[1] = ctrl1
	mgr.controllers[2] = ctrl2

	if err := mgr.SetChannel(1, 10, 255); err != nil {
		t.Fatalf("unexpected error setting Universe 1 channel 10: %v", err)
	}
	if err := mgr.SetChannel(2, 10, 64); err != nil {
		t.Fatalf("unexpected error setting Universe 2 channel 10: %v", err)
	}

	if ctrl1.universe[10] != 255 {
		t.Errorf("Universe 1 ch 10 = %d, want 255", ctrl1.universe[10])
	}
	if ctrl2.universe[10] != 64 {
		t.Errorf("Universe 2 ch 10 = %d, want 64", ctrl2.universe[10])
	}
	if ctrl1.universe[11] != 0 || ctrl2.universe[11] != 0 {
		t.Errorf("adjacent channels bled over: U1[11]=%d, U2[11]=%d", ctrl1.universe[11], ctrl2.universe[11])
	}
}

func TestDMXManager_MissingSecondUniverseGraceful(t *testing.T) {
	mgr := NewDMXManager()
	mgr.controllers[1] = newMockController("/dev/cu.usbserial-A50285BI", true)
	// Universe 2 is intentionally nil (unplugged second card)

	if err := mgr.SetChannel(2, 1, 200); err != nil {
		t.Errorf("expected nil error when Universe 2 card is unplugged, got: %v", err)
	}
	if mgr.ConnectedCount() != 1 {
		t.Errorf("ConnectedCount() = %d, want 1", mgr.ConnectedCount())
	}
}

func TestControllerConfig_OutOfRangeValidation(t *testing.T) {
	cfg := NewControllerConfig(nil)
	cfg.Manager.controllers[1] = newMockController("/dev/cu.usbserial-A50285BI", true)

	tests := []struct {
		name     string
		universe int
		address  int16
		wantErr  bool
	}{
		{"valid U1 ch1", 1, 1, false},
		{"valid U2 ch512", 2, 512, false},
		{"universe 0 invalid", 0, 1, true},
		{"universe 3 invalid", 3, 1, true},
		{"address 0 invalid", 1, 0, true},
		{"address 513 invalid", 1, 513, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := cfg.SetChannel(tt.universe, tt.address, 128)
			if (err != nil) != tt.wantErr {
				t.Errorf("SetChannel(%d, %d) error = %v, wantErr %v", tt.universe, tt.address, err, tt.wantErr)
			}
		})
	}
}

func TestDMXManager_SwapAndSetActiveUniverse(t *testing.T) {
	mgr := NewDMXManager()
	ctrlA := newMockController("/dev/cu.usbserial-A50285BI", true)
	ctrlB := newMockController("/dev/cu.usbserial-3", true)
	mgr.controllers[1] = ctrlA
	mgr.controllers[2] = ctrlB

	// Switch active primary universe to 2 (swaps ctrlA and ctrlB in memory)
	if err := mgr.SetActiveUniverse(2); err != nil {
		t.Fatalf("SetActiveUniverse(2) returned unexpected error: %v", err)
	}
	if mgr.ActiveUniverse() != 2 {
		t.Errorf("ActiveUniverse() = %d, want 2", mgr.ActiveUniverse())
	}

	// Calling SetActiveUniverse(2) again should be idempotent (must NOT swap back)
	if err := mgr.SetActiveUniverse(2); err != nil {
		t.Fatalf("second SetActiveUniverse(2) returned error: %v", err)
	}

	// Sending to Universe 1 should now hit ctrlB
	if err := mgr.SetChannel(1, 5, 180); err != nil {
		t.Fatalf("SetChannel(1, 5, 180) failed: %v", err)
	}
	if ctrlB.universe[5] != 180 {
		t.Errorf("ctrlB ch 5 = %d, want 180 after swapping active universe", ctrlB.universe[5])
	}
	if ctrlA.universe[5] != 0 {
		t.Errorf("ctrlA ch 5 = %d, want 0", ctrlA.universe[5])
	}
}

func TestDMXManager_BlackoutClearsBothUniverses(t *testing.T) {
	mgr := NewDMXManager()
	ctrl1 := newMockController("/dev/cu.usbserial-A50285BI", true)
	ctrl2 := newMockController("/dev/cu.usbserial-3", true)
	mgr.controllers[1] = ctrl1
	mgr.controllers[2] = ctrl2

	_ = mgr.SetChannel(1, 1, 255)
	_ = mgr.SetChannel(2, 512, 255)

	mgr.Blackout()

	for ch := 1; ch <= 512; ch++ {
		if ctrl1.universe[ch] != 0 {
			t.Fatalf("Universe 1 ch %d = %d after Blackout, want 0", ch, ctrl1.universe[ch])
		}
		if ctrl2.universe[ch] != 0 {
			t.Fatalf("Universe 2 ch %d = %d after Blackout, want 0", ch, ctrl2.universe[ch])
		}
	}
}

func TestDMXManager_UniverseStatusesFormat(t *testing.T) {
	mgr := NewDMXManager()
	mgr.controllers[1] = newMockController("/dev/cu.usbserial-A50285BI", true)
	// Universe 2 left disconnected

	statuses := mgr.UniverseStatuses()
	if len(statuses) != 2 {
		t.Fatalf("len(UniverseStatuses()) = %d, want 2", len(statuses))
	}

	wantU1 := "U1: Connected (/dev/cu.usbserial-A50285BI)"
	wantU2 := "U2: Disconnected"
	if statuses[0] != wantU1 {
		t.Errorf("statuses[0] = %q, want %q", statuses[0], wantU1)
	}
	if statuses[1] != wantU2 {
		t.Errorf("statuses[1] = %q, want %q", statuses[1], wantU2)
	}
}
