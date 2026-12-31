package buttons

import (
	"reflect"
	"sync"
	"testing"

	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

func buildTestScannerSetup(t *testing.T) ([]*common.Sequence, *CurrentState, *fixture.Fixtures, chan common.ALight, chan common.ALight, []chan common.Command, []chan common.Sequence, *sync.Mutex, *[]common.Command) {
	t.Helper()

	fixturesConfig := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{ID: 1, Name: "Scanner 1", Label: "ComScan1", Number: 1, Description: "American DJ Comscan LED", Type: "scanner", Group: 3},
			{ID: 2, Name: "Scanner 2", Label: "ComScan2", Number: 2, Description: "American DJ Comscan LED", Type: "scanner", Group: 3},
			{ID: 3, Name: "Scanner 3", Label: "InnoSpot1", Number: 3, Description: "American DJ Inno Pocket Spot", Type: "scanner", Group: 3},
			{ID: 4, Name: "Scanner 4", Label: "InnoSpot2", Number: 4, Description: "American DJ Inno Pocket Spot", Type: "scanner", Group: 3},
		},
	}

	seq := &common.Sequence{
		Number:         2,
		Type:           "scanner",
		NumberFixtures: 4,
		ScannerGobo:    make(map[int]int),
		ScannerColor:   make(map[int]int),
		ScannersAvailable: []common.StaticColorButton{
			{Name: "Scanner 1", Label: "ComScan1", Number: 1, Color: colors.Cyan},
			{Name: "Scanner 2", Label: "ComScan2", Number: 2, Color: colors.Cyan},
			{Name: "Scanner 3", Label: "InnoSpot1", Number: 3, Color: colors.Cyan},
			{Name: "Scanner 4", Label: "InnoSpot2", Number: 4, Color: colors.Cyan},
		},
		ScannerAvailableGobos: map[int][]common.StaticColorButton{
			1: {{Name: "White Circle", Number: 1, Color: colors.Yellow}, {Name: "Yellow Cluster", Number: 2, Color: colors.Yellow}},
			2: {{Name: "White Circle", Number: 1, Color: colors.Yellow}, {Name: "Yellow Cluster", Number: 2, Color: colors.Yellow}},
			3: {{Name: "Open", Number: 1, Color: colors.Yellow}, {Name: "Gobo 1", Gobo: "Inno Gobo 1", Number: 2, Color: colors.Yellow}},
			4: {{Name: "Open", Number: 1, Color: colors.Yellow}, {Name: "Gobo 1", Gobo: "Inno Gobo 1", Number: 2, Color: colors.Yellow}},
		},
	}

	sequences := []*common.Sequence{
		{Number: 0, Type: "rgb"},
		{Number: 1, Type: "rgb"},
		seq,
		{Number: 3, Type: "switch"},
		{Number: 4, Type: "chaser"},
	}

	this := &CurrentState{
		SelectedSequence:         2,
		DisplaySequence:          2,
		TargetSequence:           2,
		SelectedType:             "scanner",
		SelectedFixture:          0,
		SelectedFixtures:         []int{0},
		EditFixtureSelectionMode: true,
		FollowingAction:          "ShowGoboSelectionButtons",
		ScannerChaser:            map[int]bool{2: false},
	}

	eventsForLaunchpad := make(chan common.ALight, 64)
	guiButtons := make(chan common.ALight, 64)

	doneDrain := make(chan struct{})
	go func() {
		for {
			select {
			case <-doneDrain:
				return
			case <-eventsForLaunchpad:
			case <-guiButtons:
			}
		}
	}()

	commandChannels := make([]chan common.Command, 5)
	updateChannels := make([]chan common.Sequence, 5)
	for i := range commandChannels {
		commandChannels[i] = make(chan common.Command, 16)
		updateChannels[i] = make(chan common.Sequence, 4)
	}

	var cmdMu sync.Mutex
	var recordedCommands []common.Command

	go func() {
		for cmd := range commandChannels[2] {
			if cmd.Action == common.UpdateGobo {
				cmdMu.Lock()
				recordedCommands = append(recordedCommands, cmd)
				cmdMu.Unlock()
				continue
			}
			updateChannels[2] <- *seq
		}
	}()

	t.Cleanup(func() {
		close(doneDrain)
		close(commandChannels[2])
	})

	return sequences, this, fixturesConfig, eventsForLaunchpad, guiButtons, commandChannels, updateChannels, &cmdMu, &recordedCommands
}

