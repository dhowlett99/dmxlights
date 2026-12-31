package buttons

import (
	"fmt"
	"time"

	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

func selectFixture(sequences []*common.Sequence, X int, Y int, this *CurrentState, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, commandChannels []chan common.Command, fixturesConfig *fixture.Fixtures) {

	if !isScannerSelectableForAction(*sequences[this.SelectedSequence], X, this.FollowingAction) {
		return
	}

	// If a multi-scanner group is already flashing (via the '>' button), tapping any scanner
	// inside that highlighted group confirms the whole group instead of collapsing back to 1 scanner.
	inSelectedGroup := false
	if len(this.SelectedFixtures) > 1 {
		for _, idx := range this.SelectedFixtures {
			if idx == X {
				inSelectedGroup = true
				break
			}
		}
	}

	if inSelectedGroup {
		this.SelectedFixture = this.SelectedFixtures[0]
	} else {
		this.SelectedFixture = X
		this.SelectedFixtures = []int{X}
		this.ScannerGroupIndex = 0
	}

	// Restore the sequence '>' button label now that fixture selection is confirmed.
	common.LabelButton(8, this.SelectedSequence, ">", guiButtons)

	// Briefly flash the confirmed scanner (or group of scanners) for 400ms so the user
	// sees visual confirmation before advancing to Gobo or Color selection.
	targetSeq := *sequences[this.SelectedSequence]
	for fixtureNumber, f := range targetSeq.ScannersAvailable {
		isSelected := false
		for _, idx := range this.SelectedFixtures {
			if idx == fixtureNumber {
				isSelected = true
				break
			}
		}
		if isSelected {
			common.FlashLight(common.Button{X: fixtureNumber, Y: this.SelectedSequence}, colors.White, f.Color, eventsForLaunchpad, guiButtons)
		} else {
			common.LightLamp(common.Button{X: fixtureNumber, Y: this.SelectedSequence}, f.Color, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
		}
	}
	time.Sleep(400 * time.Millisecond)

	if debug {
		fmt.Printf("Sequence %d Selected Fixtures: %v (primary %d)\n", Y, this.SelectedFixtures, this.SelectedFixture)
	}

	// Clear the fixture selection buttons.
	common.ClearSelectedRowOfButtons(this.SelectedSequence, eventsForLaunchpad, guiButtons)

	// Show the Gobo or Color selection buttons for the selected scanner (or group).
	if this.FollowingAction == "ShowGoboSelectionButtons" {
		ShowGoboSelectionButtons(*sequences[this.SelectedSequence], this, eventsForLaunchpad, guiButtons)
	}
	if this.FollowingAction == "ShowScannerColorSelectionButtons" {
		err := ShowScannerColorSelectionButtons(*sequences[this.SelectedSequence], this, eventsForLaunchpad, fixturesConfig, guiButtons)
		if err != nil {
			fmt.Printf("error: %v\n", err)
			targetMode := NORMAL
			if this.ScannerChaser[this.SelectedSequence] {
				targetMode = CHASER_DISPLAY
			}
			this.SelectedMode[this.SelectedSequence] = targetMode
			common.ClearSelectedRowOfButtons(this.SelectedSequence, eventsForLaunchpad, guiButtons)
			displayMode(this.SelectedSequence, targetMode, this, sequences, eventsForLaunchpad, guiButtons, commandChannels)
			lightSelectedButton(eventsForLaunchpad, guiButtons, this)
			common.UpdateStatusBar(printMode(targetMode), "displaymode", false, guiButtons)
		}
	}

	this.EditFixtureSelectionMode = false
}
