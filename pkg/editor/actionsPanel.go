// Copyright (C) 2022,2023 dhowlett99.
// This is the dmxlights fixture editor it is attached to a fixture and
// describes the fixtures properties which is then saved in the fixtures.yaml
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
// along with this program.  If not, see <http://gnu.org>.

package editor

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

type ActionPanel struct {
	Fixture                   fixture.Fixture
	ActionsPanel              *container.Scroll
	ActionsList               []fixture.Action
	ActionNameOptions         []string
	ActionColorsOptions       []string
	ActionShutterOptions      []string
	ActionModeOptions         []string
	ActionFadeOptions         []string
	ActionSizeOptions         []string
	ActionSpeedOptions        []string
	ActionRotateStaticOptions []string
	ActionRotateChaseOptions  []string
	ActionRotateSpeedOptions  []string
	ActionMusicOptions        []string
	ActionProgramOptions      []string
	ActionProgramSpeedOptions []string
	ActionStrobeOptions       []string
	ActionGoboOptions         []string
	ActionGoboSpeedOptions    []string
	UpdateActions             bool
	UpdateThisAction          int
	CurrentState              int
	CurrentStateName          string
	ErrorPanel                *ErrorPanel
	OnActionUpdated           func()
	refreshForm               func()
}

// Refresh syncs the action form controls with ap.ActionsList[0] and resets scroll position.
func (ap *ActionPanel) Refresh() {
	if ap.refreshForm != nil {
		ap.refreshForm()
	}
	if ap.ActionsPanel != nil {
		ap.ActionsPanel.Offset = fyne.Position{}
		ap.ActionsPanel.Refresh()
	}
}

const (
	LABEL int = iota
	SELECT
)

const (
	COLOR_LABEL int = iota
	COLOR_SELECT
	COLOR_SELECTION_BOX
)

const (
	SHUTTER_LABEL int = iota
	SHUTTER_RADIO_BUTTON
)

const (
	COLOR1 int = iota
	COLOR2
	COLOR3
	COLOR4
	COLOR5
	COLOR6
	COLOR7
	COLOR8
	COLOR9
	COLOR10
)

const (
	ACTIONS_LABEL int = iota
	ACTIONS_MODE
	ACTIONS_COLORS
	ACTIONS_SHUTTER
	ACTIONS_FADE
	ACTIONS_SIZE
	ACTIONS_SPEED
	ACTIONS_ROTATE
	ACTIONS_ROTATESPEED
	ACTIONS_PROGRAM
	ACTIONS_PROGRAM_SPEED
	ACTIONS_STROBE
	ACTIONS_GOBO
	ACTIONS_GOBO_SPEED
)

type ErrorPanel struct {
	Answer        bool
	PopupOnlyOnce bool
}

type actionFieldWidgets struct {
	label   *widget.Label
	control fyne.CanvasObject
}

func (f actionFieldWidgets) Show() {
	f.label.Show()
	f.control.Show()
}

func (f actionFieldWidgets) Hide() {
	f.label.Hide()
	f.control.Hide()
}

