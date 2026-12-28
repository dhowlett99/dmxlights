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
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/buttons"
	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
	"github.com/dhowlett99/dmxlights/pkg/icons"
	"github.com/dhowlett99/dmxlights/pkg/override"
)

type FixturesPanel struct {
	FixturePanel      *widget.Table
	FixtureList       []fixture.Fixture
	UpdateThisFixture int

	UpdateChannels      bool
	UpdateStates        bool
	UpdatedChannelsList []fixture.Channel
	UpdatedStatesList   []fixture.State

	UpdateUseFixture bool
	UseFixture       string

	UpdateDescription bool
	Description       string

	GroupOptions  []string
	NumberOptions []string
	TypeOptions   []string

	DMXAddressEntryError  map[int]bool
	NameEntryError        map[int]bool
	LabelEntryError       map[int]bool
	DescriptionEntryError map[int]bool

	Fixtures *fixture.Fixtures
}

const RECTANGLE = 0
const TEXT = 1

const (
	FIXTURE_ID int = iota
	FIXTURE_TYPE
	FIXTURE_GROUP
	FIXTURE_NUMBER
	FIXTURE_NAME
	FIXTURE_LABEL
	FIXTURE_UNIVERSE
	FIXTURE_ADDRESS
	FIXTURE_DESCRIPTION
	FIXTURE_ICON
	FIXTURE_DELETE
	FIXTURE_ADD
	FIXTURE_CHANNELS
)

// Convert the list of fixtures to an array of strings containing an array of strings with
// the values from each fixture.
// This is done once when the fixture panel is loaded and the fixture info comes from the fixtures.yaml
func makeArray(fixtures *fixture.Fixtures) [][]string {

	if debug {
		fmt.Printf("makeArray\n")
	}
	var data = [][]string{}

	// scan the fixtures structure for the selected fixture.
	for _, f := range fixtures.Fixtures {
		iconVal := f.Icon
		if iconVal == "" {
			iconVal = "None"
		}
		newFixture := []string{
			fmt.Sprintf("%d", f.ID),
			f.Type,
			fmt.Sprintf("%d", f.Group),
			fmt.Sprintf("%d", f.Number),
			f.Name,
			f.Label,
			fmt.Sprintf("%d", f.Universe),
			fmt.Sprintf("%d", f.Address),
			f.Description,
			iconVal,
			"-",
			"+",
			findNextStep(f.Type),
		}

		data = append(data, newFixture)
	}

	return data
}

// updateArray is called by either add or delete fixture, and takes the fixture data and
// updates the data array used by the panel's table.
func updateArray(fixtures []fixture.Fixture) [][]string {

	if debug {
		fmt.Printf("updateArray\n")
	}

	var data = [][]string{}

	// scan the fixtures structure for the selected fixture.
	for _, f := range fixtures {
		iconVal := f.Icon
		if iconVal == "" {
			iconVal = "None"
		}
		newFixture := []string{
			fmt.Sprintf("%d", f.ID),
			f.Type,
			fmt.Sprintf("%d", f.Group),
			fmt.Sprintf("%d", f.Number),
			f.Name,
			f.Label,
			fmt.Sprintf("%d", f.Universe),
			fmt.Sprintf("%d", f.Address),
			f.Description,
			iconVal,
			"-",
			"+",
			findNextStep(f.Type),
		}

		data = append(data, newFixture)
	}

	return data
}

func generateFixtureNumberOptions(totalNumberOptions int) []string {

	var options []string
	for x := 1; x <= totalNumberOptions; x++ {
		options = append(options, strconv.Itoa(x))
	}
	return options
}

