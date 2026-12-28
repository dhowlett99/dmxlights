// Copyright (C) 2022, 2023 dhowlett99.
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
// along with this program.  If not, see <http://gnu.org>.

package editor

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

// Show a list of States.
func NewStatesEditor(w fyne.Window, fixtureID int, useFixtureName string, fp *FixturesPanel, fixturesConfig *fixture.Fixtures, doClose func()) (modal *widget.PopUp, err error) {

	if debug {
		fmt.Printf("NewStateEditor\n")
	}

	// Create the save button early so we can pass the pointer to error checks.
	buttonSave := widget.NewButton("OK", func() {})
	buttonSave.Importance = widget.HighImportance

	dimSaveButton := func() {
		if buttonSave != nil {
			buttonSave.Importance = widget.MediumImportance
			buttonSave.Refresh()
		}
	}

	restoreStateFocus := func() {
		if w != nil && w.Canvas() != nil {
			w.Canvas().Unfocus()
		}
		if buttonSave != nil && !buttonSave.Disabled() {
			buttonSave.Importance = widget.HighImportance
			buttonSave.Refresh()
		}
	}

	// Get the details of this fixture.
	thisFixture, err := fixture.GetFixtureDetailsById(fixtureID, fixturesConfig)
	if err != nil {
		return nil, fmt.Errorf("GetFixtureDetailsById %s", err.Error())
	}

	// Get used fixture id from its label.
	useFixture, err := fixture.GetFixtureDetailsByLabel(useFixtureName, fixturesConfig)
	if err != nil {
		return nil, fmt.Errorf("GetFixtureDetailsByLabel %s", err.Error())
	}

	// If this is a pretend virtual fixture i.e a switch.
	// Find the original fixture's details so we can make decisions on
	// what options to put in the menus based on the fixtures capabilities.
	basedOnFixture, err := fixture.GetFixtureDetailsByLabel(thisFixture.UseFixture, fixturesConfig)
	if err != nil {
		return nil, fmt.Errorf("GetFixtureDetailsByLabel %s", err.Error())
	}
	fixtureInfo := fixture.GetFixtureInfo(basedOnFixture, fixturesConfig)
	if debug {
		fmt.Printf("This fixture has Rotate Feature %+v\n", fixtureInfo)
	}

	// Generate a list of functions that switches can use.
	fixturesAvailable := GetFixtureLabelsForSwitches(fp.FixtureList)

	// Title.
	title := widget.NewLabel(fmt.Sprintf("ID:%d Edit Switch States for Switch %d", thisFixture.ID, thisFixture.Number))
	title.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	// Name.
	nameInput := widget.NewLabel(thisFixture.Name)
	nameLabel := widget.NewLabel("Name")
	name := container.NewAdaptiveGrid(3, nameLabel, nameInput, layout.NewSpacer())

	// Description.
	descInput := common.NewFocusEntry(dimSaveButton, func() {
		fyne.Do(restoreStateFocus)
	})
	descInput.SetPlaceHolder(thisFixture.Description)
	descLabel := widget.NewLabel("Description")
	desc := container.NewAdaptiveGrid(3, descLabel, descInput, layout.NewSpacer())
	// Update the Description.
	descInput.OnChanged = func(value string) {
		fp.UpdateThisFixture = thisFixture.ID - 1
		fp.UpdateDescription = true
		fp.Description = value
	}
	descInput.OnSubmitted = func(string) {
		fyne.Do(restoreStateFocus)
	}

	// Create Actions Panel. fixtureInfo controls what options we see.
	ap := NewActionsPanel(w, []fixture.Action{}, fixtureInfo, fixturesConfig, dimSaveButton, restoreStateFocus)
	ap.Fixture = thisFixture
	ap.ActionGoboOptions = []string{"Default", "Auto"}

	// If this fixture has a gobo channel.
	if fixtureInfo.HasGobo {
		// Add all the specified options for the gobo channel
		ap.ActionGoboOptions = append(ap.ActionGoboOptions, populateGoboNames(*useFixture, fixturesConfig)...)
	}

	ap.ActionsPanel.Hide()

	// Create Settings Panel.
	channelPanel := false
	// You can have a setting for every channel on a fixture.
	// So if your creating a fixture channel setting
	// technically you can only have as many settings as you can have channels.
	// So max setting is the same as the number of channels available.
	maxNumberSettings := len(useFixture.Channels)
	st := NewSettingsPanel(w, channelPanel, []fixture.Setting{}, maxNumberSettings, buttonSave)
	st.ChannelOptions = populateChannelNames(useFixture.Channels)
	st.SettingsPanel.Hide()
	st.Fixtures = fp.Fixtures
	st.UseFixtureName = useFixtureName

	// Use Fixture.
	useInput := common.NewFocusSelect(fixturesAvailable, func(value string) {}, dimSaveButton)
	useLabel := widget.NewLabel("Use Fixture")
	use := container.NewAdaptiveGrid(3, useLabel, useInput, layout.NewSpacer())

	// Fixture Address.
	addressInput := widget.NewEntry()
	addressInput.Disable()
	addressLabel := widget.NewLabel("DMX Address")
	address := container.NewAdaptiveGrid(3, addressLabel, addressInput, layout.NewSpacer())

	// Update Use Fixture.
	useInput.OnChanged = func(value string) {

		// Update the address from the use fixture field in the fixture panel.
		fp.UseFixture = useInput.Selected
		fp.UpdateThisFixture = thisFixture.ID - 1
		fp.UpdateUseFixture = true

		useFixture, err := fixture.GetFixtureDetailsByLabel(useInput.Selected, fixturesConfig)
		if err != nil {
			addressInput.SetText("Not Found")
		} else {
			addressInput.SetText(fmt.Sprintf("%d", useFixture.Address))
		}

		// Based on a new use fixture - Try again to populate the program and rotate options as available for this states action.
		fixture, err := findFixtureByLabel(value, fixturesConfig)
		if err != nil {
			fmt.Printf("findFixtureByName: fixtureName: %s error %s\n", fixture.Name, err.Error())
			return
		}
		// Look for any options for the Program channel.
		ap.ActionProgramOptions = populateOptions(fixture, "Program", fixturesConfig)

		// Based on a new use fixture - Try again to populate the channel names in the settings panel.
		st.ChannelOptions = populateChannelNames(useFixture.Channels)

		fyne.Do(restoreStateFocus)
	}

	// Show the currently selected fixture option.
	for _, option := range fixturesAvailable {
		if option == thisFixture.UseFixture {
			useInput.SetSelected(option)
		}
	}

	formTop := container.NewVBox(name, desc, use, address)

	labelStates := widget.NewLabel("Switch States")
	labelStates.TextStyle = fyne.TextStyle{
		Bold: true,
	}

	// Populate State settings.
	statesList := make([]fixture.State, len(thisFixture.States))
	copy(statesList, thisFixture.States)

	// Store the current states incase we cancel changes.
	savedStates := append(statesList[:0:0], statesList...)

	// Create States Panel.
	var StatesPanel *widget.Table
	var resizeModal func()
	sp := NewStatePanel(statesList, ap, st, dimSaveButton, restoreStateFocus, func() {
		if resizeModal != nil {
			resizeModal()
		}
	})
	StatesPanel = sp.StatePanel

	ap.OnActionUpdated = func() {
		if ap.UpdateActions && ap.CurrentState >= 0 && ap.CurrentState < len(sp.StatesList) {
			sp.StatesList[ap.CurrentState].Actions = ap.ActionsList
			ap.UpdateActions = false
		}
	}

	// Setup forms.
	scrollableStateList := container.NewScroll(StatesPanel)

	// Action panel is auto sized depending on options.
	scrollableActionsList := ap.ActionsPanel
	scrollableSettingsList := container.NewScroll(st.SettingsPanel)

	stateBorder := canvas.NewRectangle(color.Transparent)
	stateBorder.StrokeColor = color.RGBA{R: 180, G: 180, B: 190, A: 255}
	stateBorder.StrokeWidth = 1
	stateBorder.CornerRadius = 4

	rightBorder := canvas.NewRectangle(color.Transparent)
	rightBorder.StrokeColor = color.RGBA{R: 180, G: 180, B: 190, A: 255}
	rightBorder.StrokeWidth = 1
	rightBorder.CornerRadius = 4

	leftBox := container.NewStack(stateBorder, container.NewPadded(scrollableStateList))
	rightBox := container.NewStack(rightBorder, container.NewPadded(scrollableStateList))

	forms := container.NewBorder(nil, nil, leftBox, nil, rightBox)

	content := fyne.Container{}

	resizeModal = func() {
		spW := float32(40+80+100+20+20+60+60) + 45
		rightW := st.TotalWidth()
		if ap.ActionsPanel.Visible() && rightW < 450 {
			rightW = 450
		}

		scrollableStateList.SetMinSize(fyne.Size{Height: 260, Width: spW})
		scrollableActionsList.SetMinSize(fyne.Size{Height: 260, Width: rightW})
		scrollableSettingsList.SetMinSize(fyne.Size{Height: 260, Width: rightW})

		if modal != nil {
			totalW := spW + rightW + 48
			totalH := float32(580)
			canvasSize := w.Canvas().Size()
			if totalH > canvasSize.Height-40 {
				totalH = canvasSize.Height - 40
			}
			modal.Resize(fyne.NewSize(totalW, totalH))
			modal.Move(fyne.NewPos(
				(canvasSize.Width-totalW)/2,
				(canvasSize.Height-totalH)/2,
			))
		}
	}

	st.OnGoboVisibilityChanged = func(_ bool) {
		resizeModal()
		scrollableSettingsList.Refresh()
	}

	var cleanupKeys func()

	// Cancel action (runs on Cancel click OR Escape key)
	doCancel := func() {
		if cleanupKeys != nil {
			cleanupKeys()
		}
		fp.UpdateStates = false
		fp.UpdateDescription = false
		fp.UpdateUseFixture = false
		// Restore any changed state settings and actions.
		for stateNumber := range thisFixture.States {
			if stateNumber < len(savedStates) {
				thisFixture.States[stateNumber].Settings = append(thisFixture.States[stateNumber].Settings[:0:0], savedStates[stateNumber].Settings...)
				thisFixture.States[stateNumber].Actions = append(thisFixture.States[stateNumber].Actions[:0:0], savedStates[stateNumber].Actions...)
			}
		}
		modal.Hide()
		if doClose != nil {
			fyne.Do(doClose)
		}
	}

	// OK/Save action (runs on OK click OR Return/Enter key)
	doSave := func() {
		if cleanupKeys != nil {
			cleanupKeys()
		}
		// Flush any pending action edits into the active state.
		if ap.CurrentState >= 0 && ap.CurrentState < len(sp.StatesList) && len(ap.ActionsList) > 0 {
			sp.StatesList[ap.CurrentState].Actions = ap.ActionsList
			ap.UpdateActions = false
		}
		// Flush any pending settings edits into the active state.
		if st.UpdateSettings && st.CurrentChannel > 0 && st.CurrentChannel <= len(sp.StatesList) {
			sp.StatesList[st.CurrentChannel-1].Settings = st.SettingsList
			st.UpdateSettings = false
		}
		// Find the matching fixture index by ID.
		targetIdx := thisFixture.ID - 1
		for idx, f := range fp.FixtureList {
			if f.ID == fixtureID {
				targetIdx = idx
				break
			}
		}
		cleanedStates := ClearNoneActions(sp.StatesList)
		// Apply directly onto fp.FixtureList AND set update flags.
		if targetIdx >= 0 && targetIdx < len(fp.FixtureList) {
			fp.FixtureList[targetIdx].UseFixture = useInput.Selected
			fp.FixtureList[targetIdx].States = cleanedStates
		}
		fp.UseFixture = useInput.Selected
		fp.UpdateThisFixture = targetIdx
		fp.UpdateUseFixture = true
		fp.UpdateStates = true
		fp.UpdatedStatesList = cleanedStates
		modal.Hide()
		if doClose != nil {
			fyne.Do(doClose)
		}

		// Refresh the fixtures panel incase something has changed.
		fp.FixturePanel.Refresh()
	}

	buttonCancel := widget.NewButton("Cancel", doCancel)
	buttonSave.OnTapped = doSave

	saveCancel := container.NewHBox(layout.NewSpacer(), buttonCancel, buttonSave)

	stateBorder = canvas.NewRectangle(color.Transparent)
	stateBorder.StrokeColor = color.RGBA{R: 180, G: 180, B: 190, A: 255}
	stateBorder.StrokeWidth = 1
	stateBorder.CornerRadius = 4

	rightBorder = canvas.NewRectangle(color.Transparent)
	rightBorder.StrokeColor = color.RGBA{R: 180, G: 180, B: 190, A: 255}
	rightBorder.StrokeWidth = 1
	rightBorder.CornerRadius = 4

	scrollableList := container.New(layout.NewStackLayout(), scrollableActionsList, scrollableSettingsList)

	leftBox = container.NewStack(stateBorder, container.NewPadded(scrollableStateList))
	rightBox = container.NewStack(rightBorder, container.NewPadded(scrollableList))

	forms = container.NewBorder(nil, nil, leftBox, nil, rightBox)

	topSection := container.NewVBox(title, formTop, labelStates)
	content = *container.NewBorder(topSection, saveCancel, nil, nil, forms)

	cleanupKeys = common.BindKeyboard(w.Canvas(), doCancel, doSave)

	// Layout of settings panel.
	modal = widget.NewModalPopUp(
		&content,
		w.Canvas(),
	)
	fyne.Do(resizeModal)
	return modal, nil
}