func NewActionsPanel(w fyne.Window, actionsList []fixture.Action, fixtureInfo fixture.FixtureInfo, fixturesConfig *fixture.Fixtures, dimSaveButton func(), restoreActionFocus func()) *ActionPanel {

	ap := ActionPanel{}

	ep := ErrorPanel{}
	ap.ErrorPanel = &ep

	ap.ActionsList = actionsList
	// TODO all these options should be set dynamically from fixtureInfo.
	ap.ActionModeOptions = []string{"None", "Off", "Static", "Chase", "Control"}
	ap.ActionSizeOptions = []string{"Off", "Short", "Medium", "Long"}
	ap.ActionFadeOptions = []string{"Off", "Soft", "Normal", "Sharp"}
	ap.ActionSpeedOptions = []string{"Off", "Slow", "Medium", "Fast", "VeryFast", "Music"}
	ap.ActionRotateStaticOptions = fixtureInfo.RotateStaticOptions
	ap.ActionRotateChaseOptions = fixtureInfo.RotateChaseOptions
	ap.ActionRotateSpeedOptions = fixtureInfo.RotateSpeedOptions
	ap.ActionProgramSpeedOptions = []string{"Slow", "Medium", "Fast"}
	ap.ActionMusicOptions = []string{"Off", "On"}
	ap.ActionStrobeOptions = []string{"Off", "Slow", "Medium", "Fast"}
	ap.ActionShutterOptions = []string{"Static", "Chase"}
	// ap.ActionGoboOptions are setup in the StatePanel that calls this func.
	ap.ActionGoboSpeedOptions = []string{"Slow", "Medium", "Fast"}

	cp := NewColorPickerPanel()

	modeSelect := common.NewFocusSelect(ap.ActionModeOptions, func(value string) {}, dimSaveButton)
	colorBtn := widget.NewButton("Select", func() {})
	colorRects := container.NewHBox(
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
		canvas.NewRectangle(colors.White),
	)
	shutterRadio := widget.NewRadioGroup(ap.ActionShutterOptions, nil)

	fadeSelect := common.NewFocusSelect(ap.ActionFadeOptions, func(value string) {}, dimSaveButton)
	sizeSelect := common.NewFocusSelect(ap.ActionSizeOptions, func(value string) {}, dimSaveButton)
	speedSelect := common.NewFocusSelect(ap.ActionSpeedOptions, func(value string) {}, dimSaveButton)
	rotateSelect := common.NewFocusSelect(ap.ActionRotateStaticOptions, func(value string) {}, dimSaveButton)
	rotSpeedSelect := common.NewFocusSelect(ap.ActionRotateSpeedOptions, func(value string) {}, dimSaveButton)
	progSelect := common.NewFocusSelect(ap.ActionProgramOptions, func(value string) {}, dimSaveButton)
	progSpeedSelect := common.NewFocusSelect(ap.ActionProgramSpeedOptions, func(value string) {}, dimSaveButton)
	strobeSelect := common.NewFocusSelect(ap.ActionStrobeOptions, func(value string) {}, dimSaveButton)
	goboSelect := common.NewFocusSelect(ap.ActionGoboOptions, func(value string) {}, dimSaveButton)
	goboSpeedSelect := common.NewFocusSelect(ap.ActionGoboSpeedOptions, func(value string) {}, dimSaveButton)

	colorLabel := widget.NewLabel("Colors")
	colorControls := container.NewHBox(colorBtn, colorRects)

	fields := map[int]actionFieldWidgets{
		ACTIONS_COLORS:        {colorLabel, colorControls},
		ACTIONS_FADE:          {widget.NewLabel("Fade"), fadeSelect},
		ACTIONS_SIZE:          {widget.NewLabel("Size"), sizeSelect},
		ACTIONS_SPEED:         {widget.NewLabel("Speed"), speedSelect},
		ACTIONS_ROTATE:        {widget.NewLabel("Rotate"), rotateSelect},
		ACTIONS_ROTATESPEED:   {widget.NewLabel("Rotate Speed"), rotSpeedSelect},
		ACTIONS_PROGRAM:       {widget.NewLabel("Program"), progSelect},
		ACTIONS_PROGRAM_SPEED: {widget.NewLabel("Program Speed"), progSpeedSelect},
		ACTIONS_STROBE:        {widget.NewLabel("Strobe"), strobeSelect},
		ACTIONS_GOBO:          {widget.NewLabel("Gobo"), goboSelect},
		ACTIONS_GOBO_SPEED:    {widget.NewLabel("Gobo Change"), goboSpeedSelect},
	}

	// 2-pair (4-column) compact grid for all remaining controls after Dimmer Action:
	// Row 1: Fade    | Size
	// Row 2: Speed   | Strobe
	// Row 3: Rotate  | Rotate Speed
	// Row 4: Gobo    | Gobo Change
	// Row 5: Program | Program Speed
	fieldsGrid := container.NewGridWithColumns(4,
		fields[ACTIONS_FADE].label, fields[ACTIONS_FADE].control,
		fields[ACTIONS_SIZE].label, fields[ACTIONS_SIZE].control,

		fields[ACTIONS_SPEED].label, fields[ACTIONS_SPEED].control,
		fields[ACTIONS_STROBE].label, fields[ACTIONS_STROBE].control,

		fields[ACTIONS_ROTATE].label, fields[ACTIONS_ROTATE].control,
		fields[ACTIONS_ROTATESPEED].label, fields[ACTIONS_ROTATESPEED].control,

		fields[ACTIONS_GOBO].label, fields[ACTIONS_GOBO].control,
		fields[ACTIONS_GOBO_SPEED].label, fields[ACTIONS_GOBO_SPEED].control,

		fields[ACTIONS_PROGRAM].label, fields[ACTIONS_PROGRAM].control,
		fields[ACTIONS_PROGRAM_SPEED].label, fields[ACTIONS_PROGRAM_SPEED].control,
	)

	modeAndColorRow := container.NewHBox(
		widget.NewLabel("Mode"),
		modeSelect,
		layout.NewSpacer(),
		colorLabel,
		colorControls,
	)

	shutterRow := container.NewHBox(widget.NewLabel("Dimmer Action"), shutterRadio)

	actionBox := container.NewVBox(
		widget.NewLabel("Actions"),
		modeAndColorRow,
		shutterRow,
		fieldsGrid,
	)

	setColorBoxSizes(colorRects, cp)
	ap.refreshForm = func() {
		if len(ap.ActionsList) == 0 {
			return
		}
		i := 0

		if cp.UpdateColors && cp.UpdateThisAction < len(ap.ActionsList) {
			newAction := createCopyOfAction(ap, cp.UpdateThisAction)
			newAction.Colors = strings.Split(cp.ColorSelection, ",")
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[cp.UpdateThisAction].Number, newAction)
			ap.UpdateActions = true
			ap.OnActionUpdated()
			ap.UpdateThisAction = ap.CurrentState
			cp.UpdateColors = false
		}

		mode := ap.ActionsList[i].Mode
		applyActionModeVisibility(actionBox, shutterRow, shutterRadio, colorBtn, colorRects, fieldsGrid, fields, mode, fixtureInfo, &ap, cp, i)

		// Mode
		modeSelect.OnChanged = nil
		modeSelect.SetSelected(mode)
		modeSelect.OnChanged = func(value string) {
			applyActionModeVisibility(actionBox, shutterRow, shutterRadio, colorBtn, colorRects, fieldsGrid, fields, value, fixtureInfo, &ap, cp, i)

			switch value {
			case "None", "", "Off":
				newAction := createBlankAction(ap, i)
				newAction.Mode = value
				ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
				ap.UpdateActions = true
				ap.UpdateThisAction = ap.CurrentState

			case "Static", "Chase":
				newAction := createCopyOfAction(ap, i)
				newAction.Mode = value
				ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
				ap.UpdateActions = true
				ap.UpdateThisAction = ap.CurrentState

			case "Control":
				newAction := createBlankAction(ap, i)
				newAction.Name = ap.ActionsList[i].Name
				newAction.Number = ap.ActionsList[i].Number
				newAction.Colors = []string{}
				newAction.Mode = value
				newAction.Program = ap.ActionsList[i].Program
				newAction.ProgramSpeed = ap.ActionsList[i].ProgramSpeed
				ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
				ap.UpdateActions = true
				ap.UpdateThisAction = ap.CurrentState
			}

			if ap.ActionsPanel != nil {
				ap.ActionsPanel.Refresh()
			}
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Button for Color Selection.
		colorBtn.OnTapped = func() {
			if dimSaveButton != nil {
				dimSaveButton()
			}
			cp.ActionNumber = i
			cp.Modal = widget.NewModalPopUp(
				cp.Panel,
				w.Canvas(),
			)
			cp.Modal.Show()
		}

		// Update the color selection swatches.
		SetRectangleColorsFromString(cp, ap.ActionsList[i].Colors)

		// DimmerAction controls dimmer action: static or chaser dims master dimmer channel.
		shutterRadio.OnChanged = nil
		shutterRadio.SetSelected(ap.ActionsList[i].DimmerAction)
		shutterRadio.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.DimmerAction = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Fade
		fadeSelect.OnChanged = nil
		fadeSelect.SetSelected(ap.ActionsList[i].Fade)
		fadeSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.Fade = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Size
		sizeSelect.OnChanged = nil
		sizeSelect.SetSelected(ap.ActionsList[i].Size)
		sizeSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.Size = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Speed
		speedSelect.OnChanged = nil
		speedSelect.SetSelected(ap.ActionsList[i].Speed)
		speedSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.Speed = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Rotate
		rotateSelect.OnChanged = nil
		rotateSelect.SetSelected(ap.ActionsList[i].Rotate)

		if ap.ActionsList[i].Rotate == "Auto" && fields[ACTIONS_ROTATE].control.Visible() {
			fields[ACTIONS_ROTATESPEED].Show()
		} else {
			fields[ACTIONS_ROTATESPEED].Hide()
		}

		rotateSelect.OnChanged = func(value string) {
			if value == "Auto" {
				fields[ACTIONS_ROTATESPEED].Show()
			} else {
				fields[ACTIONS_ROTATESPEED].Hide()
			}

			newAction := createCopyOfAction(ap, i)
			newAction.Rotate = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			fieldsGrid.Refresh()
			actionBox.Refresh()
			if ap.ActionsPanel != nil {
				ap.ActionsPanel.Refresh()
			}
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// RotateSpeed
		rotSpeedSelect.OnChanged = nil
		rotSpeedSelect.SetSelected(ap.ActionsList[i].RotateSpeed)
		rotSpeedSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.RotateSpeed = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Program
		progSelect.Options = ap.ActionProgramOptions
		progSelect.OnChanged = nil
		progSelect.SetSelected(ap.ActionsList[i].Program)
		progSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.Program = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Program Speed
		progSpeedSelect.OnChanged = nil
		progSpeedSelect.SetSelected(ap.ActionsList[i].ProgramSpeed)
		progSpeedSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.ProgramSpeed = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Strobe
		strobeSelect.OnChanged = nil
		strobeSelect.SetSelected(ap.ActionsList[i].Strobe)
		strobeSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.Strobe = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Gobo
		goboSelect.Options = ap.ActionGoboOptions
		goboSelect.OnChanged = nil
		goboSelect.SetSelected(ap.ActionsList[i].Gobo)

		if ap.ActionsList[i].Gobo == "Auto" && fields[ACTIONS_GOBO].control.Visible() {
			fields[ACTIONS_GOBO_SPEED].Show()
		} else {
			fields[ACTIONS_GOBO_SPEED].Hide()
		}

		goboSelect.OnChanged = func(value string) {
			if !ep.PopupOnlyOnce && ap.ActionsList[i].Gobo != "" && !fixtureInfo.HasGobo {
				ep.PopupOnlyOnce = true
				popupGoboErrorMessage(w, ap, &ep, fixturesConfig, dimSaveButton, restoreActionFocus)
			}

			if value == "Auto" {
				fields[ACTIONS_GOBO_SPEED].Show()
			} else {
				fields[ACTIONS_GOBO_SPEED].Hide()
			}

			newAction := createCopyOfAction(ap, i)
			newAction.Gobo = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			fieldsGrid.Refresh()
			actionBox.Refresh()
			if ap.ActionsPanel != nil {
				ap.ActionsPanel.Refresh()
			}
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}

		// Gobo Speed
		goboSpeedSelect.OnChanged = nil
		goboSpeedSelect.SetSelected(ap.ActionsList[i].GoboSpeed)
		goboSpeedSelect.OnChanged = func(value string) {
			newAction := createCopyOfAction(ap, i)
			newAction.GoboSpeed = value
			ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
			ap.UpdateActions = true
			ap.UpdateThisAction = ap.CurrentState
			if restoreActionFocus != nil {
				fyne.Do(restoreActionFocus)
			}
		}
	}
	ap.ActionsPanel = container.NewVScroll(actionBox)
	ap.refreshForm()
	return &ap
}
func popupGoboErrorMessage(myWindow fyne.Window, ap ActionPanel, errorPanel *ErrorPanel, fixturesConfig *fixture.Fixtures, dimSaveButton func(), restoreActionFocus func()) {
	if dimSaveButton != nil {
		dimSaveButton()
	}
	// Create a dialog for error messages.
	popupErrorPanel := &widget.PopUp{}
	// Ok button.
	okButton := widget.NewButton("Yes", func() {
		popupErrorPanel.Hide()
		errorPanel.Answer = true
		if errorPanel.Answer {
			fixConfig(ap, fixturesConfig)
			ap.Refresh()
			errorPanel.Answer = false
		}
		if restoreActionFocus != nil {
			fyne.Do(restoreActionFocus)
		}
	})
	cancelButton := widget.NewButton("No", func() {
		popupErrorPanel.Hide()
		errorPanel.Answer = false
		if restoreActionFocus != nil {
			fyne.Do(restoreActionFocus)
		}
	})
	popupErrorPanel = widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel("Title"),
			widget.NewLabel("Error Message"),
			widget.NewLabel("Question"),
			container.NewHBox(layout.NewSpacer(), cancelButton, okButton),
		),
		myWindow.Canvas(),
	)
	popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "Erorr Message"
	popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = "We have data for Gobo, but no gobo channel"
	popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = "Delete Gobo on this Action ?"
	popupErrorPanel.Show()
}

