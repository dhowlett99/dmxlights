package editor

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

func findModeSelect(ap *ActionPanel) *common.FocusSelect {
	actionBox := ap.ActionsPanel.Content.(*fyne.Container)
	modeAndColorRow := actionBox.Objects[1].(*fyne.Container)
	return modeAndColorRow.Objects[1].(*common.FocusSelect)
}

func findColorSelectButton(ap *ActionPanel) *widget.Button {
	actionBox := ap.ActionsPanel.Content.(*fyne.Container)
	modeAndColorRow := actionBox.Objects[1].(*fyne.Container)
	colorControls := modeAndColorRow.Objects[4].(*fyne.Container)
	return colorControls.Objects[0].(*widget.Button)
}

func TestActionsPanel_MultipleStatesDoNotShiftColors(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	win := test.NewWindow(widget.NewLabel("test"))
	t.Cleanup(win.Close)

	fixturesConfig := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{
				ID:       1,
				Name:     "PAR 1",
				Label:    "PAR1",
				Type:     "rgb",
				Group:    1,
				Number:   1,
				Universe: 1,
				Address:  1,
				Channels: []fixture.Channel{
					{Number: 1, Name: "Red1"},
					{Number: 2, Name: "Green1"},
					{Number: 3, Name: "Blue1"},
				},
			},
			{
				ID:         2,
				Name:       "Switch 1",
				Label:      "SW1",
				Type:       "switch",
				Group:      4,
				Number:     1,
				UseFixture: "PAR1",
				States: []fixture.State{
					{Number: 1, Name: "Red", ButtonColor: "Red"},
					{Number: 2, Name: "Green", ButtonColor: "Green"},
					{Number: 3, Name: "Blue", ButtonColor: "Blue"},
				},
			},
		},
	}

	info := fixture.FixtureInfo{HasRGBChannels: true}
	ap := NewActionsPanel(win, []fixture.Action{}, info, fixturesConfig, nil, nil)
	st := NewSettingsPanel(win, false, []fixture.Setting{}, 3, widget.NewButton("OK", nil))

	statesList := make([]fixture.State, len(fixturesConfig.Fixtures[1].States))
	copy(statesList, fixturesConfig.Fixtures[1].States)

	sp := NewStatePanel(statesList, ap, st, nil, nil, nil)
	ap.OnActionUpdated = func() {
		if ap.UpdateActions && ap.CurrentState >= 0 && ap.CurrentState < len(sp.StatesList) {
			sp.StatesList[ap.CurrentState].Actions = ap.ActionsList
			ap.UpdateActions = false
		}
	}

	rows := []fyne.CanvasObject{
		sp.StatePanel.CreateCell(),
		sp.StatePanel.CreateCell(),
		sp.StatePanel.CreateCell(),
	}

	swatchIndices := map[string]int{
		"Red":   0,
		"Green": 3,
		"Blue":  5,
	}

	wantColors := []string{"Red", "Green", "Blue"}
	for idx, wantColor := range wantColors {
		sp.StatePanel.UpdateCell(widget.TableCellID{Row: idx, Col: STATE_ACTIONS}, rows[idx])
		actionsBtn := rows[idx].(*fyne.Container).Objects[STATE_ACTIONS].(*widget.Button)
		test.Tap(actionsBtn)

		modeSel := findModeSelect(ap)
		modeSel.OnChanged("Static")

		colorBtn := findColorSelectButton(ap)
		test.Tap(colorBtn)

		overlay := win.Canvas().Overlays().Top()
		if overlay == nil {
			t.Fatalf("state %d: expected ColorPickerPanel overlay on canvas", idx+1)
		}

		swatchIdx := swatchIndices[wantColor]
		grid := findAdaptiveGrid(overlay)
		if grid == nil || len(grid.Objects) <= swatchIdx {
			t.Fatalf("state %d: could not find ColorPanel grid inside overlay", idx+1)
		}
		swatchStack := grid.Objects[swatchIdx].(*fyne.Container)
		swatchCheck := swatchStack.Objects[1].(*widget.Check)
		swatchCheck.SetChecked(true)

		okBtn := findButtonByText(overlay, "OK")
		if okBtn == nil {
			t.Fatalf("state %d: could not find OK button inside ColorPickerPanel", idx+1)
		}
		test.Tap(okBtn)

	}

	if ap.CurrentState >= 0 && ap.CurrentState < len(sp.StatesList) && len(ap.ActionsList) > 0 {
		sp.StatesList[ap.CurrentState].Actions = ap.ActionsList
	}
	cleaned := ClearNoneActions(sp.StatesList)

	if len(cleaned) != 3 {
		t.Fatalf("len(cleaned) = %d, want 3", len(cleaned))
	}
	for idx, wantColor := range wantColors {
		if len(cleaned[idx].Actions) != 1 {
			t.Fatalf("state %d (%s): len(Actions) = %d, want 1", idx+1, cleaned[idx].Name, len(cleaned[idx].Actions))
		}
		got := cleaned[idx].Actions[0]
		if got.Mode != "Static" {
			t.Errorf("state %d (%s): Mode = %q, want %q", idx+1, cleaned[idx].Name, got.Mode, "Static")
		}
		if !reflect.DeepEqual(got.Colors, []string{wantColor}) {
			t.Errorf("state %d (%s): Colors = %v, want [%s]", idx+1, cleaned[idx].Name, got.Colors, wantColor)
		}
	}
}