func ClearNoneActions(statesList []fixture.State) []fixture.State {

	// Remove any none actions in the states list.
	cleanStateList := []fixture.State{}

	for _, state := range statesList {

		newState := state

		cleanActionList := []fixture.Action{}

		for _, action := range state.Actions {
			//fmt.Printf("State %s Action Mode %s\n", state.Name, action.Mode)
			if action.Mode == "Off" {
				cleanActionList = append(cleanActionList, action)
			}
			if action.Mode == "Static" {
				cleanActionList = append(cleanActionList, action)
			}
			if action.Mode == "Control" {
				cleanActionList = append(cleanActionList, action)
			}
			if action.Mode == "Chase" {
				cleanActionList = append(cleanActionList, action)
			}
		}

		newState.Actions = cleanActionList

		cleanStateList = append(cleanStateList, newState)
	}

	return cleanStateList
}

func populateOptions(thisFixture *fixture.Fixture, channelName string, fixtures *fixture.Fixtures) []string {

	if debug {
		fmt.Printf("populateOptions for channel %s fixture %s\n", channelName, thisFixture.Name)
	}

	options := []string{}
	programSettings, err := fixture.GetChannelSettinsByName(thisFixture, channelName, fixtures)
	if err == nil {
		for _, setting := range programSettings {
			options = append(options, setting.Name)
		}
	}
	if len(options) == 0 {
		options = append(options, "None")
	}

	return options
}

