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
	"image/color"
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

func Test_checkDMXnumber(t *testing.T) {
	type args struct {
		value string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{

		{
			name: "some text which is an error",
			args: args{
				value: "Hello",
			},
			wantErr: true,
		},
		{
			name: "single number",
			args: args{
				value: "100",
			},
			wantErr: false,
		},
		{
			name: "single number with text is an error",
			args: args{
				value: "1A00",
			},
			wantErr: true,
		},
		{
			name: "string with a - in is an error",
			args: args{
				value: "1A-00",
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkDMXValue(tt.args.value)
			if err != nil && !tt.wantErr {
				t.Errorf("checkDMXValue() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_removeEmptyActions(t *testing.T) {

	one := int16(1)
	two := int(2)

	type args struct {
		fixtureList []fixture.Fixture
	}
	tests := []struct {
		name string
		args args
		want []fixture.Fixture
	}{
		{
			name: "Test1 delete action named none.",
			args: args{
				fixtureList: []fixture.Fixture{
					{
						ID:          1,
						Name:        "Fixture1",
						Number:      1,
						Label:       "Label1",
						Description: "Description1",
						Type:        "Type1",
						Group:       1,
						Address:     1,
						Channels: []fixture.Channel{
							{
								Number:     1,
								Name:       "Name",
								Value:      &one,
								MaxDegrees: &two,
								Offset:     &two,
								Comment:    "Comment",
								Settings: []fixture.Setting{
									{
										Name:          "Name",
										Label:         "Label",
										Number:        1,
										Channel:       "Channel",
										Value:         "Value",
										SelectedValue: "SelectedValue",
									},
								},
							},
						},
						States: []fixture.State{
							{
								Name:        "State1",
								Number:      1,
								Label:       "Label1",
								ButtonColor: "ButtonColor",
								Master:      1,
								Actions: []fixture.Action{
									{
										Name:         "Action1",
										Number:       1,
										Mode:         "Chase",
										Colors:       []string{"Red", "Green", "Blue"},
										DimmerAction: "Static",
										Fade:         "Fade",
										Size:         "Size",
										Speed:        "Speed",
										Rotate:       "Rotate",
										RotateSpeed:  "RotateSpeed",
										Program:      "Progran",
										ProgramSpeed: "ProgramSpeed",
										Strobe:       "Strobe",
										Gobo:         "Gobo",
										GoboSpeed:    "GoboSpeed",
									},
									{
										Name:         "Action2",
										Number:       2,
										Mode:         "None",
										Colors:       []string{"Red", "Green", "Blue"},
										DimmerAction: "Static",
										Fade:         "Fade",
										Size:         "Size",
										Speed:        "Speed",
										Rotate:       "Rotate",
										RotateSpeed:  "RotateSpeed",
										Program:      "Progran",
										ProgramSpeed: "ProgramSpeed",
										Strobe:       "Strobe",
										Gobo:         "Gobo",
										GoboSpeed:    "GoboSpeed",
									},
								},
								Settings: []fixture.Setting{
									{
										Name:          "Name",
										Label:         "Label",
										Number:        1,
										Channel:       "Channel",
										Value:         "Value",
										SelectedValue: "SelectedValue",
									},
								},
								Flash: false,
							},
						},
						FixtureInfo: fixture.FixtureInfo{
							MultiFixtureDevice: false,
							NumberSubFixtures:  8,
						},
						UseFixture: "PAR1",
					},
				},
			},
			want: []fixture.Fixture{
				{
					Name:        "Fixture1",
					ID:          1,
					Label:       "Label1",
					Number:      1,
					Description: "Description1",
					Type:        "Type1",
					Group:       1,
					Address:     1,
					Channels: []fixture.Channel{
						{
							Number:     1,
							Name:       "Name",
							Value:      &one,
							MaxDegrees: &two,
							Offset:     &two,
							Comment:    "Comment",
							Settings: []fixture.Setting{
								{
									Name:          "Name",
									Label:         "Label",
									Number:        1,
									Channel:       "Channel",
									Value:         "Value",
									SelectedValue: "SelectedValue",
								},
							},
						},
					},
					States: []fixture.State{
						{
							Name:        "State1",
							Number:      1,
							Label:       "Label1",
							ButtonColor: "ButtonColor",
							Master:      1,
							Actions: []fixture.Action{
								{
									Name:         "Action1",
									Number:       1,
									Mode:         "Chase",
									Colors:       []string{"Red", "Green", "Blue"},
									DimmerAction: "Static",
									Fade:         "Fade",
									Size:         "Size",
									Speed:        "Speed",
									Rotate:       "Rotate",
									RotateSpeed:  "RotateSpeed",
									Program:      "Progran",
									ProgramSpeed: "ProgramSpeed",
									Strobe:       "Strobe",
									Gobo:         "Gobo",
									GoboSpeed:    "GoboSpeed",
								},
							},
							Settings: []fixture.Setting{
								{
									Name:          "Name",
									Label:         "Label",
									Number:        1,
									Channel:       "Channel",
									Value:         "Value",
									SelectedValue: "SelectedValue",
								},
							},
							Flash: false,
						},
					},
					FixtureInfo: fixture.FixtureInfo{
						MultiFixtureDevice: false,
						NumberSubFixtures:  8,
					},
					UseFixture: "PAR1",
				},
			},
		},

		{
			name: "Test2 nothing to delete, should pass all through",
			args: args{
				fixtureList: []fixture.Fixture{
					{
						ID:          1,
						Name:        "Fixture1",
						Number:      1,
						Label:       "Label1",
						Description: "Description1",
						Type:        "Type1",
						Group:       1,
						Address:     1,
						Channels: []fixture.Channel{
							{
								Number:     1,
								Name:       "Name",
								Value:      &one,
								MaxDegrees: &two,
								Offset:     &two,
								Comment:    "Comment",
								Settings: []fixture.Setting{
									{
										Name:          "Name",
										Label:         "Label",
										Number:        1,
										Channel:       "Channel",
										Value:         "Value",
										SelectedValue: "SelectedValue",
									},
								},
							},
						},
						States: []fixture.State{
							{
								Name:        "State1",
								Number:      1,
								Label:       "Label1",
								ButtonColor: "ButtonColor",
								Master:      1,
								Actions: []fixture.Action{
									{
										Name:         "Action1",
										Number:       1,
										Mode:         "Chase",
										Colors:       []string{"Red", "Green", "Blue"},
										DimmerAction: "Static",
										Fade:         "Fade",
										Size:         "Size",
										Speed:        "Speed",
										Rotate:       "Rotate",
										RotateSpeed:  "RotateSpeed",
										Program:      "Progran",
										ProgramSpeed: "ProgramSpeed",
										Strobe:       "Strobe",
										Gobo:         "Gobo",
										GoboSpeed:    "GoboSpeed",
									},
									{
										Name:         "Action2",
										Number:       2,
										Mode:         "Static",
										Colors:       []string{"Red", "Green", "Blue"},
										DimmerAction: "Static",
										Fade:         "Fade",
										Size:         "Size",
										Speed:        "Speed",
										Rotate:       "Rotate",
										RotateSpeed:  "RotateSpeed",
										Program:      "Progran",
										ProgramSpeed: "ProgramSpeed",
										Strobe:       "Strobe",
										Gobo:         "Gobo",
										GoboSpeed:    "GoboSpeed",
									},
								},
								Settings: []fixture.Setting{
									{
										Name:          "Name",
										Label:         "Label",
										Number:        1,
										Channel:       "Channel",
										Value:         "Value",
										SelectedValue: "SelectedValue",
									},
								},
								Flash: false,
							},
						},
						FixtureInfo: fixture.FixtureInfo{
							MultiFixtureDevice: false,
							NumberSubFixtures:  8,
						},
						UseFixture: "PAR1",
					},
				},
			},
			want: []fixture.Fixture{
				{
					Name:        "Fixture1",
					ID:          1,
					Label:       "Label1",
					Number:      1,
					Description: "Description1",
					Type:        "Type1",
					Group:       1,
					Address:     1,
					Channels: []fixture.Channel{
						{
							Number:     1,
							Name:       "Name",
							Value:      &one,
							MaxDegrees: &two,
							Offset:     &two,
							Comment:    "Comment",
							Settings: []fixture.Setting{
								{
									Name:          "Name",
									Label:         "Label",
									Number:        1,
									Channel:       "Channel",
									Value:         "Value",
									SelectedValue: "SelectedValue",
								},
							},
						},
					},
					States: []fixture.State{
						{
							Name:        "State1",
							Number:      1,
							Label:       "Label1",
							ButtonColor: "ButtonColor",
							Master:      1,
							Actions: []fixture.Action{
								{
									Name:         "Action1",
									Number:       1,
									Mode:         "Chase",
									Colors:       []string{"Red", "Green", "Blue"},
									DimmerAction: "Static",
									Fade:         "Fade",
									Size:         "Size",
									Speed:        "Speed",
									Rotate:       "Rotate",
									RotateSpeed:  "RotateSpeed",
									Program:      "Progran",
									ProgramSpeed: "ProgramSpeed",
									Strobe:       "Strobe",
									Gobo:         "Gobo",
									GoboSpeed:    "GoboSpeed",
								},
								{
									Name:         "Action2",
									Number:       2,
									Mode:         "Static",
									Colors:       []string{"Red", "Green", "Blue"},
									DimmerAction: "Static",
									Fade:         "Fade",
									Size:         "Size",
									Speed:        "Speed",
									Rotate:       "Rotate",
									RotateSpeed:  "RotateSpeed",
									Program:      "Progran",
									ProgramSpeed: "ProgramSpeed",
									Strobe:       "Strobe",
									Gobo:         "Gobo",
									GoboSpeed:    "GoboSpeed",
								},
							},
							Settings: []fixture.Setting{
								{
									Name:          "Name",
									Label:         "Label",
									Number:        1,
									Channel:       "Channel",
									Value:         "Value",
									SelectedValue: "SelectedValue",
								},
							},
							Flash: false,
						},
					},
					FixtureInfo: fixture.FixtureInfo{
						MultiFixtureDevice: false,
						NumberSubFixtures:  8,
					},
					UseFixture: "PAR1",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := removeEmptyActions(tt.args.fixtureList); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("removeEmptyActions() got = %+v\n", got)
				t.Errorf("removeEmptyActions() want %+v\n", tt.want)
			}
		})
	}
}

func makeTestChannels(count int) []fixture.Channel {
	channels := make([]fixture.Channel, count)
	for i := 0; i < count; i++ {
		channels[i] = fixture.Channel{
			Number: int16(i + 1),
			Name:   "Ch",
		}
	}
	return channels
}

func TestCheckForNoOverlap2(t *testing.T) {
	tests := []struct {
		name          string
		fixtures      []fixture.Fixture
		expectError   bool
		expectErrorID int
	}{
		{
			name: "Valid non-overlapping fixtures on Universe 1",
			fixtures: []fixture.Fixture{
				{ID: 1, Name: "PAR 1", Type: "rgb", Universe: 1, Address: 1, Channels: makeTestChannels(4)},
				{ID: 2, Name: "PAR 2", Type: "rgb", Universe: 1, Address: 5, Channels: makeTestChannels(4)},
			},
			expectError: false,
		},
		{
			name: "Overlapping fixtures on Universe 1",
			fixtures: []fixture.Fixture{
				{ID: 1, Name: "PAR 1", Type: "rgb", Universe: 1, Address: 1, Channels: makeTestChannels(4)},
				{ID: 2, Name: "PAR 2", Type: "rgb", Universe: 1, Address: 4, Channels: makeTestChannels(4)},
			},
			expectError:   true,
			expectErrorID: 1,
		},
		{
			name: "Same address on Universe 1 and Universe 2 does not overlap",
			fixtures: []fixture.Fixture{
				{ID: 1, Name: "FOH PAR 1", Type: "rgb", Universe: 1, Address: 1, Channels: makeTestChannels(7)},
				{ID: 2, Name: "Stage PAR 1", Type: "rgb", Universe: 2, Address: 1, Channels: makeTestChannels(7)},
			},
			expectError: false,
		},
		{
			name: "Legacy fixture with Universe 0 defaults to Universe 1 and catches overlap",
			fixtures: []fixture.Fixture{
				{ID: 1, Name: "Legacy PAR", Type: "rgb", Universe: 0, Address: 1, Channels: makeTestChannels(4)},
				{ID: 2, Name: "New PAR", Type: "rgb", Universe: 1, Address: 3, Channels: makeTestChannels(4)},
			},
			expectError:   true,
			expectErrorID: 1,
		},
		{
			name: "Switch fixtures sharing address are ignored",
			fixtures: []fixture.Fixture{
				{ID: 1, Name: "PAR 1", Type: "rgb", Universe: 1, Address: 1, Channels: makeTestChannels(4)},
				{ID: 2, Name: "Smoke Switch", Type: "switch", Universe: 1, Address: 1, Channels: makeTestChannels(1)},
			},
			expectError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fp := FixturesPanel{
				DMXAddressEntryError: make(map[int]bool),
			}
			fixturesConfig := &fixture.Fixtures{
				Fixtures: tc.fixtures,
			}

			reports, err := checkForNoOverlap(fixturesConfig, fp)

			if tc.expectError {
				if err == nil {
					t.Fatalf("expected overlap error, got nil")
				}
				if len(reports) == 0 {
					t.Fatalf("expected error report message, got empty slice")
				}
				if !fp.DMXAddressEntryError[tc.expectErrorID] {
					t.Fatalf("expected DMXAddressEntryError[%d] to be true, got false", tc.expectErrorID)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got: %v (reports: %v)", err, reports)
				}
			}
		})
	}
}

func newTestFixturesPanel(t *testing.T) (*FixturesPanel, [][]string, *fixture.Fixtures, *fixture.Groups, *widget.PopUp, *widget.Button) {
	t.Helper()
	app := test.NewApp()
	t.Cleanup(app.Quit)

	win := test.NewWindow(widget.NewLabel("test"))
	t.Cleanup(win.Close)

	fixturesConfig := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{
				ID:          1,
				Type:        "rgb",
				Group:       1,
				Number:      1,
				Name:        "Front Wash 1",
				Label:       "Wash1",
				Universe:    1,
				Address:     1,
				Description: "Front RGB Wash",
				Icon:        "LED Par",
				Channels:    []fixture.Channel{{Number: 1, Name: "Red1"}},
			},
			{
				ID:          2,
				Type:        "scanner",
				Group:       3,
				Number:      1,
				Name:        "Claypaky Sharpy",
				Label:       "Sharpy",
				Universe:    1,
				Address:     10,
				Description: "Beam Moving Head",
				Icon:        "Moving Head",
				Channels:    []fixture.Channel{{Number: 1, Name: "Pan"}},
			},
			{
				ID:          3,
				Type:        "switch",
				Group:       2,
				Number:      1,
				Name:        "Switch 1",
				Label:       "Wash1",
				UseFixture:  "Wash1",
				Universe:    1,
				Address:     0,
				Description: "Switch Control",
				States:      []fixture.State{{Number: 1, Name: "New"}},
			},
		},
	}

	groupConfig := &fixture.Groups{
		Groups: []fixture.Group{
			{Number: "1", Name: "Wash"},
			{Number: "2", Name: "Switch"},
			{Number: "3", Name: "Scanner"},
		},
	}

	data := makeArray(fixturesConfig)

	fp := &FixturesPanel{
		Fixtures:              fixturesConfig,
		FixtureList:           append([]fixture.Fixture(nil), fixturesConfig.Fixtures...),
		DMXAddressEntryError:  make(map[int]bool),
		NameEntryError:        make(map[int]bool),
		LabelEntryError:       make(map[int]bool),
		DescriptionEntryError: make(map[int]bool),
	}

	fp.FixturePanel = widget.NewTable(
		func() (int, int) { return len(data), len(data[0]) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(widget.TableCellID, fyne.CanvasObject) {},
	)

	popup := widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel("Title"),
			widget.NewLabel("Message"),
			widget.NewLabel("Report"),
		),
		win.Canvas(),
	)
	saveBtn := widget.NewButton("OK", func() {})

	return fp, data, fixturesConfig, groupConfig, popup, saveBtn
}

func TestHandleTypeChanged_ToSwitchInitializesStatesAndTargetLabel(t *testing.T) {
	fp, data, _, _, _, _ := newTestFixturesPanel(t)

	// Convert row 1 (Claypaky Sharpy, scanner) into a switch.
	fp.handleTypeChanged(widget.TableCellID{Row: 1, Col: FIXTURE_TYPE}, "switch", &data, nil)

	got := fp.FixtureList[1]
	if got.Type != "switch" {
		t.Fatalf("Type = %q, want %q", got.Type, "switch")
	}
	if len(got.States) != 1 || got.States[0].Name != "New" {
		t.Fatalf("States = %+v, want 1 default 'New' state", got.States)
	}
	// Existing Label ("Sharpy") is preserved while UseFixture targets the first non-switch fixture ("Wash1").
	if got.Label != "Sharpy" {
		t.Errorf("Label = %q, want %q", got.Label, "Sharpy")
	}
	if got.UseFixture != "Wash1" {
		t.Errorf("UseFixture = %q, want %q", got.UseFixture, "Wash1")
	}
	if data[1][FIXTURE_CHANNELS] != "States ->" {
		t.Errorf("data[1][FIXTURE_CHANNELS] = %q, want %q", data[1][FIXTURE_CHANNELS], "States ->")
	}

	// Converting a fixture with an empty Label defaults Label to "SW<Number>".
	fp.FixtureList[0].Label = ""
	data[0][FIXTURE_LABEL] = ""
	fp.handleTypeChanged(widget.TableCellID{Row: 0, Col: FIXTURE_TYPE}, "switch", &data, nil)

	if fp.FixtureList[0].Label != "SW1" {
		t.Errorf("empty Label defaulted to %q, want %q", fp.FixtureList[0].Label, "SW1")
	}
}

func TestHandleSwitchLabelChanged_UpdatesLabelOnly(t *testing.T) {
	fp, data, _, _, _, _ := newTestFixturesPanel(t)

	fp.handleSwitchLabelChanged(widget.TableCellID{Row: 2, Col: FIXTURE_LABEL}, "SW1 DiscoBall", &data, nil)

	if fp.FixtureList[2].Label != "SW1 DiscoBall" {
		t.Errorf("Label = %q, want %q", fp.FixtureList[2].Label, "SW1 DiscoBall")
	}
	if fp.FixtureList[2].UseFixture != "Wash1" {
		t.Errorf("UseFixture = %q, want %q (unchanged)", fp.FixtureList[2].UseFixture, "Wash1")
	}
	if data[2][FIXTURE_LABEL] != "SW1 DiscoBall" {
		t.Errorf("data[2][FIXTURE_LABEL] = %q, want %q", data[2][FIXTURE_LABEL], "SW1 DiscoBall")
	}
}

func TestHandleGroupNumberAndUniverseChanged(t *testing.T) {
	fp, data, _, groupConfig, _, _ := newTestFixturesPanel(t)

	fp.handleGroupChanged(widget.TableCellID{Row: 0, Col: FIXTURE_GROUP}, "Scanner", &data, groupConfig, nil)
	if fp.FixtureList[0].Group != 3 || data[0][FIXTURE_GROUP] != "3" {
		t.Errorf("Group = %d (data=%q), want 3", fp.FixtureList[0].Group, data[0][FIXTURE_GROUP])
	}

	fp.handleNumberChanged(widget.TableCellID{Row: 0, Col: FIXTURE_NUMBER}, "5", &data, nil)
	if fp.FixtureList[0].Number != 5 || data[0][FIXTURE_NUMBER] != "5" {
		t.Errorf("Number = %d (data=%q), want 5", fp.FixtureList[0].Number, data[0][FIXTURE_NUMBER])
	}

	fp.handleUniverseChanged(widget.TableCellID{Row: 0, Col: FIXTURE_UNIVERSE}, "2", &data, nil)
	if fp.FixtureList[0].Universe != 2 || data[0][FIXTURE_UNIVERSE] != "2" {
		t.Errorf("Universe = %d (data=%q), want 2", fp.FixtureList[0].Universe, data[0][FIXTURE_UNIVERSE])
	}
}

func TestHandleNameChanged_ValidAndInvalid(t *testing.T) {
	fp, data, _, _, popup, saveBtn := newTestFixturesPanel(t)
	entry := common.NewFocusEntry(func() {}, nil)

	// Invalid characters should set NameEntryError and disable saveBtn.
	fp.handleNameChanged(widget.TableCellID{Row: 0, Col: FIXTURE_NAME}, "Bad@Name!", entry, &data, popup, saveBtn, nil)
	if !fp.NameEntryError[1] {
		t.Errorf("expected NameEntryError[1] = true for invalid name")
	}
	if !saveBtn.Disabled() {
		t.Errorf("expected saveBtn to be disabled on invalid name")
	}

	// Valid name should clear error and re-enable saveBtn.
	fp.handleNameChanged(widget.TableCellID{Row: 0, Col: FIXTURE_NAME}, "Front Wash A", entry, &data, popup, saveBtn, nil)
	if fp.NameEntryError[1] {
		t.Errorf("expected NameEntryError[1] = false for valid name")
	}
	if saveBtn.Disabled() {
		t.Errorf("expected saveBtn to be enabled on valid name")
	}
	if fp.FixtureList[0].Name != "Front Wash A" {
		t.Errorf("Name = %q, want %q", fp.FixtureList[0].Name, "Front Wash A")
	}
}

func TestHandleTextLabelAndDescriptionChanged(t *testing.T) {
	fp, data, _, _, popup, saveBtn := newTestFixturesPanel(t)
	entry := common.NewFocusEntry(func() {}, nil)

	// Invalid text label disables save button.
	fp.handleTextLabelChanged(widget.TableCellID{Row: 0, Col: FIXTURE_LABEL}, "Bad#Label", entry, &data, popup, saveBtn, nil)
	if !fp.LabelEntryError[1] || !saveBtn.Disabled() {
		t.Errorf("expected LabelEntryError[1]=true and saveBtn disabled")
	}

	// Valid text label clears error.
	fp.handleTextLabelChanged(widget.TableCellID{Row: 0, Col: FIXTURE_LABEL}, "Wash_1", entry, &data, popup, saveBtn, nil)
	if fp.LabelEntryError[1] || saveBtn.Disabled() || fp.FixtureList[0].Label != "Wash_1" {
		t.Errorf("expected valid label 'Wash_1' with error cleared, got label=%q err=%v", fp.FixtureList[0].Label, fp.LabelEntryError[1])
	}

	// Invalid description disables save button.
	fp.handleDescriptionChanged(widget.TableCellID{Row: 0, Col: FIXTURE_DESCRIPTION}, "", entry, &data, popup, saveBtn, nil)
	if !fp.DescriptionEntryError[1] || !saveBtn.Disabled() {
		t.Errorf("expected DescriptionEntryError[1]=true and saveBtn disabled")
	}

	// Valid description clears error.
	fp.handleDescriptionChanged(widget.TableCellID{Row: 0, Col: FIXTURE_DESCRIPTION}, "Updated Wash Desc", entry, &data, popup, saveBtn, nil)
	if fp.DescriptionEntryError[1] || saveBtn.Disabled() || fp.FixtureList[0].Description != "Updated Wash Desc" {
		t.Errorf("expected valid description with error cleared, got desc=%q err=%v", fp.FixtureList[0].Description, fp.DescriptionEntryError[1])
	}
}

func TestHandleAddressChanged_ValidAndOutOfRange(t *testing.T) {
	fp, data, _, _, popup, saveBtn := newTestFixturesPanel(t)
	rect := canvas.NewRectangle(colors.White)
	entry := common.NewFocusEntry(func() {}, nil)

	// Out-of-range DMX address (> 512) sets error and disables saveBtn.
	fp.handleAddressChanged(widget.TableCellID{Row: 0, Col: FIXTURE_ADDRESS}, "999", rect, entry, &data, popup, saveBtn, nil)
	if !fp.DMXAddressEntryError[1] || !saveBtn.Disabled() {
		t.Errorf("expected DMXAddressEntryError[1]=true and saveBtn disabled for address 999")
	}

	// Valid DMX address updates Address and re-enables saveBtn.
	fp.handleAddressChanged(widget.TableCellID{Row: 0, Col: FIXTURE_ADDRESS}, "42", rect, entry, &data, popup, saveBtn, nil)
	if fp.DMXAddressEntryError[1] || saveBtn.Disabled() {
		t.Errorf("expected valid address 42 to clear error and enable saveBtn")
	}
	if fp.FixtureList[0].Address != 42 || data[0][FIXTURE_ADDRESS] != "42" {
		t.Errorf("Address = %d (data=%q), want 42", fp.FixtureList[0].Address, data[0][FIXTURE_ADDRESS])
	}
}

func TestHandleIconChanged_SetsAndClearsIcon(t *testing.T) {
	fp, data, _, _, _, _ := newTestFixturesPanel(t)
	previewed := ""
	updatePreview := func(name string) { previewed = name }

	fp.handleIconChanged(widget.TableCellID{Row: 0, Col: FIXTURE_ICON}, "LED Bar (4 Dots)", updatePreview, &data, nil)
	if fp.FixtureList[0].Icon != "LED Bar (4 Dots)" || previewed != "LED Bar (4 Dots)" {
		t.Errorf("Icon=%q previewed=%q, want 'LED Bar (4 Dots)'", fp.FixtureList[0].Icon, previewed)
	}

	fp.handleIconChanged(widget.TableCellID{Row: 0, Col: FIXTURE_ICON}, "None", updatePreview, &data, nil)
	if fp.FixtureList[0].Icon != "" || data[0][FIXTURE_ICON] != "None" {
		t.Errorf("Icon=%q data=%q, want empty stored icon and 'None' display", fp.FixtureList[0].Icon, data[0][FIXTURE_ICON])
	}
}

func TestAddAndDeleteFixture(t *testing.T) {
	initial := []fixture.Fixture{
		{ID: 1, Name: "First", Type: "rgb"},
		{ID: 2, Name: "Second", Type: "scanner"},
	}

	// Insert after ID 1 and verify sequential ID re-indexing.
	afterAdd := addFixture(initial, 1)
	if len(afterAdd) != 3 {
		t.Fatalf("len(afterAdd) = %d, want 3", len(afterAdd))
	}
	if afterAdd[0].Name != "First" || afterAdd[1].Name != "Fixture 2" || afterAdd[2].Name != "Second" {
		t.Errorf("unexpected order after addFixture: %+v", afterAdd)
	}
	for idx, f := range afterAdd {
		if f.ID != idx+1 {
			t.Errorf("afterAdd[%d].ID = %d, want %d", idx, f.ID, idx+1)
		}
	}

	// Delete middle fixture (ID 2) and verify IDs re-index to 1..2.
	afterDel := deleteFixture(afterAdd, 2)
	if len(afterDel) != 2 {
		t.Fatalf("len(afterDel) = %d, want 2", len(afterDel))
	}
	if afterDel[0].ID != 1 || afterDel[0].Name != "First" || afterDel[1].ID != 2 || afterDel[1].Name != "Second" {
		t.Errorf("unexpected fixtures after deleteFixture: %+v", afterDel)
	}

	// Deleting the final remaining fixture creates a default placeholder fixture.
	single := deleteFixture(afterDel[:1], 1)
	if len(single) != 1 || single[0].ID != 1 || single[0].Name != "Fixture 1" {
		t.Errorf("expected default placeholder fixture when deleting last item, got %+v", single)
	}
}

func TestCheckForNoOverlap(t *testing.T) {
	fp := FixturesPanel{
		DMXAddressEntryError: make(map[int]bool),
	}

	// Non-overlapping on Universe 1 (ch 1..3 and ch 4..6) + overlapping address on Universe 2 (ch 1..4) -> valid.
	validFixtures := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{
				ID:       1,
				Name:     "Par 1",
				Type:     "rgb",
				Universe: 1,
				Address:  1,
				Channels: make([]fixture.Channel, 3),
			},
			{
				ID:       2,
				Name:     "Par 2",
				Type:     "rgb",
				Universe: 1,
				Address:  4,
				Channels: make([]fixture.Channel, 3),
			},
			{
				ID:       3,
				Name:     "Par U2",
				Type:     "rgb",
				Universe: 2,
				Address:  1,
				Channels: make([]fixture.Channel, 4),
			},
			{
				ID:       4,
				Name:     "Switch 1",
				Type:     "switch",
				Universe: 1,
				Address:  1,
			},
		},
	}

	reports, err := checkForNoOverlap(validFixtures, fp)
	if err != nil {
		t.Fatalf("expected no overlap error, got %v (reports=%v)", err, reports)
	}

	// Overlapping on Universe 1 (Par 1 occupies 1..3, Par 3 starts at 3) -> error.
	overlappingFixtures := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			validFixtures.Fixtures[0],
			{
				ID:       5,
				Name:     "Par Overlap",
				Type:     "rgb",
				Universe: 1,
				Address:  3,
				Channels: make([]fixture.Channel, 3),
			},
		},
	}

	reports, err = checkForNoOverlap(overlappingFixtures, fp)
	if err == nil {
		t.Fatalf("expected overlap error, got nil")
	}
	if !fp.DMXAddressEntryError[1] || len(reports) == 0 {
		t.Errorf("expected DMXAddressEntryError[1]=true and non-empty report, got errMap=%v reports=%v", fp.DMXAddressEntryError, reports)
	}
}