func TestFixturesPanel_FlushPendingUpdatesCommitsStates(t *testing.T) {
	fp, data, fixturesConfig, _, _, _ := newTestFixturesPanel(t)

	newStates := []fixture.State{
		{
			Number:      1,
			Name:        "Red",
			ButtonColor: "Red",
			Actions: []fixture.Action{
				{Name: "Red", Number: 1, Mode: "Static", Colors: []string{"Red"}},
			},
		},
	}

	fp.UpdateThisFixture = 2
	fp.UpdateStates = true
	fp.UpdatedStatesList = newStates
	fp.UpdateUseFixture = true
	fp.UseFixture = "Sharpy"

	fp.flushPendingUpdates(&data, fixturesConfig)

	if fp.UpdateStates || fp.UpdateUseFixture {
		t.Errorf("expected pending update flags to be cleared after flushPendingUpdates")
	}
	if fp.FixtureList[2].UseFixture != "Sharpy" {
		t.Errorf("UseFixture = %q, want %q", fp.FixtureList[2].UseFixture, "Sharpy")
	}
	if len(fp.FixtureList[2].States) != 1 || !reflect.DeepEqual(fp.FixtureList[2].States[0].Actions[0].Colors, []string{"Red"}) {
		t.Errorf("States not committed properly: %+v", fp.FixtureList[2].States)
	}
}

func childObjects(obj fyne.CanvasObject) []fyne.CanvasObject {
	if c, ok := obj.(*fyne.Container); ok {
		return c.Objects
	}
	if w, ok := obj.(fyne.Widget); ok {
		return test.WidgetRenderer(w).Objects()
	}
	return nil
}

func findAdaptiveGrid(obj fyne.CanvasObject) *fyne.Container {
	if c, ok := obj.(*fyne.Container); ok && len(c.Objects) == 12 {
		if _, isBtn := c.Objects[11].(*widget.Button); isBtn {
			return c
		}
	}
	for _, child := range childObjects(obj) {
		if found := findAdaptiveGrid(child); found != nil {
			return found
		}
	}
	return nil
}

func findButtonByText(obj fyne.CanvasObject, label string) *widget.Button {
	if btn, ok := obj.(*widget.Button); ok && btn.Text == label {
		return btn
	}
	for _, child := range childObjects(obj) {
		if found := findButtonByText(child, label); found != nil {
			return found
		}
	}
	return nil
}

func TestColorPanel_SetFromCheckStateAndSetRectangleColorsFromString(t *testing.T) {
	app := test.NewApp()
	t.Cleanup(app.Quit)

	cp := NewColorPickerPanel()
	rectsContainer := container.NewHBox()
	for i := 0; i < 10; i++ {
		rectsContainer.Add(canvas.NewRectangle(colors.White))
	}
	setColorBoxSizes(rectsContainer, cp)

	// 1. Check Red, Green, and Blue out of order -> SetFromCheckState should return
	//    canonical color order ("Red,Green,Blue") and update the first 3 swatch rectangles.
	cp.Buttons["Blue"].check.Checked = true
	cp.Buttons["Red"].check.Checked = true
	cp.Buttons["Green"].check.Checked = true

	SetFromCheckState(cp)

	if cp.ColorSelection != "Red,Green,Blue" {
		t.Errorf("ColorSelection = %q, want %q", cp.ColorSelection, "Red,Green,Blue")
	}

	wantSelected := []string{"Red", "Green", "Blue"}
	for idx, name := range wantSelected {
		wantRGBA := common.ConvertRGBtoRGBA(common.GetRGBColorByName(name))
		if cp.Rectanges[idx].FillColor != wantRGBA {
			t.Errorf("Rectanges[%d].FillColor = %v, want %v (%s)", idx, cp.Rectanges[idx].FillColor, wantRGBA, name)
		}
	}
	for idx := 3; idx < 10; idx++ {
		if cp.Rectanges[idx].FillColor != colors.White {
			t.Errorf("Rectanges[%d].FillColor = %v, want White", idx, cp.Rectanges[idx].FillColor)
		}
	}

	// 2. SetRectangleColorsFromString resets previous checkboxes and loads the new color list.
	SetRectangleColorsFromString(cp, []string{"Cyan", "Pink", "Off"})

	if cp.Buttons["Red"].check.Checked || cp.Buttons["Green"].check.Checked || cp.Buttons["Blue"].check.Checked {
		t.Errorf("expected previous Red/Green/Blue checkboxes to be cleared")
	}
	if !cp.Buttons["Cyan"].check.Checked || !cp.Buttons["Pink"].check.Checked {
		t.Errorf("expected Cyan and Pink checkboxes to be checked")
	}

	wantCyan := common.ConvertRGBtoRGBA(common.GetRGBColorByName("Cyan"))
	wantPink := common.ConvertRGBtoRGBA(common.GetRGBColorByName("Pink"))
	if cp.Rectanges[0].FillColor != wantCyan {
		t.Errorf("Rectanges[0].FillColor = %v, want Cyan (%v)", cp.Rectanges[0].FillColor, wantCyan)
	}
	if cp.Rectanges[1].FillColor != wantPink {
		t.Errorf("Rectanges[1].FillColor = %v, want Pink (%v)", cp.Rectanges[1].FillColor, wantPink)
	}
	if cp.Rectanges[2].FillColor != colors.White {
		t.Errorf("Rectanges[2].FillColor = %v, want White for 'Off'", cp.Rectanges[2].FillColor)
	}
}