func NewFixturePanel(this *buttons.CurrentState, sequences []*common.Sequence, w fyne.Window, groupConfig *fixture.Groups, fixturesConfig *fixture.Fixtures, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, commandChannels []chan common.Command, switchOverrides *[][]common.Override) (fixturePanel fyne.Window, err error) {

	if debug {
		fmt.Printf("NewFixturesPanel\n")
	}

	// We use a variable to track where the focus of save button is.
	var restoreFixtureFocus func()

	// Create a window for the fixture panel.
	fixturePanel = fyne.CurrentApp().NewWindow("Fixture List")
	// Resize and center.
	fixturePanel.Resize(fyne.NewSize(1360, 760))
	fixturePanel.CenterOnScreen()

	fp := FixturesPanel{}
	fp.Fixtures = fixturesConfig
	fp.FixtureList = []fixture.Fixture{}

	// Populate group options from the available sequence labels.
	fp.GroupOptions = getGroupOptions(groupConfig)
	fp.NumberOptions = generateFixtureNumberOptions(8)
	fp.TypeOptions = []string{"rgb", "scanner", "switch", "projector"}

	// Storage for error flags for each fixture.
	fp.DMXAddressEntryError = make(map[int]bool, len(fp.FixtureList))
	fp.NameEntryError = make(map[int]bool, len(fp.FixtureList))
	fp.LabelEntryError = make(map[int]bool, len(fp.FixtureList))
	fp.DescriptionEntryError = make(map[int]bool, len(fp.FixtureList))

	// Create the save widget.
	var buttonSave *widget.Button

	dimSaveButton := func() {
		if buttonSave != nil {
			buttonSave.Importance = widget.MediumImportance
			buttonSave.Refresh()
		}
	}

	// Create a dialog for error messages.
	var reports []string
	popupErrorPanel := &widget.PopUp{}
	// Ok button.
	button := widget.NewButton("OK", func() {
		popupErrorPanel.Hide()
		if restoreFixtureFocus != nil {
			fyne.Do(restoreFixtureFocus)
		}
	})
	popupErrorPanel = widget.NewModalPopUp(
		container.NewVBox(
			widget.NewLabel("Title"),
			widget.NewLabel("Error Message"),
			widget.NewLabel("Report"),
			container.NewHBox(layout.NewSpacer(), button),
		),
		fixturePanel.Canvas(),
	)

	// Load the fixtures into the array used by the table.
	data := makeArray(fixturesConfig)

	// Title.
	title := widget.NewLabel("Fixture List")
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	// Generate the fixture list.
	for no, f := range fixturesConfig.Fixtures {
		newItem := fixture.Fixture{}

		if f.ID == 0 { // We have an empty ID for this fixture.
			newItem.ID = no + 1
		} else {
			newItem.ID = f.ID
		}

		newItem.Name = f.Name
		newItem.Label = f.Label
		newItem.Group = f.Group
		newItem.Number = f.Number
		newItem.Universe = f.Universe
		newItem.Address = f.Address
		newItem.Description = f.Description
		newItem.Icon = f.Icon
		newItem.Type = f.Type
		newItem.Channels = f.Channels
		newItem.States = f.States
		newItem.FixtureInfo = f.FixtureInfo
		newItem.UseFixture = f.UseFixture
		fp.FixtureList = append(fp.FixtureList, newItem)
	}

	// Create a new fixtures list.
	fp.FixturePanel = widget.NewTableWithHeaders(
		// Function to find length of this table.
		func() (int, int) {
			if fp.UpdateChannels {
				fp.FixtureList[fp.UpdateThisFixture].Channels = fp.UpdatedChannelsList
				fp.UpdateChannels = false
			}
			if fp.UpdateStates {
				fp.FixtureList[fp.UpdateThisFixture].States = fp.UpdatedStatesList
				fp.UpdateStates = false
			}
			if fp.UpdateUseFixture {
				address := fixture.GetFadeValuesFixtureAddressByName(fp.UseFixture, fixturesConfig)
				data[fp.UpdateThisFixture][FIXTURE_ADDRESS] = address
				fp.FixtureList[fp.UpdateThisFixture].UseFixture = fp.UseFixture
				dmx, _ := strconv.Atoi(address)
				fp.FixtureList[fp.UpdateThisFixture].Address = int16(dmx)
				fp.UpdateUseFixture = false
			}
			if fp.UpdateDescription {
				fp.FixtureList[fp.UpdateThisFixture].Description = fp.Description
				fp.UpdateDescription = false
			}

			return len(data), len(data[0])
		},

		// Function to create items in this table.
		func() (o fyne.CanvasObject) {
			previewBg := canvas.NewRectangle(color.RGBA{R: 35, G: 35, B: 42, A: 255})
			previewBg.SetMinSize(fyne.NewSize(34, 34))
			previewBg.CornerRadius = 4

			previewImg := &canvas.Image{}
			previewImg.FillMode = canvas.ImageFillContain
			previewImg.SetMinSize(fyne.NewSize(26, 26))
			previewImg.Hidden = true

			iconSelect := common.NewFocusSelect(icons.FixtureIconNames, func(value string) {}, dimSaveButton)
			iconCell := container.NewBorder(nil, nil, nil, container.NewStack(previewBg, container.NewCenter(previewImg)), iconSelect)

			return container.NewStack(

				// Create ID
				widget.NewLabel("id"), // ID.
				common.NewFocusSelect(fp.TypeOptions, func(value string) {}, dimSaveButton),   // Type rgb, scanner or switch.
				common.NewFocusSelect(fp.GroupOptions, func(value string) {}, dimSaveButton),  // Group Number.
				common.NewFocusSelect(fp.NumberOptions, func(value string) {}, dimSaveButton), // Fixture Number.

				// Create Name
				container.NewStack(
					canvas.NewRectangle(colors.White),
					common.NewFocusEntry(dimSaveButton, func() {
						if restoreFixtureFocus != nil {
							fyne.Do(restoreFixtureFocus)
						}
					}),
				),

				// Create Label
				container.NewStack(
					// Label text entry (Objects[1]).
					canvas.NewRectangle(colors.White),
					common.NewFocusEntry(dimSaveButton, func() {
						if restoreFixtureFocus != nil {
							fyne.Do(restoreFixtureFocus)
						}
					}),
					// Label dropdown for switches (Objects[2]).
					common.NewFocusSelect([]string{}, func(value string) {}, dimSaveButton),
				),

				// Create Universe (1 or 2).
				container.NewStack(
					canvas.NewRectangle(colors.White),
					common.NewFocusSelect([]string{"1", "2"}, func(value string) {}, dimSaveButton),
				),

				// Create DMX Address.
				container.NewStack(
					canvas.NewRectangle(colors.White),
					common.NewFocusEntry(dimSaveButton, func() {
						if restoreFixtureFocus != nil {
							fyne.Do(restoreFixtureFocus)
						}
					}),
				),

				// Create Description.
				container.NewStack(
					canvas.NewRectangle(colors.White),
					common.NewFocusEntry(dimSaveButton, func() {
						if restoreFixtureFocus != nil {
							fyne.Do(restoreFixtureFocus)
						}
					}),
				),

				// Create Fixture Icon selector + live preview.
				iconCell,

				// Fixture delete button.
				widget.NewButton("-", func() {}),

				// Fixture add button.
				widget.NewButton("+", func() {}),

				// Channel button.
				widget.NewButton("1Channels", func() {}),
			)
		},

		// Function to update items in this table.
		func(i widget.TableCellID, o fyne.CanvasObject) {

			// Hide all field types.
			hideAllFields(o)

			// Update Fixture ID.
			if i.Col == FIXTURE_ID {
				showField(FIXTURE_ID, o)
				o.(*fyne.Container).Objects[FIXTURE_ID].(*widget.Label).SetText(data[i.Row][i.Col])
			}

			// Update Fixture Type.
			if i.Col == FIXTURE_TYPE {
				showField(FIXTURE_TYPE, o)
				o.(*fyne.Container).Objects[FIXTURE_TYPE].(*common.FocusSelect).OnChanged = nil
				o.(*fyne.Container).Objects[FIXTURE_TYPE].(*common.FocusSelect).Selected = data[i.Row][i.Col]
				o.(*fyne.Container).Objects[FIXTURE_TYPE].(*common.FocusSelect).Refresh()
				o.(*fyne.Container).Objects[FIXTURE_TYPE].(*common.FocusSelect).OnChanged = func(value string) {
					if data[i.Row][FIXTURE_ID] == fmt.Sprintf("%d", fp.FixtureList[i.Row].ID) {
						newFixture := makeNewFixture(data, i, FIXTURE_TYPE, value, fp.FixtureList)
						if newFixture.Type == "switch" {
							if len(newFixture.States) == 0 {
								newFixture.Channels = []fixture.Channel{}
								newFixture.States = []fixture.State{
									{
										Number: 1,
										Name:   "New",
									},
								}
							}
							fixturesConfig.Fixtures = fp.FixtureList
							available := GetFixtureLabelsForSwitches(fixturesConfig)
							if len(available) > 0 {
								newFixture.Label = available[0]
								newFixture.UseFixture = available[0]
							}
						}

						fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
						data = updateArray(fp.FixtureList)
						fp.FixturePanel.Refresh()

						// Set the next step button.
						o.(*fyne.Container).Objects[FIXTURE_CHANNELS].(*widget.Button).SetText(findNextStep(newFixture.Type))
						o.(*fyne.Container).Objects[FIXTURE_CHANNELS].(*widget.Button).Refresh()

					}
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
			}

			// Update Fixture Group.
			if i.Col == FIXTURE_GROUP {
				showField(FIXTURE_GROUP, o)
				o.(*fyne.Container).Objects[FIXTURE_GROUP].(*common.FocusSelect).OnChanged = nil
				o.(*fyne.Container).Objects[FIXTURE_GROUP].(*common.FocusSelect).Options = fp.GroupOptions
				o.(*fyne.Container).Objects[FIXTURE_GROUP].(*common.FocusSelect).SetSelected(getGroupName(groupConfig, data[i.Row][i.Col]))
				o.(*fyne.Container).Objects[FIXTURE_GROUP].(*common.FocusSelect).OnChanged = func(groupName string) {
					newFixture := makeNewFixture(data, i, FIXTURE_GROUP, getGroupFromName(groupConfig, groupName), fp.FixtureList)
					fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
					data = updateArray(fp.FixtureList)
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
			}

			// Update Fixture Number.
			if i.Col == FIXTURE_NUMBER {
				showField(FIXTURE_NUMBER, o)
				o.(*fyne.Container).Objects[FIXTURE_NUMBER].(*common.FocusSelect).OnChanged = nil
				o.(*fyne.Container).Objects[FIXTURE_NUMBER].(*common.FocusSelect).SetSelected(data[i.Row][i.Col])
				o.(*fyne.Container).Objects[FIXTURE_NUMBER].(*common.FocusSelect).OnChanged = func(value string) {
					newFixture := makeNewFixture(data, i, FIXTURE_NUMBER, value, fp.FixtureList)
					fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
					data = updateArray(fp.FixtureList)
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
				o.(*fyne.Container).Objects[FIXTURE_NUMBER].(*common.FocusSelect).PlaceHolder = "X"
			}

			// Update Fixture Name.
			if i.Col == FIXTURE_NAME {
				showField(FIXTURE_NAME, o)
				o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnSubmitted = nil
				o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnSubmitted = func(string) {
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
				if fp.NameEntryError[fp.FixtureList[i.Row].ID] {
					o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.Red
				} else {
					o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.White
				}
				o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnChanged = nil
				o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).SetText(data[i.Row][i.Col])
				o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnChanged = func(value string) {
					if value != "" {
						o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).FocusGained()
						newFixture := makeNewFixture(data, i, FIXTURE_NAME, value, fp.FixtureList)
						fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
						data = updateArray(fp.FixtureList)

						for row := 0; row < len(data); row++ {
							fp.NameEntryError[row] = false
						}

						err := checkTextEntry(value)
						if err != nil {
							fp.NameEntryError[fp.FixtureList[i.Row].ID] = true
							fp.FixturePanel.Refresh()
							popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "Name Entry Error"
							popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = err.Error()
							popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = strings.Join(reports, "\n")
							o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).SetText(data[i.Row][i.Col])
							fp.FixtureList[i.Row].Name = data[i.Row][i.Col]
							popupErrorPanel.Show()
							buttonSave.Disable()
							buttonSave.Importance = widget.MediumImportance
							buttonSave.Refresh()
						} else {
							fp.NameEntryError[fp.FixtureList[i.Row].ID] = false
							fp.FixturePanel.Refresh()
							buttonSave.Enable()
						}
					}
				}
				o.(*fyne.Container).Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).PlaceHolder = "Name"
			}

			// Fixture Label (dropdown of target fixtures when Type == "switch", text entry otherwise).
			if i.Col == FIXTURE_LABEL {
				labelContainer := o.(*fyne.Container).Objects[FIXTURE_LABEL].(*fyne.Container)
				labelBg := labelContainer.Objects[RECTANGLE].(*canvas.Rectangle)
				labelEntry := labelContainer.Objects[TEXT].(*common.FocusEntry)
				labelSelect := labelContainer.Objects[2].(*common.FocusSelect)

				if data[i.Row][FIXTURE_TYPE] == "switch" {
					labelBg.Hide()
					labelEntry.Hide()
					labelSelect.Show()

					fixturesConfig.Fixtures = fp.FixtureList
					options := GetFixtureLabelsForSwitches(fixturesConfig)
					labelSelect.OnChanged = nil
					labelSelect.Options = options

					current := data[i.Row][i.Col]
					valid := false
					for _, opt := range options {
						if opt == current {
							valid = true
							break
						}
					}
					if !valid && len(options) > 0 {
						current = options[0]
						newFixture := makeNewFixture(data, i, FIXTURE_LABEL, current, fp.FixtureList)
						fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
						data = updateArray(fp.FixtureList)
					}
					labelSelect.SetSelected(current)

					labelSelect.OnChanged = func(value string) {
						newFixture := makeNewFixture(data, i, FIXTURE_LABEL, value, fp.FixtureList)
						fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
						data = updateArray(fp.FixtureList)
						fp.FixturePanel.Refresh()
						if restoreFixtureFocus != nil {
							fyne.Do(restoreFixtureFocus)
						}
					}
				} else {
					labelSelect.Hide()
					labelBg.Show()
					labelEntry.Show()

					labelEntry.OnSubmitted = nil
					labelEntry.OnSubmitted = func(string) {
						if restoreFixtureFocus != nil {
							fyne.Do(restoreFixtureFocus)
						}
					}
					if fp.LabelEntryError[fp.FixtureList[i.Row].ID] {
						labelBg.FillColor = colors.Red
					} else {
						labelBg.FillColor = colors.White
					}
					labelEntry.OnChanged = nil
					labelEntry.SetText(data[i.Row][i.Col])
					labelEntry.OnChanged = func(value string) {
						labelEntry.FocusGained()
						newFixture := makeNewFixture(data, i, FIXTURE_LABEL, value, fp.FixtureList)
						fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
						data = updateArray(fp.FixtureList)

						for row := 0; row < len(data); row++ {
							fp.LabelEntryError[row] = false
						}

						err := checkTextEntry(value)
						if err != nil {
							fp.LabelEntryError[fp.FixtureList[i.Row].ID] = true
							fp.FixturePanel.Refresh()
							popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "Label Entry Error"
							popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = err.Error()
							popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = strings.Join(reports, "\n")
							labelEntry.SetText(data[i.Row][i.Col])
							fp.FixtureList[i.Row].Label = data[i.Row][i.Col]
							popupErrorPanel.Show()
							buttonSave.Disable()
							buttonSave.Importance = widget.MediumImportance
							buttonSave.Refresh()
						} else {
							fp.LabelEntryError[fp.FixtureList[i.Row].ID] = false
							fp.FixturePanel.Refresh()
							buttonSave.Enable()
						}
					}
				}
			}

			// Update Fixture Universe.
			if i.Col == FIXTURE_UNIVERSE {
				showField(FIXTURE_UNIVERSE, o)
				o.(*fyne.Container).Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.White
				o.(*fyne.Container).Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[TEXT].(*common.FocusSelect).OnChanged = nil
				uniVal := data[i.Row][i.Col]
				if uniVal != "1" && uniVal != "2" {
					uniVal = "1"
				}
				o.(*fyne.Container).Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[TEXT].(*common.FocusSelect).SetSelected(uniVal)
				o.(*fyne.Container).Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[TEXT].(*common.FocusSelect).OnChanged = func(val string) {
					fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, makeNewFixture(data, i, FIXTURE_UNIVERSE, val, fp.FixtureList))
					data = updateArray(fp.FixtureList)
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
			}

			// Update Fixture DMX Address.
			if i.Col == FIXTURE_ADDRESS {
				showField(FIXTURE_ADDRESS, o)
				o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnSubmitted = nil
				o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnSubmitted = func(string) {
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
				if fp.DMXAddressEntryError[fp.FixtureList[i.Row].ID] {
					o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.Red
				} else {
					o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.White
				}
				o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnChanged = nil
				o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnSubmitted = nil
				o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).SetText(data[i.Row][i.Col])
				o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnChanged = func(value string) {
					if value != "" {
						o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).FocusGained()
						o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.White
						newFixture := makeNewFixture(data, i, FIXTURE_ADDRESS, value, fp.FixtureList)
						fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
						data = updateArray(fp.FixtureList)
						for row := 0; row < len(data); row++ {
							fp.DMXAddressEntryError[row] = false
						}
						err := checkDMXAddress(value)
						if err != nil {
							fp.DMXAddressEntryError[fp.FixtureList[i.Row].ID] = true
							fp.FixturePanel.Refresh()
							popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "DMX Entry Error"
							popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = err.Error()
							popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = strings.Join(reports, "\n")
							o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).SetText(data[i.Row][i.Col])
							address, _ := strconv.Atoi(data[i.Row][i.Col])
							fp.FixtureList[i.Row].Address = int16(address)
							popupErrorPanel.Show()
							buttonSave.Disable()
							buttonSave.Importance = widget.MediumImportance
							buttonSave.Refresh()
						} else {
							fp.DMXAddressEntryError[fp.FixtureList[i.Row].ID] = false
							fp.FixturePanel.Refresh()
							buttonSave.Enable()
							buttonSave.Importance = widget.HighImportance
							buttonSave.Refresh()
						}
					}
				}
				if data[i.Row][FIXTURE_TYPE] == "switch" {
					o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).Disable()
				} else {
					o.(*fyne.Container).Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).Enable()
				}
			}
			// Update Fixture Description.
			if i.Col == FIXTURE_DESCRIPTION {
				showField(FIXTURE_DESCRIPTION, o)
				o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnSubmitted = nil
				o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnSubmitted = func(string) {
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
				if fp.DescriptionEntryError[fp.FixtureList[i.Row].ID] {
					o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.Red
				} else {
					o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[RECTANGLE].(*canvas.Rectangle).FillColor = colors.White
				}
				o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnChanged = nil
				o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).SetText(data[i.Row][i.Col])
				o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).OnChanged = func(value string) {
					o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).FocusGained()
					newFixture := makeNewFixture(data, i, FIXTURE_DESCRIPTION, value, fp.FixtureList)
					fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
					data = updateArray(fp.FixtureList)
					for row := 0; row < len(data); row++ {
						fp.DescriptionEntryError[row] = false
					}
					err := checkTextEntry(value)
					if err != nil {
						fp.DescriptionEntryError[fp.FixtureList[i.Row].ID] = true
						fp.FixturePanel.Refresh()
						popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "Description Entry Error"
						popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = err.Error()
						popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = strings.Join(reports, "\n")
						o.(*fyne.Container).Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].(*common.FocusEntry).SetText(data[i.Row][i.Col])
						fp.FixtureList[i.Row].Description = data[i.Row][i.Col]
						popupErrorPanel.Show()
						buttonSave.Disable()
						buttonSave.Importance = widget.MediumImportance
						buttonSave.Refresh()
					} else {
						fp.DescriptionEntryError[fp.FixtureList[i.Row].ID] = false
						fp.FixturePanel.Refresh()
						buttonSave.Enable()
					}
				}
			}
			// Update Fixture Icon selector + live preview.
			if i.Col == FIXTURE_ICON {
				showField(FIXTURE_ICON, o)
				iconCell := o.(*fyne.Container).Objects[FIXTURE_ICON].(*fyne.Container)
				// In container.NewBorder(nil, nil, nil, rightPreview, centerSelect),
				// Objects[0] is centerSelect, Objects[1] is rightPreview.
				iconSelect := iconCell.Objects[0].(*common.FocusSelect)
				previewStack := iconCell.Objects[1].(*fyne.Container)
				previewImg := previewStack.Objects[1].(*fyne.Container).Objects[0].(*canvas.Image)

				iconVal := data[i.Row][i.Col]
				if iconVal == "" {
					iconVal = "None"
				}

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

				iconSelect.OnChanged = nil
				iconSelect.SetSelected(iconVal)
				updatePreview(iconVal)

				iconSelect.OnChanged = func(val string) {
					updatePreview(val)
					storedIcon := val
					if val == "None" {
						storedIcon = ""
					}
					newFixture := makeNewFixture(data, i, FIXTURE_ICON, storedIcon, fp.FixtureList)
					fp.FixtureList = UpdateFixture(fp.FixtureList, fp.FixtureList[i.Row].ID, newFixture)
					data = updateArray(fp.FixtureList)
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
			}

			// Update Fixture Delete Button.
			if i.Col == FIXTURE_DELETE {
				showField(FIXTURE_DELETE, o)
				o.(*fyne.Container).Objects[FIXTURE_DELETE].(*widget.Button).OnTapped = nil
				o.(*fyne.Container).Objects[FIXTURE_DELETE].(*widget.Button).SetText(data[i.Row][i.Col])
				o.(*fyne.Container).Objects[FIXTURE_DELETE].(*widget.Button).OnTapped = func() {
					fp.FixtureList = deleteFixture(fp.FixtureList, fp.FixtureList[i.Row].ID)
					data = updateArray(fp.FixtureList)
					fp.FixturePanel.Refresh()
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
			}

			// Update Fixture Add Button.
			if i.Col == FIXTURE_ADD {
				showField(FIXTURE_ADD, o)
				o.(*fyne.Container).Objects[FIXTURE_ADD].(*widget.Button).OnTapped = nil
				o.(*fyne.Container).Objects[FIXTURE_ADD].(*widget.Button).SetText(data[i.Row][i.Col])
				o.(*fyne.Container).Objects[FIXTURE_ADD].(*widget.Button).OnTapped = func() {
					fp.FixtureList = addFixture(fp.FixtureList, fp.FixtureList[i.Row].ID)
					data = updateArray(fp.FixtureList)
					fp.FixturePanel.Refresh()
					if restoreFixtureFocus != nil {
						fyne.Do(restoreFixtureFocus)
					}
				}
			}

			// Updsate Fixture Channels or States Button.
			if i.Col == FIXTURE_CHANNELS {
				showField(FIXTURE_CHANNELS, o)
				o.(*fyne.Container).Objects[FIXTURE_CHANNELS].(*widget.Button).OnTapped = nil
				o.(*fyne.Container).Objects[FIXTURE_CHANNELS].(*widget.Button).SetText(data[i.Row][i.Col])
				o.(*fyne.Container).Objects[FIXTURE_CHANNELS].(*widget.Button).OnTapped = func() {
					fixturesConfig.Fixtures = fp.FixtureList
					var modal *widget.PopUp
					if fp.FixtureList[i.Row].Type == "switch" {
						useFixture := fp.FixtureList[i.Row].UseFixture
						if useFixture == "" {
							useFixture = fp.FixtureList[i.Row].Label
						}
						modal, err = NewStatesEditor(fixturePanel, fp.FixtureList[i.Row].ID, fp.FixtureList[i.Row].UseFixture, &fp, fixturesConfig, restoreFixtureFocus)
						if err != nil {
							fmt.Printf("config not found for Group %d and Fixture %d  - %s\n", fp.FixtureList[i.Row].Group, fp.FixtureList[i.Row].Number, err)
							return
						}
					} else {
						modal, err = NewChannelEditor(fixturePanel, fp.FixtureList[i.Row].ID, fp.FixtureList[i.Row].Channels, &fp,
							groupConfig, fixturesConfig, restoreFixtureFocus)
						if err != nil {
							fmt.Printf("config not found for Group %d and Fixture %d  - %s\n", fp.FixtureList[i.Row].Group, fp.FixtureList[i.Row].Number, err)
							return
						}
					}
					buttonSave.Importance = widget.MediumImportance
					buttonSave.Refresh()
					modal.Show()
					modal.Refresh()
				}
			}
		},
	)
	// Add headers
	fp.FixturePanel.ShowHeaderColumn = false
	fp.FixturePanel.CreateHeader = headerCreate
	fp.FixturePanel.UpdateHeader = headerUpdate

	fp.FixturePanel.SetColumnWidth(0, 40)   // Id
	fp.FixturePanel.SetColumnWidth(1, 100)  // Type
	fp.FixturePanel.SetColumnWidth(2, 100)  // Sequence Number
	fp.FixturePanel.SetColumnWidth(3, 59)   // Fixture Number
	fp.FixturePanel.SetColumnWidth(4, 150)  // Name
	fp.FixturePanel.SetColumnWidth(5, 150)  // Label
	fp.FixturePanel.SetColumnWidth(6, 80)   // Universe
	fp.FixturePanel.SetColumnWidth(7, 50)   // DMX Address
	fp.FixturePanel.SetColumnWidth(8, 220)  // Description
	fp.FixturePanel.SetColumnWidth(9, 175)  // Fixture Icon
	fp.FixturePanel.SetColumnWidth(10, 20)  // Delete Button
	fp.FixturePanel.SetColumnWidth(11, 20)  // Add Button
	fp.FixturePanel.SetColumnWidth(12, 130) // Channels Button

	// Save button.
	doSave := func() {
		if buttonSave != nil && buttonSave.Disabled() {
			return
		}

		restoreFixtureFocus()

		// Remove any empty "None" actions from fixture list.
		fp.FixtureList = removeEmptyActions(fp.FixtureList)

		// Insert updated fixture into fixtures.
		fixturesConfig.Fixtures = fp.FixtureList

		// Re-populate the fixture info based on the new state of fixtures.
		fixture.PopulateFixturesInfo(fixturesConfig)

		for _, sequence := range sequences {
			cmd := common.Command{
				Action: common.UpdateFixturesConfig,
				Args: []common.Arg{
					{Name: "Fixtures", Value: fixturesConfig},
				},
			}
			common.SendCommandToSequence(sequence.Number, cmd, commandChannels)
		}

		override.CreateOverrides(this.SwitchSequenceNumber, fixturesConfig, switchOverrides)
		buttons.FullClear(this, sequences, fixturesConfig, commandChannels, eventsForLaunchpad, guiButtons)
		fixture.RefreshSequenceIcons(fixturesConfig, guiButtons)

		// Check DMX addresses don't overlap.
		reports, err = checkForNoOverlap(fixturesConfig, fp)
		if err != nil {
			fmt.Printf("DMX Address %s:%s \n", err, strings.Join(reports, "\n"))
			fp.FixturePanel.Refresh()
			popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "DMX Address"
			popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = err.Error()
			popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = strings.Join(reports, "\n")
			popupErrorPanel.Show()
			buttonSave.Disable()
			buttonSave.Importance = widget.MediumImportance
			buttonSave.Refresh()

			return
		}

		// Check Name is not duplicated.
		reports, err = checkForDuplicateName(fixturesConfig, fp)
		if err != nil {
			fmt.Printf("Name Duplicated %s:%s \n", err, strings.Join(reports, "\n"))
			fp.FixturePanel.Refresh()
			popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "Name Duplicated "
			popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = err.Error()
			popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = strings.Join(reports, "\n")
			popupErrorPanel.Show()
			// Disable the save button.
			buttonSave.Disable()
			buttonSave.Importance = widget.MediumImportance
			buttonSave.Refresh()
			return
		}

		// Check Label is not duplicated.
		reports, err = checkForDuplicateLabel(fixturesConfig, fp)
		if err != nil {
			fmt.Printf("Label Duplicated %s:%s \n", err, strings.Join(reports, "\n"))
			fp.FixturePanel.Refresh()
			popupErrorPanel.Content.(*fyne.Container).Objects[0].(*widget.Label).Text = "Label Duplicated "
			popupErrorPanel.Content.(*fyne.Container).Objects[1].(*widget.Label).Text = err.Error()
			popupErrorPanel.Content.(*fyne.Container).Objects[2].(*widget.Label).Text = strings.Join(reports, "\n")
			popupErrorPanel.Show()
			// Disable the save button.
			buttonSave.Disable()
			buttonSave.Importance = widget.MediumImportance
			buttonSave.Refresh()
			return
		}

		// All checks passed: enable button and close window cleanly
		buttonSave.Enable()
		fixturePanel.Close()
	}
	buttonSave = widget.NewButton("OK", doSave)
	restoreFixtureFocus = common.BindPrimaryActionFocus(fixturePanel, buttonSave)

	// Cancel button.
	doCancel := func() {
		restoreFixtureFocus()
		fixturePanel.Close()
	}
	buttonCancel := widget.NewButton("Cancel", doCancel)

	saveCancel := container.NewHBox(layout.NewSpacer(), buttonCancel, buttonSave)

	main := container.NewBorder(title, nil, nil, nil, fp.FixturePanel)
	content := container.NewBorder(nil, saveCancel, nil, nil, main)

	fixturePanel.SetContent(content)

	cleanupKeys := common.BindKeyboard(fixturePanel.Canvas(), doCancel, doSave)
	fixturePanel.SetOnClosed(cleanupKeys)

	return fixturePanel, nil
}