func populateSelectedValueNames(selectedChannelName string, useFixtureName string, fixtures *fixture.Fixtures) []string {

	var selectedValueOptions []string

	// Now if this channel has some settings, populate the options setting value.
	if channelHasSettings(useFixtureName, selectedChannelName, fixtures) {
		selectedValueOptions = getSettingsForChannel(useFixtureName, selectedChannelName, fixtures)
	} else {
		selectedValueOptions = makeDMXoptions()
	}

	// return selectable channel options.
	return selectedValueOptions
}

func populateGoboNames(useFixture fixture.Fixture, fixtures *fixture.Fixtures) []string {

	var actionGoboOptions []string

	// Find all the specified options for the gobo channel
	goboSettings, err := fixture.GetChannelSettinsByName(&useFixture, "Gobo", fixtures)
	if err != nil && debug {
		fmt.Printf("newMiniSequencer: warning! no gobos found for fixture %s\n", useFixture.Name)
	}
	// Look through the available gobos and populate the available gobos values.
	for _, setting := range goboSettings {
		actionGoboOptions = append(actionGoboOptions, setting.Name)
	}

	return actionGoboOptions
}

func populateChannelNames(channels []fixture.Channel) []string {

	if debug {
		fmt.Printf("Channels available are %v\n", channels)
	}

	options := []string{}

	for _, channel := range channels {
		options = append(options, channel.Name)
	}
	if len(options) == 0 {
		options = append(options, "None")
	}

	return options
}