// fixConfig clears Gobo and GoboSpeed on the active state's primary action
// when the target fixture does not have a Gobo channel.
func fixConfig(ap ActionPanel, fixturesConfig *fixture.Fixtures) {
	if fixturesConfig == nil {
		return
	}
	for fIdx, item := range fixturesConfig.Fixtures {
		if item.ID == ap.Fixture.ID {
			for sIdx, state := range item.States {
				if state.Number == ap.CurrentState+1 && len(state.Actions) > 0 {
					fixturesConfig.Fixtures[fIdx].States[sIdx].Actions[0].Gobo = ""
					fixturesConfig.Fixtures[fIdx].States[sIdx].Actions[0].GoboSpeed = ""
				}
			}
		}
	}
}

// createCopyOfAction returns a copy of the action at index i with an independent Colors slice.
func createCopyOfAction(ap ActionPanel, i int) fixture.Action {
	newAction := ap.ActionsList[i]
	newAction.Colors = append([]string(nil), ap.ActionsList[i].Colors...)
	return newAction
}

// createBlankAction returns a reset fixture.Action preserving the existing action's Name and Number.
func createBlankAction(ap ActionPanel, i int) fixture.Action {
	return fixture.Action{
		Name:         ap.ActionsList[i].Name,
		Number:       ap.ActionsList[i].Number,
		Colors:       []string{},
		Mode:         "None",
		DimmerAction: "Static",
	}
}

