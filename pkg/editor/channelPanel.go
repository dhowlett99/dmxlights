// Copyright (C) 2022 dhowlett99.
// This is the dmxlights channel editor it is attached to a fixture and
// describes the fixtures channel properties which is then saved in the fixtures.yaml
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
// along with this program.  If not, see <http://gnu.org>.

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
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

const debug bool = false

type ChannelPanel struct {
	ChannelPanel   *widget.Table
	ChannelList    []fixture.Channel
	ChannelOptions []string
}

const (
	CHANNEL_NUMBER int = iota
	CHANNEL_NAME
	CHANNEL_DELETE
	CHANNEL_ADD
	CHANNEL_SETTINGS
	CHANNEL_OVERRIDE
)

func headerChannelsCreate() fyne.CanvasObject {
	h := &ActiveHeader{}
	h.ExtendBaseWidget(h)
	h.SetText("000")
	return h
}

func headerChannelsUpdate(id widget.TableCellID, o fyne.CanvasObject) {
	header := o.(*ActiveHeader)
	header.TextStyle.Bold = true
	switch id.Col {
	case -1:
		header.SetText(strconv.Itoa(id.Row + 1))
	case 0:
		header.SetText("ID")
	case 1:
		header.SetText("Channel Name")
	case 2:
		header.SetText("-")
	case 3:
		header.SetText("+")
	case 4:
		header.SetText("Settings")
	case 5:
		header.SetText("OVR")
	}
}

