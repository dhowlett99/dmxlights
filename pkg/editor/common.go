// Copyright (C) 2026 dhowlett99.
// This is the dmxlights function that attaches keyboard actions to windows.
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
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// BindKeyboard attaches Escape (Cancel) and Return (OK/Save) key handlers to a canvas
// while a modal popup is visible, and restores any previous OnTypedKey handler on close.
func BindKeyboard(c fyne.Canvas, onCancel func(), onConfirm func()) (cleanup func()) {
	prevHandler := c.OnTypedKey()

	c.SetOnTypedKey(func(ke *fyne.KeyEvent) {
		switch ke.Name {
		case fyne.KeyEscape:
			if onCancel != nil {
				onCancel()
			}
		case fyne.KeyReturn, fyne.KeyEnter:
			// Avoid hijacking Return if the user is actively typing inside a multi-line Entry
			if _, isEntry := c.Focused().(*widget.Entry); isEntry {
				if onConfirm != nil {
					onConfirm()
				}
				return
			}
			if onConfirm != nil {
				onConfirm()
			}
		default:
			if prevHandler != nil {
				prevHandler(ke)
			}
		}
	})

	return func() {
		c.SetOnTypedKey(prevHandler)
	}
}
