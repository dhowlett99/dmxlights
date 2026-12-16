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

// BindPrimaryActionFocus highlights confirmBtn in blue (HighImportance) when the window
// is ready for Return/Enter confirmation, and returns a helper to unfocus active widgets
// (dropdowns/entries) and re-highlight confirmBtn after child modals or inputs finish.
func BindPrimaryActionFocus(win fyne.Window, confirmBtn *widget.Button) func() {
	setPrimary := func(active bool) {
		if confirmBtn == nil {
			return
		}
		if active && !confirmBtn.Disabled() {
			confirmBtn.Importance = widget.HighImportance
		} else {
			confirmBtn.Importance = widget.MediumImportance
		}
		confirmBtn.Refresh()
	}

	// Highlight OK in blue immediately when the window opens
	setPrimary(true)

	// Return a helper to release dropdown/entry focus and re-highlight OK
	return func() {
		if win != nil && win.Canvas() != nil {
			win.Canvas().Unfocus()
			win.RequestFocus()
		}
		setPrimary(true)
	}
}

// focusEntry wraps widget.Entry to notify the parent panel when text editing
// starts or ends so primary action buttons (such as OK) can update their focus styling.
type focusEntry struct {
	widget.Entry
	onFocus func()
	onBlur  func()
}

// newFocusEntry creates an extended Entry widget with callbacks for focus gain and blur/Escape events.
func newFocusEntry(onFocus func(), onBlur func()) *focusEntry {
	e := &focusEntry{onFocus: onFocus, onBlur: onBlur}
	e.ExtendBaseWidget(e)
	return e
}

// FocusGained dims the parent primary action button while the user is typing in the entry.
func (e *focusEntry) FocusGained() {
	e.Entry.FocusGained()
	if e.onFocus != nil {
		e.onFocus()
	}
}

// FocusLost restores the parent primary action button highlight when focus leaves the entry.
func (e *focusEntry) FocusLost() {
	e.Entry.FocusLost()
	if e.onBlur != nil {
		e.onBlur()
	}
}

// TypedKey intercepts the Escape key while typing to unfocus the entry and return focus
// to the parent panel's OK button without closing the window.
func (e *focusEntry) TypedKey(ev *fyne.KeyEvent) {
	if ev.Name == fyne.KeyEscape {
		if e.onBlur != nil {
			e.onBlur()
		}
		return
	}
	e.Entry.TypedKey(ev)
}

// focusSelect wraps widget.Select to notify the parent panel when a dropdown is opened
// so primary action buttons can dim while a selection is in progress.
type focusSelect struct {
	widget.Select
	onTap func()
}

// newFocusSelect creates an extended Select widget with options, change handler, and tap callback.
func newFocusSelect(options []string, changed func(string), onTap func()) *focusSelect {
	s := &focusSelect{onTap: onTap}
	s.Options = options
	s.OnChanged = changed
	s.ExtendBaseWidget(s)
	return s
}

// Tapped triggers the onTap callback to dim the parent OK button before opening the dropdown menu.
func (s *focusSelect) Tapped(ev *fyne.PointEvent) {
	if s.onTap != nil {
		s.onTap()
	}
	s.Select.Tapped(ev)
}