func NewChannelEditor(w fyne.Window, id int, channels []fixture.Channel, fp *FixturesPanel, groupConfig *fixture.Groups, fixtures *fixture.Fixtures, onClose func()) (modal *widget.PopUp, err error) {

	if debug {
		fmt.Printf("NewChannelEditor\n")
	}

	// Save Button. Create the save button early so we can pass the pointer to error checks.
	buttonSave := widget.NewButton("OK", func() {})
	buttonSave.Importance = widget.HighImportance

	dimSaveButton := func() {
		if buttonSave != nil {
			buttonSave.Importance = widget.MediumImportance
			buttonSave.Refresh()
		}
	}

	restoreChannelFocus := func() {
		if w != nil && w.Canvas() != nil {
			w.Canvas().Unfocus()
		}
		if buttonSave != nil && !buttonSave.Disabled() {
			buttonSave.Importance = widget.HighImportance
			buttonSave.Refresh()
		}
	}

	thisFixture, err := fixture.GetFixtureDetailsById(id, fixtures)
	if err != nil {
		return nil, fmt.Errorf("GetFixtureDetailsById %s", err.Error())
	}

	// Resolve the group number to a name.
	groupName := getGroupName(groupConfig, strconv.Itoa(thisFixture.Group))

	// Title.
	title := widget.NewLabel(fmt.Sprintf("Edit Channel Config for Sequence %s Fixture %d", groupName, thisFixture.Number))
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	// Name, Description,Type and DMX address
	var formTopItems []*widget.FormItem
	name := widget.NewEntry()
	name.TextStyle.Bold = true
	name.SetText(thisFixture.Name)
	name.Disable()
	nameItem := widget.NewFormItem("Name", name)
	formTopItems = append(formTopItems, nameItem)

	tYpe := widget.NewEntry()
	tYpe.TextStyle.Bold = true
	tYpe.SetText(thisFixture.Type)
	tYpe.Disable()
	typeItem := widget.NewFormItem("Type", tYpe)
	formTopItems = append(formTopItems, typeItem)

	description := widget.NewEntry()
	description.TextStyle.Bold = true
	description.SetText(thisFixture.Description)
	description.Disable()
	descriptionItem := widget.NewFormItem("Description", description)
	formTopItems = append(formTopItems, descriptionItem)

	fileName := common.NewFocusEntry(dimSaveButton, func() {
		fyne.Do(restoreChannelFocus)
	})
	fileName.TextStyle.Bold = true
	fileName.SetText(convert2Filename(thisFixture.Description))
	fileName.OnSubmitted = func(string) {
		fyne.Do(restoreChannelFocus)
	}
	fileNameItem := widget.NewFormItem("Config Filename", fileName)
	formTopItems = append(formTopItems, fileNameItem)

	dmxAddress := widget.NewEntry()
	dmxAddress.TextStyle.Bold = true
	dmxAddress.SetText(fmt.Sprintf("%d", thisFixture.Address))
	dmxAddress.Disable()
	dmxAddressItem := widget.NewFormItem("DMX Address", dmxAddress)
	formTopItems = append(formTopItems, dmxAddressItem)

	formTop := &widget.Form{
		Items: formTopItems,
	}

	formTop.Items[0].HintText = "Name of Fixture"

	labelChannels := widget.NewLabel("Channels")
	labelChannels.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	settingsList := []fixture.Setting{}
	var st *SettingsPanel

	// Create Channel Settings Panel
	var settingsPanel *widget.Table
	channelPanel := true
	// You can have a setting for every channel on a fixture.
	// So if your creating a fixture channel setting
	// technically you could occupy the whole of the DMX universe.
	st = NewSettingsPanel(w, channelPanel, settingsList, MAX_NUMBER_SETTINGS, buttonSave)
	settingsPanel = st.SettingsPanel

	// Create Channel Panel.
	cp := NewChannelPanel(thisFixture, channels, st, dimSaveButton, restoreChannelFocus)

	// Setup forms with a compact minimum height so the modal always fits inside the parent window
	scrollableChannelList := container.NewVScroll(cp.ChannelPanel)
	scrollableSettingsList := container.NewVScroll(settingsPanel)

	// Ensure every channel has a 1-based Number even if omitted in fixtures.yaml.
	cp.ChannelList = make([]fixture.Channel, len(channels))
	for idx, ch := range channels {
		if ch.Number == 0 {
			ch.Number = int16(idx + 1)
		}
		cp.ChannelList[idx] = ch
	}

	// Load fixture config button.
	buttonLoadFixture := widget.NewButton("Load Fixture", func() {

		selectedLabel := widget.NewLabel("No file selected")
		dimSaveButton()

		loadFixturePanel := showDirectoryPopup("./fixturesLibrary", w, func(path string) {
			selectedLabel.SetText(path)

			// Open the selected fixture config.
			newFixture := ReadFixtureConfigFromFile(selectedLabel.Text)

			// Insert updated fixture into fixtures.
			for fixtureNumber, fixture := range fixtures.Fixtures {
				if fixture.ID == id {
					// Insert new channels into fixture above us, in the fixture selection panel.
					fp.UpdateChannels = true
					fp.UpdateThisFixture = fixtureNumber
					// Assign the new channels for this fixture.
					cp.ChannelList = newFixture.Channels
					fp.UpdatedChannelsList = cp.ChannelList
				}
			}
			cp.ChannelPanel.Refresh()
			fyne.Do(restoreChannelFocus)
		})
		if loadFixturePanel != nil {
			loadFixturePanel.Resize(fyne.NewSize(600, 400))
			loadFixturePanel.Show()
		}
	})

	var cleanupKeys func()

	// Cancel action (runs on Cancel click OR Escape key)
	doCancel := func() {
		if cleanupKeys != nil {
			cleanupKeys()
		}
		fp.UpdateChannels = false
		modal.Hide()
		if onClose != nil {
			fyne.Do(onClose)
		}
	}

	// OK/Save action (runs on OK click OR Return/Enter key)
	doSave := func() {
		if cleanupKeys != nil {
			cleanupKeys()
		}
		for fixtureNumber, fixture := range fixtures.Fixtures {
			if fixture.ID == id {
				fp.UpdateChannels = true
				fp.UpdateThisFixture = fixtureNumber
				fp.UpdatedChannelsList = cp.ChannelList
				thisFixture.Channels = cp.ChannelList
			}
		}
		modal.Hide()
		if onClose != nil {
			fyne.Do(onClose)
		}
	}

	// Save fixture config to disk button (keeps modal open)
	buttonSaveFixture := widget.NewButton("Save Fixture", func() {
		thisFixture.Channels = cp.ChannelList
		WriteFixtureConfigToFile(thisFixture, fileName.Text)
		fyne.Do(restoreChannelFocus)
	})

	buttonCancel := widget.NewButton("Cancel", doCancel)
	buttonSave.OnTapped = doSave

	saveCancel := container.NewHBox(layout.NewSpacer(), buttonLoadFixture, buttonSaveFixture, buttonCancel, buttonSave)

	// Keep title + formTop + labelChannels fixed at the TOP, saveCancel pinned at the BOTTOM,
	// and the scrollable channel/settings tables in the CENTER so they never push buttons off-screen.
	topSection := container.NewVBox(title, formTop, labelChannels)

	resizeModal := func() {
		chW := float32(40+160+20+20+80+20) + 45
		stW := st.TotalWidth()

		scrollableChannelList.SetMinSize(fyne.Size{Height: 220, Width: chW})
		scrollableSettingsList.SetMinSize(fyne.Size{Height: 220, Width: stW})

		if modal != nil {
			totalW := chW + stW + 48
			modal.Resize(fyne.NewSize(totalW, 600))
			canvasSize := w.Canvas().Size()
			modal.Move(fyne.NewPos(
				(canvasSize.Width-totalW)/2,
				(canvasSize.Height-600)/2,
			))
		}
	}

	st.OnGoboVisibilityChanged = func(_ bool) {
		resizeModal()
		scrollableSettingsList.Refresh()
	}

	resizeModal()

	channelBorder := canvas.NewRectangle(color.Transparent)
	channelBorder.StrokeColor = color.RGBA{R: 180, G: 180, B: 190, A: 255}
	channelBorder.StrokeWidth = 1
	channelBorder.CornerRadius = 4

	settingsBorder := canvas.NewRectangle(color.Transparent)
	settingsBorder.StrokeColor = color.RGBA{R: 180, G: 180, B: 190, A: 255}
	settingsBorder.StrokeWidth = 1
	settingsBorder.CornerRadius = 4

	leftBox := container.NewStack(channelBorder, container.NewPadded(scrollableChannelList))
	rightBox := container.NewStack(settingsBorder, container.NewPadded(scrollableSettingsList))

	box := container.NewBorder(nil, nil, leftBox, nil, rightBox)
	content := container.NewBorder(topSection, saveCancel, nil, nil, box)

	// Bind Escape -> doCancel and Return/Enter -> onSave on the active canvas
	cleanupKeys = common.BindKeyboard(w.Canvas(), doCancel, doSave)

	// Layout of channel config modal.
	modal = widget.NewModalPopUp(
		content,
		w.Canvas(),
	)
	return modal, nil

}