func findNextStep(value string) (nextStep string) {
	if value == "switch" {
		nextStep = "States ->"
	} else {
		nextStep = "Channels ->"
	}
	return nextStep
}

func getGroupOptions(groupConfig *fixture.Groups) []string {
	if debug {
		fmt.Printf("getGroupOptions\n")
	}
	var groupOptions []string
	for _, group := range groupConfig.Groups {
		groupOptions = append(groupOptions, group.Name)
	}
	return groupOptions
}

func getGroupFromName(groupConfig *fixture.Groups, groupName string) string {
	if debug {
		fmt.Printf("getGroupFromName %s\n", groupName)
	}
	for _, group := range groupConfig.Groups {
		if group.Name == groupName {
			return group.Number
		}
	}
	return groupName
}

func getGroupName(groupConfig *fixture.Groups, groupNumber string) string {
	if debug {
		fmt.Printf("getGroupName %s\n", groupNumber)
	}
	for _, group := range groupConfig.Groups {
		if group.Number == groupNumber {
			return group.Name
		}
	}
	return groupNumber
}

func checkForDuplicateName(fixtures *fixture.Fixtures, fp FixturesPanel) ([]string, error) {

	if debug {
		fmt.Printf("checkForDuplicateName\n")
	}

	var err error
	var reports []string

	for _, fixture := range fixtures.Fixtures {
		for _, testfixture := range fixtures.Fixtures {
			if fixture.Type != "switch" && fixture.ID != testfixture.ID {
				if len(strings.TrimSpace(fixture.Name)) == 0 {
					fp.NameEntryError[fixture.ID] = true
					// We have an empty name
					err = fmt.Errorf("empty name")
					reports = append(reports, fmt.Sprintf("empty name on fixture ID %d and ID %d with name %s", fixture.ID, testfixture.ID, fixture.Name))
					return reports, err
				}
				if fixture.Name == testfixture.Name {
					fp.NameEntryError[fixture.ID] = true
					// We have an duplicate name
					err = fmt.Errorf("duplicate names")
					reports = append(reports, fmt.Sprintf("duplicate names on fixture ID %d and ID %d with name %s", fixture.ID, testfixture.ID, fixture.Name))
				}
			}
		}
	}
	return reports, err
}