func findFixtureByLabel(label string, fixtures *fixture.Fixtures) (*fixture.Fixture, error) {

	if debug {
		fmt.Printf("Look for fixture by Label %s\n", label)
	}

	if label == "" {
		return nil, fmt.Errorf("findFixtureByName: fixture name is empty")
	}

	for _, fixture := range fixtures.Fixtures {
		if strings.Contains(fixture.Label, label) {
			if debug {
				fmt.Printf("Found fixture %s Group %d Number %d Address %d\n", fixture.Name, fixture.Group, fixture.Number, fixture.Address)
			}
			return &fixture, nil
		}
	}
	return nil, fmt.Errorf("findFixtureByLabel: failed to find fixture by label %s", label)
}

type StatePanel struct {
	StatePanel         *widget.Table
	StatesList         []fixture.State
	ButtonColorOptions []string
	StateOptions       []string
}

const (
	STATE_NUMBER int = iota
	STATE_NAME
	STATE_BUTTONCOLOR
	STATE_DELETE
	STATE_ADD
	STATE_ACTIONS
	STATE_SETTINGS
)

func NewStatePanel(statesList []fixture.State, ap *ActionPanel, st *SettingsPanel, dimSaveButton func(), restoreStateFocus func(), onViewChanged func()) *StatePanel {

	if debug {
		fmt.Printf("NewStatePanel\n")
	}

	var data = [][]string{}

	sp := StatePanel{}
	sp.ButtonColorOptions = []string{"Red", "Orange", "Yellow", "Green", "Cyan", "Blue", "Purple", "Pink", "White", "Black"}
	sp.StateOptions = []string{"Off", "On", "Red", "Green", "Blue", "Soft", "Sharp", "Sound", "Rotate"}
	sp.StatesList = statesList

	// states Selection Panel.
	sp.StatePanel = widget.NewTable(
		// Function to find length.
		func() (int, int) {
			if ap.UpdateActions && ap.CurrentState >= 0 && ap.CurrentState < len(sp.StatesList) {
				sp.StatesList[ap.CurrentState].Actions = ap.ActionsList
				ap.UpdateActions = false
			}
			if st.UpdateSettings && st.CurrentChannel > 0 && st.CurrentChannel <= len(sp.StatesList) {
				sp.StatesList[st.CurrentChannel-1].Settings = st.SettingsList
				st.UpdateSettings = false
			}

			height := len(data)
			width := 7
			return height, width

		},
		// Function to create table.
		func() (o fyne.CanvasObject) {

			// Load the fixtures into the array used by the table.
			data = updateStatesArray(sp.StatesList)

			return container.NewStack(

				// State Number.
				widget.NewLabel("template"),

				// State Name.
				common.NewFocusEntry(dimSaveButton, func() {
					if restoreStateFocus != nil {
						fyne.Do(restoreStateFocus)
					}
				}),

				// Button Color.
				common.NewFocusSelect(sp.ButtonColorOptions, func(value string) {}, dimSaveButton),

				// Chanell delete button.
				widget.NewButton("-", func() {}),

				// Channel add button
				widget.NewButton("+", func() {}),

				// Actions button.
				widget.NewButton("Actions", nil),

				// Settings button.
				widget.NewButton("Values", nil),
			)
		},
		// Function to update item in this table.
		func(thisState widget.TableCellID, o fyne.CanvasObject) {

			// Hide all field types.
			hideAllStatesFields(o)

			// Show the state Number.
			if thisState.Col == STATE_NUMBER {
				showStatesField(STATE_NUMBER, o)
				o.(*fyne.Container).Objects[STATE_NUMBER].(*widget.Label).SetText(fmt.Sprintf("%d", sp.StatesList[thisState.Row].Number))
			}

			// Show the state name.
			if thisState.Col == STATE_NAME {
				showStatesField(STATE_NAME, o)
				o.(*fyne.Container).Objects[STATE_NAME].(*common.FocusEntry).OnSubmitted = nil
				o.(*fyne.Container).Objects[STATE_NAME].(*common.FocusEntry).OnSubmitted = func(string) {
					if restoreStateFocus != nil {
						fyne.Do(restoreStateFocus)
					}
				}
				o.(*fyne.Container).Objects[STATE_NAME].(*common.FocusEntry).OnChanged = nil
				o.(*fyne.Container).Objects[STATE_NAME].(*common.FocusEntry).SetText(sp.StatesList[thisState.Row].Name)
				o.(*fyne.Container).Objects[STATE_NAME].(*common.FocusEntry).OnChanged = func(value string) {
					newState := fixture.State{}
					newState.Name = value
					newState.Number = sp.StatesList[thisState.Row].Number
					newState.Master = sp.StatesList[thisState.Row].Master
					newState.Label = value
					newState.ButtonColor = sp.StatesList[thisState.Row].ButtonColor
					newState.Flash = sp.StatesList[thisState.Row].Flash
					newState.Settings = sp.StatesList[thisState.Row].Settings
					newState.Actions = sp.StatesList[thisState.Row].Actions
					sp.StatesList = updateStateItem(sp.StatesList, sp.StatesList[thisState.Row].Number, newState)
					data = updateStatesArray(sp.StatesList)
				}
			}

			// Show the selection box for button color.
			if thisState.Col == STATE_BUTTONCOLOR {
				showStatesField(STATE_BUTTONCOLOR, o)

				o.(*fyne.Container).Objects[STATE_BUTTONCOLOR].(*common.FocusSelect).OnChanged = nil
				for _, option := range sp.ButtonColorOptions {
					if option == sp.StatesList[thisState.Row].ButtonColor {
						o.(*fyne.Container).Objects[STATE_BUTTONCOLOR].(*common.FocusSelect).SetSelected(option)
					}
				}
				o.(*fyne.Container).Objects[STATE_BUTTONCOLOR].(*common.FocusSelect).OnChanged = func(value string) {
					newState := fixture.State{}
					newState.Name = sp.StatesList[thisState.Row].Name
					newState.Number = sp.StatesList[thisState.Row].Number
					newState.Master = sp.StatesList[thisState.Row].Master
					newState.Label = sp.StatesList[thisState.Row].Label
					newState.ButtonColor = value
					newState.Flash = sp.StatesList[thisState.Row].Flash
					newState.Settings = sp.StatesList[thisState.Row].Settings
					newState.Actions = sp.StatesList[thisState.Row].Actions
					sp.StatesList = updateStateItem(sp.StatesList, sp.StatesList[thisState.Row].Number, newState)
					data = updateStatesArray(sp.StatesList)
					if restoreStateFocus != nil {
						fyne.Do(restoreStateFocus)
					}
				}
				o.(*fyne.Container).Objects[STATE_BUTTONCOLOR].(*common.FocusSelect).PlaceHolder = "Select"
			}
			// State delete button.
			if thisState.Col == STATE_DELETE {
				showStatesField(STATE_DELETE, o)
				o.(*fyne.Container).Objects[STATE_DELETE].(*widget.Button).OnTapped = func() {
					sp.StatesList = deleteState(sp.StatesList, sp.StatesList[thisState.Row].Number)
					data = updateStatesArray(sp.StatesList)
					sp.StatePanel.Refresh()
					if restoreStateFocus != nil {
						fyne.Do(restoreStateFocus)
					}
				}
			}

			// State add button.
			if thisState.Col == STATE_ADD {
				showStatesField(STATE_ADD, o)
				o.(*fyne.Container).Objects[STATE_ADD].(*widget.Button).OnTapped = func() {
					sp.StatesList = addState(sp.StatesList, sp.StatesList[thisState.Row].Number)
					data = updateStatesArray(sp.StatesList)
					sp.StatePanel.Refresh()
					if restoreStateFocus != nil {
						fyne.Do(restoreStateFocus)
					}
				}
			}

			// Actions button.
			if thisState.Col == STATE_ACTIONS {
				ap.ErrorPanel.PopupOnlyOnce = false
				showStatesField(STATE_ACTIONS, o)
				o.(*fyne.Container).Objects[STATE_ACTIONS].(*widget.Button).OnTapped = func() {
					// Flush any edits from the previously selected state before switching states.
					if ap.UpdateActions && ap.CurrentState >= 0 && ap.CurrentState < len(sp.StatesList) {
						sp.StatesList[ap.CurrentState].Actions = ap.ActionsList
						ap.UpdateActions = false
					}
					// Highlight this channel
					sp.StatePanel.Select(thisState)
					if sp.StatesList != nil {
						// Get Existing Actions for this state.
						index := sp.StatesList[thisState.Row].Number - 1
						data = updateStatesArray(sp.StatesList)
						ap.ActionsList = sp.StatesList[index].Actions
						// If the settings are empty create a new set of settings.
						if len(ap.ActionsList) == 0 {
							// Create new settings.
							ap.ActionsList = append(ap.ActionsList, CreateActionsList(sp.StatesList, thisState.Row))
							sp.StatesList[index].Actions = ap.ActionsList
						}
					}
					ap.CurrentState = int(sp.StatesList[thisState.Row].Number - 1)
					ap.CurrentStateName = sp.StatesList[thisState.Row].Name
					ap.ActionsPanel.Show()
					st.SettingsPanel.Hide()
					if onViewChanged != nil {
						onViewChanged()
					}
					ap.Refresh()

					if restoreStateFocus != nil {
						fyne.Do(restoreStateFocus)
					}
				}
			}

			// Settings Button.
			if thisState.Col == STATE_SETTINGS {
				showStatesField(STATE_SETTINGS, o)
				o.(*fyne.Container).Objects[STATE_SETTINGS].(*widget.Button).OnTapped = func() {

					// Highlight this channel
					sp.StatePanel.Select(thisState)
					if sp.StatesList != nil {
						// Get Existing Settings for channel.
						st.SettingsList = populateSettingList(sp.StatesList, sp.StatesList[thisState.Row].Number)
						data = updateStatesArray(sp.StatesList)
						// If the settings are empty create a new set of settings.
						if len(st.SettingsList) == 0 {
							// Create new settings.
							st.SettingsList = createSettingList()
							st.CurrentChannel = int(sp.StatesList[thisState.Row].Number)

						} else {
							// Edit existing settings.
							st.CurrentChannel = int(sp.StatesList[thisState.Row].Number)
						}
						ap.ActionsPanel.Hide()
						st.SettingsPanel.Hidden = false

						st.ShowGobo = false
						st.updateGoboColumnWidth()
						ap.ActionsPanel.Hide()
						st.SettingsPanel.Hidden = false

						st.SettingsPanel.Refresh()
					}
					if restoreStateFocus != nil {
						fyne.Do(restoreStateFocus)
					}
				}
			}
		},
	)

	// Setup the columns of this table.
	sp.StatePanel.SetColumnWidth(0, 40)  // Number
	sp.StatePanel.SetColumnWidth(1, 80)  // Name
	sp.StatePanel.SetColumnWidth(2, 100) // Button Color
	sp.StatePanel.SetColumnWidth(3, 20)  // Delete
	sp.StatePanel.SetColumnWidth(4, 20)  // Add
	sp.StatePanel.SetColumnWidth(5, 60)  // Actions
	sp.StatePanel.SetColumnWidth(6, 60)  // Settings

	return &sp
}