// convert2Filename takes a description and creates a filename.
func convert2Filename(description string) string {
	// 1. Convert to lowercase
	s := strings.ToLower(description)

	// 2. Replace any non-alphanumeric characters (including spaces and special chars) with a dash
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	s = reg.ReplaceAllString(s, "-")

	// 3. Trim leading and trailing dashes
	s = strings.Trim(s, "-")

	return s
}

func NewChannelPanel(thisFixture fixture.Fixture, channels []fixture.Channel, st *SettingsPanel, dimSaveButton func(), restoreChannelFocus func()) *ChannelPanel {

	if debug {
		fmt.Printf("NewChannelPanel\n")
	}

	var data = [][]string{}

	cp := ChannelPanel{}

	// UnSupported channels names are "Macro", "ColorMacros", "FinePan" & "FineTilt can be configures but are not used."
	cp.ChannelOptions = []string{"Rotate",
		"Red1", "Red2", "Red3", "Red4", "Red5", "Red6", "Red7", "Red8",
		"Green1", "Green2", "Green3", "Green4", "Green5", "Green6", "Green7", "Green8",
		"Blue1", "Blue2", "Blue3", "Blue4", "Blue5", "Blue6", "Blue7", "Blue8",
		"White",
		"Master", "Master Reverse", "Dimmer", "Static",
		"Pan", "FinePan", "Tilt", "FineTilt", "Shutter", "Strobe",
		"Color", "Gobo", "Program", "ProgramSpeed", "Show", "ShowSpeed",
		"Music", "SoundActive", "Sound", "Curve", "Speed"}
	cp.ChannelList = channels

	// Channel or Switch State Selection Panel.
	cp.ChannelPanel = widget.NewTableWithHeaders(

		// Function to find length.
		func() (int, int) {
			if st.UpdateSettings {
				if st.UpdateThisChannel < 0 {
					st.UpdateThisChannel = 0
				}
				cp.ChannelList[st.UpdateThisChannel].Settings = st.SettingsList
				cp.ChannelList[st.UpdateThisChannel].MaxDegrees = st.SettingMaxDegrees
				st.UpdateSettings = false
			}
			// Number of rows in table.
			height := len(data)
			// Number of columns in table.
			width := 6
			return height, width
		},

		// Function to create table.
		func() (o fyne.CanvasObject) {

			// Load the settings into the array used by the table.
			data = makeChannelsArray(cp.ChannelList)

			return container.NewStack(

				// Channel Number.
				widget.NewLabel("template"),

				// Channel Value as a selectable dialog box.
				common.NewFocusSelect(cp.ChannelOptions, func(value string) {}, dimSaveButton),

				// Chanell delete button.
				widget.NewButton("-", func() {}),

				// Channel add button
				widget.NewButton("+", func() {}),

				// Settings for this channel button.
				widget.NewButton("Settings", func() {}),

				// Override switch
				widget.NewCheck("", func(bool) {}),
			)
		},

		// Function to update items in this table.
		func(i widget.TableCellID, o fyne.CanvasObject) {

			// Hide all field types.
			hideAllChannelsFields(o)

			// Show the Channel Number.
			if i.Col == CHANNEL_NUMBER {
				showChannelsField(CHANNEL_NUMBER, o)
				o.(*fyne.Container).Objects[CHANNEL_NUMBER].(*widget.Label).SetText(fmt.Sprintf("%d", cp.ChannelList[i.Row].Number))
			}

			// Show the currently selected Channel option.
			if i.Col == CHANNEL_NAME {
				showChannelsField(CHANNEL_NAME, o)
				o.(*fyne.Container).Objects[CHANNEL_NAME].(*common.FocusSelect).OnChanged = nil
				o.(*fyne.Container).Objects[CHANNEL_NAME].(*common.FocusSelect).Selected = cp.ChannelList[i.Row].Name
				o.(*fyne.Container).Objects[CHANNEL_NAME].(*common.FocusSelect).Refresh()
				// Edit the channel Value.
				o.(*fyne.Container).Objects[CHANNEL_NAME].(*common.FocusSelect).OnChanged = func(value string) {
					newChannel := fixture.Channel{}
					newChannel.Name = value
					newChannel.Number = cp.ChannelList[i.Row].Number
					newChannel.Value = cp.ChannelList[i.Row].Value
					newChannel.Settings = cp.ChannelList[i.Row].Settings
					newChannel.Comment = cp.ChannelList[i.Row].Comment
					newChannel.MaxDegrees = cp.ChannelList[i.Row].MaxDegrees
					newChannel.Offset = cp.ChannelList[i.Row].Offset
					newChannel.Overridable = cp.ChannelList[i.Row].Overridable
					cp.ChannelList = updateChannelItem(cp.ChannelList, cp.ChannelList[i.Row].Number, newChannel)
					data = makeChannelsArray(cp.ChannelList)
					if restoreChannelFocus != nil {
						fyne.Do(restoreChannelFocus)
					}
				}
			}

			// Channel Delete Button.
			if i.Col == CHANNEL_DELETE {
				showChannelsField(CHANNEL_DELETE, o)
				o.(*fyne.Container).Objects[CHANNEL_DELETE].(*widget.Button).OnTapped = func() {
					cp.ChannelList = deleteChannelItem(cp.ChannelList, cp.ChannelList[i.Row].Number)
					data = makeChannelsArray(cp.ChannelList)
					cp.ChannelPanel.Refresh()
					if restoreChannelFocus != nil {
						fyne.Do(restoreChannelFocus)
					}
				}
			}

			// Channel Add Button.
			if i.Col == CHANNEL_ADD {
				showChannelsField(CHANNEL_ADD, o)
				o.(*fyne.Container).Objects[CHANNEL_ADD].(*widget.Button).OnTapped = func() {
					cp.ChannelList = addChannelItem(cp.ChannelList, cp.ChannelList[i.Row].Number)
					data = makeChannelsArray(cp.ChannelList)
					cp.ChannelPanel.Refresh()
					if restoreChannelFocus != nil {
						fyne.Do(restoreChannelFocus)
					}
				}
			}

			if i.Col == CHANNEL_SETTINGS {
				showChannelsField(CHANNEL_SETTINGS, o)
				o.(*fyne.Container).Objects[CHANNEL_SETTINGS].(*widget.Button).OnTapped = func() {
					cp.ChannelPanel.Select(i)
					if cp.ChannelList != nil && i.Row < len(cp.ChannelList) {
						st.ShowGobo = strings.Contains(strings.ToLower(cp.ChannelList[i.Row].Name), "gobo")
						st.CurrentChannel = int(cp.ChannelList[i.Row].Number)
						st.UpdateThisChannel = i.Row

						// Get Existing Settings for channel.
						st.SettingsList = populateChannelSettingList(cp.ChannelList, cp.ChannelList[i.Row].Number)
						// If the settings are empty create a new set of settings.
						if len(st.SettingsList) == 0 {
							// Create new settings.
							st.SettingsList = createNewChannelSettingList()
							st.SettingsPanel.Hidden = false
						}
						st.updateGoboColumnWidth()
						st.SettingsPanel.Refresh()
					}
					if restoreChannelFocus != nil {
						fyne.Do(restoreChannelFocus)
					}
				}
			}

			// Override Check Box.
			if i.Col == CHANNEL_OVERRIDE {
				showChannelsField(CHANNEL_OVERRIDE, o)
				o.(*fyne.Container).Objects[CHANNEL_OVERRIDE].(*widget.Check).OnChanged = nil
				o.(*fyne.Container).Objects[CHANNEL_OVERRIDE].(*widget.Check).SetChecked(cp.ChannelList[i.Row].Overridable)
				o.(*fyne.Container).Objects[CHANNEL_OVERRIDE].(*widget.Check).OnChanged = func(value bool) {
					if cp.ChannelList != nil {
						newChannel := fixture.Channel{}
						newChannel.Name = cp.ChannelList[i.Row].Name
						newChannel.Number = cp.ChannelList[i.Row].Number
						newChannel.Value = cp.ChannelList[i.Row].Value
						newChannel.Settings = cp.ChannelList[i.Row].Settings
						newChannel.Comment = cp.ChannelList[i.Row].Comment
						newChannel.MaxDegrees = cp.ChannelList[i.Row].MaxDegrees
						newChannel.Offset = cp.ChannelList[i.Row].Offset
						newChannel.Overridable = value

						cp.ChannelList = updateChannelItem(cp.ChannelList, cp.ChannelList[i.Row].Number, newChannel)
						data = makeChannelsArray(cp.ChannelList)
					}
					if restoreChannelFocus != nil {
						fyne.Do(restoreChannelFocus)
					}
				}
			}
		},
	)

	cp.ChannelPanel.CreateHeader = headerChannelsCreate
	cp.ChannelPanel.UpdateHeader = headerChannelsUpdate
	cp.ChannelPanel.ShowHeaderColumn = false

	// Setup the columns of this table.
	cp.ChannelPanel.SetColumnWidth(0, 40)  // Number
	cp.ChannelPanel.SetColumnWidth(1, 160) // Name
	cp.ChannelPanel.SetColumnWidth(2, 20)  // Delete
	cp.ChannelPanel.SetColumnWidth(3, 20)  // Add
	cp.ChannelPanel.SetColumnWidth(4, 80)  // Settings
	cp.ChannelPanel.SetColumnWidth(5, 20)  // Override

	return &cp
}

