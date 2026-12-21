// Copyright (C) 2022,2025 dhowlett99.
// Fixture icon selector and live preview widget for the fixture editor.

package editor

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/icons"
)

// NewFixtureIconSelector builds a dropdown + live preview box for choosing a fixture icon.
// It initializes from currentIcon and calls onChanged whenever the selection changes.
func NewFixtureIconSelector(currentIcon string, onChanged func(selected string)) *fyne.Container {
	if currentIcon == "" {
		currentIcon = "None"
	}

	previewBg := canvas.NewRectangle(color.RGBA{R: 35, G: 35, B: 42, A: 255})
	previewBg.SetMinSize(fyne.NewSize(40, 40))
	previewBg.CornerRadius = 6

	previewImg := &canvas.Image{}
	previewImg.FillMode = canvas.ImageFillContain
	previewImg.SetMinSize(fyne.NewSize(30, 30))

	updatePreview := func(name string) {
		res := icons.GetFixtureIcon(name)
		if res == nil {
			previewImg.Resource = nil
			previewImg.Hidden = true
		} else {
			previewImg.Resource = res
			previewImg.Hidden = false
		}
		previewImg.Refresh()
	}

	updatePreview(currentIcon)

	selector := widget.NewSelect(icons.FixtureIconNames, func(value string) {
		updatePreview(value)
		if onChanged != nil {
			onChanged(value)
		}
	})
	selector.SetSelected(currentIcon)

	previewBox := container.NewStack(previewBg, container.NewCenter(previewImg))
	return container.NewBorder(nil, nil, nil, previewBox, selector)
}
