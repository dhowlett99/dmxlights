// Copyright (C) 2022,2025 dhowlett99.
// This is the dmxlights graphical user interface.
// Implemented and depends on fyne.io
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
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package gui

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/buttons"
	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/dmx"
	"github.com/dhowlett99/dmxlights/pkg/editor"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
	"github.com/dhowlett99/dmxlights/pkg/override"
	"github.com/dhowlett99/dmxlights/pkg/presets"
	"github.com/dhowlett99/dmxlights/pkg/sound"
)

const ColumnWidth int = 9

type Button struct {
	button    *noHoverButton
	rectangle *canvas.Rectangle
	container *fyne.Container
}

type MyPanel struct {
	Buttons          [][]Button
	SpeedLabel       *widget.Button
	ShiftLabel       *widget.Button
	SizeLabel        *widget.Button
	FadeLabel        *widget.Button
	VersionLabel     *widget.Button
	DisplayMode      *widget.Button
	ColorDisplay     *fyne.Container
	TiltLabel        *widget.Button
	RedLabel         *widget.Label
	GreenLabel       *widget.Label
	BlueLabel        *widget.Button // Used for Pan as well.
	SensitivityLabel *widget.Button
	MasterLabel      *widget.Button
}

func NewPanel() MyPanel {

	panel := MyPanel{}

	empty := Button{}

	panel.Buttons = [][]Button{
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
		{empty, empty, empty, empty, empty, empty, empty, empty, empty},
	}

	// Create an empty color display.
	panel.ColorDisplay = ShowColorDisplay()

	return panel
}

func (panel *MyPanel) LabelRightHandButtons() {
	panel.UpdateButtonLabel(8, 1, ">")
	panel.UpdateButtonLabel(8, 2, ">")
	panel.UpdateButtonLabel(8, 3, ">")

	panel.UpdateButtonLabel(8, 4, "FLOOD")
	panel.UpdateButtonLabel(8, 5, "SAVE")
	panel.UpdateButtonLabel(8, 6, "START.STOP")
	panel.UpdateButtonLabel(8, 7, "STROBE")

	panel.UpdateButtonLabel(8, 8, "BLACK.OUT")
}

func (panel *MyPanel) ListenAndSendToGUI(guiButtons chan common.ALight, GuiFlashButtons [][]common.ALight) {
	go func() {
		for {
			alight := <-guiButtons
			if !alight.ColorDisplay {
				panel.UpdateButtonColor(alight, GuiFlashButtons)
			}

			if alight.ColorDisplay {
				panel.UpdateColorDisplayWidget(alight.ColorDisplayControl)
			}
		}
	}()
}

const Red = 0
const Orange = 1
const Yellow = 2
const Green = 3
const Cyan = 4
const Blue = 5
const Purple = 6
const Magenta = 7

const Crimson = 8
const DarkOrange = 9
const Gold = 10
const ForestGreen = 11
const Aqua = 12
const SkyBlue = 13
const DarkPurple = 14
const Pink = 15

const Salmon = 16
const LightOrange = 17
const Olive = 18
const LawnGreen = 19
const Teal = 20
const LightBlue = 21
const Violet = 22
const White = 23

