// Copyright (C) 2022,2023,2024,2025,2026 dhowlett99.
// This is the dmxlights beam test functions.
// It generates a representation of the scanner position inside a button.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.

// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.package common

package common

import (
	"image/color"
	"testing"
)

func resetRadarTestState(t *testing.T) {
	t.Helper()
	radarMu.Lock()
	radarState = [MAX_NUMBER_OF_CHANNELS]ScannerRadarState{}
	panTiltHidden = [MAX_NUMBER_OF_CHANNELS]bool{}
	radarMu.Unlock()
}

func TestUpdateScannerRadarPositionAndPush(t *testing.T) {
	resetRadarTestState(t)
	guiButtons := make(chan ALight, 4)

	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	UpdateScannerRadarPositionAndPush(2, 1, 120, 64, red, 200, "star.png", guiButtons)

	select {
	case msg := <-guiButtons:
		if msg.Button.X != 2 || msg.Button.Y != 2 {
			t.Errorf("Button = %+v, want {X:2 Y:2}", msg.Button)
		}
		if !msg.UpdatePanTilt {
			t.Errorf("expected UpdatePanTilt = true")
		}
		if msg.Pan != 120 || msg.Tilt != 64 {
			t.Errorf("Pan/Tilt = (%d,%d), want (120,64)", msg.Pan, msg.Tilt)
		}
		if msg.Red != 255 || msg.Green != 0 || msg.Blue != 0 || msg.Brightness != 200 {
			t.Errorf("Color/Brightness = (%d,%d,%d) @ %d, want (255,0,0) @ 200", msg.Red, msg.Green, msg.Blue, msg.Brightness)
		}
		if msg.GoboIcon != "star.png" {
			t.Errorf("GoboIcon = %q, want %q", msg.GoboIcon, "star.png")
		}
	default:
		t.Fatal("expected ALight event on guiButtons channel")
	}
}

func TestUpdateScannerRadarGoboAndPush(t *testing.T) {
	resetRadarTestState(t)
	guiButtons := make(chan ALight, 4)

	blue := color.RGBA{R: 0, G: 0, B: 255, A: 255}
	UpdateScannerRadarPositionAndPush(0, 0, 50, 90, blue, 180, "circle.png", guiButtons)
	<-guiButtons

	UpdateScannerRadarGoboAndPush(0, 0, "spiral.png", guiButtons)

	select {
	case msg := <-guiButtons:
		if msg.GoboIcon != "spiral.png" {
			t.Errorf("GoboIcon = %q, want %q", msg.GoboIcon, "spiral.png")
		}
		if msg.Pan != 50 || msg.Tilt != 90 || msg.Blue != 255 || msg.Brightness != 180 {
			t.Errorf("expected existing Pan/Tilt/Color/Brightness preserved, got %+v", msg)
		}
	default:
		t.Fatal("expected ALight event after UpdateScannerRadarGoboAndPush")
	}
}

func TestUpdateChaserBeamRadarAndPush_OverridesScannerState(t *testing.T) {
	resetRadarTestState(t)
	guiButtons := make(chan ALight, 4)

	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	green := color.RGBA{R: 0, G: 255, B: 0, A: 255}

	// Set base scanner position and color.
	UpdateScannerRadarPositionAndPush(1, 0, 100, 150, red, 120, "base.png", guiButtons)
	<-guiButtons

	// Activate chaser override with green color and its own gobo.
	UpdateChaserBeamRadarAndPush(1, 0, true, green, 255, "chaser.png", guiButtons)
	msg := <-guiButtons
	if msg.Red != 0 || msg.Green != 255 || msg.Blue != 0 || msg.Brightness != 255 {
		t.Errorf("expected chaser green @ 255, got (%d,%d,%d) @ %d", msg.Red, msg.Green, msg.Blue, msg.Brightness)
	}
	if msg.GoboIcon != "chaser.png" {
		t.Errorf("GoboIcon = %q, want %q", msg.GoboIcon, "chaser.png")
	}
	if msg.Pan != 100 || msg.Tilt != 150 {
		t.Errorf("expected Pan/Tilt (100,150) preserved during chaser override, got (%d,%d)", msg.Pan, msg.Tilt)
	}

	// Empty ChaserGoboIcon falls back to scanner's GoboIcon while keeping chaser color.
	UpdateChaserBeamRadarAndPush(1, 0, true, green, 240, "", guiButtons)
	msg = <-guiButtons
	if msg.GoboIcon != "base.png" {
		t.Errorf("GoboIcon = %q, want fallback %q", msg.GoboIcon, "base.png")
	}

	// Deactivating chaser restores scanner's base color, brightness, and gobo.
	UpdateChaserBeamRadarAndPush(1, 0, false, green, 0, "", guiButtons)
	msg = <-guiButtons
	if msg.Red != 255 || msg.Green != 0 || msg.Brightness != 120 || msg.GoboIcon != "base.png" {
		t.Errorf("expected scanner state restored on chaser deactivation, got %+v", msg)
	}
}

