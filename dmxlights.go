// Copyright (C) 2022, 2023, 2024 dhowlett99.
// dmxlights is a DMX lighting controller.
// This is the dmxlights main program and calls all others.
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

package main

import (
	"fmt"
	"image/color"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/dhowlett99/dmxlights/pkg/buttons"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/dmx"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
	"github.com/dhowlett99/dmxlights/pkg/gui"
	"github.com/dhowlett99/dmxlights/pkg/labels"
	"github.com/dhowlett99/dmxlights/pkg/launchpad"
	"github.com/dhowlett99/dmxlights/pkg/override"
	"github.com/dhowlett99/dmxlights/pkg/pattern"
	"github.com/dhowlett99/dmxlights/pkg/presets"
	"github.com/dhowlett99/dmxlights/pkg/sequence"
	"github.com/dhowlett99/dmxlights/pkg/sound"
)

const debug = false

const NumberOfSwitches = 8

const DEFAULT_PROJECT = "Default"

type dmxTheme struct {
	fyne.Theme
	bgColor color.Color
}

func (t *dmxTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameBackground {
		return t.bgColor
	}
	return t.Theme.Color(name, variant)
}

func main() {

	fmt.Println("DMX Lighting")

	os.Setenv("FYNE_THEME", "light")

	// Start the GUI.
	fmt.Println("Starting GUI")
	panel := gui.NewPanel() // Panel represents the buttons in the GUI.
	myApp := app.NewWithID("com.github.dhowlett99.dmxlights")

	myApp.Settings().SetTheme(&dmxTheme{
		Theme:   theme.DefaultTheme(),
		bgColor: color.NRGBA{R: 227, G: 227, B: 227, A: 255}, // Dark stage-lighting slate
	})

	myWindow := myApp.NewWindow("DMX Lights")

	if desk, ok := myApp.(desktop.App); ok {
		menu := fyne.NewMenu("MyApp",
			fyne.NewMenuItem("Show", func() {
				myWindow.Show()
			}))
		desk.SetSystemTrayMenu(menu)
	}

	// Create storage for the current state.
	this := buttons.CurrentState{}

	// Load button labels.
	var err error
	this.Labels, err = labels.LoadLabels()
	if err != nil {
		fmt.Printf("Loading labels: %s\n", err.Error())
		os.Exit(-1)
	}

	// Configure buttons.
	this.ButtonConfig = buttons.ConfigureButtons(&this)

	// Read sequences config file
	fmt.Println("Load Sequences Config File")
	sequencesConfig, numberOfSequences, err := sequence.LoadSequences()
	if err != nil {
		fmt.Printf("dmxlights: error failed to load sequences config: %s\n", err.Error())
		os.Exit(1)
	}

	// Get a list of all the fixtures in the groups.
	fixturesConfig, err := fixture.LoadFixtures(DEFAULT_PROJECT)
	if err != nil {
		fmt.Printf("dmxlights: error failed to load fixtures: %s\n", err.Error())
		os.Exit(1)
	}

	this.FixturesConfig = fixturesConfig

	// Load groups.
	groupConfig, err := fixture.LoadFixtureGroups("groups.yaml")
	if err != nil {
		fmt.Printf("dmxlights: error failed to load groups: %s\n", err.Error())
		os.Exit(1)
	}

	// Create storage for overrides.
	overrides := make([][]common.Override, NumberOfSwitches)

	// Setup the current state.
	this.ProjectName = DEFAULT_PROJECT                                      // Project Name.
	this.MyWindow = myWindow                                                // Pointer to main window.
	this.Blackout = false                                                   // Blackout starts in off.
	this.Flood = false                                                      // Flood starts in off.
	this.Running = make(map[int]bool, numberOfSequences)                    // Initialise storage for four sequences.
	this.Paused = make(map[int]bool, numberOfSequences)                     // Initialise storage for four sequences.
	this.Strobe = make(map[int]bool, numberOfSequences)                     // Initialise storage for four sequences.
	this.MasterBrightness = make([]int, numberOfSequences+NumberOfSwitches) // Affects selected sequences DMX fixtures and launchpad lamps.
	this.SoundGain = 0                                                      // Fine gain -0.09 -> 0.09
	this.OffsetPan = common.SCANNER_MID_POINT                               // Start pan from the center
	this.OffsetTilt = common.SCANNER_MID_POINT                              // Start tilt from the center.
	this.SelectButtonPressed = make([]bool, numberOfSequences)              // Initialise four select buttons.
	this.SelectedMode = make([]int, numberOfSequences)                      // Initialise four mode variables.
	this.LastMode = make([]int, numberOfSequences)                          // Initialise four mode variables.
	this.ShowRGBColorPicker = false                                         // Remember when we are in editing sequence colors mode.
	this.EditScannerColorsMode = false                                      // Remember when we are in setting scanner color mode.
	this.EditGoboSelectionMode = false                                      // Remember when we are in selecting gobo mode.
	this.Static = make([]bool, numberOfSequences)                           // Remember when this sequence is in static mode.
	this.WasStatic = make([]bool, numberOfSequences)                        // Remember when this sequence is was in static mode.
	this.StaticFlashing = make([]bool, numberOfSequences)                   // Remember when we are in static buttons are flashing.
	this.SequenceType = make([]string, numberOfSequences)                   // Remember sequence type.
	this.EditPatternMode = false                                            // Remember when we are in editing pattern mode.
	this.StaticButtons = makeStaticButtonsStorage()                         // Make storgage for color editing button results.
	this.Speed = make(map[int]int, numberOfSequences+NumberOfSwitches)      // Initialise storage for four sequences and eight switches.
	this.SwitchOverrides = &overrides                                       // Initialise local override storage for eight switches. Indexed by switch number and state.
	this.RGBSize = make(map[int]int, numberOfSequences+NumberOfSwitches)    // Initialise storage for four sequences and eight switches.
	this.ScannerSize = make(map[int]int, numberOfSequences)                 // Initialise storage for four sequences.
	this.RGBShift = make(map[int]int, numberOfSequences+NumberOfSwitches)   // Initialise storage for four sequences and eight switches..
	this.ScannerShift = make(map[int]int, numberOfSequences)                // Initialise storage for four sequences.
	this.RGBFade = make(map[int]int, numberOfSequences)                     // Initialise storage for four sequences.
	this.ScannerFade = make(map[int]int, numberOfSequences)                 // Initialise storage for four sequences.
	this.StrobeSpeed = make(map[int]int, numberOfSequences)                 // Initialise storage for four sequences.
	this.ClearPressed = make(map[int]bool, numberOfSequences)               // Initialise storage for four sequences.
	this.ScannerChaser = make(map[int]bool, numberOfSequences)              // Initialise storage for four sequences.
	this.ScannerCoordinates = make(map[int]int, numberOfSequences)          // Number of coordinates for scanner patterns is selected from 4 choices. 0=12, 1=16,2=24,3=32,4=64
	this.LaunchPadConnected = false                                         // Assume launchpad is not present, until tested.
	this.DmxInterfacePresent = false                                        // Assume DMX interface card is not present, until tested.
	this.LaunchpadName = "Novation Launchpad Mk3 Mini"                      // Name of launchpad.
	this.Functions = make(map[int][]common.Function)                        // Array holding functions for each sequence.
	this.SavedSequenceColors = make(map[int][]color.RGBA)                   // Array holding saved sequence colors for each sequence. Used by the color picker.
	this.LastSelectedSwitch = common.NOT_SELECTED                           // Set the last selected switch to not selected.

	// Load default preset file.
	this.PresetsStore, err = presets.LoadPresets(this.ProjectName) // Loads the preset definitions from their json file.
	if err != nil {
		fmt.Printf("error loading preset store for Default project")
	}

	// Now add channels to communicate with mini-sequencers on switch channels.
	this.SwitchChannels = []common.SwitchChannel{}
	for switchChannel := 0; switchChannel < NumberOfSwitches+1; switchChannel++ {
		newSwitch := common.SwitchChannel{}
		newSwitch.Stop = make(chan bool)
		newSwitch.KeepRotateAlive = make(chan bool)
		newSwitch.StopRotate = make(chan bool)
		newSwitch.StopFadeUp = make(chan bool)
		newSwitch.StopFadeDown = make(chan bool)
		newSwitch.CommandChannel = make(chan common.Command)
		this.SwitchChannels = append(this.SwitchChannels, newSwitch)
	}

	// Setup DMX interfaces (supports multiple FTDI OpenDMX cards).
	fmt.Println("Setup DMX Interfaces")
	dmxManager := dmx.NewDMXManager()
	defer dmxManager.CloseAll()

	// Store manager on CurrentState (add `DmxManager *dmx.DMXManager` to buttons.CurrentState)
	this.DmxManager = dmxManager

	// Helper to update overall connection status whenever any card connects/disconnects
	updateDMXStatus := func(universe int, port string, connected bool) {
		if connected {
			fmt.Printf("DMX Universe %d connected on %s\n", universe, port)
		} else {
			fmt.Printf("DMX Universe %d disconnected (%s)\n", universe, port)
		}
		this.DmxInterfacePresent = dmxManager.ConnectedCount() > 0
	}

	// Auto-discover and bind all plugged-in FTDI cards to Universes 1..N
	// (Or use dmxManager.AddUniverse(1, "/dev/cu.usbserial-...", ...) for fixed port mapping)
	boundCount, err := dmxManager.DiscoverAndBindAll(updateDMXStatus)
	if err != nil {
		fmt.Printf("dmx interfaces: %v\n", err)
		this.DmxInterfacePresent = false
	} else {
		fmt.Printf("Bound %d DMX universe(s)\n", boundCount)
		this.DmxInterfacePresent = dmxManager.ConnectedCount() > 0
	}

	// Keep scanning every 1s so cards plugged in AFTER startup auto-bind to Universe 1..N
	fmt.Printf("Start DMX Interface Hot Plug Watcher...\n")
	dmxManager.StartHotPlugWatcher(1*time.Second, updateDMXStatus)

	// Attach dmxManager directly so UniverseStatuses(), SetUniverseChannel(), and IsConnected() see all universes
	this.DmxControllerConfig = &dmx.ControllerConfig{
		Manager: dmxManager,
	}

	// Save the presets and close all DMX serial ports cleanly on exit.
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Println("Saving Presets & Closing DMX Interfaces")
		presets.SavePresets(this.PresetsStore, this.ProjectName)
		dmxManager.CloseAll()
		os.Exit(0)
	}()

	// Setup a connection to the Novation Launchpad.
	// Tested with a Novation Launchpad mini mk3.
	fmt.Println("Setup Novation Launchpad")
	this.Pad, err = launchpad.NewLaunchPad()
	if err != nil {
		fmt.Printf("launchpad: %v\n", err)
		this.LaunchPadConnected = false
		this.LaunchpadName = "Not Found"
	} else {
		defer this.Pad.Close()
		this.LaunchPadConnected = this.Pad.IsConnected()
		if !this.LaunchPadConnected {
			this.LaunchpadName = "Not Found"
		}
	}

	fyne.Do(func() {
		// Report on connected devices.
		panel.PopupNotFoundMessage(myWindow,
			gui.Device{
				Name:   "DMX Interface",
				Status: this.DmxInterfacePresent},
			gui.Device{
				Name:   "LaunchPad",
				Status: this.LaunchPadConnected})

	})

	// Create a channel to send events to the launchpad.
	eventsForLaunchpad := make(chan common.ALight, 256)

	// We need to be in programmers mode to use the launchpad.
	if this.LaunchPadConnected {
		this.Pad.Program()
	}

	// Create a channel to send events to the GUI.
	guiButtons := make(chan common.ALight, 256)

	// Make space for info on which GUI button is flashing.
	GuiFlashButtons := make([][]common.ALight, 10)
	for y := 0; y < 10; y++ {
		GuiFlashButtons[y] = make([]common.ALight, 10)
		for x := 0; x < 10; x++ {
			GuiFlashButtons[y][x].FlashStopChannel = make(chan bool)
		}
	}

	// Update the fixture list with the sequence type.
	for _, sequence := range sequencesConfig.Sequences {
		for fixtureNumber, fixture := range fixturesConfig.Fixtures {
			if sequence.Group == fixture.Group {
				fixturesConfig.Fixtures[fixtureNumber].Type = sequence.Type
			}
		}
	}

	// Populate the fixture info.
	fixture.PopulateFixturesInfo(fixturesConfig)

	// Now that the fixtures config is setup, make a copy.
	startConfig := &fixture.Fixtures{}
	startConfig.Fixtures = []fixture.Fixture{}
	startConfig.Fixtures = append(startConfig.Fixtures, fixturesConfig.Fixtures...)

	myWindow.SetTitle("DMX Lights:" + DEFAULT_PROJECT)

	// If you try to quit without saving your changed project. Uses startConfig as a ref to determine changes.
	myWindow.SetCloseIntercept(func() {
		theSame, message := fixture.CheckFixturesAreTheSame(fixturesConfig, startConfig)
		if !theSame {
			fyne.Do(func() {
				model := gui.AreYouSureDialog(myWindow, message)
				model.Show()
			})
		} else {
			done := make(chan struct{})
			go func() {
				dmxManager.CloseAll()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(500 * time.Millisecond):
			}
			os.Exit(0)
		}
	})

	// Create the sequences from config file.
	// Add Sequence to an array.
	sequences := []*common.Sequence{}
	for sequenceNumber, sequenceConf := range sequencesConfig.Sequences {

		newSequence := sequence.NewSequence(sequenceConf.Type, sequenceConf.Label, sequenceNumber, fixturesConfig, this.SequenceChannels)

		// Add the name, label and description to the new sequence.
		newSequence.Name = sequenceConf.Name
		newSequence.Description = sequenceConf.Description
		newSequence.Label = sequenceConf.Label
		newSequence.Type = sequenceConf.Type

		if newSequence.Label == "switch" {
			this.SwitchSequenceNumber = sequenceNumber
			// Create a new set of overrides.
			override.CreateOverrides(sequenceNumber, fixturesConfig, this.SwitchOverrides)
		}

		if newSequence.Label == "chaser" {
			common.GlobalChaserSequenceNumber = sequenceNumber
		}

		if newSequence.Type == "scanner" {
			common.GlobalScannerSequenceNumber = sequenceNumber
		}

		if newSequence.Type == "switch" {
			common.GlobalSwitchSequenceNumber = sequenceNumber
		}

		// Count the number of fixtures for this sequence.
		// The chaser uses the fixtures from the scanner group.
		if newSequence.Label == "chaser" {
			newSequence.NumberFixtures = fixture.GetNumberOfFixturesInGroup(common.GlobalChaserSequenceNumber, fixturesConfig)
		} else {
			newSequence.NumberFixtures = fixture.GetNumberOfFixturesInGroup(sequenceNumber, fixturesConfig)
		}

		newSequence.RGBAvailablePatterns = pattern.MakePatterns(newSequence.NumberFixtures)
		sequences = append(sequences, &newSequence)

		// Report on what we found.
		if debug {
			fmt.Printf("Found sequence %s, fixtures %d, label:%s \tdesc: %s, \ttype: \t%s\n", sequenceConf.Name, newSequence.NumberFixtures, sequenceConf.Label, sequenceConf.Description, sequenceConf.Type)
		}

		// Setup Default State.
		this.Speed[sequenceNumber] = common.DEFAULT_SPEED                            // Selected speed for the sequence. Common to all types of sequence.
		this.Running[sequenceNumber] = false                                         // Set this sequence to be in the not running state. Common to all types of sequence.
		this.Paused[sequenceNumber] = false                                          // Set this sequence to not be paused.
		this.Strobe[sequenceNumber] = false                                          // Set strobe to be off for all sequences.
		this.StrobeSpeed[sequenceNumber] = common.DEFAULT_STROBE_SPEED               // Set the strobe speed to be the fastest for this sequence.
		this.RGBShift[sequenceNumber] = common.DEFAULT_RGB_SHIFT                     // Default RGB shift size.
		this.ScannerShift[sequenceNumber] = common.DEFAULT_SCANNER_SHIFT             // Default scanner shift size.
		this.SequenceType[sequenceNumber] = newSequence.Type                         // Set the sequence type.
		this.RGBSize[sequenceNumber] = common.DEFAULT_RGB_SIZE                       // Set the defaults size for the RGB fixtures.
		this.ScannerSize[sequenceNumber] = common.DEFAULT_SCANNER_SIZE               // Set the defaults size for the scanner fixtures.
		this.RGBFade[sequenceNumber] = common.DEFAULT_RGB_FADE                       // Set the default fade time for RGB fixtures.
		this.ScannerFade[sequenceNumber] = common.DEFAULT_SCANNER_FADE               // Set the default fade time for scanners.
		this.ScannerCoordinates[sequenceNumber] = common.DEFAULT_SCANNER_COORDNIATES // Set the default fade time for scanners.

		// Setup Functions Labels.
		setupFunctionLabels(&newSequence, &this)

		// Make functions for each of the sequences.
		for function := 0; function < 8; function++ {
			newFunction := common.Function{
				Name:           strconv.Itoa(function),
				SequenceNumber: sequenceNumber,
				Number:         function,
				State:          false,
				State2:         false,
				Position:       0,
				Label:          this.FunctionLabels[function],
			}
			this.Functions[sequenceNumber] = append(this.Functions[sequenceNumber], newFunction)
		}
	}

	// Create all the channels I need.
	commandChannels := []chan common.Command{}
	replyChannels := []chan common.Sequence{}
	updateChannels := []chan common.Sequence{}

	// Make four default channels & one for the scanner chaser for commands.
	for range sequences {
		commandChannel := make(chan common.Command)
		commandChannels = append(commandChannels, commandChannel)
		replyChannel := make(chan common.Sequence)
		replyChannels = append(replyChannels, replyChannel)
		updateChannel := make(chan common.Sequence)
		updateChannels = append(updateChannels, updateChannel)
	}

	// SoundTriggers is a an array of switches and channels which control which sequence gets a music trigger.
	this.SoundTriggers = []*common.Trigger{}

	NumberOfMusicTriggers := numberOfSequences + NumberOfSwitches

	// Setting trigger names.
	for triggerNumber := 0; triggerNumber < NumberOfMusicTriggers; triggerNumber++ {
		newChannel := make(chan common.Command)
		var name string
		var newTrigger common.Trigger
		// First three triggers occupied by sequence 0=FOH, 1=Uplighter,2=Scanners, 3-10 switched 11=shutter chase
		if triggerNumber == 0 {
			name = fmt.Sprintf("sequence%d", triggerNumber) // FOH
		}
		if triggerNumber == 1 {
			name = fmt.Sprintf("sequence%d", triggerNumber) // Uplighters
		}
		if triggerNumber == 2 {
			name = fmt.Sprintf("sequence%d", triggerNumber) // Scanners
		}
		if triggerNumber == 3 {
			name = fmt.Sprintf("sequence%d", triggerNumber) // Switches
		}
		if triggerNumber == 4 {
			name = fmt.Sprintf("sequence%d", triggerNumber) // Shutter Chaser
		}
		// 5-12, eight switches
		if triggerNumber > 4 {
			name = fmt.Sprintf("switch%d", triggerNumber-4)
		}

		newTrigger = common.Trigger{
			Name:    name,
			State:   false,
			Gain:    this.SoundGain,
			Channel: newChannel,
		}

		this.SoundTriggers = append(this.SoundTriggers, &newTrigger)
	}

	if debug {
		for triggerNumber, trigger := range this.SoundTriggers {
			fmt.Printf("%d: trigger %s installed, enabled %t\n", triggerNumber, trigger.Name, trigger.State)
		}
	}

	// Now add them all to a handy channels struct.
	this.SequenceChannels = common.Channels{}
	this.SequenceChannels.CommandChannels = commandChannels
	this.SequenceChannels.ReplyChannels = replyChannels
	this.SequenceChannels.UpdateChannels = updateChannels
	this.SequenceChannels.SoundTriggers = this.SoundTriggers

	// Create a timer for timing buttons, long and short presses.
	this.ButtonTimer = &time.Time{}

	// Create a sound trigger object and give it the sequences so it can access their configs.
	this.SoundConfig = sound.NewSoundTrigger(this.SequenceChannels, guiButtons, eventsForLaunchpad)

	// Generate the toolbar at the top.
	toolbar := gui.MakeToolbar(myWindow, sequences, this.DmxControllerConfig,
		guiButtons, eventsForLaunchpad, commandChannels, updateChannels,
		fixturesConfig, startConfig, &this)

	// Create objects for bottom status bar.
	panel.SpeedLabel = widget.NewButton(fmt.Sprintf("Speed %02d", common.DEFAULT_SPEED), func() {})
	panel.ShiftLabel = widget.NewButton(fmt.Sprintf("Shift %02d", common.DEFAULT_RGB_SHIFT), func() {})
	panel.SizeLabel = widget.NewButton(fmt.Sprintf("Size %02d", common.DEFAULT_RGB_SIZE), func() {})
	panel.FadeLabel = widget.NewButton(fmt.Sprintf("Fade %02d", common.DEFAULT_RGB_FADE), func() {})
	panel.VersionLabel = widget.NewButton("Version"+" "+common.VERSION, func() {})
	panel.VersionLabel.Hidden = false
	panel.DisplayMode = widget.NewButton("NORMAL", func() {})
	panel.DisplayMode.Hidden = false
	panel.ColorDisplay.Hidden = false

	// Create objects for top status bar.
	upLabel := widget.NewButton("       ", func() {})
	panel.TiltLabel = upLabel

	redLabel := widget.NewLabel(fmt.Sprintf("Red %02d", 0))
	panel.RedLabel = redLabel

	greenLabel := widget.NewLabel(fmt.Sprintf("Green %02d", 0))
	panel.GreenLabel = greenLabel

	// The blue button is also used for Pan info.
	blueLabel := widget.NewButton(fmt.Sprintf("Blue %02d", 0), func() {})
	panel.BlueLabel = blueLabel

	sensitivity := common.FindSensitivity(this.SoundGain)
	sensitivityLabel := widget.NewButton(fmt.Sprintf("Sensitivity %02d", sensitivity), func() {})
	panel.SensitivityLabel = sensitivityLabel

	masterLabel := widget.NewButton(fmt.Sprintf("Master %02d", common.MAX_DMX_BRIGHTNESS), func() {})
	panel.MasterLabel = masterLabel

	// Create a thread to handle GUI button events.
	panel.ListenAndSendToGUI(guiButtons, GuiFlashButtons)

	// Now create a thread to handle launchpad light button events.
	launchpad.ListenAndSendToLaunchPad(eventsForLaunchpad, this.Pad, this.LaunchPadConnected)

	// Add buttons to the main panel.
	row0 := panel.GenerateRow(myWindow, 0, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row1 := panel.GenerateRow(myWindow, 1, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row2 := panel.GenerateRow(myWindow, 2, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row3 := panel.GenerateRow(myWindow, 3, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row4 := panel.GenerateRow(myWindow, 4, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row5 := panel.GenerateRow(myWindow, 5, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row6 := panel.GenerateRow(myWindow, 6, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row7 := panel.GenerateRow(myWindow, 7, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)
	row8 := panel.GenerateRow(myWindow, 8, sequences, &this, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, groupConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent, this.SwitchOverrides)

	// Gather all the rows into a container called squares.
	squares := container.New(layout.NewGridLayoutWithRows(gui.ColumnWidth), row0, row1, row2, row3, row4, row5, row6, row7, row8)

	// Create top status bar.
	// Keep original HBoxLayout with 1 spacer per visible group so MinSize stays < 733px.
	// Create top status bar with equal spacing between Tilt, Pan, Sensitivity, and Master.
	topStatusBar := container.New(layout.NewHBoxLayout(),
		panel.ColorDisplay,
		layout.NewSpacer(),
		upLabel,
		layout.NewSpacer(),
		blueLabel,
		layout.NewSpacer(),
		sensitivityLabel,
		layout.NewSpacer(),
		masterLabel,
		layout.NewSpacer(),
		toolbar,
	)

	// Create bottom status bar.
	var bottonStatusBar *fyne.Container
	if debug {
		bottonStatusBar = container.New(
			layout.NewHBoxLayout(), panel.DisplayMode, layout.NewSpacer(), panel.SpeedLabel, layout.NewSpacer(), panel.ShiftLabel, layout.NewSpacer(), panel.SizeLabel, layout.NewSpacer(), panel.FadeLabel, layout.NewSpacer(), panel.VersionLabel)
	} else {
		// Only display the mode in debug mode.
		bottonStatusBar = container.New(
			layout.NewHBoxLayout(), layout.NewSpacer(), panel.SpeedLabel, layout.NewSpacer(), panel.ShiftLabel, layout.NewSpacer(), panel.SizeLabel, layout.NewSpacer(), panel.FadeLabel, layout.NewSpacer(), panel.VersionLabel)
	}

	// Now configure the panel content to contain the top toolbar and the squares.
	main := container.NewBorder(topStatusBar, nil, nil, nil, squares)
	content := container.NewBorder(main, nil, nil, nil, bottonStatusBar)

	// Start threads for each sequence.
	for sequenceNumber := 0; sequenceNumber < numberOfSequences; sequenceNumber++ {
		go sequence.StartSequence(*sequences[sequenceNumber], eventsForLaunchpad, guiButtons, this.DmxControllerConfig, fixturesConfig, this.SequenceChannels, this.SwitchChannels, this.SoundConfig, this.DmxInterfacePresent)
	}

	// Light the first sequence as the default selected.
	this.SelectedSequence = 0
	this.SelectedType = "rgb"
	buttons.InitButtons(&this, sequences[0].SequenceColors, eventsForLaunchpad, guiButtons)

	// Label the right hand buttons.
	panel.LabelRightHandButtons()

	// Clear the pad. Strobe is set to 0.
	fixture.AllFixturesOff(sequences, eventsForLaunchpad, guiButtons, this.DmxControllerConfig, fixturesConfig, this.DmxInterfacePresent)
	buttons.Clear(&this, sequences, fixturesConfig, commandChannels, eventsForLaunchpad, guiButtons, updateChannels)

	fixture.RefreshSequenceIcons(fixturesConfig, guiButtons)

	// Callback to reinitialise the launchpad on reconnect.
	if this.Pad != nil {
		this.Pad.OnReconnect = func() {
			fmt.Println("Launchpad reconnected: restoring LED state")
			this.LaunchPadConnected = true
			this.LaunchpadName = "Novation Launchpad Mk3 Mini"

			// Repaint the active sequence's pads, running status, and strobe status
			buttons.InitButtons(&this, sequences[this.SelectedSequence].SequenceColors, eventsForLaunchpad, guiButtons)
			common.ShowRunningStatus(this.Running[this.SelectedSequence], eventsForLaunchpad, guiButtons)
			common.ShowStrobeButtonStatus(this.Strobe[this.SelectedSequence], eventsForLaunchpad, guiButtons)
		}
	}

	// If present create a thread to listen to launchpad button events.
	if this.Pad != nil {
		go func(guiButtons chan common.ALight,
			this *buttons.CurrentState,
			sequences []*common.Sequence,
			eventsForLaunchpad chan common.ALight,
			dmxControllerConfig *dmx.ControllerConfig,
			fixturesConfig *fixture.Fixtures,
			commandChannels []chan common.Command,
			replyChannels []chan common.Sequence,
			updateChannels []chan common.Sequence,
			dmxInterfaceCardPresent bool) {

			launchpad.ReadLaunchPadButtons(guiButtons, this, sequences, eventsForLaunchpad, dmxControllerConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, dmxInterfaceCardPresent)

		}(guiButtons, &this, sequences, eventsForLaunchpad, this.DmxControllerConfig, fixturesConfig, commandChannels, replyChannels, updateChannels, this.DmxInterfacePresent)
	}

	// Show this sequence running status in the start/stop button.
	common.ShowRunningStatus(this.Running[this.SelectedSequence], eventsForLaunchpad, guiButtons)
	common.ShowStrobeButtonStatus(this.Strobe[this.SelectedSequence], eventsForLaunchpad, guiButtons)

	myWindow.SetContent(content)
	myWindow.Resize(content.MinSize())
	myWindow.CenterOnScreen()

	// Attach keyboard handler to main window: Escape triggers Clear.
	var clearInProgress atomic.Bool
	myWindow.Canvas().SetOnTypedKey(func(key *fyne.KeyEvent) {
		if key.Name == fyne.KeyEscape {
			if clearInProgress.CompareAndSwap(false, true) {
				go func() {
					defer clearInProgress.Store(false)
					buttons.Clear(&this, sequences, fixturesConfig, commandChannels, eventsForLaunchpad, guiButtons, updateChannels)
				}()
			}
		}
	})

	// Main menu.
	openProject := fyne.NewMenuItem("Open", func() {
		gui.FileOpen(myWindow, startConfig, &this, sequences, this.DmxControllerConfig, fixturesConfig,
			commandChannels, eventsForLaunchpad, guiButtons, updateChannels)
	})
	saveProject := fyne.NewMenuItem("Save", func() {
		gui.FileSave(myWindow, startConfig, fixturesConfig, commandChannels)
	})
	editSettings := fyne.NewMenuItem("Edit", func() {
		modal := gui.RunSettingsPopUp(myWindow, this.SoundConfig, guiButtons, eventsForLaunchpad, this.DmxControllerConfig, this.LaunchpadName)
		modal.Resize(fyne.NewSize(250, 250))
		modal.Show()
	})
	editFixtures := fyne.NewMenuItem("Edit", func() {
		gui.NewFixtureEditor(&this, sequences, myWindow, groupConfig, fixturesConfig, eventsForLaunchpad, guiButtons, commandChannels, this.SwitchOverrides)
	})
	projectMenu := fyne.NewMenu("Project", openProject, saveProject)
	settingsMenu := fyne.NewMenu("Settings", editSettings)
	fixturesMenu := fyne.NewMenu("Fixtures", editFixtures)
	helpMenu := fyne.NewMenu("Help")
	mainMenu := fyne.NewMainMenu(projectMenu, settingsMenu, fixturesMenu, helpMenu)
	myWindow.SetMainMenu(mainMenu)

	myWindow.ShowAndRun()

	fmt.Println("Saving Presets")
	presets.SavePresets(this.PresetsStore, this.ProjectName)

}

func makeStaticButtonsStorage() []common.StaticColorButton {

	// Create storage for the static color buttons.
	staticButton1 := common.StaticColorButton{}
	staticButton2 := common.StaticColorButton{}
	staticButton3 := common.StaticColorButton{}
	staticButton4 := common.StaticColorButton{}
	staticButton5 := common.StaticColorButton{}
	staticButton6 := common.StaticColorButton{}
	staticButton7 := common.StaticColorButton{}
	staticButton8 := common.StaticColorButton{}

	// Add the color buttons to an array.
	staticButtons := []common.StaticColorButton{}
	staticButtons = append(staticButtons, staticButton1)
	staticButtons = append(staticButtons, staticButton2)
	staticButtons = append(staticButtons, staticButton3)
	staticButtons = append(staticButtons, staticButton4)
	staticButtons = append(staticButtons, staticButton5)
	staticButtons = append(staticButtons, staticButton6)
	staticButtons = append(staticButtons, staticButton7)
	staticButtons = append(staticButtons, staticButton8)

	return staticButtons
}

// Modify the function key labels.
func setupFunctionLabels(sequence *common.Sequence, this *buttons.CurrentState) {
	if sequence.Type == "rgb" {
		this.FunctionLabels[0] = labels.GetLabel(this.Labels, "RGB Buttons", "Pattern")
		this.FunctionLabels[1] = labels.GetLabel(this.Labels, "RGB Buttons", "Auto Color")
		this.FunctionLabels[2] = labels.GetLabel(this.Labels, "RGB Buttons", "Auto Pattern")
		this.FunctionLabels[3] = labels.GetLabel(this.Labels, "RGB Buttons", "Bounce")
		this.FunctionLabels[4] = labels.GetLabel(this.Labels, "RGB Buttons", "Chase Color")
		this.FunctionLabels[5] = labels.GetLabel(this.Labels, "RGB Buttons", "Static Color")
		this.FunctionLabels[6] = labels.GetLabel(this.Labels, "RGB Buttons", "Invert")
		this.FunctionLabels[7] = labels.GetLabel(this.Labels, "RGB Buttons", "Music")
	}

	if sequence.Type == "scanner" && sequence.Label != "chaser" {
		this.FunctionLabels[0] = labels.GetLabel(this.Labels, "Scanner Buttons", "Pattern")
		this.FunctionLabels[1] = labels.GetLabel(this.Labels, "Scanner Buttons", "Auto Color")
		this.FunctionLabels[2] = labels.GetLabel(this.Labels, "Scanner Buttons", "Auto Pattern")
		this.FunctionLabels[3] = labels.GetLabel(this.Labels, "Scanner Buttons", "Bounce")
		this.FunctionLabels[4] = labels.GetLabel(this.Labels, "Scanner Buttons", "Color")
		this.FunctionLabels[5] = labels.GetLabel(this.Labels, "Scanner Buttons", "Gobo")
		this.FunctionLabels[6] = labels.GetLabel(this.Labels, "Scanner Buttons", "Shutter Chaser")
		this.FunctionLabels[7] = labels.GetLabel(this.Labels, "Scanner Buttons", "Music")
	}

	if sequence.Type == "rgb" && sequence.Label == "chaser" {
		this.FunctionLabels[0] = labels.GetLabel(this.Labels, "Chaser Buttons", "Pattern")
		this.FunctionLabels[1] = labels.GetLabel(this.Labels, "Chaser Buttons", "Auto Color")
		this.FunctionLabels[2] = labels.GetLabel(this.Labels, "Chaser Buttons", "Auto Pattern")
		this.FunctionLabels[3] = labels.GetLabel(this.Labels, "Chaser Buttons", "Bounce")
		this.FunctionLabels[4] = labels.GetLabel(this.Labels, "Chaser Buttons", "Chase Color")
		this.FunctionLabels[5] = labels.GetLabel(this.Labels, "Chaser Buttons", "Static Color")
		this.FunctionLabels[6] = labels.GetLabel(this.Labels, "Chaser Buttons", "Invert")
		this.FunctionLabels[7] = labels.GetLabel(this.Labels, "Chaser Buttons", "Music")
	}
}
