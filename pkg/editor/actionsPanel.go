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
	ActionsPanel              *widget.List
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

	// Actions Selection Panel.
	ap.ActionsPanel = widget.NewList(
		// Function to find length.
		func() int {
			if cp.UpdateColors {
				newAction := fixture.Action{}
				newAction.Name = ap.ActionsList[cp.UpdateThisAction].Name
				newAction.Number = ap.ActionsList[cp.UpdateThisAction].Number
				newAction.Colors = strings.Split(cp.ColorSelection, ",")
				newAction.Mode = ap.ActionsList[cp.UpdateThisAction].Mode
				newAction.Fade = ap.ActionsList[cp.UpdateThisAction].Fade
				newAction.Size = ap.ActionsList[cp.UpdateThisAction].Size
				newAction.Speed = ap.ActionsList[cp.UpdateThisAction].Speed
				newAction.Rotate = ap.ActionsList[cp.UpdateThisAction].Rotate
				newAction.RotateSpeed = ap.ActionsList[cp.UpdateThisAction].RotateSpeed
				newAction.Program = ap.ActionsList[cp.UpdateThisAction].Program
				newAction.Strobe = ap.ActionsList[cp.UpdateThisAction].Strobe
				newAction.DimmerAction = ap.ActionsList[cp.UpdateThisAction].DimmerAction
				newAction.Gobo = ap.ActionsList[cp.UpdateThisAction].Gobo
				newAction.GoboSpeed = ap.ActionsList[cp.UpdateThisAction].GoboSpeed
				ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[cp.UpdateThisAction].Number, newAction)
				ap.UpdateActions = true
				ap.UpdateThisAction = ap.CurrentState
				cp.UpdateColors = false
				if restoreActionFocus != nil {
					fyne.Do(restoreActionFocus)
				}
			}

			return len(ap.ActionsList)
		},

		// Function to create list.
		func() fyne.CanvasObject {
			return container.NewVBox(

				widget.NewLabel("Actions"),

				container.NewHBox(
					widget.NewLabel("Mode"),
					common.NewFocusSelect(ap.ActionModeOptions, func(value string) {}, dimSaveButton),
				),

				container.NewHBox(
					widget.NewLabel("Colors"),
					widget.NewButton("Select", func() {}),

					container.NewHBox(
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
					),
				),

				container.NewHBox(
					widget.NewLabel("Dimmer Action"),
					widget.NewRadioGroup(ap.ActionShutterOptions, nil),
				),

				container.NewHBox(
					widget.NewLabel("Fade"),
					common.NewFocusSelect(ap.ActionFadeOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Size"),
					common.NewFocusSelect(ap.ActionSizeOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Speed"),
					common.NewFocusSelect(ap.ActionSpeedOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Rotate"),
					common.NewFocusSelect(ap.ActionRotateStaticOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Rotate Speed"),
					common.NewFocusSelect(ap.ActionRotateSpeedOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Program"),
					common.NewFocusSelect(ap.ActionProgramOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Program Speed"),
					common.NewFocusSelect(ap.ActionProgramSpeedOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Strobe"),
					common.NewFocusSelect(ap.ActionStrobeOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Gobo"),
					common.NewFocusSelect(ap.ActionGoboOptions, func(value string) {}, dimSaveButton),
				),
				container.NewHBox(
					widget.NewLabel("Gobo Change"),
					common.NewFocusSelect(ap.ActionGoboSpeedOptions, func(value string) {}, dimSaveButton),
				),
			)
		},
		// Function to update items in this list.
		func(i widget.ListItemID, o fyne.CanvasObject) {
			hideAllActionFields(o.(*fyne.Container))

			// Label
			o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).SetText("Actions")
			o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{
				Bold: true,
			}

			// Mode
			o.(*fyne.Container).Objects[ACTIONS_MODE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_MODE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Mode)
			o.(*fyne.Container).Objects[ACTIONS_MODE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {

				if value == "None" || value == "" {

					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).SetText("There is no action for this fixture")
					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{
						Italic: true,
						Bold:   true,
					}

					hideAllActionFields(o.(*fyne.Container))
					newAction := createBlankAction(ap, i)
					newAction.Mode = value
					ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
					ap.UpdateActions = true
					ap.UpdateThisAction = ap.CurrentState
				}

				if value == "Off" || value == "" {

					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action will turn off this fixture")
					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{
						Italic: true,
						Bold:   true,
					}

					hideAllActionFields(o.(*fyne.Container))
					newAction := createBlankAction(ap, i)
					newAction.Mode = value
					ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
					ap.UpdateActions = true
					ap.UpdateThisAction = ap.CurrentState
				}

				if value == "Static" {

					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action create a static scene for this fixture")
					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{
						Italic: true,
						Bold:   true,
					}

					hideAllActionFields(o.(*fyne.Container))

					newAction := createCopyOfAction(ap, i)
					newAction.Mode = value
					ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
					ap.UpdateActions = true
					ap.UpdateThisAction = ap.CurrentState

					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[SELECT].(*widget.Button).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR1].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR2].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR3].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR4].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR5].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR6].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR7].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR8].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR9].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR10].(*canvas.Rectangle).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).Horizontal = true
					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).Hidden = true

					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = !fixtureInfo.HasRotate
					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = !fixtureInfo.HasRotate
					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Options = ap.ActionRotateStaticOptions

					o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = !fixtureInfo.HasGobo
					o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = !fixtureInfo.HasGobo

				}

				if value == "Chase" {
					hideAllActionFields(o.(*fyne.Container))

					newAction := createCopyOfAction(ap, i)
					newAction.Mode = value
					ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
					ap.UpdateActions = true
					ap.UpdateThisAction = ap.CurrentState

					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action creates a chaser for this fixture")
					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{
						Italic: true,
						Bold:   true,
					}

					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[SELECT].(*widget.Button).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR1].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR2].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR3].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR4].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR5].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR6].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR7].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR8].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR9].(*canvas.Rectangle).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR10].(*canvas.Rectangle).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).Horizontal = true
					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = false

					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = !fixtureInfo.HasRotate
					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = !fixtureInfo.HasRotate
					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Options = ap.ActionRotateChaseOptions

					o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = !fixtureInfo.HasGobo
					o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = !fixtureInfo.HasGobo

					// If this fixture has no color wheel or no RGB color channels.
					// Display black and white and disable color selection box.
					if !fixtureInfo.HasColorChannel && !fixtureInfo.HasRGBChannels {

						// Disable color select button.
						o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[SELECT].(*widget.Button).SetText("N/A")
						o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[SELECT].(*widget.Button).Disable()
						// Set default colors to this actions color.
						defaultColors := []string{"White", "Black"}
						ap.ActionsList[i].Colors = defaultColors
						// Set color selection boxs to white and black.
						SetRectangleColorsFromString(cp, ap.ActionsList[i].Colors)
					}
				}
				if value == "Control" {
					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).SetText("This action controls which show is active on this fixture")
					o.(*fyne.Container).Objects[ACTIONS_LABEL].(*widget.Label).TextStyle = fyne.TextStyle{
						Italic: true,
						Bold:   true,
					}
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
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[SELECT].(*widget.Button).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR1].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR2].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR3].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR4].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR5].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR6].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR7].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR8].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR9].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR10].(*canvas.Rectangle).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).Horizontal = true
					o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = !fixtureInfo.HasGobo
					o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = !fixtureInfo.HasGobo
					// Program, only show if fixture has a program channel.
					o.(*fyne.Container).Objects[ACTIONS_PROGRAM].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = !fixtureInfo.HasProgram
					o.(*fyne.Container).Objects[ACTIONS_PROGRAM].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = !fixtureInfo.HasProgram
					// Program Speed, only show if fixture has a program speed channel.
					o.(*fyne.Container).Objects[ACTIONS_PROGRAM_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = !fixtureInfo.HasProgramSpeed
					o.(*fyne.Container).Objects[ACTIONS_PROGRAM_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = !fixtureInfo.HasProgramSpeed
				}
				if restoreActionFocus != nil {
					fyne.Do(restoreActionFocus)
				}
			}

			// Button for Color Selection.
			o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[SELECT].(*widget.Button).OnTapped = func() {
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

			// Setup the color selection box.
			setColorBoxSizes(o, cp)
			SetRectangleColorsFromString(cp, ap.ActionsList[i].Colors)

			// DimmerAction controls dimmer action: static or chaser dims master dimmer channel.
			o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).SetSelected(ap.ActionsList[i].DimmerAction)
			o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Fade)
			o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Size)
			o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Speed)
			o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Rotate)
			o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {

				// If the rotate is set to auto then we need to show the rotate speed.
				if o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Selected == "Auto" {
					o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = false
				} else {
					o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
				}

				newAction := createCopyOfAction(ap, i)
				newAction.Rotate = value
				ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
				ap.UpdateActions = true
				ap.UpdateThisAction = ap.CurrentState
				if restoreActionFocus != nil {
					fyne.Do(restoreActionFocus)
				}
			}

			// RotateSpeed
			o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].RotateSpeed)
			o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_PROGRAM].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_PROGRAM].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Program)
			o.(*fyne.Container).Objects[ACTIONS_PROGRAM].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_PROGRAM_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_PROGRAM_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].ProgramSpeed)
			o.(*fyne.Container).Objects[ACTIONS_PROGRAM_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_STROBE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_STROBE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Strobe)
			o.(*fyne.Container).Objects[ACTIONS_STROBE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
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
			o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].Gobo)
			o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
				// We have data for Gobo, but no gobo channel.
				if !ep.PopupOnlyOnce && ap.ActionsList[i].Gobo != "" && !fixtureInfo.HasGobo {
					ep.PopupOnlyOnce = true
					popupGoboErrorMessage(w, ap, &ep, fixturesConfig, dimSaveButton, restoreActionFocus)
				}

				if value == "Auto" {
					o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = false
					o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = false
				} else {
					o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
					o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
				}

				newAction := createCopyOfAction(ap, i)
				newAction.Gobo = value
				ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
				ap.UpdateActions = true
				ap.UpdateThisAction = ap.CurrentState
				if restoreActionFocus != nil {
					fyne.Do(restoreActionFocus)
				}
			}

			// Gobo Speed
			o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = nil
			o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).SetSelected(ap.ActionsList[i].GoboSpeed)
			o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).OnChanged = func(value string) {
				newAction := createCopyOfAction(ap, i)
				newAction.GoboSpeed = value
				ap.ActionsList = updateAction(ap.CurrentStateName, ap.ActionsList, ap.ActionsList[i].Number, newAction)
				ap.UpdateActions = true
				ap.UpdateThisAction = ap.CurrentState
				if restoreActionFocus != nil {
					fyne.Do(restoreActionFocus)
				}
			}
		})
	// If you click on the list, it highlights the whole panel in blue
	// Since I don't want the panel to ever be blue, I de-select it every time you select it.
	ap.ActionsPanel.OnSelected = func(id widget.ListItemID) {
		ap.ActionsPanel.Unselect(id)
	}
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
			ap.ActionsPanel.Refresh()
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