func TestRemoveEmptyActions(t *testing.T) {
	input := []fixture.Fixture{
		{
			ID:   1,
			Name: "Switch 1",
			Type: "switch",
			States: []fixture.State{
				{
					Number: 1,
					Name:   "On",
					Actions: []fixture.Action{
						{Mode: "None"},
						{Mode: "Color"},
						{Mode: "None"},
						{Mode: "Gobo"},
					},
				},
			},
		},
	}

	got := removeEmptyActions(input)
	if len(got) != 1 || len(got[0].States) != 1 {
		t.Fatalf("unexpected structure returned: %+v", got)
	}
	actions := got[0].States[0].Actions
	if len(actions) != 2 || actions[0].Mode != "Color" || actions[1].Mode != "Gobo" {
		t.Errorf("Actions = %+v, want only [Color, Gobo]", actions)
	}
}

func TestCheckForDuplicateName_EnforcesUniqueNamesAcrossAllRows(t *testing.T) {
	// Unique names across physical fixtures and switches -> valid.
	valid := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{ID: 1, Name: "FOH PAR 1", Label: "PAR1", Type: "rgb"},
			{ID: 2, Name: "Switch 1", Label: "PAR1", Type: "switch"},
			{ID: 3, Name: "Switch 2", Label: "PAR1", Type: "switch"},
		},
	}
	fp := FixturesPanel{NameEntryError: make(map[int]bool)}
	if reports, err := checkForDuplicateName(valid, fp); err != nil {
		t.Fatalf("expected unique names to pass, got err=%v reports=%v", err, reports)
	}

	// Duplicate name between a physical fixture and a switch -> error.
	dupSwitchName := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{ID: 1, Name: "FOH PAR 1", Label: "PAR1", Type: "rgb"},
			{ID: 2, Name: "FOH PAR 1", Label: "PAR1", Type: "switch"},
		},
	}
	fp = FixturesPanel{NameEntryError: make(map[int]bool)}
	reports, err := checkForDuplicateName(dupSwitchName, fp)
	if err == nil {
		t.Fatalf("expected duplicate name error when switch shares name with fixture, got nil")
	}
	if !fp.NameEntryError[1] || !fp.NameEntryError[2] || len(reports) == 0 {
		t.Errorf("expected NameEntryError on IDs 1 and 2, got errMap=%v reports=%v", fp.NameEntryError, reports)
	}

	// Duplicate name between two switches -> error.
	dupTwoSwitches := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{ID: 1, Name: "Switch 1", Label: "PAR1", Type: "switch"},
			{ID: 2, Name: "Switch 1", Label: "PAR2", Type: "switch"},
		},
	}
	fp = FixturesPanel{NameEntryError: make(map[int]bool)}
	if _, err := checkForDuplicateName(dupTwoSwitches, fp); err == nil {
		t.Fatalf("expected duplicate name error between two switches, got nil")
	}

	// Empty or whitespace-only name -> error.
	emptyName := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{ID: 1, Name: "   ", Label: "SW1", Type: "switch"},
		},
	}
	fp = FixturesPanel{NameEntryError: make(map[int]bool)}
	if _, err := checkForDuplicateName(emptyName, fp); err == nil || !fp.NameEntryError[1] {
		t.Fatalf("expected empty name error on ID 1, got err=%v errMap=%v", err, fp.NameEntryError)
	}
}

