// Copyright (C) 2022, 2023 , 2024 dhowlett99.
// This is button processor, used by the launchpad and gui interfaces.
// This file controls the display when pressing the select button.
// Decides which menu items / buttons are displayed.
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
package buttons

import (
	"fmt"
	"strings"

	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

// Select modes.
const (
	NORMAL                 int = iota // Normal RGB or Scanner Rotation display.
	EDIT_STATIC                       // Normal RGB in edit individual static fixtures.
	EDIT_ALL_STATIC                   // Normal RGB in edit all static fixtures.
	FUNCTION                          // Show the RGB or Scanner functions.
	CHASER_DISPLAY                    //  Show the scanner shutter display.
	CHASER_EDIT_STATIC                //  Shutter chaser in edit all fixtures mode.
	CHASER_EDIT_ALL_STATIC            //  Shutter chaser in edit all fixtures mode.
	CHASER_FUNCTION                   // Show the scammer shutter chaser functions.
	STATUS                            // Show the fixture status states.
)

func RestoreSequenceRowLabels(seqRow int, fixturesConfig *fixture.Fixtures, guiButtons chan common.ALight) {
	if fixturesConfig == nil || guiButtons == nil || seqRow < 0 || seqRow >= 3 {
		return
	}
	colLabels := make([][]string, 8)
	for _, f := range fixturesConfig.Fixtures {
		if f.Type == "switch" || f.Group-1 != seqRow || f.Number < 1 || f.Number > 8 {
			continue
		}
		baseLbl := f.Label
		if baseLbl == "" {
			baseLbl = f.Name
		}
		if baseLbl == "" {
			continue
		}
		subCount := fixture.CountSubFixtures(f)
		for sub := 0; sub < subCount; sub++ {
			col := (f.Number - 1) + sub
			if col >= 8 {
				break
			}
			lbl := baseLbl
			if subCount > 1 {
				lbl = fmt.Sprintf("%s.%d", baseLbl, sub+1)
			}
			colLabels[col] = append(colLabels[col], lbl)
		}
	}
	for col := 0; col < 8; col++ {
		common.LabelButton(col, seqRow, strings.Join(colLabels[col], " "), guiButtons)
	}
}

func displayMode(sequenceNumber int, mode int, this *CurrentState, sequences []*common.Sequence, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, commandChannels []chan common.Command) {

	debug := false

	if debug {
		fmt.Printf("displayMode %s\n", printMode(mode))
	}

	// Show this sequence running status in the start/stop button.
	common.ShowRunningStatus(this.Running[sequenceNumber], eventsForLaunchpad, guiButtons)
	common.ShowStrobeButtonStatus(this.Strobe[this.SelectedSequence], eventsForLaunchpad, guiButtons)

	// Update the status bar.
	showStatusBars(this, sequences, eventsForLaunchpad, guiButtons)

	// Light the sequence selector button.
	lightSelectedButton(eventsForLaunchpad, guiButtons, this)

	switch {

	case mode == NORMAL:

		if debug {
			fmt.Printf("%d: DisplayMode: NORMAL\n", sequenceNumber)
		}

		// Stop any static scene in this sequence.
		if this.WasStatic[sequenceNumber] {
			common.StopStaticSequence(sequenceNumber, commandChannels)
			this.WasStatic[sequenceNumber] = false
		}

		// Start any static scene in this sequence.
		if this.Static[sequenceNumber] {
			this.WasStatic[sequenceNumber] = true
			common.StartStaticSequence(sequenceNumber, commandChannels)
		}

		// Make sure we hide the shutter chaser.
		if this.SequenceType[sequenceNumber] == "scanner" {
			common.HideSequence(common.GlobalChaserSequenceNumber, commandChannels)
		}

		common.RevealSequence(sequenceNumber, commandChannels)
		RestoreSequenceRowLabels(sequenceNumber, this.FixturesConfig, guiButtons)

		// Label the select button to let you know your in static mode.
		if this.SelectedSequence < 3 {
			if this.SelectedSequence == sequenceNumber {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Magenta, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.LabelButton(8, this.SelectedSequence, ">", guiButtons)
		}

		return

	case mode == EDIT_STATIC:

		if debug {
			fmt.Printf("%d: DisplayMode: EDIT_STATIC\n", sequenceNumber)
		}

		// Select individual fixtures.
		this.SelectAllStaticFixtures = false

		// Make sure we hide the shutter chaser.
		if this.SequenceType[sequenceNumber] == "scanner" {
			common.HideSequence(common.GlobalChaserSequenceNumber, commandChannels)
		}

		common.RevealSequence(sequenceNumber, commandChannels)
		RestoreSequenceRowLabels(sequenceNumber, this.FixturesConfig, guiButtons)

		// Label the select button to let you know your in edit individual static mode.
		if this.SelectedSequence < 3 {
			if this.SelectedSequence == sequenceNumber {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Magenta, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.LabelButton(8, this.SelectedSequence, "Edit Static", guiButtons)
		}

		return

	case mode == EDIT_ALL_STATIC:

		if debug {
			fmt.Printf("%d: DisplayMode: EDIT_ALL_STATIC \n", sequenceNumber)
		}

		// Select all fixtures.
		this.SelectAllStaticFixtures = true

		if sequences[sequenceNumber].Type == "scanner" {
			// Make sure we hide any rotates and show chaser.
			common.HideSequence(sequenceNumber, commandChannels)
			common.RevealSequence(common.GlobalChaserSequenceNumber, commandChannels)
		} else {
			// Reveal the selected sequence.
			common.RevealSequence(sequenceNumber, commandChannels)
		}
		RestoreSequenceRowLabels(sequenceNumber, this.FixturesConfig, guiButtons)

		// Label the select button to let you know your in edit all static mode.
		if this.SelectedSequence < 3 {
			if this.SelectedSequence == sequenceNumber {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Magenta, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.LabelButton(8, this.SelectedSequence, "Edit Static All >", guiButtons)
		}

		return

	case mode == CHASER_DISPLAY:

		if debug {
			fmt.Printf("%d: DisplayMode: CHASER_DISPLAY \n", sequenceNumber)
		}

		// Hide the selected sequence.
		common.HideSequence(sequenceNumber, commandChannels)

		// Reveal the chaser sequence.
		common.RevealSequence(common.GlobalChaserSequenceNumber, commandChannels)
		RestoreSequenceRowLabels(sequenceNumber, this.FixturesConfig, guiButtons)

		// Label the select button to let you know your in chaser mode.
		if this.SelectedSequence < 3 {
			if this.SelectedSequence == sequenceNumber {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Yellow, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.LabelButton(8, this.SelectedSequence, "Chaser >", guiButtons)
		}

		return

	case mode == CHASER_EDIT_STATIC:

		if debug {
			fmt.Printf("%d: DisplayMode: CHASER_EDIT_STATIC\n", sequenceNumber)
		}

		// Hide the selected sequence.
		common.HideSequence(sequenceNumber, commandChannels)

		// Reveal the chaser sequence.
		common.RevealSequence(common.GlobalChaserSequenceNumber, commandChannels)
		RestoreSequenceRowLabels(sequenceNumber, this.FixturesConfig, guiButtons)

		// Select individual fixtures.
		this.SelectAllStaticFixtures = false

		// Label the select button to let you know your in chaser mode.
		if this.SelectedSequence < 3 {
			if this.SelectedSequence == sequenceNumber {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Yellow, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.LabelButton(8, this.SelectedSequence, "Edit Static", guiButtons)
		}

		return

	case mode == CHASER_EDIT_ALL_STATIC:

		if debug {
			fmt.Printf("%d: DisplayMode: CHASER_EDIT_ALL_STATIC\n", sequenceNumber)
		}

		// Hide the selected sequence.
		common.HideSequence(sequenceNumber, commandChannels)

		// Reveal the chaser sequence.
		common.RevealSequence(common.GlobalChaserSequenceNumber, commandChannels)
		RestoreSequenceRowLabels(sequenceNumber, this.FixturesConfig, guiButtons)

		// Select all fixtures.
		this.SelectAllStaticFixtures = true

		// Label the select button to let you know your in chaser mode.
		if this.SelectedSequence < 3 {
			if this.SelectedSequence == sequenceNumber {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Yellow, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.LabelButton(8, this.SelectedSequence, "Edit Static All >", guiButtons)
		}

		return

	case mode == FUNCTION:

		if debug {
			fmt.Printf("%d: DisplayMode: FUNCTION  Shutter Chaser is %t\n", sequenceNumber, this.ScannerChaser[sequenceNumber])
		}

		hideAllFunctionKeys(this, sequences, eventsForLaunchpad, guiButtons, commandChannels)

		// If we have a shutter chaser running hide it.
		if this.SequenceType[sequenceNumber] == "scanner" {
			common.HideSequence(common.GlobalChaserSequenceNumber, commandChannels)
		}

		// Hide the sequence.
		common.HideSequence(sequenceNumber, commandChannels)

		// Show the function buttons.
		ShowFunctionButtons(this, eventsForLaunchpad, guiButtons)

		// Label the select button to let you know your in function mode.
		if this.SelectedSequence < 3 {
			if this.SelectedSequence == sequenceNumber {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Magenta, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			common.LabelButton(8, this.SelectedSequence, "Function >", guiButtons)
		}

		return

	case mode == CHASER_FUNCTION:

		if debug {
			fmt.Printf("%d: DisplayMode: CHASER_FUNCTION\n", sequenceNumber)
		}
		// If we have a shutter chaser running hide it.
		if this.ScannerChaser[sequenceNumber] && this.SelectedType == "scanner" {
			common.HideSequence(common.GlobalChaserSequenceNumber, commandChannels)
		}
		// Hide the normal sequence.
		common.HideSequence(sequenceNumber, commandChannels)

		// Show the chaser function buttons.
		this.TargetSequence = common.GlobalChaserSequenceNumber
		ShowFunctionButtons(this, eventsForLaunchpad, guiButtons)

		// Label the select button to let you know your in chaser mode.
		if this.SelectedSequence < 3 {
			common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Yellow, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			common.LabelButton(8, this.SelectedSequence, "Chaser >", guiButtons)
		}

		return

	case mode == STATUS:

		if debug {
			fmt.Printf("%d: DisplayMode: STATUS\n", sequenceNumber)
		}

		// If we're a scanner sequence and trying to display the status bar we don't want a shutter chaser in view.
		if this.SelectedType == "scanner" {
			common.HideSequence(common.GlobalChaserSequenceNumber, commandChannels)
		}
		// Hide the normal sequence.
		common.HideSequence(sequenceNumber, commandChannels)
		// Display the fixture status bar.
		showFixtureStatus(this.TargetSequence, sequences[sequenceNumber], eventsForLaunchpad, guiButtons, commandChannels)
		// Label the select button to let you know your in status mode.
		if this.SelectedSequence < 3 {
			common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Green, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			common.LabelButton(8, this.SelectedSequence, "Status >", guiButtons)
		}
		return
	}
	if debug {
		fmt.Printf("%d: No Mode Selected\n", sequenceNumber)
	}
}

func printMode(mode int) string {
	if mode == NORMAL {
		return "    NORMAL     "
	}
	if mode == EDIT_STATIC {
		return "  EDITSTATIC   "
	}
	if mode == EDIT_ALL_STATIC {
		return " EDITALLSTATIC "
	}
	if mode == CHASER_DISPLAY {
		return "    CHASER     "
	}
	if mode == CHASER_EDIT_STATIC {
		return " CHASER_EDIT_ALL_STATIC "
	}
	if mode == CHASER_EDIT_ALL_STATIC {
		return " FUNCTION "
	}

	if mode == FUNCTION {
		return "   FUNCTION    "
	}
	if mode == CHASER_FUNCTION {
		return "CHASER_FUNCTION"
	}
	if mode == STATUS {
		return "     STATUS    "
	}
	return "UNKNOWN"
}

func clearAllModes(sequences []*common.Sequence, this *CurrentState) {
	for sequenceNumber := range sequences {
		this.SelectButtonPressed[sequenceNumber] = false
		this.SelectedMode[sequenceNumber] = NORMAL
		this.ShowRGBColorPicker = false
		this.Static[this.DisplaySequence] = false
		this.Static[this.TargetSequence] = false
		this.ShowStaticColorPicker = false
		this.EditGoboSelectionMode = false
		this.EditPatternMode = false
		for function := range this.Functions {
			this.Functions[sequenceNumber][function].State = false
			this.Functions[sequenceNumber][function].State2 = false
			this.Functions[sequenceNumber][common.Function4_Bounce].Position = 0
		}
	}
}

// SetTarget - If we're a scanner and we're in shutter chase mode and if we're in either CHASER_DISPLAY or CHASER_FUNCTION mode then
// set the target sequence to the chaser sequence number.
// Else the target is just this sequence number.
// Returns the target sequence number.
func SetTarget(this *CurrentState) {
	if this.SelectedType == "scanner" &&
		this.ScannerChaser[this.SelectedSequence] &&
		(this.SelectedMode[this.SelectedSequence] == CHASER_FUNCTION || this.SelectedMode[this.SelectedSequence] == CHASER_DISPLAY) {
		this.TargetSequence = common.GlobalChaserSequenceNumber
		this.DisplaySequence = this.SelectedSequence
	} else {
		this.TargetSequence = this.SelectedSequence
		this.DisplaySequence = this.SelectedSequence
	}
}