// UpdateItem replaces the selected item by id with newItem.
func updateStateItem(states []fixture.State, id int, newState fixture.State) []fixture.State {

	if debug {
		fmt.Printf("updateStateItem\n")
	}
	newStates := []fixture.State{}
	for _, state := range states {
		if state.Number == id {
			// update the channel information.
			newStates = append(newStates, newState)
		} else {
			// just add what was there before.
			newStates = append(newStates, state)
		}
	}
	return newStates
}

func addState(states []fixture.State, id int) (outItems []fixture.State) {

	if debug {
		fmt.Printf("addState\n")
	}

	newStates := []fixture.State{}
	newItem := fixture.State{}
	newItem.Number = id + 1
	newItem.Name = "New"
	var added bool // Only add once.
	if len(states) == 0 {
		newItem.Number = 1
		return []fixture.State{newItem}
	}
	for no, item := range states {
		// Insert at this position.
		if item.Number == id+1 && !added {
			newStates = append(newStates, newItem)
			added = true
		}
		newStates = append(newStates, item)
		// Append an item at the very end.
		if no == len(states)-1 && !added {
			newStates = append(newStates, newItem)
			added = true
		}
	}

	// Now fix the item numbers
	for number, indexedItem := range newStates {
		indexedItem.Number = number + 1
		outItems = append(outItems, indexedItem)
	}

	return outItems
}