func checkForDuplicateLabel(fixtures *fixture.Fixtures, fp FixturesPanel) ([]string, error) {

	if debug {
		fmt.Printf("checkForDuplicateLabel\n")
	}

	var err error
	var reports []string

	for _, fixture := range fixtures.Fixtures {
		for _, testfixture := range fixtures.Fixtures {
			if fixture.Type != "switch" && fixture.ID != testfixture.ID {
				if fixture.Label == testfixture.Label {
					fp.LabelEntryError[fixture.ID] = true
					// We have an duplicate label
					err = fmt.Errorf("duplicate labels")
					reports = append(reports, fmt.Sprintf("duplicate label on fixture ID %d and ID %d with label %s", fixture.ID, testfixture.ID, fixture.Label))
				}
			}
		}
	}
	return reports, err
}

func checkForNoOverlap(fixtures *fixture.Fixtures, fp FixturesPanel) ([]string, error) {

	if debug {
		fmt.Printf("checkForNoOverlap\n")
	}

	var err error
	var reports []string

	for _, f := range fixtures.Fixtures {
		u1 := f.Universe
		if u1 < 1 {
			u1 = 1
		}
		for _, testfixture := range fixtures.Fixtures {
			u2 := testfixture.Universe
			if u2 < 1 {
				u2 = 1
			}
			// Only check for overlapping addresses when both fixtures are on the same universe
			if f.Type != "switch" && testfixture.Type != "switch" && f.ID != testfixture.ID && u1 == u2 {
				if checkOverlap(int(f.Address), int(f.Address)+len(f.Channels), int(testfixture.Address), int(testfixture.Address)+len(testfixture.Channels)) {
					fp.DMXAddressEntryError[f.ID] = true
					// We have an overlapping DMX address.
					err = fmt.Errorf("overlapping DMX Address")
					reports = append(reports, fmt.Sprintf("overlapping DMX Address on Universe %d: fixture %s with fixture %s", u1, f.Name, testfixture.Name))
					return reports, err
				}
			}
		}
	}
	return reports, err
}

