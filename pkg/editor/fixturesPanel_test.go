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
	"reflect"
	"testing"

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

func TestCheckForNoOverlap(t *testing.T) {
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