// createNewChannelSettingList returns a default single-item Settings slice
// used when initializing settings for a channel that has none configured.
func createNewChannelSettingList() []fixture.Setting {

	if debug {
		fmt.Printf("createNewChannelSettingList\n")
	}

	return []fixture.Setting{
		{
			Name:    "New",
			Label:   "New",
			Channel: "New",
			Number:  1,
			Value:   "0",
		},
	}
}

// populateChannelSettingList returns a copy of the Settings slice for the channel
// matching channelNumber, or nil if no matching channel is found.
func populateChannelSettingList(channelList []fixture.Channel, channelNumber int16) []fixture.Setting {
	if debug {
		fmt.Printf("populateChannelSettingList\n")
	}

	for _, channel := range channelList {
		if channelNumber == channel.Number {
			out := make([]fixture.Setting, len(channel.Settings))
			for idx, s := range channel.Settings {
				if s.Number == 0 {
					s.Number = idx + 1
				}
				out[idx] = s
			}
			return out
		}
	}
	return nil
}

// addChannelItem inserts a new default channel immediately after the channel with the given number
// and re-indexes all channel numbers sequentially.
func addChannelItem(channels []fixture.Channel, number int16) []fixture.Channel {

	if debug {
		fmt.Printf("addChannelItem\n")
	}

	emptyValue := int16(0)
	newItem := fixture.Channel{
		Number: number + 1,
		Name:   "(Select one)",
		Value:  &emptyValue,
	}

	if len(channels) == 0 {
		newItem.Number = 1
		return []fixture.Channel{newItem}
	}

	var outItems []fixture.Channel
	var added bool

	for _, item := range channels {
		item.Number = int16(len(outItems) + 1)
		outItems = append(outItems, item)

		if item.Number == number && !added {
			newItem.Number = int16(len(outItems) + 1)
			outItems = append(outItems, newItem)
			added = true
		}
	}

	if !added {
		newItem.Number = int16(len(outItems) + 1)
		outItems = append(outItems, newItem)
	}

	return outItems
}

