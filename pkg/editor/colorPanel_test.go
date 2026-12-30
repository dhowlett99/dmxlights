package editor

import (
	"testing"

	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"github.com/dhowlett99/dmxlights/pkg/colors"
)

func TestColorPanel_SingleVsMultiSelection(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	cp := NewColorPickerPanel()
	rectsContainer := container.NewHBox()
	for i := 0; i < 10; i++ {
		rectsContainer.Add(canvas.NewRectangle(colors.White))
	}
	setColorBoxSizes(rectsContainer, cp)

	// 1. Multi-selection mode (SingleSelection == false, e.g. Chase mode):
	//    Checking Red and Blue keeps both checked.
	cp.SingleSelection = false
	cp.Buttons["Red"].check.SetChecked(true)
	cp.Buttons["Blue"].check.SetChecked(true)

	if !cp.Buttons["Red"].check.Checked || !cp.Buttons["Blue"].check.Checked {
		t.Fatalf("expected both Red and Blue to remain checked in multi-selection mode")
	}

	SetFromCheckState(cp)
	if cp.ColorSelection != "Red,Blue" {
		t.Errorf("ColorSelection = %q, want %q", cp.ColorSelection, "Red,Blue")
	}

	// 2. Single-selection mode (SingleSelection == true, e.g. Static mode):
	//    Checking Green automatically unchecks Red and Blue.
	cp.SingleSelection = true
	cp.Buttons["Green"].check.SetChecked(true)

	if !cp.Buttons["Green"].check.Checked {
		t.Fatalf("expected Green to be checked")
	}
	if cp.Buttons["Red"].check.Checked || cp.Buttons["Blue"].check.Checked {
		t.Errorf("expected Red and Blue to be unchecked in single-selection mode")
	}

	SetFromCheckState(cp)
	if cp.ColorSelection != "Green" {
		t.Errorf("ColorSelection = %q, want %q", cp.ColorSelection, "Green")
	}

	// 3. SetRectangleColorsFromString in SingleSelection mode only loads the first valid color.
	SetRectangleColorsFromString(cp, []string{"Cyan", "Pink", "Yellow"})
	if !cp.Buttons["Cyan"].check.Checked {
		t.Errorf("expected Cyan to be checked")
	}
	if cp.Buttons["Pink"].check.Checked || cp.Buttons["Yellow"].check.Checked {
		t.Errorf("expected Pink and Yellow to remain unchecked when SingleSelection is true")
	}
}
