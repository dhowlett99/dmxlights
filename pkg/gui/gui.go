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
// along with this program.  If not, see <http://gnu.org>.

package gui

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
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
	"github.com/dhowlett99/dmxlights/pkg/icons"
	"github.com/dhowlett99/dmxlights/pkg/override"
	"github.com/dhowlett99/dmxlights/pkg/presets"
	"github.com/dhowlett99/dmxlights/pkg/sound"

	_ "embed"
)

// ... your existing imports ...

//go:embed padlights_icon.png
var padlightsIconBytes []byte

var padlightsTileResource = fyne.NewStaticResource("padlights_icon.png", padlightsIconBytes)

const ColumnWidth int = 9

type Button struct {
	button      *noHoverButton
	rectangle   *canvas.Rectangle
	iconRow     *fyne.Container
	labelBox    *fyne.Container
	container   *fyne.Container
	rawLabel    string
	iconNames   []string
	panTiltBox  *fyne.Container
	panTiltH    *canvas.Line
	panTiltV    *canvas.Line
	panTiltDot  *canvas.Circle
	panTiltGobo *canvas.Image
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
	mu               *sync.Mutex
	buttonQueue      chan func()
}

func NewPanel() MyPanel {

	panel := MyPanel{}

	panel.mu = &sync.Mutex{}
	panel.buttonQueue = make(chan func(), 64)
	go func() {
		for fn := range panel.buttonQueue {
			fn()
		}
	}()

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
	labels := map[int]string{
		1: ">",
		2: ">",
		3: ">",
		4: "FLOOD",
		5: "SAVE",
		6: "START STOP",
		7: "STROBE",
		8: "BLACK OUT",
	}
	fyne.Do(func() {
		for y, text := range labels {
			if panel.Buttons[8][y].button != nil {
				panel.Buttons[8][y].button.rawLabel = text
			}
			if panel.mu != nil {
				panel.mu.Lock()
				panel.Buttons[8][y].rawLabel = text
				panel.mu.Unlock()
			}
			panel.renderButtonText(8, y, text)
		}
	})
}