// deleteChannelItem removes the channel with the given number, re-indexes the remaining
// channel numbers sequentially, and creates a default placeholder channel if the list becomes empty.
func deleteChannelItem(channelList []fixture.Channel, id int16) []fixture.Channel {

	if debug {
		fmt.Printf("deleteChannelItem\n")
	}

	var outItems []fixture.Channel
	for _, channel := range channelList {
		if channel.Number != id {
			channel.Number = int16(len(outItems) + 1)
			outItems = append(outItems, channel)
		}
	}

	// If we have no items create a default one.
	if len(outItems) == 0 {
		emptyValue := int16(0)
		outItems = append(outItems, fixture.Channel{
			Number: 1,
			Name:   "(Select one)",
			Value:  &emptyValue,
		})
	}

	return outItems
}

// updateChannelItem replaces the channel matching the given channel number with newChannel.
func updateChannelItem(channels []fixture.Channel, id int16, newChannel fixture.Channel) []fixture.Channel {

	if debug {
		fmt.Printf("updateChannelItem\n")
	}

	newChannels := make([]fixture.Channel, 0, len(channels))
	for _, channel := range channels {
		if channel.Number == id {
			newChannels = append(newChannels, newChannel)
		} else {
			newChannels = append(newChannels, channel)
		}
	}
	return newChannels
}