func GetFixtureLabelsForSwitches(fixtures *fixture.Fixtures) []string {

	if debug {
		fmt.Printf("GetFixtureLabelsForSwitches\n")
	}

	fixturesAvailable := []string{}
	for _, fixture := range fixtures.Fixtures {
		if fixture.Type != "switch" {
			fixturesAvailable = append(fixturesAvailable, fixture.Label)
		}
	}
	return fixturesAvailable
}

func UpdateFixture(fixtures []fixture.Fixture, id int, newItem fixture.Fixture) []fixture.Fixture {

	if debug {
		fmt.Printf("UpdateFixture\n")
	}

	newFixtures := []fixture.Fixture{}
	for _, fixture := range fixtures {
		if fixture.ID == id {
			// update the settings information.
			newFixtures = append(newFixtures, newItem)
		} else {
			// just add what was there before.
			newFixtures = append(newFixtures, fixture)
		}
	}
	return newFixtures
}

// checkOverlap
func checkOverlap(aStart int, aEnd int, bStart int, bEnd int) bool {
	if debug {
		fmt.Printf("checkOverlap\n")
	}
	return (aStart >= bEnd) != (aEnd > bStart)
}

func checkDMXAddress(value string) error {

	if len(strings.TrimSpace(value)) == 0 || len(value) == 0 {
		return fmt.Errorf("DMX error, value is empty")
	}

	address, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("DMX Address error, must only contain numbers")
	}
	if address == 0 {
		return fmt.Errorf("DMX Address error, cannot be zero")
	}
	if address > common.MAX_DMX_ADDRESS {
		return fmt.Errorf("DMX Address error, cannot be greater than %d", common.MAX_DMX_ADDRESS)
	}
	return nil
}