func deleteState(stateList []fixture.State, id int) (outItems []fixture.State) {

	if debug {
		fmt.Printf("deleteState\n")
	}

	newStates := []fixture.State{}
	for _, channel := range stateList {
		if channel.Number != id {
			newStates = append(newStates, channel)
		}
	}

	// Now fix the item numbers
	for number, indexedItem := range newStates {
		indexedItem.Number = number + 1
		outItems = append(outItems, indexedItem)
	}

	if len(outItems) == 0 {
		// Create a default State
		newItem := fixture.State{}
		newItem.Number = 1
		newItem.Name = "NewState"
		outItems = append(outItems, newItem)
	}

	return outItems
}

func populateSettingList(statesList []fixture.State, stateNumber int) (settingsList []fixture.Setting) {

	if debug {
		fmt.Printf("populateSettingList\n")
	}

	for _, state := range statesList {
		if stateNumber == state.Number {
			return state.Settings
		}
	}
	return settingsList
}

func createSettingList() (settingsList []fixture.Setting) {

	if debug {
		fmt.Printf("createSettingList\n")
	}

	newItem := fixture.Setting{}
	newItem.Name = "New Setting"
	newItem.Number = 1
	newItem.Value = "0"
	settingsList = append(settingsList, newItem)
	return settingsList
}