func setColorBoxSizes(colorRects *fyne.Container, cp *ColorPanel) {
	cp.Rectanges = nil
	for idx := COLOR1; idx <= COLOR10; idx++ {
		rect := colorRects.Objects[idx].(*canvas.Rectangle)
		rect.SetMinSize(fyne.Size{Height: 5, Width: 8})
		cp.Rectanges = append(cp.Rectanges, rect)
	}
}

func hideAllActionFields(shutterRow *fyne.Container, colorRects *fyne.Container, fields map[int]actionFieldWidgets) {
	shutterRow.Hide()
	for _, f := range fields {
		f.Hide()
	}
	for _, box := range colorRects.Objects {
		box.Show()
	}
}

func applyActionModeVisibility(o *fyne.Container, shutterRow *fyne.Container, shutterRadio *widget.RadioGroup, colorBtn *widget.Button, colorRects *fyne.Container, fieldsGrid *fyne.Container, fields map[int]actionFieldWidgets, mode string, fixtureInfo fixture.FixtureInfo, ap *ActionPanel, cp *ColorPanel, i int) {
	hideAllActionFields(shutterRow, colorRects, fields)
	colorBtn.SetText("Select")
	colorBtn.Enable()
	switch mode {
	case "None", "":
		o.Objects[ACTIONS_LABEL].(*widget.Label).SetText("There is no action for this fixture")
		o.Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{Italic: true, Bold: true}
	case "Off":
		o.Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action will turn off this fixture")
		o.Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{Italic: true, Bold: true}
	case "Static":
		o.Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action create a static scene for this fixture")
		o.Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{Italic: true, Bold: true}
		fields[ACTIONS_COLORS].Show()
		if fixtureInfo.HasRotate {
			fields[ACTIONS_ROTATE].Show()
			fields[ACTIONS_ROTATE].control.(*common.FocusSelect).Options = ap.ActionRotateStaticOptions
		}
		if fixtureInfo.HasGobo {
			fields[ACTIONS_GOBO].Show()
		}
	case "Chase":
		o.Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action creates a chaser for this fixture")
		o.Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{Italic: true, Bold: true}
		fields[ACTIONS_COLORS].Show()
		shutterRow.Show()
		shutterRadio.Horizontal = true
		fields[ACTIONS_FADE].Show()
		fields[ACTIONS_SIZE].Show()
		fields[ACTIONS_SPEED].Show()
		if fixtureInfo.HasRotate {
			fields[ACTIONS_ROTATE].Show()
			fields[ACTIONS_ROTATE].control.(*common.FocusSelect).Options = ap.ActionRotateChaseOptions
		}
		if fixtureInfo.HasGobo {
			fields[ACTIONS_GOBO].Show()
		}
		if !fixtureInfo.HasColorChannel && !fixtureInfo.HasRGBChannels {
			colorBtn.SetText("N/A")
			colorBtn.Disable()
			ap.ActionsList[i].Colors = []string{"White", "Black"}
			SetRectangleColorsFromString(cp, ap.ActionsList[i].Colors)
		}
	case "Control":
		o.Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action controls which show is active on this fixture")
		o.Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{Italic: true, Bold: true}
		if fixtureInfo.HasGobo {
			fields[ACTIONS_GOBO].Show()
		}
		if fixtureInfo.HasProgram {
			fields[ACTIONS_PROGRAM].Show()
		}
		if fixtureInfo.HasProgramSpeed {
			fields[ACTIONS_PROGRAM_SPEED].Show()
		}
	}
	fieldsGrid.Refresh()
	o.Refresh()
}