func TestCheckForDuplicateLabel_IgnoresSwitches(t *testing.T) {
	// Switch sharing "PAR1" with a physical fixture -> valid.
	sharedWithSwitch := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{ID: 1, Name: "FOH PAR 1", Label: "PAR1", Type: "rgb"},
			{ID: 2, Name: "FOH PAR 2", Label: "PAR2", Type: "rgb"},
			{ID: 3, Name: "Switch 1", Label: "PAR1", Type: "switch"},
			{ID: 4, Name: "Switch 2", Label: "PAR1", Type: "switch"},
		},
	}
	fp := FixturesPanel{LabelEntryError: make(map[int]bool)}
	if reports, err := checkForDuplicateLabel(sharedWithSwitch, fp); err != nil {
		t.Fatalf("expected shared switch/fixture label to pass, got err=%v reports=%v", err, reports)
	}

	// Two physical fixtures sharing "PAR1" -> error.
	dupPhysicalLabels := &fixture.Fixtures{
		Fixtures: []fixture.Fixture{
			{ID: 1, Name: "FOH PAR 1", Label: "PAR1", Type: "rgb"},
			{ID: 2, Name: "FOH PAR 2", Label: "PAR1", Type: "rgb"},
			{ID: 3, Name: "Switch 1", Label: "PAR1", Type: "switch"},
		},
	}
	fp = FixturesPanel{LabelEntryError: make(map[int]bool)}
	reports, err := checkForDuplicateLabel(dupPhysicalLabels, fp)
	if err == nil {
		t.Fatalf("expected duplicate label error between physical fixtures, got nil")
	}
	if !fp.LabelEntryError[1] || !fp.LabelEntryError[2] || fp.LabelEntryError[3] || len(reports) == 0 {
		t.Errorf("expected LabelEntryError only on physical IDs 1 & 2 (not switch ID 3), got errMap=%v reports=%v", fp.LabelEntryError, reports)
	}
}