// makeStatesArray - Convert the list of states to an array of strings containing and array of strings with
// the values from each state.
// This is done once when the state panel is loaded.
func updateStatesArray(states []fixture.State) [][]string {

	if debug {
		fmt.Printf("makeSettingsArray\n")
	}

	var data = [][]string{}

	for _, state := range states {
		newState := []string{}
		newState = append(newState, fmt.Sprintf("%d", state.Number))
		newState = append(newState, state.Name)
		newState = append(newState, state.ButtonColor)
		newState = append(newState, "-")
		newState = append(newState, "+")
		newState = append(newState, "Actions")
		newState = append(newState, "Values")
		data = append(data, newState)
	}

	return data
}

func showStatesField(field int, o fyne.CanvasObject) {
	if debug {
		fmt.Printf("showStatesField\n")
	}
	// Now show the selected field.
	switch {
	case field == STATE_NUMBER:
		o.(*fyne.Container).Objects[STATE_NUMBER].(*widget.Label).Hidden = false
	case field == STATE_NAME:
		o.(*fyne.Container).Objects[STATE_NAME].(*common.FocusEntry).Hidden = false
	case field == STATE_BUTTONCOLOR:
		o.(*fyne.Container).Objects[STATE_BUTTONCOLOR].(*common.FocusSelect).Hidden = false
	case field == STATE_DELETE:
		o.(*fyne.Container).Objects[STATE_DELETE].(*widget.Button).Hidden = false
	case field == STATE_ADD:
		o.(*fyne.Container).Objects[STATE_ADD].(*widget.Button).Hidden = false
	case field == STATE_ACTIONS:
		o.(*fyne.Container).Objects[STATE_ACTIONS].(*widget.Button).Hidden = false
	case field == STATE_SETTINGS:
		o.(*fyne.Container).Objects[STATE_SETTINGS].(*widget.Button).Hidden = false
	}
}

func hideAllStatesFields(o fyne.CanvasObject) {
	if debug {
		fmt.Printf("hideAllSettingsFields\n")
	}
	o.(*fyne.Container).Objects[STATE_NUMBER].(*widget.Label).Hidden = true
	o.(*fyne.Container).Objects[STATE_NAME].(*common.FocusEntry).Hidden = true
	o.(*fyne.Container).Objects[STATE_BUTTONCOLOR].(*common.FocusSelect).Hidden = true
	o.(*fyne.Container).Objects[STATE_DELETE].(*widget.Button).Hidden = true
	o.(*fyne.Container).Objects[STATE_ADD].(*widget.Button).Hidden = true
	o.(*fyne.Container).Objects[STATE_ACTIONS].(*widget.Button).Hidden = true
	o.(*fyne.Container).Objects[STATE_SETTINGS].(*widget.Button).Hidden = true

}