func setColorBoxSizes(o fyne.CanvasObject, cp *ColorPanel) {

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR1].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR1].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR2].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR2].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR3].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR3].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR4].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR4].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR5].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR5].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR6].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR6].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR7].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR7].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR8].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR8].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR9].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR9].(*canvas.Rectangle))

	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR10].(*canvas.Rectangle).SetMinSize(fyne.Size{Height: 5, Width: 8})
	cp.Rectanges = append(cp.Rectanges, o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR10].(*canvas.Rectangle))
}

func hideAllActionFields(o fyne.CanvasObject) {

	// Color Selection.
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[SELECT].(*widget.Button).Hidden = true
	// Color Display Boxes.
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR1].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR2].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR3].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR4].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR5].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR6].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR7].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR8].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR9].(*canvas.Rectangle).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_COLORS].(*fyne.Container).Objects[COLOR_SELECTION_BOX].(*fyne.Container).Objects[COLOR10].(*canvas.Rectangle).Hidden = true
	// Shutter
	o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_SHUTTER].(*fyne.Container).Objects[SHUTTER_RADIO_BUTTON].(*widget.RadioGroup).Hidden = true
	// Fade
	o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_FADE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Size
	o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_SIZE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Speed
	o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Rotate
	o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_ROTATE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Rotate RotateSpeed
	o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_ROTATESPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Program
	o.(*fyne.Container).Objects[ACTIONS_PROGRAM].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_PROGRAM].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Program Speed
	o.(*fyne.Container).Objects[ACTIONS_PROGRAM_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_PROGRAM_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Strobe
	o.(*fyne.Container).Objects[ACTIONS_STROBE].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_STROBE].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Gobo
	o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_GOBO].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
	// Gobo Speed
	o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[LABEL].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[ACTIONS_GOBO_SPEED].(*fyne.Container).Objects[SELECT].(*common.FocusSelect).Hidden = true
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
		Name:         stateList[selectedState].Name, // Action Name has the same name as the state.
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