func TestHideAndShowBeamRadar(t *testing.T) {
	resetRadarTestState(t)
	guiButtons := make(chan ALight, 16)

	HideBeamRadar(2, guiButtons)
	if !IsRowPanTiltHidden(2) {
		t.Fatalf("expected IsRowPanTiltHidden(2) = true after HideBeamRadar")
	}

	// HideBeamRadar should emit 8 HidePanTilt messages for row Y=3 (seq 2 + 1).
	if len(guiButtons) != 8 {
		t.Fatalf("len(guiButtons) = %d, want 8 HidePanTilt messages", len(guiButtons))
	}
	for x := 0; x < 8; x++ {
		msg := <-guiButtons
		if !msg.HidePanTilt || msg.Button.X != x || msg.Button.Y != 3 {
			t.Errorf("msg[%d] = %+v, want HidePanTilt at {X:%d Y:3}", x, msg, x)
		}
	}

	// While row 2 is hidden, radar updates for sequence 2 are suppressed.
	UpdateScannerRadarPositionAndPush(0, 2, 10, 20, color.RGBA{R: 255, A: 255}, 255, "", guiButtons)
	if len(guiButtons) != 0 {
		t.Errorf("expected radar update to be suppressed while row 2 is hidden, got %d messages", len(guiButtons))
	}

	// ShowBeamRadar re-enables pushes for sequence 2.
	ShowBeamRadar(2, guiButtons)
	if IsRowPanTiltHidden(2) {
		t.Fatalf("expected IsRowPanTiltHidden(2) = false after ShowBeamRadar")
	}

	UpdateScannerRadarPositionAndPush(0, 2, 10, 20, color.RGBA{R: 255, A: 255}, 255, "", guiButtons)
	if len(guiButtons) != 1 {
		t.Fatalf("expected 1 radar message after ShowBeamRadar, got %d", len(guiButtons))
	}
}

func TestBeamRadar_OutOfBoundsAndNilChannelSafe(t *testing.T) {
	resetRadarTestState(t)
	guiButtons := make(chan ALight, 4)

	// Out-of-bounds fixture and sequence indices should safely no-op without panicking.
	UpdateScannerRadarPositionAndPush(-1, 0, 10, 10, color.RGBA{}, 100, "", guiButtons)
	UpdateScannerRadarPositionAndPush(8, 0, 10, 10, color.RGBA{}, 100, "", guiButtons)
	UpdateScannerRadarGoboAndPush(99, 0, "x.png", guiButtons)
	UpdateChaserBeamRadarAndPush(-2, 0, true, color.RGBA{}, 100, "", guiButtons)
	HideBeamRadar(-1, guiButtons)
	HideBeamRadar(8, guiButtons)
	ShowBeamRadar(-1, guiButtons)
	ShowBeamRadar(8, guiButtons)

	if IsRowPanTiltHidden(-1) || IsRowPanTiltHidden(8) {
		t.Errorf("expected out-of-bounds IsRowPanTiltHidden to return false")
	}
	if len(guiButtons) != 0 {
		t.Errorf("expected 0 messages for out-of-bounds calls, got %d", len(guiButtons))
	}

	// Nil guiButtons channel should not panic.
	UpdateScannerRadarPositionAndPush(0, 0, 10, 10, color.RGBA{}, 100, "", nil)
	HideBeamRadar(0, nil)
}