func (panel *MyPanel) ListenAndSendToGUI(guiButtons chan common.ALight, GuiFlashButtons [][]common.ALight) {
	go func() {
		var pendingUI atomic.Int32
		for {
			alight := <-guiButtons

			// Drop high-frequency radar/derby animation frames if Fyne's main thread
			// is paused (e.g., macOS sleep) so the UI queue never backs up overnight.
			// TODO put the derby back here
			//isAnimationFrame := alight.UpdatePanTilt || alight.UpdateDerby
			isAnimationFrame := alight.UpdatePanTilt
			if isAnimationFrame && pendingUI.Load() > 32 {
				continue
			}

			pendingUI.Add(1)
			msg := alight
			go func() {
				defer pendingUI.Add(-1)
				if !msg.ColorDisplay {
					panel.UpdateButtonColor(msg, GuiFlashButtons)
				} else {
					panel.UpdateColorDisplayWidget(msg.ColorDisplayControl)
				}
			}()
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

	fyne.Do(func() {
		// Clear all colors.
		for box := range panel.ColorDisplay.Objects {
			rect := panel.ColorDisplay.Objects[box].(*fyne.Container).Objects[0].(*canvas.Rectangle)
			rect.FillColor = colors.Grey
			rect.Hidden = false
		}

		setBox := func(idx int, c color.Color) {
			rect := panel.ColorDisplay.Objects[idx].(*fyne.Container).Objects[0].(*canvas.Rectangle)
			rect.FillColor = c
			rect.Hidden = false
		}

		if control.Red {
			setBox(Red, colors.Red)
		}
		if control.Orange {
			setBox(Orange, colors.Orange)
		}
		if control.Yellow {
			setBox(Yellow, colors.Yellow)
		}
		if control.Green {
			setBox(Green, colors.Green)
		}
		if control.Cyan {
			setBox(Cyan, colors.Cyan)
		}
		if control.Blue {
			setBox(Blue, colors.Blue)
		}
		if control.Purple {
			setBox(Purple, colors.Purple)
		}
		if control.Magenta {
			setBox(Magenta, colors.Magenta)
		}

		if control.Crimson {
			setBox(Crimson, colors.Crimson)
		}
		if control.DarkOrange {
			setBox(DarkOrange, colors.DarkOrange)
		}
		if control.Gold {
			setBox(Gold, colors.Gold)
		}
		if control.ForestGreen {
			setBox(ForestGreen, colors.ForestGreen)
		}
		if control.Aqua {
			setBox(Aqua, colors.Aqua)
		}
		if control.SkyBlue {
			setBox(SkyBlue, colors.SkyBlue)
		}
		if control.DarkPurple {
			setBox(DarkPurple, colors.DarkPurple)
		}
		if control.Pink {
			setBox(Pink, colors.Pink)
		}

		if control.Salmon {
			setBox(Salmon, colors.Salmon)
		}
		if control.LightOrange {
			setBox(LightOrange, colors.LightOrange)
		}
		if control.Olive {
			setBox(Olive, colors.Olive)
		}
		if control.LawnGreen {
			setBox(LawnGreen, colors.LawnGreen)
		}
		if control.Teal {
			setBox(Teal, colors.Teal)
		}
		if control.LightBlue {
			setBox(LightBlue, colors.LightBlue)
		}
		if control.Violet {
			setBox(Violet, colors.Violet)
		}
		if control.White {
			setBox(White, colors.White)
		}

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

	// Shortcut to label a button (UpdateButtonLabel dispatches via fyne.Do itself).
	if alight.UpdateLabel {
		panel.UpdateButtonLabel(alight.Button.X, alight.Button.Y, alight.Label)
		return
	}

	// Shortcut to set fixture icons on a grid button.
	if alight.UpdateIcon {
		panel.UpdateButtonIcons(alight.Button.X, alight.Button.Y, alight.Icons)
		return
	}

	if alight.HidePanTilt {
		x, y := alight.Button.X, alight.Button.Y
		fyne.Do(func() {
			btn := panel.Buttons[x][y]
			if btn.panTiltBox != nil && btn.panTiltBox.Visible() {
				btn.panTiltBox.Hide()
			}
		})
		return
	}

	if alight.ShowPanTilt {
		x, y := alight.Button.X, alight.Button.Y
		fyne.Do(func() {
			btn := panel.Buttons[x][y]
			if btn.panTiltBox != nil && !btn.panTiltBox.Visible() {
				btn.panTiltBox.Show()
			}
		})
		return
	}

	if alight.UpdatePanTilt {
		x, y := alight.Button.X, alight.Button.Y
		b := float32(alight.Brightness)
		if b < 0 {
			b = 0
		}
		if b > 255 {
			b = 255
		}
		norm := b / 255.0

		// 1. Scale diameter together with brightness: 5px (dim) -> 22px (full).
		dotSize := 5.0 + norm*17.0
		half := dotSize / 2.0

		// 2. Scale RGB intensity together with brightness: 15% dim floor -> 100% full.
		colorScale := 0.15 + norm*0.85
		dotColor := color.RGBA{
			R: uint8(float32(alight.Red) * colorScale),
			G: uint8(float32(alight.Green) * colorScale),
			B: uint8(float32(alight.Blue) * colorScale),
			A: 255,
		}

		cx := 10 + (float32(alight.Pan)/255.0)*60.0
		cy := 10 + (float32(alight.Tilt)/255.0)*60.0

		goboRes := icons.GetTintedGoboIcon(alight.GoboIcon, dotColor)

		fyne.Do(func() {
			btn := panel.Buttons[x][y]
			if btn.panTiltBox != nil && btn.panTiltDot != nil {
				if !btn.panTiltBox.Visible() {
					btn.panTiltBox.Show()
				}

				if goboRes != nil && btn.panTiltGobo != nil {
					// Scale gobo icon slightly larger (12px -> 26px) so the pattern details stay crisp
					goboSize := 12.0 + norm*14.0
					goboHalf := goboSize / 2.0

					btn.panTiltDot.Hide()
					if btn.panTiltGobo.Resource != goboRes {
						btn.panTiltGobo.Resource = goboRes
					}
					btn.panTiltGobo.Resize(fyne.NewSize(goboSize, goboSize))
					btn.panTiltGobo.Move(fyne.NewPos(cx-goboHalf, cy-goboHalf))
					btn.panTiltGobo.Show()
					btn.panTiltGobo.Refresh()
				} else {
					if btn.panTiltGobo != nil {
						btn.panTiltGobo.Hide()
					}
					btn.panTiltDot.FillColor = dotColor
					btn.panTiltDot.Resize(fyne.NewSize(dotSize, dotSize))
					btn.panTiltDot.Move(fyne.NewPos(cx-half, cy-half))
					btn.panTiltDot.Show()
					btn.panTiltDot.Refresh()
				}
			}
		})
		return
	}

	// We're not flashing. Reset this button so it's not flashing.
	if !alight.Flash {

		// If the GuiFlashButtons array has a true value for this button,
		// Then there must be a thread flashing the lamp right now.
		// So we can assume its listening for a stop command.
		if GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash {
			select {
			case GuiFlashButtons[alight.Button.X][alight.Button.Y].FlashStopChannel <- true:
			default:
			}
			GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash = false
		}

		// Take into account the brightness.
		Red := (float64(alight.Red) / 100) * (float64(alight.Brightness) / 2.55)
		Green := (float64(alight.Green) / 100) * (float64(alight.Brightness) / 2.55)
		Blue := (float64(alight.Blue) / 100) * (float64(alight.Brightness) / 2.55)

		c := color.RGBA{
			R: uint8(Red),
			G: uint8(Green),
			B: uint8(Blue),
			A: 255,
		}

		x, y := alight.Button.X, alight.Button.Y
		fyne.Do(func() {
			if panel.Buttons[x][y].rectangle != nil {
				panel.Buttons[x][y].rectangle.FillColor = c
				panel.Buttons[x][y].rectangle.Refresh()
			}
			if panel.Buttons[x][y].button != nil {
				panel.mu.Lock()
				panel.renderButtonText(x, y, panel.Buttons[x][y].rawLabel)
				panel.mu.Unlock()
			}
			if panel.Buttons[x][y].container != nil {
				panel.Buttons[x][y].container.Refresh()
			}
		})
	} else {

		// Stop any existing flashing.
		if GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash {
			select {
			case GuiFlashButtons[alight.Button.X][alight.Button.Y].FlashStopChannel <- true:
			default:
			}
			GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash = false
		}

		// Let everyone know that we're flashing.
		GuiFlashButtons[alight.Button.X][alight.Button.Y].Flash = true

		flashMsg := alight

		// We create a thread to flash the button.
		go func(msg common.ALight) {
			x, y := msg.Button.X, msg.Button.Y
			for {
				// Turn on.
				// Convert the RGB color into RGBA for the fyne.io GUI.
				fyne.Do(func() {
					if panel.Buttons[x][y].rectangle != nil {
						panel.Buttons[x][y].rectangle.FillColor = common.ConvertRGBtoRGBA(msg.OnColor)
						panel.Buttons[x][y].rectangle.Refresh()
					}
					if panel.Buttons[x][y].button != nil {
						panel.mu.Lock()
						panel.renderButtonText(x, y, panel.Buttons[x][y].rawLabel)
						panel.mu.Unlock()
					}
					if panel.Buttons[x][y].container != nil {
						panel.Buttons[x][y].container.Refresh()
					}
				})

				// We wait for a stop message or 250ms which ever comes first.
				select {
				case <-GuiFlashButtons[x][y].FlashStopChannel:
					return
				case <-time.After(250 * time.Millisecond):
				}

				// Turn off.
				// Convert the RGB color into RGBA for the fyne.io GUI.
				fyne.Do(func() {
					if panel.Buttons[x][y].rectangle != nil {
						panel.Buttons[x][y].rectangle.FillColor = common.ConvertRGBtoRGBA(msg.OffColor)
						panel.Buttons[x][y].rectangle.Refresh()
					}
					if panel.Buttons[x][y].button != nil {
						panel.mu.Lock()
						panel.renderButtonText(x, y, panel.Buttons[x][y].rawLabel)
						panel.mu.Unlock()
					}
					if panel.Buttons[x][y].container != nil {
						panel.Buttons[x][y].container.Refresh()
					}
				})

				// We wait for a stop message or 250ms which ever comes first.
				select {
				case <-GuiFlashButtons[x][y].FlashStopChannel:
					return
				case <-time.After(250 * time.Millisecond):
				}
			}
		}(flashMsg)
	}
}

func (panel *MyPanel) hasVisibleIcons(X, Y int) bool {
	row := panel.Buttons[X][Y].iconRow
	return row != nil && len(row.Objects) > 0
}

func splitLabelLines(label string) []string {
	label = strings.TrimSpace(label)
	if label == "" {
		return nil
	}
	label = strings.ReplaceAll(label, "/", " ")
	lines := strings.Fields(label)

	const maxLines = 3
	if len(lines) > maxLines {
		extra := strings.Join(lines[maxLines-1:], " ")
		lines = append(lines[:maxLines-1], extra)
	}
	for idx, line := range lines {
		runes := []rune(line)
		if len(runes) > 11 {
			lines[idx] = string(runes[:10]) + "…"
		}
	}
	return lines
}

func fontSizeForLines(lines []string, hasIcon bool) float32 {
	maxLen := 0
	for _, l := range lines {
		if n := len([]rune(l)); n > maxLen {
			maxLen = n
		}
	}
	if hasIcon && len(lines) >= 3 {
		return 10.5
	}
	switch {
	case maxLen <= 6:
		return 13.0
	case maxLen <= 8:
		return 11.5
	default:
		return 10.0
	}
}

func (panel *MyPanel) renderButtonText(X, Y int, rawLabel string) {
	box := panel.Buttons[X][Y].labelBox
	if box == nil {
		return
	}
	hasIcon := panel.hasVisibleIcons(X, Y)
	lines := splitLabelLines(rawLabel)
	fontSize := fontSizeForLines(lines, hasIcon)

	// Pick crisp contrast color (white text on dark/black pads, dark text on bright pads).
	textColor := color.Color(color.NRGBA{R: 25, G: 25, B: 28, A: 255})
	if rect := panel.Buttons[X][Y].rectangle; rect != nil {
		if r, g, b, _ := rect.FillColor.RGBA(); (uint32(r)+uint32(g)+uint32(b))/3 < 0x6000 {
			textColor = color.NRGBA{R: 235, G: 235, B: 240, A: 255}
		}
	}

	objs := make([]fyne.CanvasObject, 0, len(lines)+1)
	if hasIcon && len(lines) > 0 {
		spacer := canvas.NewRectangle(color.Transparent)
		spacer.SetMinSize(fyne.NewSize(1, 18))
		objs = append(objs, spacer)
	}
	for _, line := range lines {
		txt := canvas.NewText(line, textColor)
		txt.TextSize = fontSize
		txt.TextStyle.Bold = true
		txt.Alignment = fyne.TextAlignCenter
		objs = append(objs, container.NewCenter(txt))
	}
	box.Objects = objs
	box.Refresh()
}

func (panel *MyPanel) refreshButtonVisuals(X, Y int) {
	panel.mu.Lock()
	rawLabel := panel.Buttons[X][Y].rawLabel
	iconNames := append([]string(nil), panel.Buttons[X][Y].iconNames...)
	panel.mu.Unlock()

	// 1. Update icons.
	var validResources []fyne.Resource
	for _, name := range iconNames {
		if res := icons.GetFixtureIcon(name); res != nil {
			validResources = append(validResources, res)
			if len(validResources) == 4 {
				break
			}
		}
	}

	row := panel.Buttons[X][Y].iconRow
	if row != nil {
		var iconSize fyne.Size
		switch len(validResources) {
		case 1:
			iconSize = fyne.NewSize(26, 26)
		case 2:
			iconSize = fyne.NewSize(24, 24)
		case 3:
			iconSize = fyne.NewSize(20, 20)
		case 4:
			iconSize = fyne.NewSize(16, 16)
		}
		objs := make([]fyne.CanvasObject, 0, len(validResources))
		for _, res := range validResources {
			img := canvas.NewImageFromResource(res)
			img.FillMode = canvas.ImageFillContain
			img.SetMinSize(iconSize)
			objs = append(objs, img)
		}
		row.Objects = objs
		row.Refresh()
	}

	// 2. Update text using the latest stored rawLabel & icon count.
	panel.renderButtonText(X, Y, rawLabel)

	if panel.Buttons[X][Y].container != nil {
		panel.Buttons[X][Y].container.Refresh()
	}
}

func (panel *MyPanel) UpdateButtonLabel(X int, Y int, label string) {
	panel.mu.Lock()
	panel.Buttons[X][Y].rawLabel = label
	panel.mu.Unlock()

	fyne.Do(func() {
		panel.refreshButtonVisuals(X, Y)
	})
}

func (panel *MyPanel) UpdateButtonIcons(X int, Y int, iconNames []string) {
	panel.mu.Lock()
	panel.Buttons[X][Y].iconNames = append([]string(nil), iconNames...)
	panel.mu.Unlock()

	fyne.Do(func() {
		panel.refreshButtonVisuals(X, Y)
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
	rawLabel    string
	onMouseDown func()
	onMouseUp   func()
}

// A null MouseIn func.
func (nhb *noHoverButton) MouseIn() {}

func (nhb *noHoverButton) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button == desktop.MouseButtonPrimary && nhb.onMouseDown != nil {
		nhb.onMouseDown()
	}
}

func (nhb *noHoverButton) MouseUp(ev *desktop.MouseEvent) {
	if ev.Button == desktop.MouseButtonPrimary && nhb.onMouseUp != nil {
		nhb.onMouseUp()
	}
}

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
		button.button = newNoHoverButton("", func() {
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
			if panel.buttonQueue != nil {
				select {
				case panel.buttonQueue <- func() {
					buttons.ProcessButtons(X, Y-1, sequences, this, eventsForLaunchpad, guiButtons, dmxController, fixturesConfig, commandChannels, replyChannels, updateChannels)
				}:
				default:
				}
			} else {
				go buttons.ProcessButtons(X, Y-1, sequences, this, eventsForLaunchpad, guiButtons, dmxController, fixturesConfig, commandChannels, replyChannels, updateChannels)
			}
			skipPopup = false
		})

		if X == 0 && Y == 0 {
			button.button.OnTapped = nil
			button.button.onMouseDown = func() {
				this.GUI = true
				buttons.ProcessButtons(0, -1, sequences, this, eventsForLaunchpad, guiButtons, dmxController, fixturesConfig, commandChannels, replyChannels, updateChannels)
			}
			button.button.onMouseUp = func() {
				this.GUI = true
				buttons.ProcessButtons(100, -1, sequences, this, eventsForLaunchpad, guiButtons, dmxController, fixturesConfig, commandChannels, replyChannels, updateChannels)
			}
		}

		if X == 8 && Y == 0 {
			logoBtn := widget.NewButton("", func() {
				fixturePanel, err := editor.NewFixturePanel(this, sequences, myWindow, groupConfig, fixturesConfig, eventsForLaunchpad, guiButtons, commandChannels, SwitchOverrides)
				if err != nil {
					fmt.Printf("config not found for Group %d and Fixture %d  - %s\n", Y, X, err)
					return
				}
				fixturePanel.Show()
			})
			logoBtn.Importance = widget.LowImportance

			myLogo := canvas.NewImageFromResource(padlightsTileResource)
			myLogo.FillMode = canvas.ImageFillContain

			container1 := container.NewStack(
				logoBtn,
				myLogo,
			)
			containers = append(containers, container1)
		} else {

			button.rectangle = canvas.NewRectangle(colors.White)
			size := fyne.Size{}
			size.Height = 80
			size.Width = 80
			button.rectangle.SetMinSize(size)

			button.iconRow = container.NewHBox()
			button.labelBox = container.NewVBox()
			iconTop := container.NewBorder(container.NewCenter(button.iconRow), nil, nil, nil, nil)
			labelCenter := container.NewCenter(button.labelBox)

			// Subtle 80x80 Pan/Tilt radar overlay (hidden until a scanner updates Pan/Tilt)
			hLine := canvas.NewLine(color.RGBA{255, 255, 255, 45})
			hLine.Position1 = fyne.NewPos(10, 40)
			hLine.Position2 = fyne.NewPos(70, 40)

			vLine := canvas.NewLine(color.RGBA{255, 255, 255, 45})
			vLine.Position1 = fyne.NewPos(40, 10)
			vLine.Position2 = fyne.NewPos(40, 70)

			dot := canvas.NewCircle(color.RGBA{0, 229, 255, 230})
			dot.Resize(fyne.NewSize(10, 10))
			dot.Move(fyne.NewPos(35, 35)) // Center (127, 127)

			goboImg := &canvas.Image{}
			goboImg.FillMode = canvas.ImageFillContain
			goboImg.Resize(fyne.NewSize(18, 18))
			goboImg.Move(fyne.NewPos(31, 31))
			goboImg.Hide()

			ptBox := container.NewWithoutLayout(hLine, vLine, dot, goboImg)
			ptBox.Hide()

			button.panTiltBox = ptBox
			button.panTiltH = hLine
			button.panTiltV = vLine
			button.panTiltDot = dot
			button.panTiltGobo = goboImg

			button.container = container.NewStack(button.rectangle, ptBox, iconTop, labelCenter, button.button)
			containers = append(containers, button.container)
		}
		button.button.Importance = widget.LowImportance
		NewButton := Button{}
		NewButton.button = button.button
		NewButton.iconRow = button.iconRow
		NewButton.labelBox = button.labelBox
		NewButton.container = button.container
		NewButton.rectangle = button.rectangle
		NewButton.panTiltBox = button.panTiltBox
		NewButton.panTiltH = button.panTiltH
		NewButton.panTiltV = button.panTiltV
		NewButton.panTiltDot = button.panTiltDot
		NewButton.panTiltGobo = button.panTiltGobo
		panel.Buttons[columnNumber][rowNumber] = NewButton

	}

	row0 := container.New(layout.NewGridLayout(9), containers[0], containers[1], containers[2], containers[3], containers[4], containers[5], containers[6], containers[7], containers[8])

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
			fixture.RefreshSequenceIcons(fixturesConfig, guiButtons)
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

func makeBox(c color.Color) *fyne.Container {
	rect := canvas.NewRectangle(c)
	rect.SetMinSize(fyne.Size{Height: 5, Width: 5})
	rect.StrokeColor = color.Black
	rect.StrokeWidth = 1
	rect.Hidden = true
	return container.NewStack(rect)
}

func ShowColorDisplay() *fyne.Container {

	return container.New(
		layout.NewAdaptiveGridLayout(8),

		// Top row.
		makeBox(colors.Red),
		makeBox(colors.Orange),
		makeBox(colors.Yellow),
		makeBox(colors.Green),
		makeBox(colors.Cyan),
		makeBox(colors.Blue),
		makeBox(colors.Purple),
		makeBox(colors.Magenta),

		// Middle row.
		makeBox(colors.Crimson),
		makeBox(colors.DarkOrange),
		makeBox(colors.Gold),
		makeBox(colors.ForestGreen),
		makeBox(colors.Aqua),
		makeBox(colors.SkyBlue),
		makeBox(colors.DarkPurple),
		makeBox(colors.Pink),

		// Bottom row.
		makeBox(colors.Salmon),
		makeBox(colors.LightOrange),
		makeBox(colors.Olive),
		makeBox(colors.LawnGreen),
		makeBox(colors.Teal),
		makeBox(colors.LightBlue),
		makeBox(colors.Violet),
		makeBox(colors.White),
	)
}
