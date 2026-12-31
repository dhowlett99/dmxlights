// Copyright (C) 2022, 2023 , 2024 dhowlett99.
// This is button processor, used by the launchpad and gui interfaces.
// This file processes the select buttons and controls their actions.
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

	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

func selectSequence(sequences []*common.Sequence, this *CurrentState, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, commandChannels []chan common.Command) {

	this.SelectedType = sequences[this.SelectedSequence].Type

	SetTarget(this)

	if debug {
		fmt.Printf("Select Sequence %d Type %s\n", this.SelectedSequence, this.SelectedType)
	}

	// If we're in shutter chase mode
	SetTarget(this)

	deFocusAllSwitches(this, sequences, commandChannels)
	HandleSelect(sequences, this, eventsForLaunchpad, commandChannels, guiButtons)

	this.ShowRGBColorPicker = false
	this.EditGoboSelectionMode = false
	this.EditScannerColorsMode = false
	this.EditFixtureSelectionMode = false
	this.SelectedFixtures = nil
	this.ScannerGroupIndex = 0
	this.DisplayChaserShortCut = false

}

func ShowSelectFixtureButtons(targetSequence common.Sequence, displaySequence int, this *CurrentState, eventsForLaunchpad chan common.ALight, action string, guiButtons chan common.ALight) int {
	if !isScannerSelectableForAction(targetSequence, this.SelectedFixture, action) {
		this.SelectedFixture = firstSelectableScanner(targetSequence, action)
		this.SelectedFixtures = []int{this.SelectedFixture}
	} else if len(this.SelectedFixtures) == 0 {
		this.SelectedFixtures = []int{this.SelectedFixture}
	}

	selectedSet := make(map[int]bool, len(this.SelectedFixtures))
	for _, idx := range this.SelectedFixtures {
		selectedSet[idx] = true
	}
	if len(selectedSet) == 0 {
		selectedSet[this.SelectedFixture] = true
	}

	for fixtureNumber, f := range targetSequence.ScannersAvailable {
		if !isScannerSelectableForAction(targetSequence, fixtureNumber, action) {
			common.LightLamp(common.Button{X: fixtureNumber, Y: displaySequence}, colors.Black, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			common.LabelButton(fixtureNumber, displaySequence, "", guiButtons)
			continue
		}

		if selectedSet[fixtureNumber] {
			common.FlashLight(common.Button{X: fixtureNumber, Y: displaySequence}, f.Color, colors.White, eventsForLaunchpad, guiButtons)
		} else {
			common.LightLamp(common.Button{X: fixtureNumber, Y: displaySequence}, f.Color, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
		}
		common.LabelButton(fixtureNumber, displaySequence, f.Label, guiButtons)
	}

	if this.ScannerGroupIndex == 0 {
		common.LabelButton(8, displaySequence, "Select >", guiButtons)
	}
	return this.SelectedFixture
}

// ShowGoboSelectionButtons puts up a set of red buttons used to select a fixture.
func ShowGoboSelectionButtons(sequence common.Sequence, this *CurrentState, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight) {

	if debug {
		fmt.Printf("Sequence %d Show Gobo Selection Buttons\n", this.SelectedSequence)
	}
	// Check if we need to flash this button.
	for goboNumber, gobo := range sequence.ScannerAvailableGobos[this.SelectedFixture+1] {

		if gobo.Number > 8 {
			return // We only have 8 buttons so we can't select from any more.
		}
		if gobo.Number == sequence.ScannerGobo[this.SelectedFixture] {
			gobo.Flash = true
		}
		if debug {
			fmt.Printf("goboNumber %d   current gobo %d  flash gobo %t\n", goboNumber, sequence.ScannerGobo, gobo.Flash)
		}
		if gobo.Flash {
			Black := colors.Black
			common.FlashLight(common.Button{X: goboNumber, Y: this.SelectedSequence}, gobo.Color, Black, eventsForLaunchpad, guiButtons)
		} else {
			common.LightLamp(common.Button{X: goboNumber, Y: this.SelectedSequence}, gobo.Color, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
		}

		iconName := gobo.Gobo
		if iconName == "" {
			iconName = gobo.Name
		}
		common.SetButtonIcon(goboNumber, this.SelectedSequence, iconName, guiButtons)
		goboName := common.FormatLabel(gobo.Name)
		common.LabelButton(goboNumber, this.SelectedSequence, goboName, guiButtons)
	}
}

// For the given sequence show the available scanner selection colors on the relevant buttons.
func ShowScannerColorSelectionButtons(sequence common.Sequence, this *CurrentState, eventsForLaunchpad chan common.ALight, fixtures *fixture.Fixtures, guiButtons chan common.ALight) error {

	if debug {
		fmt.Printf("Show Scanner Color Selection Buttons,  Sequence is %d  fixture is %d   color is %d \n", this.SelectedSequence, this.SelectedFixture, sequence.ScannerColor[this.SelectedFixture])
	}

	// if there are no colors available for this fixture turn everything off and print an error.
	if sequence.ScannerAvailableColors[this.SelectedFixture+1] == nil {

		// Turn off the color edit mode.
		this.ShowRGBColorPicker = false
		this.EditScannerColorsMode = false
		this.SelectedFixtures = nil
		this.ScannerGroupIndex = 0
		this.Functions[this.SelectedSequence][common.Function5_Color].State = false

		if this.GUI {
			displayErrorPopUp(this.MyWindow, "no colors available for this fixture")
		}

		return fmt.Errorf("error: no colors available for fixture number %d", this.SelectedFixture+1)
	}

	// selected fixture is +1 here because the fixtures in the yaml config file start with 1 not 0.
	for fixtureNumber, lamp := range sequence.ScannerAvailableColors[this.SelectedFixture+1] {

		if debug {
			fmt.Printf("Lamp %+v\n", lamp)
		}
		if fixtureNumber == sequence.ScannerColor[this.SelectedFixture] {
			lamp.Flash = true
		}

		if lamp.Flash {
			Black := colors.Black
			common.FlashLight(common.Button{X: fixtureNumber, Y: this.SelectedSequence}, lamp.Color, Black, eventsForLaunchpad, guiButtons)
		} else {
			common.LightLamp(common.Button{X: fixtureNumber, Y: this.SelectedSequence}, lamp.Color, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
		}
		// Remove any labels.
		common.LabelButton(fixtureNumber, this.SelectedSequence, "", guiButtons)
	}
	return nil
}

// For the given sequence show the available patterns on the relevant buttons.
// mySequenceDisplayNumber is the sequence whos buttons you want the pattern selection to show on.
// master is the master brightness for the same buttons.
// this.TargetSequence - is the squence you are updating the pattern, this could be different in the case
// of scanner shutter chaser sequence which doesn't have it's own buttons.
func ShowPatternSelectionButtons(sequence *common.Sequence, master int, targetSequence common.Sequence, displaySequence int, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight) {

	if debug {
		fmt.Printf("Sequence Name %s Type %s  Label %s\n", targetSequence.Name, targetSequence.Type, targetSequence.Label)
		for _, pattern := range sequence.RGBAvailablePatterns {
			fmt.Printf("Found a pattern called %s\n", pattern.Name)
		}
	}

	if targetSequence.Type == "rgb" {
		for _, pattern := range sequence.RGBAvailablePatterns {
			if debug {
				fmt.Printf("pattern is %s\n", pattern.Name)
			}
			if pattern.Number == targetSequence.SelectedPattern {
				common.FlashLight(common.Button{X: pattern.Number, Y: displaySequence}, colors.White, colors.LightBlue, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: pattern.Number, Y: displaySequence}, colors.LightBlue, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.SetButtonIcon(pattern.Number, displaySequence, pattern.Label, guiButtons)
			common.LabelButton(pattern.Number, displaySequence, pattern.Label, guiButtons)
		}
		return
	}

	if targetSequence.Type == "scanner" {
		for _, pattern := range targetSequence.ScannerAvailablePatterns {
			if pattern.Number == targetSequence.SelectedPattern {
				common.FlashLight(common.Button{X: pattern.Number, Y: displaySequence}, colors.White, colors.LightBlue, eventsForLaunchpad, guiButtons)
			} else {
				common.LightLamp(common.Button{X: pattern.Number, Y: displaySequence}, colors.LightBlue, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
			}
			common.SetButtonIcon(pattern.Number, displaySequence, pattern.Label, guiButtons)
			common.LabelButton(pattern.Number, displaySequence, pattern.Label, guiButtons)
		}
		return
	}
}

func lightSelectedButton(eventsForLauchpad chan common.ALight, guiButtons chan common.ALight, this *CurrentState) {

	NumberOfSelectableSequences := 4
	// 2 x RGB (FOH & Uplighters) sequences,
	// 1 x scanner sequence (chaser sequence shares its button with the scanner sequence),
	// 1 x switch sequence.

	if debug {
		fmt.Printf("lightSelectedButton\n")
	}

	if this.SelectedSequence > NumberOfSelectableSequences-1 {
		return
	}

	// Turn off all sequence lights.
	for seq := 0; seq < NumberOfSelectableSequences; seq++ {
		common.LightLamp(common.Button{X: 8, Y: seq}, colors.Cyan, common.MAX_DMX_BRIGHTNESS, eventsForLauchpad, guiButtons)
	}

	// Provided we're not the switch sequence number turn on the selected lamp.
	if this.SelectedSequence != this.SwitchSequenceNumber {
		// Turn on the correct sequence select number.
		if this.SelectedType == "scanner" && this.ScannerChaser[this.SelectedSequence] &&
			(this.SelectedMode[this.SelectedSequence] == CHASER_FUNCTION || this.SelectedMode[this.SelectedSequence] == CHASER_DISPLAY) {
			// If we are in shutter chaser mode, light the lamp yellow.
			common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Magenta, common.MAX_DMX_BRIGHTNESS, eventsForLauchpad, guiButtons)
		} else {
			// Now turn pink the selected sequence select light.
			common.LightLamp(common.Button{X: 8, Y: this.SelectedSequence}, colors.Magenta, common.MAX_DMX_BRIGHTNESS, eventsForLauchpad, guiButtons)
		}
	}
}

// For the given sequence clear the available this.Patterns on the relevant buttons.
func ClearPatternSelectionButtons(mySequenceNumber int, sequence common.Sequence, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight) {
	// Check if we need to flash this button.
	for myFixtureNumber := 0; myFixtureNumber < 4; myFixtureNumber++ {
		common.LightLamp(common.Button{X: myFixtureNumber, Y: mySequenceNumber}, colors.Black, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
	}
}

// getScannerModelGroups partitions scanner fixture indices (0..7) in sequenceNumber
// by fixture Description so only scanners with identical gobo/color wheels are grouped together.
// When requireColor is true, scanners without a Color wheel are excluded.
func getScannerModelGroups(sequenceNumber int, targetSequence common.Sequence, fixtures *fixture.Fixtures, requireColor bool) [][]int {
	var groups [][]int
	groupIdxByModel := make(map[string]int)

	for fixtureNumber := range targetSequence.ScannersAvailable {
		if requireColor && len(targetSequence.ScannerAvailableColors[fixtureNumber+1]) == 0 {
			continue
		}

		modelKey := fmt.Sprintf("fixture-%d", fixtureNumber)
		if fixtures != nil {
			for _, f := range fixtures.Fixtures {
				if f.Group == sequenceNumber+1 && f.Number == fixtureNumber+1 {
					if f.Description != "" {
						modelKey = f.Description
					}
					break
				}
			}
		}
		if idx, exists := groupIdxByModel[modelKey]; exists {
			groups[idx] = append(groups[idx], fixtureNumber)
		} else {
			groupIdxByModel[modelKey] = len(groups)
			groups = append(groups, []int{fixtureNumber})
		}
	}
	return groups
}

func cycleScannerSelectionGroup(targetSequence common.Sequence, displaySequence int, this *CurrentState, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, fixtures *fixture.Fixtures) {
	requireColor := this.FollowingAction == "ShowScannerColorSelectionButtons"
	groups := getScannerModelGroups(this.SelectedSequence, targetSequence, fixtures, requireColor)
	if len(groups) == 0 {
		return
	}

	this.ScannerGroupIndex++
	if this.ScannerGroupIndex > len(groups) {
		this.ScannerGroupIndex = 0
	}

	if this.ScannerGroupIndex == 0 {
		first := firstSelectableScanner(targetSequence, this.FollowingAction)
		this.SelectedFixture = first
		this.SelectedFixtures = []int{first}
		common.LabelButton(8, displaySequence, "Select >", guiButtons)
	} else {
		grp := groups[this.ScannerGroupIndex-1]
		this.SelectedFixtures = append([]int(nil), grp...)
		this.SelectedFixture = grp[0]
		common.LabelButton(8, displaySequence, fmt.Sprintf("Grp%d >", this.ScannerGroupIndex), guiButtons)
	}

	ShowSelectFixtureButtons(targetSequence, displaySequence, this, eventsForLaunchpad, this.FollowingAction, guiButtons)
}

func isScannerSelectableForAction(targetSequence common.Sequence, fixtureNumber int, action string) bool {
	if action == "ShowScannerColorSelectionButtons" {
		return len(targetSequence.ScannerAvailableColors[fixtureNumber+1]) > 0
	}
	return true
}

func firstSelectableScanner(targetSequence common.Sequence, action string) int {
	for fixtureNumber := range targetSequence.ScannersAvailable {
		if isScannerSelectableForAction(targetSequence, fixtureNumber, action) {
			return fixtureNumber
		}
	}
	return 0
}