func (panel *MyPanel) UpdateColorDisplayWidget(control common.ColorDisplayControl) {

	// Clear all colors.
	for box := range panel.ColorDisplay.Objects {
		panel.ColorDisplay.Objects[box].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Grey
		panel.ColorDisplay.Objects[box].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	panel.ColorDisplay.Hidden = false
	fyne.Do(func() {
		panel.ColorDisplay.Refresh()
	})

	if control.Red {
		panel.ColorDisplay.Objects[Red].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Red
		panel.ColorDisplay.Objects[Red].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Orange {
		panel.ColorDisplay.Objects[Orange].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Orange
		panel.ColorDisplay.Objects[Orange].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Yellow {
		panel.ColorDisplay.Objects[Yellow].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Yellow
		panel.ColorDisplay.Objects[Yellow].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Green {
		panel.ColorDisplay.Objects[Green].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Green
		panel.ColorDisplay.Objects[Green].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Cyan {
		panel.ColorDisplay.Objects[Cyan].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Cyan
		panel.ColorDisplay.Objects[Cyan].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Blue {
		panel.ColorDisplay.Objects[Blue].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Blue
		panel.ColorDisplay.Objects[Blue].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Purple {
		panel.ColorDisplay.Objects[Purple].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Purple
		panel.ColorDisplay.Objects[Purple].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Magenta {
		panel.ColorDisplay.Objects[Magenta].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Magenta
		panel.ColorDisplay.Objects[Magenta].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}

	if control.Crimson {
		panel.ColorDisplay.Objects[Crimson].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Crimson
		panel.ColorDisplay.Objects[Crimson].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.DarkOrange {
		panel.ColorDisplay.Objects[DarkOrange].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.DarkOrange
		panel.ColorDisplay.Objects[DarkOrange].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Gold {
		panel.ColorDisplay.Objects[Gold].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Gold
		panel.ColorDisplay.Objects[Gold].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.ForestGreen {
		panel.ColorDisplay.Objects[ForestGreen].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.ForestGreen
		panel.ColorDisplay.Objects[ForestGreen].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Aqua {
		panel.ColorDisplay.Objects[Aqua].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Aqua
		panel.ColorDisplay.Objects[Aqua].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.SkyBlue {
		panel.ColorDisplay.Objects[SkyBlue].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.SkyBlue
		panel.ColorDisplay.Objects[SkyBlue].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.DarkPurple {
		panel.ColorDisplay.Objects[DarkPurple].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.DarkPurple
		panel.ColorDisplay.Objects[DarkPurple].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Pink {
		panel.ColorDisplay.Objects[Pink].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Pink
		panel.ColorDisplay.Objects[Pink].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}

	if control.Salmon {
		panel.ColorDisplay.Objects[Salmon].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Salmon
		panel.ColorDisplay.Objects[Salmon].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.LightOrange {
		panel.ColorDisplay.Objects[LightOrange].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.LightOrange
		panel.ColorDisplay.Objects[LightOrange].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Olive {
		panel.ColorDisplay.Objects[Olive].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Olive
		panel.ColorDisplay.Objects[Olive].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.LawnGreen {
		panel.ColorDisplay.Objects[LawnGreen].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.LawnGreen
		panel.ColorDisplay.Objects[LawnGreen].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Teal {
		panel.ColorDisplay.Objects[Teal].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Teal
		panel.ColorDisplay.Objects[Teal].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.LightBlue {
		panel.ColorDisplay.Objects[LightBlue].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.LightBlue
		panel.ColorDisplay.Objects[LightBlue].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.Violet {
		panel.ColorDisplay.Objects[Violet].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.Violet
		panel.ColorDisplay.Objects[Violet].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}
	if control.White {
		panel.ColorDisplay.Objects[White].(*fyne.Container).Objects[0].(*canvas.Rectangle).FillColor = colors.White
		panel.ColorDisplay.Objects[White].(*fyne.Container).Objects[0].(*canvas.Rectangle).Hidden = false
	}

	fyne.Do(func() {
		panel.ColorDisplay.Hidden = false
		panel.ColorDisplay.Refresh()
	})
}

func (panel *MyPanel) UpdateButtonColor(alight common.ALight, GuiFlashButtons [][]common.ALight) {

	// Shortcut to label a status bar item (independent of grid X/Y coordinates).
	if alight.UpdateStatus {
		fyne.Do(func() {
			panel.UpdateStatusBar(alight.Status, alight.Hidden, alight.Which)
		})
		return
	}

	// Silently ignore fixtures beyond the 8-column GUI/Launchpad grid (e.g., 9+ sub-fixtures in a MultiFixtureDevice).
	if alight.Button.X < 0 || alight.Button.X > 8 || alight.Button.Y < 0 || alight.Button.Y > 8 {
		return
	}

	// Shortcut to label a button.
	if alight.UpdateLabel {
		fyne.Do(func() {
			panel.UpdateButtonLabel(alight.Button.X, alight.Button.Y, alight.Label)
		})
		return
	}

	// We're not flashing. Reset this button so it's not flashing.
	if !alight.Flash {

		// If the GuiFlashButtons array has a true value for this button,
		// Then there must be a thread flashing the lamp right now.
		// So we can assume its listening for a stop command.
		if GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash {
			GuiFlashButtons[alight.Button.X][alight.Button.Y].FlashStopChannel <- true
			GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash = false
		}

		// Take into account the brightness.
		Red := (float64(alight.Red) / 100) * (float64(alight.Brightness) / 2.55)
		Green := (float64(alight.Green) / 100) * (float64(alight.Brightness) / 2.55)
		Blue := (float64(alight.Blue) / 100) * (float64(alight.Brightness) / 2.55)

		color := color.RGBA{}
		color.R = uint8(Red)
		color.G = uint8(Green)
		color.B = uint8(Blue)
		color.A = 255

		fyne.Do(func() {
			panel.Buttons[alight.Button.X][alight.Button.Y].rectangle.FillColor = color
			panel.Buttons[alight.Button.X][alight.Button.Y].rectangle.Refresh()
		})
	} else {

		// Stop any existing flashing.
		if GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash {
			GuiFlashButtons[alight.Button.X][alight.Button.Y].FlashStopChannel <- true
			GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash = false
		}

		// Let everyone know that we're flashing.
		GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash = true

		// We create a thread to flash the button.
		go func() {
			for {
				// Turn on.
				// Convert the RGB color into RGBA for the fyne.io GUI.
				fyne.Do(func() {
					panel.Buttons[alight.Button.X][alight.Button.Y].rectangle.FillColor = common.ConvertRGBtoRGBA(alight.OnColor)
					panel.Buttons[alight.Button.X][alight.Button.Y].rectangle.Refresh()
				})

				// We wait for a stop message or 250ms which ever comes first.
				select {
				case <-GuiFlashButtons[alight.Button.X][alight.Button.Y].FlashStopChannel:
					return
				case <-time.After(250 * time.Millisecond):
				}

				// Turn off.
				// Convert the RGB color into RGBA for the fyne.io GUI.
				fyne.Do(func() {
					panel.Buttons[alight.Button.X][alight.Button.Y].rectangle.FillColor = common.ConvertRGBtoRGBA(alight.OffColor)
					panel.Buttons[alight.Button.X][alight.Button.Y].rectangle.Refresh()
				})

				// We wait for a stop message or 250ms which ever comes first.
				select {
				case <-GuiFlashButtons[alight.Button.X][alight.Button.Y].FlashStopChannel:
					return
				case <-time.After(250 * time.Millisecond):
				}
			}
		}()
	}
}

func (panel *MyPanel) UpdateButtonLabel(X int, Y int, label string) {
	// If the label contains a space, replace it with a new line.
	label = strings.Replace(label, " ", "\n", 2)
	// If the label contains a period, replace it with a new line.
	label = strings.Replace(label, ".", "\n", 2)
	fyne.Do(func() {
		panel.Buttons[X][Y].button.Text = label
		panel.Buttons[X][Y].button.Refresh()
	})
}

func (panel *MyPanel) UpdateStatusBar(label string, hide bool, which string) {
	if which == "speed" {
		panel.SpeedLabel.SetText(label)
	}
	if which == "shift" {
		panel.ShiftLabel.SetText(label)
	}
	if which == "size" {
		panel.SizeLabel.SetText(label)
	}
	if which == "fade" {
		panel.FadeLabel.SetText(label)
	}
	if which == "tilt" {
		panel.TiltLabel.SetText(label)
	}
	if which == "red" {
		panel.RedLabel.SetText(label)
	}
	if which == "green" {
		panel.GreenLabel.SetText(label)
	}
	if which == "blue" || which == "pan" {
		panel.BlueLabel.SetText(label)
	}
	if which == "sensitivity" {
		panel.SensitivityLabel.SetText(label)
	}
	if which == "master" {
		panel.MasterLabel.SetText(label)
	}
	if which == "displaymode" {
		panel.DisplayMode.SetText(label)
	}
	if which == "version" {
		panel.VersionLabel.SetText(label)
	}
}

func (panel *MyPanel) ConvertButtonImageToIcon(filename string) []byte {

	iconImage, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}

	return iconImage
}

func (panel *MyPanel) GetButtonColor(X int, Y int) color.Color {
	return panel.Buttons[X][Y].rectangle.FillColor
}

type Device struct {
	Name   string
	Status bool
}

func (panel *MyPanel) PopupNotFoundMessage(myWindow fyne.Window, dmxInterface Device, launchPad Device) (modal *widget.PopUp) {

	title := widget.NewLabel("Information")

	// Ok button.
	button := widget.NewButton("OK", func() {
		modal.Hide()
	})

	var dmxStatus *widget.Label
	dmxName := widget.NewLabel(dmxInterface.Name)
	if dmxInterface.Status {
		dmxStatus = widget.NewLabel("Connected")
	} else {
		dmxStatus = widget.NewLabel("Not Connected")
	}

	var launchpadStatus *widget.Label
	launchpadName := widget.NewLabel(launchPad.Name)
	if launchPad.Status {
		launchpadStatus = widget.NewLabel("Connected")
	} else {
		launchpadStatus = widget.NewLabel("Not Connected")
	}

	modal = widget.NewModalPopUp(
		container.NewVBox(
			title,
			container.NewHBox(dmxName, layout.NewSpacer(), dmxStatus),
			container.NewHBox(launchpadName, layout.NewSpacer(), launchpadStatus),
			widget.NewLabel(""),
			container.NewHBox(layout.NewSpacer(), layout.NewSpacer(), button),
		),
		myWindow.Canvas(),
	)

	modal.Show()

	return modal

}

// The latest version of the fyne.io toolkit implemnent a grey color
// which hovers over buttons when place the mouse over the button.
// Which stops us seeing the button colors.
// So we extend the button wiget to have a null MouseIn func.
type noHoverButton struct {
	widget.Button
}

// A null MouseIn func.
func (nhb *noHoverButton) MouseIn() {}

// A exteneded button functon with no hover affect.
func newNoHoverButton(label string, tapped func()) *noHoverButton {
	button := &noHoverButton{}
	button.ExtendBaseWidget(button)
	button.OnTapped = tapped
	button.SetText(label)
	return button
}

func (panel *MyPanel) GenerateRow(myWindow fyne.Window, rowNumber int,
	sequences []*common.Sequence,
	this *buttons.CurrentState,
	eventsForLaunchpad chan common.ALight,
	guiButtons chan common.ALight,
	dmxController *dmx.ControllerConfig,
	groupConfig *fixture.Groups,
	fixturesConfig *fixture.Fixtures,
	commandChannels []chan common.Command,
	replyChannels []chan common.Sequence,
	updateChannels []chan common.Sequence,
	dmxInterfacePresent bool,
	SwitchOverrides *[][]common.Override) *fyne.Container {

	var popup *widget.PopUp

	containers := []*fyne.Container{}
	for columnNumber := 0; columnNumber < ColumnWidth; columnNumber++ {
		button := Button{}
		Y := rowNumber
		X := columnNumber

		var skipPopup bool
		button.button = newNoHoverButton("     ", func() {
			// Preset 24 is now the freeze button.
			if Y == 7 && X == 7 {
				skipPopup = true
			}

			if X == 8 && Y == 5 || X > 7 || Y < 5 || Y > 7 {
				skipPopup = true
			}
			if this.SavePreset {
				if !skipPopup {

					// Popup name
					title := widget.NewLabel("Save Presets")

					// Preset name.
					presetInput := widget.NewEntry()
					presetInput.Text = presets.GetPresetNumber(X, Y)
					presetLabel := widget.NewLabel("Preset Name")
					preset := container.NewAdaptiveGrid(3, presetLabel, presetInput, layout.NewSpacer())

					if this.PresetsStore[fmt.Sprint(X)+","+fmt.Sprint(Y-1)].Label != "" {
						presetInput.SetText(this.PresetsStore[fmt.Sprint(X)+","+fmt.Sprint(Y-1)].Label)
					}

					// Button color.
					buttonColorSelect := widget.NewSelect([]string{"White", "Red", "Orange", "Yellow", "Green", "Cyan", "Blue", "Purple", "Pink", "Black"}, func(value string) {})
					buttonColorSelect.Selected = this.PresetsStore[fmt.Sprint(X)+","+fmt.Sprint(Y-1)].ButtonColor

					buttonColorLabel := widget.NewLabel("Button Color")
					buttonColor := container.NewAdaptiveGrid(3, buttonColorLabel, buttonColorSelect, layout.NewSpacer())

					// Save button.
					buttonSave := widget.NewButton("OK", func() {})

					// Cancel button.
					buttonCancel := widget.NewButton("Cancel", func() {
						presets.RemovePreset(this.PresetsStore, X, Y)
						// Unused preset is set to yellow.
						common.LightLamp(common.Button{X: X, Y: Y - 1}, colors.PresetYellow, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
						buttons.SavePresetOff(this, eventsForLaunchpad, guiButtons)
						popup.Hide()
					})

					decideContents := container.NewHBox(layout.NewSpacer(), buttonCancel, buttonSave)
					decide := container.NewAdaptiveGrid(3, layout.NewSpacer(), layout.NewSpacer(), decideContents)

					form := container.NewVBox(title, preset, buttonColor, decide)

					// Layout of settings panel.
					popup = widget.NewModalPopUp(
						form,
						myWindow.Canvas(),
					)

					// Setup OK buttons action.
					buttonSave.OnTapped = func() {

						popup.Hide()
						if presetInput.Text == "" { // We clicked cancel so give up labelling.
							return
						}
						this.PresetsStore[fmt.Sprint(X)+","+fmt.Sprint(Y-1)] = presets.Preset{Label: presetInput.Text, State: true, Selected: true, ButtonColor: buttonColorSelect.Selected}
						if Y == common.FREEZE_BUTTON.Y && X == common.FREEZE_BUTTON.X {
							fmt.Printf("We are trying to save to freeze button\n")
							return
						}
						presets.SavePresets(this.PresetsStore, this.ProjectName)
						presets.RefreshPresets(eventsForLaunchpad, guiButtons, this.PresetsStore)
					}
					popup.Show()
				}
			}
			this.GUI = true
			buttons.ProcessButtons(X, Y-1, sequences, this, eventsForLaunchpad, guiButtons, dmxController, fixturesConfig, commandChannels, replyChannels, updateChannels)

			skipPopup = false
		})
		if X == 8 && Y == 0 {
			button := widget.NewButton("DMXLIGI", func() {
				fixturePanel, err := editor.NewFixturePanel(this, sequences, myWindow, groupConfig, fixturesConfig, eventsForLaunchpad, guiButtons, commandChannels, SwitchOverrides)
				if err != nil {
					fmt.Printf("config not found for Group %d and Fixture %d  - %s\n", Y, X, err)
					return
				}
				fixturePanel.Show()

			}) // button widget
			myLogo := canvas.NewImageFromFile("dmxlights.png")
			container1 := container.NewStack(
				button,
				myLogo,
			)
			containers = append(containers, container1)
		} else {
			button.rectangle = canvas.NewRectangle(colors.White)
			size := fyne.Size{}
			size.Height = 80
			size.Width = 80
			button.rectangle.SetMinSize(size)
			button.container = container.NewStack(button.rectangle, button.button)
			containers = append(containers, button.container)
		}
		button.button.Importance = widget.LowImportance
		NewButton := Button{}
		NewButton.button = button.button
		NewButton.container = button.container
		NewButton.rectangle = button.rectangle
		panel.Buttons[columnNumber][rowNumber] = NewButton

	}

	row0 := container.New(layout.NewHBoxLayout(), containers[0], containers[1], containers[2], containers[3], containers[4], containers[5], containers[6], containers[7], containers[8])

	return row0
}

func NewFixtureEditor(this *buttons.CurrentState, sequences []*common.Sequence, myWindow fyne.Window, groupConfig *fixture.Groups, fixturesConfig *fixture.Fixtures, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, commandChannels []chan common.Command, SwitchOverrides *[][]common.Override) error {

	fixturePanel, err := editor.NewFixturePanel(this, sequences, myWindow, groupConfig, fixturesConfig, eventsForLaunchpad, guiButtons, commandChannels, SwitchOverrides)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	fixturePanel.Show()
	return nil
}

func PopupErrorMessage(myWindow fyne.Window, errorMessage string) {
	// Create a dialog for error messages.
	popupErrorPanel := &widget.PopUp{}
	// Ok button.
	button := widget.NewButton("OK", func() {
		popupErrorPanel.Hide()
	})

	popupErrorPanel = widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel("Title"),
			widget.NewLabel("Error Message"),
			container.NewHBox(layout.NewSpacer(), button),
		),
		myWindow.Canvas(),
	)

	popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "Erorr Message"
	popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = errorMessage
	popupErrorPanel.Show()
}

func AreYouSureDialog(myWindow fyne.Window, message string) *widget.PopUp {

	// Create a dialog for error messages.
	popupAreYouSurePanel := &widget.PopUp{}

	// Ok button.
	buttonOK := widget.NewButton("Quit Without Saving Project", func() {
		popupAreYouSurePanel.Hide()
		os.Exit(0)
	})

	buttonCancel := widget.NewButton("Cancel", func() {
		popupAreYouSurePanel.Hide()
	})

	popupAreYouSurePanel = widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel("Project Has Changed"),
			widget.NewLabel("If you quit with out saving"),
			widget.NewLabel("your changes will be lost"),
			widget.NewLabel(message),
			container.NewHBox(buttonCancel, buttonOK),
		),
		myWindow.Canvas(),
	)

	return popupAreYouSurePanel
}

// MakeToolbar generates a tool bar at the top of the main window.
func MakeToolbar(myWindow fyne.Window, sequences []*common.Sequence, dmxController *dmx.ControllerConfig,
	guiButtons chan common.ALight, eventsForLaunchPad chan common.ALight, commandChannels []chan common.Command, updateChannels []chan common.Sequence,
	fixturesConfig *fixture.Fixtures, startConfig *fixture.Fixtures, this *buttons.CurrentState) *widget.Toolbar {

	// Project open.
	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.FolderOpenIcon(), func() {
			FileOpen(myWindow, startConfig, this, sequences, dmxController, fixturesConfig,
				commandChannels, eventsForLaunchPad, guiButtons, updateChannels)
		}),

		// Project save.
		widget.NewToolbarAction(theme.FileIcon(), func() {
			FileSave(myWindow, startConfig, fixturesConfig, commandChannels)
		}),

		widget.NewToolbarSeparator(),
		widget.NewToolbarAction(theme.SettingsIcon(), func() {
			modal := RunSettingsPopUp(myWindow, this.SoundConfig, guiButtons, eventsForLaunchPad, this.DmxControllerConfig, this.LaunchpadName)
			modal.Resize(fyne.NewSize(250, 250))
			modal.Show()
		}),
	)
	return toolbar
}

// Open file.
func FileOpen(myWindow fyne.Window, startConfig *fixture.Fixtures, this *buttons.CurrentState, sequences []*common.Sequence, dmxController *dmx.ControllerConfig, fixturesConfig *fixture.Fixtures,
	commandChannels []chan common.Command, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, updateChannels []chan common.Sequence) {

	fileOpener := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err == nil && reader != nil {
			newFixturesConfig, err := fixture.LoadFixturesReader(reader)
			if err != nil {
				fmt.Printf("dmxlights: error failed to load fixtures: %s\n", err.Error())
				PopupErrorMessage(myWindow, err.Error())
				return
			} else {
				// Reset the startConfig.
				startConfig.Fixtures = []fixture.Fixture{}
				startConfig.Fixtures = append(startConfig.Fixtures, newFixturesConfig.Fixtures...)
				filename := filepath.Base(reader.URI().String())
				result := strings.Split(filename, ".")
				this.ProjectName = result[0]
				myWindow.SetTitle("DMX Lights:" + this.ProjectName)

				// Copy the newFixtures into the old pointer to the fixtures config.
				fixturesConfig.Fixtures = newFixturesConfig.Fixtures

				// Populate the fixture info.
				fixture.PopulateFixturesInfo(fixturesConfig)

				// Create a new set of overrides.
				override.CreateOverrides(this.SwitchSequenceNumber, fixturesConfig, this.SwitchOverrides)

				// Stop all the sequences.
				cmd := common.Command{
					Action: common.Reset,
				}
				common.SendCommandToAllSequence(cmd, commandChannels)

				// Update the fixtures config in all the sequences.
				cmd = common.Command{
					Action: common.UpdateFixturesConfig,
					Args: []common.Arg{
						{Name: "FixturesConfig", Value: fixturesConfig},
					},
				}
				common.SendCommandToAllSequence(cmd, commandChannels)

				this.PresetsStore, err = presets.LoadPresets(this.ProjectName)
				if err != nil {
					// If this project doesn't have a preset store file, create one.
					presets.SavePresets(this.PresetsStore, this.ProjectName)
				}
			}
			buttons.Clear(this, sequences, fixturesConfig, commandChannels, eventsForLaunchpad, guiButtons, updateChannels)
		}
	}, myWindow)
	pwd, _ := os.Getwd()
	currentmfolder, _ := filepath.Abs(pwd + "/projects")
	if currentmfolder != "" {
		mfileURI := storage.NewFileURI(currentmfolder)
		mfileLister, _ := storage.ListerForURI(mfileURI)
		fileOpener.SetLocation(mfileLister)
		fileOpener.SetFilter(&storage.ExtensionFileFilter{
			Extensions: []string{
				".yaml",
			},
		})
	}
	fileOpener.Show()
}

func FileSave(myWindow fyne.Window, startConfig *fixture.Fixtures, fixturesConfig *fixture.Fixtures, commandChannels []chan common.Command) {
	fileSaver := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err == nil && writer != nil {
			err = fixture.SaveFixturesWriter(writer, fixturesConfig)
			if err != nil {
				fmt.Printf("dmxlights: error failed to save fixtures: %s\n", err.Error())
			}
			// Reset the startConfig.
			startConfig.Fixtures = []fixture.Fixture{}
			startConfig.Fixtures = append(startConfig.Fixtures, fixturesConfig.Fixtures...)
		}
	}, myWindow)
	pwd, _ := os.Getwd()
	currentmfolder, _ := filepath.Abs(pwd + "/" + "projects")
	if currentmfolder != "" {
		mfileURI := storage.NewFileURI(currentmfolder)
		mfileLister, _ := storage.ListerForURI(mfileURI)

		fileSaver.SetLocation(mfileLister)
		fileSaver.SetFilter(&storage.ExtensionFileFilter{
			Extensions: []string{
				".yaml",
			},
		})
		filename := strings.Split(myWindow.Title(), ":")
		fileSaver.SetFileName(filename[1] + ".yaml")
	}
	fileSaver.Show()

}

func RunSettingsPopUp(w fyne.Window, soundConfig *sound.SoundConfig,
	guiButtons chan common.ALight, eventsForLaunchPad chan common.ALight, dmxControllerConfig *dmx.ControllerConfig, launchPadName string) (modal *widget.PopUp) {

	initialAudioInput := soundConfig.GetDeviceName()
	selectedAudioInput := initialAudioInput

	// Ok button (created early so focus helpers can update its Importance).
	button := widget.NewButton("OK", func() {})
	button.Importance = widget.HighImportance

	dimSaveButton := func() {
		if button != nil {
			button.Importance = widget.MediumImportance
			button.Refresh()
		}
	}

	restoreSettingsFocus := func() {
		if w != nil && w.Canvas() != nil {
			w.Canvas().Unfocus()
		}
		if button != nil && !button.Disabled() {
			button.Importance = widget.HighImportance
			button.Refresh()
		}
	}

	title := widget.NewLabel("Settings")
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	launchpadLabel := widget.NewLabel("Midi Interface Installed")

	// Launchpad configuration.
	launchPads := []string{launchPadName}
	launchpadSelect := common.NewFocusSelect(launchPads, func(value string) {
		fyne.Do(restoreSettingsFocus)
	}, dimSaveButton)
	launchpadSelect.PlaceHolder = launchPadName

	// Start of DMX Universe Selection.
	formatPortStatus := func(port string, connected bool) string {
		if port == "" {
			return "Not connected"
		}
		if connected {
			return fmt.Sprintf("Connected (%s)", port)
		}
		return fmt.Sprintf("Waiting (%s)", port)
	}

	dmxUniverse1Label := widget.NewLabel("Universe 1")
	dmxUniverse2Label := widget.NewLabel("Universe 2")

	var dmxInterfaceSelect1 *common.FocusSelect
	dmxInterfaceSelect2 := widget.NewLabel("Not connected")
	portStatusMap := make(map[string]string)

	refreshUniverseStatus := func() {
		rawPorts := dmxControllerConfig.ConnectedPorts()
		curU1Port, curU1Conn := dmxControllerConfig.GetUniversePort(1)
		curU2Port, curU2Conn := dmxControllerConfig.GetUniversePort(2)

		newMap := make(map[string]string)
		var newOptions []string

		for _, p := range rawPorts {
			isConnected := (p == curU1Port && curU1Conn) || (p == curU2Port && curU2Conn)
			label := formatPortStatus(p, isConnected)
			newOptions = append(newOptions, label)
			newMap[label] = p
		}
		if len(newOptions) == 0 {
			newOptions = []string{"Not connected"}
		}

		portStatusMap = newMap
		dmxInterfaceSelect1.Options = newOptions

		if curU1Port == "" {
			dmxInterfaceSelect1.Selected = ""
			dmxInterfaceSelect1.PlaceHolder = "Not connected"
		} else {
			dmxInterfaceSelect1.Selected = formatPortStatus(curU1Port, curU1Conn)
		}
		dmxInterfaceSelect1.Refresh()

		dmxInterfaceSelect2.SetText(formatPortStatus(curU2Port, curU2Conn))
	}

	stopSettingsRefresh := make(chan struct{})
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopSettingsRefresh:
				return
			case <-ticker.C:
				fyne.Do(refreshUniverseStatus)
			}
		}
	}()

	dmxInterfaceSelect1 = common.NewFocusSelect([]string{"Not connected"}, func(selectedLabel string) {
		rawPort, ok := portStatusMap[selectedLabel]
		if ok && rawPort != "" {
			dmxControllerConfig.AssignUniverse1Port(rawPort)
			fmt.Printf("Assigned Universe 1 to %s\n", rawPort)
			refreshUniverseStatus()
		}
		fyne.Do(restoreSettingsFocus)
	}, dimSaveButton)

	// Populate initial status for both Universe 1 and Universe 2.
	refreshUniverseStatus()
	// End of DMX universe selection.

	// Audio interface configuration.
	audioInterfaceLabel := widget.NewLabel("Select Audio Input")
	audioInterfaceSelect := common.NewFocusSelect(soundConfig.GetSoundConfig(), func(audioValue string) {
		if audioValue != "" {
			selectedAudioInput = audioValue
		}
		fyne.Do(restoreSettingsFocus)
	}, dimSaveButton)
	audioInterfaceSelect.PlaceHolder = selectedAudioInput

	var cleanupKeys func()
	var closeOnce sync.Once
	closeModal := func() {
		closeOnce.Do(func() {
			if cleanupKeys != nil {
				cleanupKeys()
			}
			close(stopSettingsRefresh)
			modal.Hide()
		})
	}

	// Save / OK action (runs on OK click OR Return/Enter key).
	doSave := func() {
		closeModal()
		if selectedAudioInput != "" && selectedAudioInput != initialAudioInput {
			soundConfig.StopSoundConfig()
			soundConfig.StartSoundConfig(selectedAudioInput, guiButtons, eventsForLaunchPad)
		}
	}

	// Cancel action (runs on Escape key).
	doCancel := func() {
		closeModal()
	}

	button.OnTapped = doSave

	// Layout of settings panel.
	modal = widget.NewModalPopUp(
		container.NewVBox(
			title,
			container.NewHBox(dmxUniverse1Label, dmxInterfaceSelect1),
			container.NewHBox(dmxUniverse2Label, dmxInterfaceSelect2),
			container.NewHBox(launchpadLabel, launchpadSelect),
			container.NewHBox(audioInterfaceLabel, audioInterfaceSelect),
			widget.NewLabel(""),
			container.NewHBox(layout.NewSpacer(), button),
		),
		w.Canvas(),
	)

	cleanupKeys = common.BindKeyboard(w.Canvas(), doCancel, doSave)

	return modal
}

func ShowColorDisplay() *fyne.Container {

	red := Button{}
	red.rectangle = canvas.NewRectangle(colors.Red)
	red.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	red.rectangle.StrokeColor = color.Black
	red.rectangle.StrokeWidth = 1
	red.rectangle.Hidden = true
	red.container = container.NewStack(red.rectangle)

	orange := Button{}
	orange.rectangle = canvas.NewRectangle(colors.Orange)
	orange.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	orange.rectangle.StrokeColor = color.Black
	orange.rectangle.StrokeWidth = 1
	orange.rectangle.Hidden = true
	orange.container = container.NewStack(orange.rectangle)

	yellow := Button{}
	yellow.rectangle = canvas.NewRectangle(colors.Yellow)
	yellow.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	yellow.rectangle.StrokeColor = color.Black
	yellow.rectangle.StrokeWidth = 1
	yellow.rectangle.Hidden = true
	yellow.container = container.NewStack(yellow.rectangle)

	green := Button{}
	green.rectangle = canvas.NewRectangle(colors.Green)
	green.rectangle.Hidden = true
	green.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	green.rectangle.StrokeColor = color.Black
	green.rectangle.StrokeWidth = 1
	green.rectangle.Hidden = true
	green.container = container.NewStack(green.rectangle)

	cyan := Button{}
	cyan.rectangle = canvas.NewRectangle(colors.Cyan)
	cyan.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	cyan.rectangle.StrokeColor = color.Black
	cyan.rectangle.StrokeWidth = 1
	cyan.rectangle.Hidden = true
	cyan.container = container.NewStack(cyan.rectangle)

	blue := Button{}
	blue.rectangle = canvas.NewRectangle(colors.Blue)
	blue.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	blue.rectangle.StrokeColor = color.Black
	blue.rectangle.StrokeWidth = 1
	blue.rectangle.Hidden = true
	blue.container = container.NewStack(blue.rectangle)

	purple := Button{}
	purple.rectangle = canvas.NewRectangle(colors.Purple)
	purple.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	purple.rectangle.StrokeColor = color.Black
	purple.rectangle.StrokeWidth = 1
	purple.rectangle.Hidden = true
	purple.container = container.NewStack(purple.rectangle)

	pink := Button{}
	pink.rectangle = canvas.NewRectangle(colors.Pink)
	pink.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	pink.rectangle.StrokeColor = color.Black
	pink.rectangle.StrokeWidth = 1
	pink.rectangle.Hidden = true
	pink.container = container.NewStack(pink.rectangle)

	crimsom := Button{}
	crimsom.rectangle = canvas.NewRectangle(colors.Crimson)
	crimsom.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	crimsom.rectangle.StrokeColor = color.Black
	crimsom.rectangle.StrokeWidth = 1
	crimsom.rectangle.Hidden = true
	crimsom.container = container.NewStack(crimsom.rectangle)

	darkOrange := Button{}
	darkOrange.rectangle = canvas.NewRectangle(colors.DarkOrange)
	darkOrange.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	darkOrange.rectangle.StrokeColor = color.Black
	darkOrange.rectangle.StrokeWidth = 1
	darkOrange.rectangle.Hidden = true
	darkOrange.container = container.NewStack(darkOrange.rectangle)

	gold := Button{}
	gold.rectangle = canvas.NewRectangle(colors.Gold)
	gold.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	gold.rectangle.StrokeColor = color.Black
	gold.rectangle.StrokeWidth = 1
	gold.rectangle.Hidden = true
	gold.container = container.NewStack(gold.rectangle)

	forestGreen := Button{}
	forestGreen.rectangle = canvas.NewRectangle(colors.ForestGreen)
	forestGreen.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	forestGreen.rectangle.StrokeColor = color.Black
	forestGreen.rectangle.StrokeWidth = 1
	forestGreen.rectangle.Hidden = true
	forestGreen.container = container.NewStack(forestGreen.rectangle)

	aqua := Button{}
	aqua.rectangle = canvas.NewRectangle(colors.Aqua)
	aqua.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	aqua.rectangle.StrokeColor = color.Black
	aqua.rectangle.StrokeWidth = 1
	aqua.rectangle.Hidden = true
	aqua.container = container.NewStack(aqua.rectangle)

	skyBlue := Button{}
	skyBlue.rectangle = canvas.NewRectangle(colors.SkyBlue)
	skyBlue.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	skyBlue.rectangle.StrokeColor = color.Black
	skyBlue.rectangle.StrokeWidth = 1
	skyBlue.rectangle.Hidden = true
	skyBlue.container = container.NewStack(skyBlue.rectangle)

	darkPurple := Button{}
	darkPurple.rectangle = canvas.NewRectangle(colors.DarkPurple)
	darkPurple.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	darkPurple.rectangle.StrokeColor = color.Black
	darkPurple.rectangle.StrokeWidth = 1
	darkPurple.rectangle.Hidden = true
	darkPurple.container = container.NewStack(darkPurple.rectangle)

	salmon := Button{}
	salmon.rectangle = canvas.NewRectangle(colors.Salmon)
	salmon.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	salmon.rectangle.StrokeColor = color.Black
	salmon.rectangle.StrokeWidth = 1
	salmon.rectangle.Hidden = true
	salmon.container = container.NewStack(salmon.rectangle)

	lightOrange := Button{}
	lightOrange.rectangle = canvas.NewRectangle(colors.LightOrange)
	lightOrange.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	lightOrange.rectangle.StrokeColor = color.Black
	lightOrange.rectangle.StrokeWidth = 1
	lightOrange.rectangle.Hidden = true
	lightOrange.container = container.NewStack(lightOrange.rectangle)

	olive := Button{}
	olive.rectangle = canvas.NewRectangle(colors.Olive)
	olive.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	olive.rectangle.StrokeColor = color.Black
	olive.rectangle.StrokeWidth = 1
	olive.rectangle.Hidden = true
	olive.container = container.NewStack(olive.rectangle)

	lawnGreen := Button{}
	lawnGreen.rectangle = canvas.NewRectangle(colors.LawnGreen)
	lawnGreen.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	lawnGreen.rectangle.StrokeColor = color.Black
	lawnGreen.rectangle.StrokeWidth = 1
	lawnGreen.rectangle.Hidden = true
	lawnGreen.container = container.NewStack(lawnGreen.rectangle)

	teal := Button{}
	teal.rectangle = canvas.NewRectangle(colors.Teal)
	teal.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	teal.rectangle.StrokeColor = color.Black
	teal.rectangle.StrokeWidth = 1
	teal.rectangle.Hidden = true
	teal.container = container.NewStack(teal.rectangle)

	lightBlue := Button{}
	lightBlue.rectangle = canvas.NewRectangle(colors.LightBlue)
	lightBlue.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	lightBlue.rectangle.StrokeColor = color.Black
	lightBlue.rectangle.StrokeWidth = 1
	lightBlue.rectangle.Hidden = true
	lightBlue.container = container.NewStack(lightBlue.rectangle)

	violet := Button{}
	violet.rectangle = canvas.NewRectangle(colors.Violet)
	violet.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	violet.rectangle.StrokeColor = color.Black
	violet.rectangle.StrokeWidth = 1
	violet.rectangle.Hidden = true
	violet.container = container.NewStack(violet.rectangle)

	white := Button{}
	white.rectangle = canvas.NewRectangle(colors.White)
	white.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	white.rectangle.StrokeColor = color.Black
	white.rectangle.StrokeWidth = 1
	white.rectangle.Hidden = true
	white.container = container.NewStack(white.rectangle)

	magenta := Button{}
	magenta.rectangle = canvas.NewRectangle(colors.Magenta)
	magenta.rectangle.SetMinSize(fyne.Size{Height: 5, Width: 5})
	magenta.rectangle.StrokeColor = color.Black
	magenta.rectangle.StrokeWidth = 1
	magenta.rectangle.Hidden = true
	magenta.container = container.NewStack(magenta.rectangle)

	return container.New(
		layout.NewAdaptiveGridLayout(8),

		// Top row.
		red.container,
		orange.container,
		yellow.container,
		green.container,
		cyan.container,
		blue.container,
		purple.container,
		magenta.container,

		// Middle row.
		crimsom.container,
		darkOrange.container,
		gold.container,
		forestGreen.container,
		aqua.container,
		skyBlue.container,
		darkPurple.container,
		pink.container,

		// Bottom row.
		salmon.container,
		lightOrange.container,
		olive.container,
		lawnGreen.container,
		teal.container,
		lightBlue.container,
		violet.container,
		white.container,
	)
}
