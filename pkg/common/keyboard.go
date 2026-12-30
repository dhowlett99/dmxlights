// Copyright (C) 2026 dhowlett99.
// This is the dmxlights function that attaches keyboard actions to fyne windows.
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

package common

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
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
type FocusEntry struct {
	widget.Entry
	onFocus func()
	onBlur  func()
	OnTouch func()
}

func (e *FocusEntry) MouseIn(_ *desktop.MouseEvent) {
	if e.OnTouch != nil {
		e.OnTouch()
	}
}

func (e *FocusEntry) MouseMoved(_ *desktop.MouseEvent) {}

func (e *FocusEntry) MouseOut() {}

// newFocusEntry creates an extended Entry widget with callbacks for focus gain and blur/Escape events.
func NewFocusEntry(onFocus func(), onBlur func()) *FocusEntry {
	e := &FocusEntry{onFocus: onFocus, onBlur: onBlur}
	e.ExtendBaseWidget(e)
	return e
}

// FocusGained dims the parent primary action button while the user is typing in the entry.
func (e *FocusEntry) FocusGained() {
	e.Entry.FocusGained()
	if e.onFocus != nil {
		e.onFocus()
	}
	if e.OnTouch != nil {
		e.OnTouch()
	}
}

// FocusLost restores the parent primary action button highlight when focus leaves the entry.
func (e *FocusEntry) FocusLost() {
	e.Entry.FocusLost()
}

// TypedKey intercepts the Escape key while typing to unfocus the entry and return focus
// to the parent panel's OK button without closing the window.
func (e *FocusEntry) TypedKey(ev *fyne.KeyEvent) {
	if ev.Name == fyne.KeyEscape {
		if e.onBlur != nil {
			e.onBlur()
		}
		return
	}
	e.Entry.TypedKey(ev)
}

// FocusSelect wraps widget.Select to notify the parent panel when a dropdown is opened
// so primary action buttons can dim while a selection is in progress.
type FocusSelect struct {
	widget.Select
	onTap       func()
	OnFocusLost func()
	OnTouch     func()
}

// Tapped triggers the onTap callback to dim the parent OK button before opening the dropdown menu.
func (s *FocusSelect) Tapped(e *fyne.PointEvent) {
	if s.onTap != nil {
		s.onTap()
	}
	if s.OnTouch != nil {
		s.OnTouch()
	}
	s.Select.Tapped(e)
}

func (s *FocusSelect) FocusGained() {
	if s.onTap != nil {
		s.onTap()
	}
	if s.OnTouch != nil {
		s.OnTouch()
	}
	s.Select.FocusGained()
}

func (s *FocusSelect) SetOnTap(fn func()) {
	s.onTap = fn
}

// newFocusSelect creates an extended Select widget with options, change handler, and tap callback.
func NewFocusSelect(options []string, changed func(string), onTap func()) *FocusSelect {
	s := &FocusSelect{onTap: onTap}
	s.Options = options
	s.OnChanged = changed
	s.ExtendBaseWidget(s)
	return s
}

type RowTouchWrapper struct {
	widget.BaseWidget
	Content fyne.CanvasObject
	OnTouch func()
}

func NewRowTouchWrapper(content fyne.CanvasObject, onTouch func()) *RowTouchWrapper {
	w := &RowTouchWrapper{Content: content, OnTouch: onTouch}
	w.ExtendBaseWidget(w)
	return w
}

func (w *RowTouchWrapper) MinSize() fyne.Size {
	if w.Content != nil {
		return w.Content.MinSize()
	}
	return fyne.Size{}
}

func (w *RowTouchWrapper) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.Content)
}

func (w *RowTouchWrapper) MouseDown(_ *desktop.MouseEvent) {
	if w.OnTouch != nil {
		w.OnTouch()
	}
}

func (w *RowTouchWrapper) MouseUp(_ *desktop.MouseEvent) {}

func (w *RowTouchWrapper) MouseIn(_ *desktop.MouseEvent) {
	if w.OnTouch != nil {
		w.OnTouch()
	}
}

func (s *FocusSelect) MouseIn(e *desktop.MouseEvent) {
	if s.OnTouch != nil {
		s.OnTouch()
	}
	s.Select.MouseIn(e)
}

func (w *RowTouchWrapper) MouseMoved(_ *desktop.MouseEvent) {
	if w.OnTouch != nil {
		w.OnTouch()
	}
}

func (w *RowTouchWrapper) MouseOut() {}

type FocusButton struct {
	widget.Button
	OnTouch func()
}

func NewFocusButton(label string, tapped func()) *FocusButton {
	b := &FocusButton{}
	b.Text = label
	b.OnTapped = tapped
	b.ExtendBaseWidget(b)
	return b
}

func (b *FocusButton) MouseIn(e *desktop.MouseEvent) {
	if b.OnTouch != nil {
		b.OnTouch()
	}
	b.Button.MouseIn(e)
}