func checkDMXValue(value string) error {

	if len(strings.TrimSpace(value)) == 0 || len(value) == 0 {
		return fmt.Errorf("DMX Value error, value is empty")
	}

	// Filter out any characters and special characters.
	var IsRangeOrNumber = regexp.MustCompile(`^[0-9\-]+$`).MatchString
	if !IsRangeOrNumber(value) {
		return fmt.Errorf("DMX Value error, must only numbers, ranges can be specified e.g. 10-20")
	}

	// No check the numbers in a range.
	if strings.Contains(value, "-") {
		// We've found a range of values.
		// Find the start value
		numbers := strings.Split(value, "-")

		// Now apply the range depending on the speed
		// Check the start of the range.
		err := checkDMXnumber(numbers[0])
		if err != nil {
			return err
		}
		// Check the stop value of the range.
		if numbers[1] != "" {
			err = checkDMXnumber(numbers[1])
			if err != nil {
				return err
			}
		}

		// Check the range makes sense.
		if numbers[1] < numbers[0] && numbers[1] != "" {
			return fmt.Errorf("second value in range must be greater than first")
		}
	} else {
		// Check the single value (no range case).
		err := checkDMXnumber(value)
		if err != nil {
			return err
		}
	}
	return nil
}

func checkDMXnumber(value string) error {

	if debug {
		fmt.Printf("checkDMXnumber: checking value %s\n", value)
	}

	if value == "" {
		return nil
	}
	address, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("DMX Number error, must only contain numbers")
	}
	if address < 0 {
		return fmt.Errorf("DMX Number error, cannot be less than zero")
	}
	if address > common.MAX_DMX_ADDRESS {
		return fmt.Errorf("DMX Number error, cannot be greater than %d", common.MAX_DMX_ADDRESS)
	}

	return nil
}