func TestCycleScannerSelectionGroupAndSelectGobo(t *testing.T) {
	sequences, this, fixturesConfig, eventsForLaunchpad, guiButtons, commandChannels, updateChannels, cmdMu, recordedCommands := buildTestScannerSetup(t)

	// 1. Verify model grouping splits ComScan [0, 1] and InnoSpot [2, 3] for Gobo,
	// and filters to only color-capable InnoSpot [2, 3] when requireColor is true.
	sequences[2].ScannerAvailableColors = map[int][]common.StaticColorButton{
		3: {{Name: "White", Number: 1, Color: colors.White}},
		4: {{Name: "White", Number: 1, Color: colors.White}},
	}
	groups := getScannerModelGroups(2, *sequences[2], fixturesConfig, false)
	wantGroups := [][]int{{0, 1}, {2, 3}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("getScannerModelGroups(..., false) = %v, want %v", groups, wantGroups)
	}
	colorGroups := getScannerModelGroups(2, *sequences[2], fixturesConfig, true)
	wantColorGroups := [][]int{{2, 3}}
	if !reflect.DeepEqual(colorGroups, wantColorGroups) {
		t.Fatalf("getScannerModelGroups(..., true) = %v, want %v", colorGroups, wantColorGroups)
	}

	// 2. First press of '>' highlights Group 1 (ComScans [0, 1]).
	cycleScannerSelectionGroup(*sequences[2], 2, this, eventsForLaunchpad, guiButtons, fixturesConfig)
	if this.ScannerGroupIndex != 1 || !reflect.DeepEqual(this.SelectedFixtures, []int{0, 1}) {
		t.Fatalf("after 1st cycle: groupIdx=%d selected=%v, want idx=1 [0 1]", this.ScannerGroupIndex, this.SelectedFixtures)
	}

	// 3. Second press of '>' highlights Group 2 (InnoSpots [2, 3]).
	cycleScannerSelectionGroup(*sequences[2], 2, this, eventsForLaunchpad, guiButtons, fixturesConfig)
	if this.ScannerGroupIndex != 2 || !reflect.DeepEqual(this.SelectedFixtures, []int{2, 3}) {
		t.Fatalf("after 2nd cycle: groupIdx=%d selected=%v, want idx=2 [2 3]", this.ScannerGroupIndex, this.SelectedFixtures)
	}

	// 4. Third press of '>' wraps back to single-fixture selection on Scanner 1 (index 0).
	cycleScannerSelectionGroup(*sequences[2], 2, this, eventsForLaunchpad, guiButtons, fixturesConfig)
	if this.ScannerGroupIndex != 0 || this.SelectedFixture != 0 || !reflect.DeepEqual(this.SelectedFixtures, []int{0}) {
		t.Fatalf("after 3rd cycle: groupIdx=%d fixture=%d selected=%v, want idx=0 fixture=0 [0]", this.ScannerGroupIndex, this.SelectedFixture, this.SelectedFixtures)
	}

	// 5. Select Group 2 again and tap button 3 (InnoSpot2) to confirm the entire [2, 3] group.
	cycleScannerSelectionGroup(*sequences[2], 2, this, eventsForLaunchpad, guiButtons, fixturesConfig)
	cycleScannerSelectionGroup(*sequences[2], 2, this, eventsForLaunchpad, guiButtons, fixturesConfig)
	selectFixture(sequences, 3, 2, this, eventsForLaunchpad, guiButtons, commandChannels, fixturesConfig)
	if !reflect.DeepEqual(this.SelectedFixtures, []int{2, 3}) {
		t.Fatalf("selectFixture(3) collapsed group to %v, want [2 3]", this.SelectedFixtures)
	}
	if this.EditFixtureSelectionMode {
		t.Errorf("expected EditFixtureSelectionMode to be false after confirming group")
	}

	// 6. Selecting Gobo index 1 (Gobo #2) sends UpdateGobo commands for both fixture 2 and fixture 3.
	selectGobo(sequences, 1, 2, this, eventsForLaunchpad, guiButtons, commandChannels, updateChannels, fixturesConfig, nil)

	cmdMu.Lock()
	var updatedFixtures []int
	for _, cmd := range *recordedCommands {
		if cmd.Action == common.UpdateGobo {
			for _, arg := range cmd.Args {
				if arg.Name == "FixtureNumber" {
					updatedFixtures = append(updatedFixtures, arg.Value.(int))
				}
			}
		}
	}
	cmdMu.Unlock()

	if !reflect.DeepEqual(updatedFixtures, []int{2, 3}) {
		t.Errorf("UpdateGobo sent to fixtures %v, want [2 3]", updatedFixtures)
	}

	// 7. Tapping a fixture outside the active group collapses back to single-fixture selection.
	this.SelectedFixtures = []int{2, 3}
	this.ScannerGroupIndex = 2
	this.EditFixtureSelectionMode = true
	selectFixture(sequences, 0, 2, this, eventsForLaunchpad, guiButtons, commandChannels, fixturesConfig)
	if !reflect.DeepEqual(this.SelectedFixtures, []int{0}) || this.ScannerGroupIndex != 0 {
		t.Errorf("selectFixture(0) = %v (groupIdx=%d), want [0] (groupIdx=0)", this.SelectedFixtures, this.ScannerGroupIndex)
	}
}