// makeChannelsArray converts the list of channels into a 2D string slice
// representing the rows and columns displayed in the channels table.
func makeChannelsArray(channels []fixture.Channel) [][]string {

	if debug {
		fmt.Printf("makeChannelsArray\n")
	}

	data := make([][]string, 0, len(channels))

	for _, channel := range channels {
		data = append(data, []string{
			fmt.Sprintf("%d", channel.Number),
			channel.Name,
			"-",
			"+",
			"Settings",
			"Override",
		})
	}

	return data
}

func showChannelsField(field int, o fyne.CanvasObject) {
	if debug {
		fmt.Printf("showChannelsField\n")
	}
	// Now show the selected field.
	switch field {
	case CHANNEL_NUMBER:
		o.(*fyne.Container).Objects[CHANNEL_NUMBER].(*widget.Label).Hidden = false
	case CHANNEL_NAME:
		o.(*fyne.Container).Objects[CHANNEL_NAME].(*common.FocusSelect).Hidden = false
	case CHANNEL_DELETE:
		o.(*fyne.Container).Objects[CHANNEL_DELETE].(*widget.Button).Hidden = false
	case CHANNEL_ADD:
		o.(*fyne.Container).Objects[CHANNEL_ADD].(*widget.Button).Hidden = false
	case CHANNEL_SETTINGS:
		o.(*fyne.Container).Objects[CHANNEL_SETTINGS].(*widget.Button).Hidden = false
	case CHANNEL_OVERRIDE:
		o.(*fyne.Container).Objects[CHANNEL_OVERRIDE].(*widget.Check).Hidden = false

	}
}

func hideAllChannelsFields(o fyne.CanvasObject) {
	if debug {
		fmt.Printf("hideAllChannelsFields\n")
	}
	o.(*fyne.Container).Objects[CHANNEL_NUMBER].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[CHANNEL_NAME].(*common.FocusSelect).Hidden = true
	o.(*fyne.Container).Objects[CHANNEL_DELETE].(*widget.Button).Hidden = true
	o.(*fyne.Container).Objects[CHANNEL_ADD].(*widget.Button).Hidden = true
	o.(*fyne.Container).Objects[CHANNEL_SETTINGS].(*widget.Button).Hidden = true
	o.(*fyne.Container).Objects[CHANNEL_OVERRIDE].(*widget.Check).Hidden = true
}