func checkTextEntry(value string) error {

	if debug {
		fmt.Printf("checkTextEntry %s\n", value)
	}

	if len(strings.TrimSpace(value)) == 0 || len(value) == 0 {
		return fmt.Errorf("cannot be an empty string")
	}

	var IsLetter = regexp.MustCompile(`^[a-zA-Z0-9\ \.\_]+$`).MatchString
	if !IsLetter(value) {
		return fmt.Errorf("must only contain letters and numbers, underscore and dots are allowed")
	}

	if len(value) > common.MAX_TEXT_ENTRY_LENGTH {
		return fmt.Errorf("cannot be greater than %d characters", common.MAX_TEXT_ENTRY_LENGTH)
	}
	return nil
}

// addFixture inserts a new default fixture immediately after the fixture with the given ID
// and re-indexes all fixture IDs sequentially.
func addFixture(fixtures []fixture.Fixture, id int) []fixture.Fixture {

	if debug {
		fmt.Printf("AddFixture\n")
	}

	newFixture := fixture.Fixture{
		ID:          id + 1,
		Group:       1,
		Number:      1,
		Universe:    1,
		Name:        fmt.Sprintf("Fixture %d", id+1),
		Label:       fmt.Sprintf("Label %d", id+1),
		Description: fmt.Sprintf("Desc %d", id+1),
		Type:        "(Select One)",
		Channels: []fixture.Channel{
			{Number: 1},
		},
	}

	if len(fixtures) == 0 {
		newFixture.ID = 1
		return []fixture.Fixture{newFixture}
	}

	var outItems []fixture.Fixture
	var added bool

	for _, item := range fixtures {
		item.ID = len(outItems) + 1
		outItems = append(outItems, item)

		if item.ID == id && !added {
			newFixture.ID = len(outItems) + 1
			outItems = append(outItems, newFixture)
			added = true
		}
	}

	// Append at the end if the target ID wasn't found.
	if !added {
		newFixture.ID = len(outItems) + 1
		outItems = append(outItems, newFixture)
	}

	return outItems
}

// deleteFixture removes the fixture with the given ID, re-indexes the remaining IDs sequentially,
// and creates a default placeholder fixture if the list becomes empty.
func deleteFixture(fixtureList []fixture.Fixture, id int) []fixture.Fixture {

	if debug {
		fmt.Printf("DeleteFixture\n")
	}

	var outItems []fixture.Fixture
	for _, item := range fixtureList {
		if item.ID != id {
			item.ID = len(outItems) + 1
			outItems = append(outItems, item)
		}
	}

	if len(outItems) == 0 {
		// Create a default fixture with one default channel.
		emptyValue := int16(0)
		outItems = append(outItems, fixture.Fixture{
			ID:          1,
			Group:       1,
			Number:      1,
			Universe:    1,
			Name:        "Fixture 1",
			Label:       "Label 1",
			Description: "Desc 1",
			Type:        "(Select One)",
			Channels: []fixture.Channel{
				{
					Number:  0,
					Name:    "New",
					Value:   &emptyValue,
					Comment: "New",
				},
			},
		})
	}

	return outItems
}

func hideAllFields(o fyne.CanvasObject) {

	if debug {
		fmt.Printf("hideAllFields\n")
	}

	c := o.(*fyne.Container)
	c.Objects[FIXTURE_ID].Hide()
	c.Objects[FIXTURE_TYPE].Hide()
	c.Objects[FIXTURE_GROUP].Hide()
	c.Objects[FIXTURE_NUMBER].Hide()
	c.Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].Hide()
	c.Objects[FIXTURE_NAME].(*fyne.Container).Objects[RECTANGLE].Hide()
	c.Objects[FIXTURE_LABEL].(*fyne.Container).Objects[TEXT].Hide()
	c.Objects[FIXTURE_LABEL].(*fyne.Container).Objects[RECTANGLE].Hide()
	c.Objects[FIXTURE_LABEL].(*fyne.Container).Objects[2].Hide()
	c.Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[RECTANGLE].Hide()
	c.Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[TEXT].Hide()
	c.Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[RECTANGLE].Hide()
	c.Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].Hide()
	c.Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].Hide()
	c.Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[RECTANGLE].Hide()
	c.Objects[FIXTURE_ICON].Hide()
	c.Objects[FIXTURE_DELETE].Hide()
	c.Objects[FIXTURE_ADD].Hide()
	c.Objects[FIXTURE_CHANNELS].Hide()
}