func TestFixturesPanel_SelectedRowAndHeaderHighlight(t *testing.T) {
	fp, data, fixturesConfig, _, _, _ := newTestFixturesPanel(t)
	fp.SelectedRow = -1

	// 1. Editing a field on row 1 (ID 2) sets SelectedRow = 1.
	fp.handleNumberChanged(widget.TableCellID{Row: 1, Col: FIXTURE_NUMBER}, "4", &data, nil)
	if fp.SelectedRow != 1 {
		t.Fatalf("SelectedRow = %d after handleNumberChanged on row 1, want 1", fp.SelectedRow)
	}

	// 2. Header cell for row 1 (-1 col) gets highlighted, while row 0 and column headers stay transparent.
	hdrRow0 := headerCreate()
	hdrRow1 := headerCreate()
	hdrCol0 := headerCreate()

	fp.headerUpdate(widget.TableCellID{Row: 0, Col: -1}, hdrRow0)
	fp.headerUpdate(widget.TableCellID{Row: 1, Col: -1}, hdrRow1)
	fp.headerUpdate(widget.TableCellID{Row: -1, Col: 0}, hdrCol0)

	bg0 := hdrRow0.(*fyne.Container).Objects[0].(*canvas.Rectangle)
	bg1 := hdrRow1.(*fyne.Container).Objects[0].(*canvas.Rectangle)
	bgCol := hdrCol0.(*fyne.Container).Objects[0].(*canvas.Rectangle)

	if bg0.FillColor != color.Transparent {
		t.Errorf("row 0 header FillColor = %v, want Transparent", bg0.FillColor)
	}
	wantHighlight := color.RGBA{R: 37, G: 99, B: 235, A: 220}
	if bg1.FillColor != wantHighlight {
		t.Errorf("row 1 header FillColor = %v, want %v", bg1.FillColor, wantHighlight)
	}
	if bgCol.FillColor != color.Transparent {
		t.Errorf("column 0 header FillColor = %v, want Transparent", bgCol.FillColor)
	}

	// 3. Flushing channel/state updates from a modal updates SelectedRow to the modified fixture.
	fp.UpdateThisFixture = 2
	fp.UpdateStates = true
	fp.UpdatedStatesList = []fixture.State{{Number: 1, Name: "Active"}}
	fp.flushPendingUpdates(&data, fixturesConfig)

	if fp.SelectedRow != 2 {
		t.Errorf("SelectedRow = %d after flushPendingUpdates on index 2, want 2", fp.SelectedRow)
	}
}

func TestFixturesPanel_RowTouchWrapperSelectsRowOnMouseDown(t *testing.T) {
	fp, _, _, _, _, _ := newTestFixturesPanel(t)
	fp.SelectedRow = common.NOT_SELECTED

	touchedRow := -1
	wrapper := common.NewRowTouchWrapper(widget.NewLabel("cell"), func() {
		fp.SelectedRow = 2
		touchedRow = 2
	})

	// Simulate clicking/touching any widget inside row 2.
	wrapper.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	if fp.SelectedRow != 2 || touchedRow != 2 {
		t.Fatalf("SelectedRow = %d (touchedRow=%d) after MouseDown, want 2", fp.SelectedRow, touchedRow)
	}

	// Releasing the mouse button keeps row 2 selected.
	wrapper.MouseUp(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	if fp.SelectedRow != 2 {
		t.Errorf("SelectedRow = %d after MouseUp, want 2", fp.SelectedRow)
	}

	// Nil onTouch callback safely no-ops without panicking.
	nilWrapper := common.NewRowTouchWrapper(widget.NewLabel("cell"), nil)
	nilWrapper.MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
}
