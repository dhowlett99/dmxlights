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
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

package editor

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
)

type ColorPanel struct {
	Panel            *fyne.Container
	UpdateThisAction int
	UpdateColors     bool
	ColorSelection   string // Coma seperated string of color names, Upcase first letter.
	Buttons          map[string]Button
	ActionNumber     int
	Rectanges        []*canvas.Rectangle // Display rectangles.
	Modal            *widget.PopUp
	OnColorsSaved    func()
	SingleSelection  bool
}

type Button struct {
	rectangle *canvas.Rectangle
	check     *widget.Check
	container *fyne.Container
}

func makeColorSwatch(cp *ColorPanel, name string, col color.Color) Button {
	rect := canvas.NewRectangle(col)
	rect.SetMinSize(fyne.Size{Height: 20, Width: 20})
	chk := widget.NewCheck("", func(checked bool) {
		if checked && cp.SingleSelection {
			for otherName, otherBtn := range cp.Buttons {
				if otherName != name && otherBtn.check.Checked {
					otherBtn.check.Checked = false
					otherBtn.check.Refresh()
				}
			}
		}
	})
	return Button{
		rectangle: rect,
		check:     chk,
		container: container.NewStack(rect, chk),
	}
}

func NewColorPickerPanel() *ColorPanel {
	if debug {
		fmt.Printf("NewColorPickerPanel\n")
	}

	cp := ColorPanel{}
	cp.Buttons = make(map[string]Button, 10)

	swatches := []struct {
		name  string
		color color.Color
	}{
		{"Red", colors.Red},
		{"Orange", colors.Orange},
		{"Yellow", colors.Yellow},
		{"Green", colors.Green},
		{"Cyan", colors.Cyan},
		{"Blue", colors.Blue},
		{"Purple", colors.Purple},
		{"Pink", colors.Pink},
		{"White", colors.White},
		{"Black", colors.Black},
	}

	gridItems := make([]fyne.CanvasObject, 0, len(swatches)+2)
	for _, s := range swatches {
		btn := makeColorSwatch(&cp, s.name, s.color)
		cp.Buttons[s.name] = btn
		gridItems = append(gridItems, btn.container)
	}

	ok := widget.NewButton("OK", func() {
		// Set the Rectangle display and update the color selection string.
		SetFromCheckState(&cp)
		cp.UpdateColors = true
		cp.UpdateThisAction = cp.ActionNumber
		if cp.OnColorsSaved != nil {
			cp.OnColorsSaved()
		}
		cp.Modal.Hide()
	})

	gridItems = append(gridItems, layout.NewSpacer(), ok)
	cp.Panel = container.NewAdaptiveGrid(3, gridItems...)

	return &cp
}

func SetFromCheckState(cp *ColorPanel) {

	if debug {
		fmt.Printf("SetFromCheckState\n")
	}

	var colorSelection []string

	// Clear Rectangles
	for x := 0; x < 10; x++ {
		cp.Rectanges[x].FillColor = colors.White
		cp.Rectanges[x].StrokeColor = colors.White
		cp.Rectanges[x].StrokeWidth = 1
	}

	// Now set the selected colors in the display.
	var count int

	// Enforce which order colors come back from the map in.
	labels := []string{"Red", "Orange", "Yellow", "Green", "Cyan", "Blue", "Purple", "Pink", "White", "Black"}
	for key := 0; key < len(labels); key++ {
		button := cp.Buttons[labels[key]]
		if button.check.Checked {
			currentColor := common.GetRGBColorByName(labels[key])
			cp.Rectanges[count].FillColor = common.ConvertRGBtoRGBA(currentColor)
			cp.Rectanges[count].StrokeColor = color.Black
			cp.Rectanges[count].StrokeWidth = 1
			colorSelection = append(colorSelection, labels[key])
			count++
		}
	}

	cp.ColorSelection = strings.Join(colorSelection, ",")
}

func SetRectangleColorsFromString(cp *ColorPanel, colorsIn []string) {

	if debug {
		fmt.Printf("SetRectangleColorsFromString colors %+v\n", colorsIn)
	}

	for _, btn := range cp.Buttons {
		btn.check.Checked = false
		btn.check.Refresh()
	}

	// Clear Rectangles
	for x := 0; x < 10; x++ {
		cp.Rectanges[x].FillColor = colors.White
		cp.Rectanges[x].StrokeColor = colors.White
		cp.Rectanges[x].StrokeWidth = 1
	}

	var count int
	for _, c := range colorsIn {
		if c != "" && c != "Off" {
			RGBcolor := common.GetRGBColorByName(c)
			cp.Rectanges[count].FillColor = common.ConvertRGBtoRGBA(RGBcolor)
			cp.Rectanges[count].StrokeColor = color.Black
			cp.Rectanges[count].StrokeWidth = 1
			if btn, ok := cp.Buttons[c]; ok {
				btn.check.Checked = true
				btn.check.Refresh()
			}
			count++
			if cp.SingleSelection {
				break
			}
		} else {
			cp.Rectanges[count].FillColor = colors.White
			cp.Rectanges[count].StrokeColor = colors.White
			cp.Rectanges[count].StrokeWidth = 1
			count++
		}
	}
}