func showField(field int, o fyne.CanvasObject) {

	if debug {
		fmt.Printf("showField\n")
	}

	c := o.(*fyne.Container)
	switch field {
	case FIXTURE_ID:
		c.Objects[FIXTURE_ID].Show()
	case FIXTURE_TYPE:
		c.Objects[FIXTURE_TYPE].Show()
	case FIXTURE_GROUP:
		c.Objects[FIXTURE_GROUP].Show()
	case FIXTURE_NUMBER:
		c.Objects[FIXTURE_NUMBER].Show()
	case FIXTURE_NAME:
		c.Objects[FIXTURE_NAME].(*fyne.Container).Objects[TEXT].Show()
		c.Objects[FIXTURE_NAME].(*fyne.Container).Objects[RECTANGLE].Show()
	case FIXTURE_LABEL:
		c.Objects[FIXTURE_LABEL].(*fyne.Container).Objects[TEXT].Show()
		c.Objects[FIXTURE_LABEL].(*fyne.Container).Objects[RECTANGLE].Show()
	case FIXTURE_UNIVERSE:
		c.Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[TEXT].Show()
		c.Objects[FIXTURE_UNIVERSE].(*fyne.Container).Objects[RECTANGLE].Show()
	case FIXTURE_ADDRESS:
		c.Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[TEXT].Show()
		c.Objects[FIXTURE_ADDRESS].(*fyne.Container).Objects[RECTANGLE].Show()
	case FIXTURE_DESCRIPTION:
		c.Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[TEXT].Show()
		c.Objects[FIXTURE_DESCRIPTION].(*fyne.Container).Objects[RECTANGLE].Show()
	case FIXTURE_ICON:
		c.Objects[FIXTURE_ICON].Show()
	case FIXTURE_DELETE:
		c.Objects[FIXTURE_DELETE].Show()
	case FIXTURE_ADD:
		c.Objects[FIXTURE_ADD].Show()
	case FIXTURE_CHANNELS:
		c.Objects[FIXTURE_CHANNELS].Show()
	}
}

func makeNewFixture(data [][]string, i widget.TableCellID, field int, value string, fixtureList []fixture.Fixture) fixture.Fixture {

	if debug {
		fmt.Printf("makeNewFixture\n")
	}

	// Set up all the default values.
	newFixture := fixture.Fixture{}
	newFixture.ID, _ = strconv.Atoi(data[i.Row][FIXTURE_ID])

	newFixture.Type = data[i.Row][FIXTURE_TYPE]
	newFixture.Label = data[i.Row][FIXTURE_LABEL]
	newFixture.Name = data[i.Row][FIXTURE_NAME]
	number, _ := strconv.Atoi(data[i.Row][FIXTURE_NUMBER])
	newFixture.Number = number
	group, _ := strconv.Atoi(data[i.Row][FIXTURE_GROUP])
	newFixture.Group = group
	newFixture.Description = data[i.Row][FIXTURE_DESCRIPTION]
	iconVal := data[i.Row][FIXTURE_ICON]
	if iconVal == "None" {
		iconVal = ""
	}
	newFixture.Icon = iconVal
	universe, _ := strconv.Atoi(data[i.Row][FIXTURE_UNIVERSE])
	newFixture.Universe = universe
	address, _ := strconv.Atoi(data[i.Row][FIXTURE_ADDRESS])
	newFixture.Address = int16(address)

	// Set up the pointers to further data.
	newFixture.Channels = fixtureList[i.Row].Channels
	newFixture.States = fixtureList[i.Row].States
	newFixture.FixtureInfo = fixtureList[i.Row].FixtureInfo
	newFixture.UseFixture = fixtureList[i.Row].UseFixture

	// Now setup the new selected value.
	switch {
	case field == FIXTURE_ID:
		id, _ := strconv.Atoi(value)
		newFixture.ID = id

	case field == FIXTURE_TYPE:
		newFixture.Type = value

	case field == FIXTURE_GROUP:
		group, _ := strconv.Atoi(value)
		newFixture.Group = group

	case field == FIXTURE_NUMBER:
		number, _ := strconv.Atoi(value)
		newFixture.Number = number

	case field == FIXTURE_NAME:
		newFixture.Name = value

	case field == FIXTURE_LABEL:
		newFixture.Label = value
		if newFixture.Type == "switch" {
			newFixture.UseFixture = value
		}

	case field == FIXTURE_UNIVERSE:
		universe, _ := strconv.Atoi(value)
		newFixture.Universe = universe

	case field == FIXTURE_ADDRESS:
		address, _ := strconv.Atoi(value)
		newFixture.Address = int16(address)

	case field == FIXTURE_DESCRIPTION:
		newFixture.Description = value

	case field == FIXTURE_ICON:
		if value == "None" {
			newFixture.Icon = ""
		} else {
			newFixture.Icon = value
		}
	}
	return newFixture
}

type ActiveHeader struct {
	widget.Label
	OnTapped func()
}

func headerCreate() fyne.CanvasObject {
	h := &ActiveHeader{}
	h.ExtendBaseWidget(h)
	h.SetText("000")
	return h
}

func headerUpdate(id widget.TableCellID, o fyne.CanvasObject) {
	header := o.(*ActiveHeader)
	header.TextStyle.Bold = true
	switch id.Col {
	case -1:
		header.SetText(strconv.Itoa(id.Row + 1))
	case 0:
		header.SetText("ID")
	case 1:
		header.SetText("Type")
	case 2:
		header.SetText("Group")
	case 3:
		header.SetText("No")
	case 4:
		header.SetText("Name")
	case 5:
		header.SetText("Label")
	case 6:
		header.SetText("Universe")
	case 7:
		header.SetText("DMX")
	case 8:
		header.SetText("Description")
	case 9:
		header.SetText("Icon")
	case 10:
		header.SetText("-")
	case 11:
		header.SetText("+")
	case 12:
		header.SetText("Select")
	}
}

func (h *ActiveHeader) Tapped(_ *fyne.PointEvent) {
	if h.OnTapped != nil {
		h.OnTapped()
	}
}

func (h *ActiveHeader) TappedSecondary(_ *fyne.PointEvent) {
}

func removeEmptyActions(fixtureList []fixture.Fixture) []fixture.Fixture {

	var newFixtureList []fixture.Fixture

	for _, f := range fixtureList {

		newFixture := fixture.Fixture{}

		newFixture.ID = f.ID
		newFixture.Name = f.Name
		newFixture.Label = f.Label
		newFixture.Number = f.Number
		newFixture.Description = f.Description
		newFixture.Icon = f.Icon
		newFixture.Type = f.Type
		newFixture.Group = f.Group
		newFixture.Universe = f.Universe
		newFixture.Address = f.Address
		newFixture.Channels = f.Channels

		newFixture.FixtureInfo = f.FixtureInfo
		newFixture.UseFixture = f.UseFixture

		newStates := []fixture.State{}

		for _, state := range f.States {

			newState := fixture.State{}
			newActions := []fixture.Action{}
			for _, action := range state.Actions {
				if action.Mode != "None" {
					newActions = append(newActions, action)
				}
			}

			newState.Name = state.Name
			newState.Number = state.Number
			newState.Label = state.Label
			newState.ButtonColor = state.ButtonColor
			newState.Master = state.Master
			newState.Actions = newActions
			newState.Settings = state.Settings
			newState.Flash = state.Flash

			newStates = append(newStates, newState)

		}
		newFixture.States = newStates
		newFixtureList = append(newFixtureList, newFixture)

	}
	return newFixtureList
}