// updateAction replaces the action matching id with newAction and filters out
// any other actions whose Mode is still set to "None".
func updateAction(currentStateName string, actions []fixture.Action, id int, newAction fixture.Action) []fixture.Action {
	newActions := make([]fixture.Action, 0, len(actions))
	for _, action := range actions {
		if debug {
			fmt.Printf("updateAction: Name %s Mode %s\n", newAction.Name, newAction.Mode)
		}
		if action.Number == id {
			// update the action information.
			newAction.Name = currentStateName
			newActions = append(newActions, newAction)
		} else {
			// just add what was there before.
			// Unless it's still set to None.
			if action.Mode != "None" {
				newActions = append(newActions, action)
			}
		}
	}
	return newActions
}

// CreateActionsList returns a new default fixture.Action initialized for the selected state.
func CreateActionsList(stateList []fixture.State, selectedState int) fixture.Action {
	if debug {
		fmt.Printf("createActionList with Name %s\n", stateList[selectedState].Name)
	}

	return fixture.Action{
		Name:         stateList[selectedState].Name,
		Number:       1,
		Size:         "Off",
		Rotate:       "Off",
		RotateSpeed:  "Off",
		Program:      "Off",
		ProgramSpeed: "Off",
		Strobe:       "Off",
		DimmerAction: "Static",
		Colors:       []string{"Off"},
		Mode:         "None",
		Fade:         "Off",
		Speed:        "Off",
		Gobo:         "Default",
		GoboSpeed:    "Slow",
	}
}