func TestScannerColorSelectionSkipsColorlessScanners(t *testing.T) {
	sequences, this, fixturesConfig, eventsForLaunchpad, guiButtons, commandChannels, _, _, _ := buildTestScannerSetup(t)

	// Only fixtures 3 and 4 (indices 2 and 3, InnoSpot1 & InnoSpot2) have a Color wheel.
	sequences[2].ScannerAvailableColors = map[int][]common.StaticColorButton{
		3: {{Name: "White", Number: 1, Color: colors.White}, {Name: "Red", Number: 2, Color: colors.Red}},
		4: {{Name: "White", Number: 1, Color: colors.White}, {Name: "Red", Number: 2, Color: colors.Red}},
	}

	this.FollowingAction = "ShowScannerColorSelectionButtons"
	this.SelectedFixture = 0
	this.SelectedFixtures = []int{0}
	this.ScannerGroupIndex = 0
	this.EditFixtureSelectionMode = true

	// 1. ShowSelectFixtureButtons automatically advances initial selection to InnoSpot1 (index 2)
	// and hides ComScan1..2 (indices 0..1) with black buttons and blank labels.
	selected := ShowSelectFixtureButtons(*sequences[2], 2, this, eventsForLaunchpad, this.FollowingAction, guiButtons)
	if selected != 2 || this.SelectedFixture != 2 || !reflect.DeepEqual(this.SelectedFixtures, []int{2}) {
		t.Fatalf("ShowSelectFixtureButtons selected = %d (SelectedFixture=%d, SelectedFixtures=%v), want 2", selected, this.SelectedFixture, this.SelectedFixtures)
	}

	// 2. Tapping a colorless ComScan button (index 0 or 1) is ignored and stays in EditFixtureSelectionMode.
	selectFixture(sequences, 0, 2, this, eventsForLaunchpad, guiButtons, commandChannels, fixturesConfig)
	if !this.EditFixtureSelectionMode || this.SelectedFixture != 2 {
		t.Fatalf("tapping colorless scanner 0 altered state: EditFixtureSelectionMode=%v, SelectedFixture=%d", this.EditFixtureSelectionMode, this.SelectedFixture)
	}

	// 3. Cycling '>' selects Group 1 = InnoSpot, then wraps back to individual InnoSpot1 (index 2).
	cycleScannerSelectionGroup(*sequences[2], 2, this, eventsForLaunchpad, guiButtons, fixturesConfig)
	if this.ScannerGroupIndex != 1 || !reflect.DeepEqual(this.SelectedFixtures, []int{2, 3}) {
		t.Fatalf("1st cycle in Color mode: groupIdx=%d selected=%v, want idx=1 [2 3]", this.ScannerGroupIndex, this.SelectedFixtures)
	}

	cycleScannerSelectionGroup(*sequences[2], 2, this, eventsForLaunchpad, guiButtons, fixturesConfig)
	if this.ScannerGroupIndex != 0 || this.SelectedFixture != 2 || !reflect.DeepEqual(this.SelectedFixtures, []int{2}) {
		t.Fatalf("wrap-around in Color mode: groupIdx=%d fixture=%d selected=%v, want idx=0 fixture=2 [2]", this.ScannerGroupIndex, this.SelectedFixture, this.SelectedFixtures)
	}

	// 4. Tapping InnoSpot2 (index 3) confirms individual selection on index 3 and exits EditFixtureSelectionMode.
	selectFixture(sequences, 3, 2, this, eventsForLaunchpad, guiButtons, commandChannels, fixturesConfig)
	if this.EditFixtureSelectionMode || this.SelectedFixture != 3 || !reflect.DeepEqual(this.SelectedFixtures, []int{3}) {
		t.Fatalf("selectFixture(3): EditFixtureSelectionMode=%v fixture=%d selected=%v, want false, 3, [3]", this.EditFixtureSelectionMode, this.SelectedFixture, this.SelectedFixtures)
	}
}
