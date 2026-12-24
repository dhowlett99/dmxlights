// Copyright (C) 2022,2023,2024,2025 dhowlett99.
// This is the dmxlights common functions.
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

package common

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/dhowlett99/dmxlights/pkg/colors"
)

const debug = false

const NOT_SELECTED = -1
const VERSION = "4.0"
const MAX_NUMBER_OF_CHANNELS = 8
const MAX_DMX_ADDRESS = 512
const MAX_TEXT_ENTRY_LENGTH = 35
const DEFAULT_SCANNER_SIZE = 60
const MAX_SCANNER_SIZE = 127
const MIN_SPEED = 0
const MIN_PROGRAM_SPEED = 1
const MIN_PROGRAM_NUMBER = 1
const MAX_SPEED = 12
const MIN_RGB_SHIFT = 1
const MAX_RGB_SHIFT = 10
const MIN_PROJECTOR_PROGRAM_SPEED = 1
const MIN_PROJECTOR_ROTATE_SPEED = 1
const MAX_PROJECTOR_ROTATE_SPEED = 10
const MIN_PROJECTOR_COLOR = 0
const MIN_PROJECTOR_GOBO = 1
const MIN_RGB_SIZE = 0
const MAX_RGB_SIZE = 10
const MIN_RGB_FADE = 1
const MAX_RGB_FADE = 10
const MAX_SCANNER_SHIFT = 3
const MIN_SCANNER_SHIFT = 0
const MAX_COLOR_BAR = 9 // Eight colors and a default color bar.
const MIN_DMX_BRIGHTNESS = 0
const CENTER_DMX_BRIGHTNESS = 127
const MAX_DMX_BRIGHTNESS = 255
const DEFAULT_PATTERN = 0
const DEFAULT_RGB_SIZE = 1
const DEFAULT_RGB_FADE = 1
const DEFAULT_SCANNER_FADE = 10
const DEFAULT_SPEED = 7
const DEFAULT_RGB_SHIFT = 1
const DEFAULT_SCANNER_COLOR = 0
const DEFAULT_SCANNER_GOBO = 0
const DEFAULT_SCANNER_SHIFT = 0
const DEFAULT_SCANNER_COORDNIATES = 0
const SCANNER_MID_POINT = 127
const DEFAULT_RGB_FADE_STEPS = 10
const DEFAULT_STROBE_SPEED = 255
const MAX_STROBE_SPEED = 255
const MIN_STROBE_SPEED = 1
const SEQUENCE_STEPS = 64

const IS_SCANNER = true
const IS_RGB = false

var GlobalScannerSequenceNumber int
var GlobalChaserSequenceNumber int
var GlobalSwitchSequenceNumber int

var FLOOD_BUTTON = Button{X: 8, Y: 3}
var SAVE_BUTTON = Button{X: 8, Y: 4}
var FREEZE_BUTTON = Button{X: 7, Y: 6}
var RUNNING_BUTTON = Button{X: 8, Y: 5}
var STROBE_BUTTON = Button{X: 8, Y: 6}
var BLACKOUT_BUTTON = Button{X: 8, Y: 7}

var SPEED_DOWN_BUTTON = Button{X: 0, Y: 7}
var SPEED_UP_BUTTON = Button{X: 1, Y: 7}
var SHIFT_DOWN_BUTTON = Button{X: 2, Y: 7}
var SHIFT_UP_BUTTON = Button{X: 3, Y: 7}
var SIZE_DOWN_BUTTON = Button{X: 4, Y: 7}
var SIZE_UP_BUTTON = Button{X: 5, Y: 7}
var FADE_DOWN_BUTTON = Button{X: 6, Y: 7}
var FADE_UP_BUTTON = Button{X: 7, Y: 7}

var RED_BUTTON = Button{X: 1, Y: -1}
var GREEN_BUTTON = Button{X: 2, Y: -1}
var BLUE_BUTTON = Button{X: 3, Y: -1}

type Button struct {
	X int
	Y int
}

type ColorDisplayControl struct {
	Red     bool
	Orange  bool
	Yellow  bool
	Green   bool
	Cyan    bool
	Blue    bool
	Purple  bool
	Magenta bool

	Crimson     bool
	DarkOrange  bool
	Gold        bool
	ForestGreen bool
	Aqua        bool
	SkyBlue     bool
	DarkPurple  bool
	Pink        bool

	Salmon      bool
	LightOrange bool
	Olive       bool
	LawnGreen   bool
	Teal        bool
	LightBlue   bool
	Violet      bool
	White       bool
}

type ALight struct {
	Button              Button
	Brightness          int
	Red                 uint8
	Green               uint8
	Blue                uint8
	Flash               bool
	OnColor             color.RGBA
	OffColor            color.RGBA
	UpdateLabel         bool
	Label               string
	UpdateStatus        bool
	Status              string
	Which               string
	FlashStopChannel    chan bool
	Hidden              bool
	ColorDisplay        bool
	ColorDisplayControl ColorDisplayControl
	UpdateIcon          bool
	Icons               []string
	UpdatePanTilt       bool
	Pan                 uint8
	Tilt                uint8
	GoboIcon            string
	HidePanTilt         bool
	ShowPanTilt         bool
}

// Used for static fades, remember the last color.
type FixtureColor struct {
	RGBColor     color.RGBA
	ScannerColor int
	Brightness   int // Color is different if its at a different intensity.
	Flash        bool
}

type ColorPicker struct {
	Name  string
	ID    int
	Code  byte // Launchpad hex code for this color
	Color color.RGBA
	X     int
	Y     int
}

// Used in calculating Positions.
type FixtureBuffer struct {
	BaseColor    color.RGBA
	Color        color.RGBA
	MasterDimmer int
	Brightness   int
	Gobo         int
	Pan          int
	Tilt         int
	Shutter      int
	Enabled      bool
	DebugMsg     string
	Step         int
	Rule         int
}

type Value struct {
	Channel string
	Setting string
}

type Setting struct {
	Name         string
	Label        string
	Number       int
	Channel      string
	Value        int16
	FixtureValue string
}

type State struct {
	Name        string
	Number      int
	Label       string
	Values      []Value
	ButtonColor string
	Actions     []Action
	Settings    []Setting
	Flash       bool
}

type Action struct {
	Name         string
	Number       int
	Colors       []string
	Mode         string
	Fade         string
	Size         string
	Speed        string
	Rotate       string
	RotateSpeed  string
	Music        string
	Program      string
	ProgramSpeed string
	Strobe       string
	DimmerAction string
	Gobo         string
	GoboSpeed    string
}

type Switch struct {
	ID                   int
	Name                 string
	Address              int16
	Number               int
	Label                string
	CurrentPosition      int
	Description          string
	States               map[int]State
	Fixture              string
	UseFixture           string
	MiniSequencerRunning bool
	Blackout             bool
	Master               int
	Selected             bool
	Override             Override
}

type Override struct {

	// Currents action modes are mini sequencer - Off ,Static, Control, Chase and for the mini setter - Setting.
	Mode         string
	ChaseRunning bool

	// Master.
	SignalOverrideMaster bool
	OverrideMaster       bool
	Master               int

	// Shutter
	IsShutterOverrideAble bool
	Shutter               bool

	// Strobe
	SignalOverrideStrobe         bool
	IsStrobeOverrideAble         bool
	Strobe                       bool // On / Off
	StrobeSpeed                  int  // Index into strobe speed settings
	StartingStrobeSpeed          int
	AvailableStrobeSpeedChannels []string
	MaxStrobeSpeeds              int

	// Pause Chaser mode.
	SignalOverridePause bool
	OverridePause       bool
	Pause               bool

	// RGB / Scanner Speed
	SignalOverrideSpeed bool
	IsSpeedOverrideAble bool
	OverrideSpeed       bool
	StartingSpeed       int
	Speed               int
	MaxSpeeds           int

	// Program Speed
	SignalOverrideProgramSpeed    bool
	IsProgramSpeedOverrideAble    bool
	OverrideProgramSpeed          bool
	ProgramSpeed                  int
	ProgramName                   string
	StartingProgramSpeed          int
	AvailableProgramSpeedChannels []string
	MaxProgramSpeeds              int

	// Program Number
	SignalOverrideProgram    bool
	IsProgramOverrideAble    bool
	OverrideProgram          bool
	Program                  int
	StartingProgramNumber    int
	AvailableProgramChannels []string
	MaxPrograms              int

	// Shift
	SignalOverrideShift bool
	StartingShift       int
	OverrideShift       bool
	Shift               int

	// Size
	SignalOverrideSize bool
	OverrideSize       bool
	StartingSize       int
	Size               int

	// Fade
	SignalOverrideFade bool
	OverrideFade       bool
	Fade               int
	StartingFade       int

	// Rotate
	SignalOverrideRotateSpeed bool
	IsRotateOverrideAble      bool
	OverrideRotateSpeed       bool
	Rotate                    int
	StartingRotateSpeed       int
	RotateName                string
	RotateChannels            []string
	MaxRotateSpeedChannels    int
	MaxRotateSpeed            int

	// Colors
	SignalOverrideColor bool
	HasRGBChannels      bool
	HasColorChannel     bool
	IsColorOverrideAble bool
	OverrideColors      bool
	AvailableColors     []string
	Color               int
	StartingColor       int
	MaxColors           int
	ColorName           string

	// Gobo
	SignalOverrideGobo bool
	IsGoboOverrideAble bool
	OverrideGobo       bool
	Gobo               int
	StartingGobo       int
	MaxGobos           int
	AvailableGobos     []string
	GoboName           string
}

type StaticColorButton struct {
	Name             string
	Label            string
	Number           int
	X                int
	Y                int
	SelectedSequence int
	Color            color.RGBA
	SelectedColor    int
	Flash            bool
	Setting          int
	FirstPress       bool
	Enabled          bool
}

type FixtureState struct {
	Enabled                bool
	RGBInverted            bool
	ScannerPatternReversed bool
}

type Pattern struct {
	Name   string // Pattern Name
	Label  string // Pattern Label
	Number int    // Pattern Number
	Steps  []Step `json:"-"` // Don't save the steps as they can be very large.
}

type Arg struct {
	Name  string
	Value interface{}
}

// Command tells sequences what to do.
type Command struct {
	Action int
	Args   []Arg
}

// Valid StatusBar Actions.
const (
	StatusBarAction int = iota
	ActionRGB
	ActionChaser
	ActionScanner
	ActionSwitchSetting
	ActionSwitchOff
	ActionSwitchStatic
	ActionSwitchControl
	ActionSwitchChaser
)

// Valid StatusBar Sub Actions.
const (
	DisplayAll int = iota
	DisplaySpeed
	DisplayShift
	DisplaySize
	DisplayFase
	ChangeSpeed
	ChangeShift
	ChangeSize
	ChangeFade
)

// Valid Directions
const (
	Display int = iota
	Decrease
	Increase
)

// Valid Fixture Types
const (
	RGB       int = iota // Has Red Green Blue
	Scanner              // Has Pan Tilt Color Rotate
	Derby                // Has Red Green Blue Rotate
	Projector            // Has Speed, Rotate , Color & Gobo
)

// Valid Command Actions.
const (
	Actions int = iota
	Reset
	ClearAllFixtures
	UpdateStatic
	UpdateFlashAllStaticColorButtons
	UpdateBounce
	UpdateDirection
	UpdateAllStaticColor
	UpdateStaticColor
	UpdateASingeSequenceColor
	UpdateSequenceColors
	PlayStaticOnce
	PlaySwitchOnce
	Reveal
	Hide
	Start
	UpdateRotateRunning
	StartChase
	Stop
	StopChase
	Pause
	UnPause
	ReadConfig
	LoadPreset
	UpdateSpeed
	UpdatePattern
	UpdateRGBFadeSpeed
	UpdateRGBSize
	UpdateRotateSpeed
	UpdateColors
	UpdateGobos
	UpdateScannerSize
	Blackout
	Normal
	LoadNewFixtures
	UpdateFunctions
	GetUpdatedSequence
	ResetAllSwitchPositions
	UpdateSwitch
	ClearSwitchOverrides
	OverrideSpeed
	OverrideProgramSpeed
	OverrideProgram
	OverrideShift
	OverrideSize
	OverrideFade
	OverrideRotateSpeed
	OverrideColor
	OverrideGobo
	OverrideStrobe
	OverridePause
	OverrideMaster
	Inverted
	UpdateGobo
	Flood
	StopFlood
	Strobe
	StopStrobe
	UpdateAutoColor
	UpdateAutoPattern
	ToggleFixtureState
	UpdateRGBShift
	InvertAllFixtures
	EnableAllFixtures
	UpdateRGBInvert
	UpdateScannerShift
	UpdateScannerColor
	UpdateStrobeSpeed
	ClearSequenceColor
	ClearStaticColor
	SetStaticColorBar
	Static
	StopStatic
	Master
	UpdateNumberCoordinates
	UpdateOffsetPan
	UpdateOffsetTilt
	UpdateScannerChase
	UpdateMusicTrigger
	UpdateScannerHasShutterChase
	UpdateFixturesConfig
	UpdatePause
	UpdateMaster
)

// A full step cycle is 39 ticks ie 39 values.
// 13 fade up values, 13 on values and 13 off values.
const StepSize = 39

type Gobo struct {
	Name    string
	Label   string
	Number  int
	Setting int
	Flash   bool
	Color   color.RGBA
}

// Sequence describes sequences.
type Sequence struct {
	Name                        string                      // Sequence name.
	Label                       string                      // Sequence label.
	Description                 string                      // Sequence description.
	Number                      int                         // Sequence number.
	Run                         bool                        // True if this sequence is running.
	Pause                       bool                        // True if this sequence is paused.
	SavedRun                    bool                        // Place to save state when loading.
	Bounce                      bool                        // True if this sequence is bouncing.
	RGBInvert                   bool                        // True if RGB sequence patten is inverted.
	Hidden                      bool                        // Hidden is used to indicate sequence buttons are not visible.
	Type                        string                      // Type of sequnece, current valid values are :- rgb, scanner,  or switch.
	Master                      int                         // Master Brightness
	MasterChanging              bool                        // flag to indicate we are changing brightness.
	Strobe                      bool                        // Strobe is enabled.
	StrobeSpeed                 int                         // Strobe speed.
	Rotate                      int                         // Rotate speed.
	RGBShift                    int                         // RGB shift.
	CurrentSpeed                time.Duration               // Sequence speed represented as a duration.
	Speed                       int                         // Sequence speed represented by a short number.
	MusicTrigger                bool                        // Is this sequence in music trigger mode.
	ChangeMusicTrigger          bool                        // true when we change the state of the music trigger.
	LastMusicTrigger            bool                        // Save copy of music trigger.
	Blackout                    bool                        // Flag to indicate we're in blackout mode.
	SequenceColors              []color.RGBA                // Temporay storage for changing sequence colors.
	StaticSequenceColors        []color.RGBA                // Temporay storage for changing static colors.
	ScannerSteps                []Step                      // Pan & Tilt steps in this  sequence.
	NumberSteps                 int                         // Holds the number of steps this sequence has. Will change if you change size, fade times etc.
	NumberFixtures              int                         // Total Number of fixtures for this sequence.
	EnabledNumberFixtures       int                         // Enabled Number of fixtures for this sequence.
	AutoColor                   bool                        // Sequence is going to automatically change the color.
	AutoPattern                 bool                        // Sequence is going to automatically change the pattern.
	GuiFixtureLabels            []string                    // Storage for the fixture labels. Used for scanner names.
	Pattern                     Pattern                     // Contains fixtures and RGB steps info.
	RGBAvailableColors          []StaticColorButton         // Available colors for the RGB fixtures, also used for static colors.
	RGBAvailablePatterns        []Pattern                   // Available RGB Patterns. Index by pattern number.
	RGBColor                    int                         // The selected RGB fixture color.
	FadeUp                      []int                       // Fade up values.
	FadeOn                      []int                       // Fade on values.
	FadeDown                    []int                       // Fade down values.
	FadeOff                     []int                       // Fade off values.
	RGBFade                     int                         // RGB Fade time
	RGBSize                     int                         // RGB Fade size
	SavedSequenceColors         []color.RGBA                // Used for updating the color in a sequence.
	RecoverSequenceColors       bool                        // Storage for recovering sequence colors, when you come out of automatic color change.
	SaveColors                  bool                        // Indicate we should save colors in this sequence. used for above.
	Chase                       bool                        // Tells sequnece if we're in sequence (chase) or static (static colors) mode.
	SaveChase                   bool                        // Save the state of chase in flood.
	StaticColors                []StaticColorButton         // Used in static color editing
	ClearAllFixtures            bool                        // Clear all fixtures in this sequence.
	LoadNewFixtures             bool                        // Load all fixtures for this sequence.
	LoadPatterns                bool                        // Load RGB Patterns for this sequence.
	Static                      bool                        // We're a static sequence.
	RotateRunning               bool                        // We're issueing rotate commands on Pan and Tilt.
	PlayStaticOnce              bool                        // Play a static scene only once.
	PlayStaticLampsOnce         bool                        // Play a static scene but only on indicator lamps.
	PlaySwitchOnce              bool                        // Play a switch sequence scene only once.
	StopStatic                  bool                        // Direct command to stop static.
	Override                    bool                        // Override a switch.
	PlaySingleSwitch            bool                        // Play a single switch.
	StepSwitch                  bool                        // Step the switch if true.
	FocusSwitch                 bool                        // Focus the switch.
	StaticFadeUpOnce            bool                        // Only Fade up once, used for don't fade during color config operations.
	StaticFadeDownOnce          bool                        // Only Fade down once, used for don't fade during color config operations.
	StaticLampsOn               bool                        // Show the static scene on the lamps, but don't send anything to the DMX universe.
	StartFlood                  bool                        // We're in flood mode.
	StopFlood                   bool                        // We're not in flood mode.
	LastStatic                  bool                        // Last value of static before flood.
	StartStrobe                 bool                        // We're in strobe mode.
	StopStrobe                  bool                        // We're not in strobe mode.
	FloodPlayOnce               bool                        // Play the flood sceme only once.
	FloodSelectedSequence       map[int]bool                // A map that remembers who is in flood mode.
	ScannerAvailableColorsMutex *sync.RWMutex               // Mutex to protect the scanner available colors map from syncronous access.
	ScannerAvailableColors      map[int][]StaticColorButton // Available colors for this scanner.
	ScannerAvailableGobos       map[int][]StaticColorButton // Available gobos for this scanner.
	ScannerAvailablePatterns    map[int]Pattern             // Available patterns for this scanner.
	ScannersAvailable           []StaticColorButton         // Holds a set of red buttons, one for every available fixture.
	SelectedPattern             int                         // The selected pattern.
	ScannerSize                 int                         // The selected scanner size.
	ScannerShift                int                         // Used for shifting scanners patterns apart.
	ScannerGobo                 map[int]int                 // Eight scanners per sequence, each can have their own gobo.
	ScannerChaser               bool                        // Chase the scanner shutters instead of allways being on.
	Reverse                     bool                        // Reverse the sequence, i.e scan in the opposite direction.
	ScannerColor                map[int]int                 // Eight scanners per sequence, each can have their own color.
	ScannerCoordinates          []int                       // Number of scanner coordinates.
	ScannerSelectedCoordinates  int                         // index into scanner coordinates.
	ScannerOffsetPan            int                         // Offset for pan values.
	ScannerOffsetTilt           int                         // Offset for tilt values.
	FixtureState                []FixtureState              // Map of fixtures which are disabled.
	DisableOnce                 map[int]bool                // Map used to play disable only once.
	UpdateSize                  bool                        // Command to update size.
	UpdateShift                 bool                        // Command to update the shift.
	StartPattern                bool                        // Flag to indicate we're going to start the pattern.
	NewPattern                  bool                        // Flag to indicate we are selecting a new pattern.
	UpdateColors                bool                        // Command to update the sequence colors.
	Switches                    []Switch                    // A switch sequence stores its data in here. Indexed by switch number.
	CurrentSwitch               int                         // Play this current switch position.
	Optimisation                bool                        // Flag to decide on calculatePositions Optimisation.
	RGBNumberStepsInFade        int                         // Number of steps in a RGB fade.
	LastSelectedSwitch          int                         // Storage for the last selected switch.
	LastSelectedSequence        int                         // Storage for the last selected sequence, same data held in every sequence.
}

type Function struct {
	Name           string
	SequenceNumber int
	Number         int
	State          bool
	State2         bool
	Position       int
	Flash          bool
	Label          string
}

type Channels struct {
	CommandChannels []chan Command
	ReplyChannels   []chan Sequence
	UpdateChannels  []chan Sequence
	SoundTriggers   []*Trigger
}

type SwitchChannel struct {
	Stop            chan bool
	StopRotate      chan bool
	StopFadeDown    chan bool
	StopFadeUp      chan bool
	KeepRotateAlive chan bool
	CommandChannel  chan Command
}

type Hit struct {
	X int
	Y int
}

type Step struct {
	StepNumber int
	KeyStep    bool
	Fixtures   map[int]Fixture
}

type FixtureCommand struct {
	Stop bool

	Step           int
	NumberSteps    int
	Type           string
	Label          string
	SequenceNumber int
	FixtureState   FixtureState
	LastColor      FixtureColor

	// Common commands.
	Hidden         bool
	Strobe         bool
	StrobeSpeed    int
	Master         int
	MasterChanging bool
	Blackout       bool
	ClearFixture   bool

	StartFlood bool
	StopFlood  bool

	// RGB commands.
	RGBPosition       Position
	RGBStaticOff      bool
	RGBStaticOn       bool
	RGBStaticFadeUp   bool
	RGBStaticColors   []StaticColorButton
	RGBPlayStaticOnce bool
	RGBFade           int

	// Chaser
	RotateRunning bool // The scanner is rotating.

	// Scanner Commands.
	ScannerColor             int
	ScannerPosition          Position
	ScannerChaser            bool
	ScannerAvailableColors   []StaticColorButton
	ScannerGobo              int
	ScannerOffsetPan         int
	ScannerOffsetTilt        int
	ScannerNumberCoordinates int
	ScannerShutterPositions  map[int]Position

	// General Commands
	Rotate int
	Music  int

	// Program or Show Commands.
	Program      int
	ProgramSpeed int

	// Switch Commands
	CurrentSwitch      int
	SwiTch             Switch
	State              State
	CurrentSwitchState int
	Override           Override
}

type Position struct {
	// RGB
	Fixtures map[int]Fixture
}

// A common fixture can have any or some of the
// following, depending if its a light or
// a scanner.
type Fixture struct {
	ID             string
	Number         int
	Name           string
	Label          string
	MasterDimmer   int
	Brightness     int
	ScannerColor   color.RGBA
	BaseColor      color.RGBA
	HasRGBChannels bool
	Color          color.RGBA
	Pan            int
	Tilt           int
	Shutter        int
	Rotate         int
	Music          int
	Gobo           int
	Program        int
	ProgramSpeed   int
	Enabled        bool
	Inverted       bool
	State          int // Last thing we did :- MAKE SAME AGAIN ,FADEUP or FADEDOWN
}

type ButtonPresets struct {
	X int
	Y int
}

type Event struct {
	Fixture   int
	Run       bool
	Stop      bool
	Start     bool
	Fadeup    bool
	Fadedown  bool
	Shift     int
	FadeTime  time.Duration
	LastColor color.RGBA
	Color     color.RGBA
}

type Trigger struct {
	Name    string
	State   bool
	Gain    float32
	Channel chan Command
}

// Define the function keys. These match the launch pad X coordinate.
const (
	Function1_Pattern       = 0 // Set pattern mode.
	Function2_Auto_Color    = 1 // Auto Color change.
	Function3_Auto_Pattern  = 2 // Auto Pattern change
	Function4_Bounce        = 3 // Sequence auto reverses.  doesn't apply in scanner mode.
	Function5_Color         = 4 // Set RGB chase color. or select the scanner color.
	Function6_Static_Gobo   = 5 // Set static color / set scanner gobo.
	Function7_Invert_Chase  = 6 // Invert the RGB colors  / Set scanner chase mode.
	Function8_Music_Trigger = 7 // Music trigger on and off. Both RGB and scanners.
)

func SendCommandToSequence(targetSequence int, command Command, commandChannels []chan Command) {
	if commandChannels != nil {
		commandChannels[targetSequence] <- command
	}
}

func SendCommandToAllSequence(command Command, commandChannels []chan Command) {
	commandChannels[0] <- command
	commandChannels[1] <- command
	commandChannels[2] <- command
	commandChannels[3] <- command
	commandChannels[4] <- command

}

func SendCommandToAllSequenceOfType(sequences []*Sequence, command Command, commandChannels []chan Command, Type string) {
	for index, s := range sequences {
		if s.Type == Type {
			commandChannels[index] <- command
		}
	}
}

func SendCommandToAllSequenceExcept(targetSequence int, command Command, commandChannels []chan Command) {
	for index := range commandChannels {
		if index != targetSequence {
			commandChannels[index] <- command
		}
	}
}

func StopStaticSequence(targetSequence int, commandChannels []chan Command) {

	if debug {
		fmt.Printf("\tStopStaticSequence Number %d\n", targetSequence)
	}

	cmd := Command{
		Action: StopStatic,
	}
	SendCommandToSequence(targetSequence, cmd, commandChannels)
}

func RevealSequence(targetSequence int, commandChannels []chan Command) {

	if debug {
		fmt.Printf("\tRevealSequence Number %d\n", targetSequence)
	}

	cmd := Command{
		Action: Reveal,
	}
	SendCommandToSequence(targetSequence, cmd, commandChannels)
}

func HideSequence(targetSequence int, commandChannels []chan Command) {

	if debug {
		fmt.Printf("\tHideSequence Number %d\n", targetSequence)
	}

	cmd := Command{
		Action: Hide,
	}
	SendCommandToSequence(targetSequence, cmd, commandChannels)
}

func HideAllSequences(commandChannels []chan Command) {

	if debug {
		fmt.Printf("\tHideAllSequences \n")
	}

	cmd := Command{
		Action: Hide,
	}
	SendCommandToAllSequence(cmd, commandChannels)
}

func StartStaticSequence(sequenceNumber int, commandChannels []chan Command) {

	if debug {
		fmt.Printf("\tStartStaticSequence Number %d\n", sequenceNumber)
	}

	cmd := Command{
		Action: Normal,
	}
	SendCommandToSequence(sequenceNumber, cmd, commandChannels)
}

// Colors are selected from a pallete of 8 colors, this function takes 0-9 (repeating 4 time) and
// returns the color array
func GetColorButtonsArray(colorIn int) color.RGBA {

	switch colorIn {
	case 0:
		return colors.Red
	case 1:
		return colors.Orange
	case 2:
		return colors.Yellow
	case 3:
		return colors.Green
	case 4:
		return colors.Cyan
	case 5:
		return colors.Blue
	case 6:
		return colors.Purple
	case 7:
		return colors.Magenta
	case 8:
		return colors.White
	case 9:
		return colors.Black
	case 10:
		return colors.Red
	case 11:
		return colors.Orange
	case 12:
		return colors.Yellow
	case 13:
		return colors.Green
	case 14:
		return colors.Cyan
	case 15:
		return colors.Blue
	case 16:
		return colors.Purple
	case 17:
		return colors.Magenta
	case 18:
		return colors.White
	case 19:
		return colors.Black
	case 20:
		return colors.Red
	case 21:
		return colors.Orange
	case 22:
		return colors.Yellow
	case 23:
		return colors.Green
	case 24:
		return colors.Cyan
	case 25:
		return colors.Blue
	case 26:
		return colors.Purple
	case 27:
		return colors.Magenta
	case 28:
		return colors.White
	case 29:
		return colors.Black
	case 30:
		return colors.Red
	case 31:
		return colors.Orange
	case 32:
		return colors.Yellow
	case 33:
		return colors.Green
	case 34:
		return colors.Cyan
	case 35:
		return colors.Blue
	case 36:
		return colors.Purple
	case 37:
		return colors.Magenta
	case 38:
		return colors.White
	case 39:
		return colors.Black
	case 40:
		return colors.Red
	case 41:
		return colors.Orange
	case 42:
		return colors.Yellow
	case 43:
		return colors.Green
	case 44:
		return colors.Cyan
	case 45:
		return colors.Blue
	case 46:
		return colors.Purple
	case 47:
		return colors.Magenta
	case 48:
		return colors.White
	case 49:
		return colors.Black
	case 50:
		return colors.Red
	case 51:
		return colors.Orange
	case 52:
		return colors.Yellow
	case 53:
		return colors.Green
	case 54:
		return colors.Cyan
	case 55:
		return colors.Blue
	case 56:
		return colors.Purple
	case 57:
		return colors.Magenta
	case 58:
		return colors.White
	case 59:
		return colors.Black
	case 60:
		return colors.Red
	case 61:
		return colors.Orange
	case 62:
		return colors.Yellow
	case 63:
		return colors.Green
	case 64:
		return colors.Cyan
	case 65:
		return colors.Blue
	case 66:
		return colors.Purple
	case 67:
		return colors.Magenta
	case 68:
		return colors.White
	case 69:
		return colors.Black
	}

	return color.RGBA{}
}

func GetColorArrayByNames(names []string) ([]color.RGBA, error) {

	if debug {
		fmt.Printf("GetColorArrayByNames: names are %+v\n", names)
	}

	colors := []color.RGBA{}
	for _, color := range names {
		// Find the color by name from the library of supported colors.
		colorLibrary := GetRGBColorByName(color)
		newColor := colorLibrary

		// Add the color to the chase colors.
		colors = append(colors, newColor)
	}

	if debug {
		fmt.Printf("GetColorArrayByNames: colors are %+v\n", colors)
	}
	return colors, nil
}

// Convert my common.Color RGB into color.RGBA used by the fyne.io GUI library.
func ConvertRGBtoRGBA(alight color.RGBA) color.RGBA {
	RGBAcolor := color.RGBA{}
	RGBAcolor.R = uint8(alight.R)
	RGBAcolor.G = uint8(alight.G)
	RGBAcolor.B = uint8(alight.B)
	RGBAcolor.A = 255
	return RGBAcolor
}

func GetRGBColorByName(colorIn string) color.RGBA {

	if debug {
		fmt.Printf("Looking for color %s\n", colorIn)
	}

	switch colorIn {

	case "Unknown":
		return colors.White

	case "Red":
		return colors.Red

	case "Orange":
		return colors.Orange

	case "Yellow":
		return colors.Yellow

	case "Magenta":
		return colors.Magenta

	case "Green":
		return colors.Green

	case "Cyan":
		return colors.Cyan

	case "Blue":
		return colors.Blue

	case "Purple":
		return colors.Purple

	case "Pink":
		return colors.Pink

	case "White":
		return colors.White

	case "Light Blue":
		return colors.LightBlue

	case "Black":
		return colors.Black

	default:
		return colors.White
	}
}

func GetColorNameByRGB(colorIn color.RGBA) string {
	switch colorIn {
	case colors.LightBlue:
		return "LightBlue"
	case colors.Red:
		return "Red"
	case colors.Orange:
		return "Orange"
	case colors.Yellow:
		return "Yellow"
	case colors.Green:
		return "Green"
	case colors.Cyan:
		return "Cyan"
	case colors.Blue:
		return "Blue"
	case colors.Purple:
		return "Purple"
	case colors.Pink:
		return "Pink"
	case colors.Magenta:
		return "Magenta"

	case colors.Crimson:
		return "Crimson"
	case colors.DarkOrange:
		return "DarkOrange"
	case colors.Gold:
		return "Gold"
	case colors.ForestGreen:
		return "ForestGreen"
	case colors.Aqua:
		return "Aqua"
	case colors.SkyBlue:
		return "SkyBlue"
	case colors.DarkPurple:
		return "DarkPurple"
	case colors.Pink:
		return "Pink"

	case colors.Salmon:
		return "Salmon"
	case colors.LightOrange:
		return "LightOrange"
	case colors.Olive:
		return "Olive"
	case colors.LawnGreen:
		return "LawnGreen"
	case colors.Teal:
		return "Teal"
	case colors.LightBlue:
		return "LightBlue"
	case colors.Violet:
		return "Violet"
	case colors.White:
		return "White"

	case colors.Black:
		return "Black"
	}

	return "White"
}

func HowManyColorsInSteps(steps []Step) (colors []color.RGBA) {

	if debug {
		fmt.Printf("HowManyColorsInSteps \n")
	}
	colorMap := make(map[color.RGBA]bool)
	for _, step := range steps {
		for _, fixture := range step.Fixtures {
			if fixture.Color.R > 0 || fixture.Color.G > 0 || fixture.Color.B > 0 {
				colorMap[fixture.Color] = true
			}
		}
	}

	for color := range colorMap {
		if debug {
			fmt.Printf("add color %+v\n", color)
		}
		colors = append(colors, color)
	}

	return colors
}

func HowManyColorsInPositions(positionsMap map[int]Position) (colors []color.RGBA) {

	colorMap := make(map[color.RGBA]bool)
	for _, position := range positionsMap {
		for _, fixture := range position.Fixtures {
			if fixture.Color.R > 0 || fixture.Color.G > 0 || fixture.Color.B > 0 {
				colorMap[fixture.Color] = true
			}
		}
	}

	for color := range colorMap {
		colors = append(colors, color)
	}

	return colors
}

func HowManyStepColors(steps []Step) (colors []color.RGBA) {

	colorMap := make(map[color.RGBA]bool)
	for _, step := range steps {
		for _, fixture := range step.Fixtures {
			if fixture.Color.R > 0 || fixture.Color.G > 0 || fixture.Color.B > 0 {
				colorMap[fixture.Color] = true
			}
		}
	}

	for color := range colorMap {
		colors = append(colors, color)
	}

	if debug {
		fmt.Printf("HowManyStepColors %d\n", len(colors))
	}

	return colors
}

// Get an upto date copy of the sequence.
func RefreshSequence(selectedSequence int, commandChannels []chan Command, updateChannels []chan Sequence) *Sequence {

	cmd := Command{
		Action: GetUpdatedSequence,
	}

	SendCommandToSequence(selectedSequence, cmd, commandChannels)
	newSequence := <-updateChannels[selectedSequence]
	return &newSequence
}

func ShowStaticButtons(sequence *Sequence, staticFlashing bool, eventsForLaunchpad chan ALight, guiButtons chan ALight) {

	var sequenceNumber int
	if sequence.Number == 4 {
		sequenceNumber = 2
	} else {
		sequenceNumber = sequence.Number
	}

	if debug {
		fmt.Printf("%d: ShowStaticButtons\n", sequenceNumber)
	}

	for fixtureNumber, staticColorButton := range sequence.StaticColors {

		// Only the first 8 colors are used for static color defaults.
		if fixtureNumber > 7 {
			break
		}

		if staticColorButton.Enabled {
			if staticColorButton.Flash || staticFlashing {
				onColor := color.RGBA{R: staticColorButton.Color.R, G: staticColorButton.Color.G, B: staticColorButton.Color.B, A: staticColorButton.Color.A}
				FlashLight(Button{X: fixtureNumber, Y: sequenceNumber}, onColor, colors.Black, eventsForLaunchpad, guiButtons)
			} else {
				LightLamp(Button{X: fixtureNumber, Y: sequenceNumber}, staticColorButton.Color, sequence.Master, eventsForLaunchpad, guiButtons)
			}
		}
	}
}

func ClearSelectedRowOfButtons(selectedSequence int, eventsForLaunchpad chan ALight, guiButtons chan ALight) {
	if debug {
		fmt.Printf("%d: ClearSelectedRowOfButtons\n", selectedSequence)
	}
	// TODO replace with constants for switch and chase sequence numbers.
	if selectedSequence == 4 || selectedSequence == 3 {
		return
	}
	for x := 0; x < 8; x++ {
		LightLamp(Button{X: x, Y: selectedSequence}, colors.Black, 0, eventsForLaunchpad, guiButtons)
		LabelButton(x, selectedSequence, "", guiButtons)
		SetButtonIcons(x, selectedSequence, nil, guiButtons)
	}
}

func ClearLabelsSelectedRowOfButtons(selectedSequence int, guiButtons chan ALight) {
	if selectedSequence == 4 {
		return
	}
	for x := 0; x < 8; x++ {
		LabelButton(x, selectedSequence, "", guiButtons)
	}
}

func ShowRunningStatus(runningState bool, eventsForLaunchpad chan ALight, guiButtons chan ALight) {
	if runningState {
		LightLamp(RUNNING_BUTTON, colors.Green, MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
	} else {
		LightLamp(RUNNING_BUTTON, colors.White, MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
	}
}

func ShowStrobeButtonStatus(state bool, eventsForLaunchpad chan ALight, guiButtons chan ALight) {
	if state {
		FlashLight(STROBE_BUTTON, colors.White, colors.Magenta, eventsForLaunchpad, guiButtons)
		return
	}
	LightLamp(STROBE_BUTTON, colors.White, MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
}

func LabelButton(X int, Y int, label string, guiButtons chan ALight) {
	if debug {
		fmt.Printf("Label Button  X:%d  Y:%d  with %s\n", X, Y, label)
	}
	// Send message to GUI
	event := ALight{
		UpdateLabel: true,
		Button: Button{
			X: X,
			Y: Y + 1,
		},
		Label: label,
	}
	guiButtons <- event
}

// SetButtonIcons sends up to 4 fixture icons for a GUI grid button (Launchpad X: 0..7, Y: 0..3).
func SetButtonIcons(X int, Y int, iconNames []string, guiButtons chan ALight) {
	if guiButtons == nil {
		return
	}
	if Y == GlobalChaserSequenceNumber {
		Y = GlobalScannerSequenceNumber
	}
	if len(iconNames) > 4 {
		iconNames = iconNames[:4]
	}
	guiButtons <- ALight{
		Button:     Button{X: X, Y: Y + 1},
		UpdateIcon: true,
		Icons:      iconNames,
	}
}

// SetButtonIcon sets a single fixture icon (or clears all icons when iconName == "").
func SetButtonIcon(X int, Y int, iconName string, guiButtons chan ALight) {
	if iconName == "" {
		SetButtonIcons(X, Y, nil, guiButtons)
		return
	}
	SetButtonIcons(X, Y, []string{iconName}, guiButtons)
}

// LightOn Turn on a Light.
func LightLamp(button Button, color color.RGBA, brightness int, eventsForLauchpad chan ALight, guiButtons chan ALight) {
	if debug {
		fmt.Printf("LightLamp  X:%d  Y:%d Red %d Green %d Blue %d Brightnes %d\n", button.X, button.Y, color.R, color.G, color.B, brightness)
	}
	// Send message to Novation Launchpad.
	event := ALight{
		Button:     button,
		Brightness: brightness,
		Red:        color.R,
		Green:      color.G,
		Blue:       color.B,
		Flash:      false,
	}
	eventsForLauchpad <- event // Event will be received by pkg/launchpad/launchpad.go ListenAndSendToLaunchPad()

	// Send message to fyne.io GUI.
	event = ALight{
		Button: Button{
			X: button.X,
			Y: button.Y + 1,
		},
		Brightness: brightness,
		Red:        color.R,
		Green:      color.G,
		Blue:       color.B,
		Flash:      false,
	}
	if guiButtons != nil {
		guiButtons <- event // Event will be received by dmxlights.go by pkg/gui/gui.go ListenAndSendToGUI()
	}
}

func UpdateColorDisplay(control ColorDisplayControl, guiButtons chan ALight) {
	if debug {
		fmt.Printf("UpdateColorDisplay: trying to display control %+v\n", control)
	}
	event := ALight{
		ColorDisplay:        true,
		ColorDisplayControl: control,
	}
	guiButtons <- event // Event will be received by dmxlights.go by pkg/gui/gui.go ListenAndSendToGUI()
}

// GetColorList takes an array of colors and creates a ControlDisplayControl object which has the colors selected inside it.
func GetColorList(colors []color.RGBA) ColorDisplayControl {

	if debug {
		fmt.Printf("GetColorList Colors=%+v\n", colors)
	}

	control := ColorDisplayControl{}

	for _, color := range colors {
		found := GetColorNameByRGB(color)
		switch {
		case found == "Red":
			control.Red = true
		case found == "Orange":
			control.Orange = true
		case found == "Yellow":
			control.Yellow = true
		case found == "Green":
			control.Green = true
		case found == "Cyan":
			control.Cyan = true
		case found == "Blue":
			control.Blue = true
		case found == "Purple":
			control.Purple = true
		case found == "Magenta":
			control.Magenta = true

		case found == "Crimson":
			control.Crimson = true
		case found == "DarkOrange":
			control.DarkOrange = true
		case found == "Gold":
			control.Gold = true
		case found == "ForestGreen":
			control.ForestGreen = true
		case found == "Aqua":
			control.Aqua = true
		case found == "SkyBlue":
			control.SkyBlue = true
		case found == "DarkPurple":
			control.DarkPurple = true
		case found == "Pink":
			control.Pink = true

		case found == "Salmon":
			control.Salmon = true
		case found == "LightOrange":
			control.LightOrange = true
		case found == "Olive":
			control.Olive = true
		case found == "LawnGreen":
			control.LawnGreen = true
		case found == "Teal":
			control.Teal = true
		case found == "LightBlue":
			control.LightBlue = true
		case found == "Violet":
			control.Violet = true
		case found == "White":
			control.White = true
		}

	}

	if debug {
		fmt.Printf("GetColorList Control=%+v\n", control)
	}

	return control

}

// GetColorListByNames takes an array of color names and creates a ControlDisplayControl object which has the colors selected inside it.
func GetColorListByNames(colors []string) ColorDisplayControl {

	if debug {
		fmt.Printf("GetColorListByNames Colors=%+v\n", colors)
	}

	control := ColorDisplayControl{}

	for _, color := range colors {

		switch color {
		case "Red":
			control.Red = true
		case "Orange":
			control.Orange = true
		case "Yellow":
			control.Yellow = true
		case "Green":
			control.Green = true
		case "Cyan":
			control.Cyan = true
		case "Blue":
			control.Blue = true
		case "Purple":
			control.Purple = true
		case "Magenta":
			control.Magenta = true

		case "Crimson":
			control.Crimson = true
		case "DarkOrange":
			control.DarkOrange = true
		case "Gold":
			control.Gold = true
		case "ForestGreen":
			control.ForestGreen = true
		case "Aqua":
			control.Aqua = true
		case "SkyBlue":
			control.SkyBlue = true
		case "DarkPurple":
			control.DarkPurple = true
		case "Pink":
			control.Pink = true

		case "Salmon":
			control.Salmon = true
		case "LightOrange":
			control.LightOrange = true
		case "Olive":
			control.Olive = true
		case "LawnGreen":
			control.LawnGreen = true
		case "Teal":
			control.Teal = true
		case "LightBlue":
			control.LightBlue = true
		case "Violet":
			control.Violet = true
		case "White":
			control.White = true
		}

	}

	if debug {
		fmt.Printf("GetColorList Control=%+v\n", control)
	}

	return control

}

func UpdateStatusBar(status string, which string, hide bool, guiButtons chan ALight) {
	// Send message to fyne.io GUI.
	event := ALight{
		UpdateStatus: true,
		Status:       status,
		Which:        which,
		Hidden:       hide,
	}
	guiButtons <- event
}

func ClearBottomStatusBar(guiButtons chan ALight) {
	UpdateStatusBar(" ", "speed", false, guiButtons)
	UpdateStatusBar(" ", "shift", false, guiButtons)
	UpdateStatusBar(" ", "size", false, guiButtons)
	UpdateStatusBar(" ", "fade", false, guiButtons)
}

func FlashLight(button Button, onColor color.RGBA, offColor color.RGBA, eventsForLauchpad chan ALight, guiButtons chan ALight) {

	// Now ask the fixture lamp to flash on the launch pad by sending an event.
	e := ALight{
		Button:     button,
		Brightness: MAX_DMX_BRIGHTNESS,
		Flash:      true,
		OnColor:    onColor,
		OffColor:   offColor,
	}
	eventsForLauchpad <- e // Event will be received by pkg/launchpad/launchpad.go ListenAndSendToLaunchPad()

	// Send message to GUI
	event := ALight{
		Button:     Button{X: button.X, Y: button.Y + 1},
		Brightness: MAX_DMX_BRIGHTNESS,
		Flash:      true,
		OnColor:    onColor,
		OffColor:   offColor,
	}
	guiButtons <- event // Event will be received by dmxlights.go by pkg/gui/gui.go ListenAndSendToGUI()

}

// InvertColor just reverses the DMX values.
func InvertColor(colorIn color.RGBA) (out color.RGBA) {

	out.R = ReverseDmx(colorIn.R)
	out.G = ReverseDmx(colorIn.G)
	out.B = ReverseDmx(colorIn.B)
	out.A = 255

	return out
}

// Takes a DMX value 1-255 and reverses the value.
func ReverseDmx(n uint8) uint8 {
	in := make(map[uint8]uint8, 255)
	var y uint8 = 255
	var x uint8

	for x = 0; x < 255; x++ {

		in[x] = y
		y--
	}
	return in[n]
}

// Defaults the static colors.
// Create 1 row of 8 colors.
func SetDefaultStaticColorButtons() []StaticColorButton {
	return makeColors(1, 8)
}

// Populates the static colors pallete to default values.
// Create 3 rows of 8 colors = 24 colors.
func PopulateStaticColorPallete() []StaticColorButton {
	return makeColors(3, 8)
}

func makeColors(height int, width int) []StaticColorButton {

	// Make an array to hold static colors.
	staticColorsButtons := []StaticColorButton{}

	var selectedColor int

	for Y := 0; Y < height; Y++ {
		for X := 0; X < width; X++ {
			if selectedColor >= 24 {
				break
			}

			staticColorButton := StaticColorButton{}

			colorPicker := GetColor(X, Y)
			staticColorButton.Name = colorPicker.Name
			staticColorButton.Color = colorPicker.Color
			staticColorButton.Enabled = true
			staticColorButton.X = X
			staticColorButton.Y = Y
			staticColorButton.SelectedColor = selectedColor
			selectedColor++

			staticColorsButtons = append(staticColorsButtons, staticColorButton)
		}

	}

	return staticColorsButtons
}

func Reverse(in int) int {
	switch in {
	case 0:
		return 20
	case 1:
		return 15
	case 2:
		return 10
	case 3:
		return 7
	case 4:
		return 6
	case 5:
		return 5
	case 6:
		return 4
	case 7:
		return 3
	case 8:
		return 2
	case 9:
		return 1
	case 10:
		return 0
	default:
		return 20
	}
}

func Reverse12(in int) int {
	switch in {
	case 0:
		return 12
	case 1:
		return 11
	case 2:
		return 10
	case 3:
		return 9
	case 4:
		return 8
	case 5:
		return 7
	case 6:
		return 6
	case 7:
		return 5
	case 8:
		return 4
	case 9:
		return 3
	case 10:
		return 2
	case 11:
		return 1
	case 12:
		return 0
	default:
		return 12
	}
}

// CalculateFadeValues - calculate fade curve values.
func CalculateFadeValues(sequence *Sequence) {
	sequence.FadeUp = GetFadeValues(sequence.RGBNumberStepsInFade, MIN_DMX_BRIGHTNESS, MAX_DMX_BRIGHTNESS, sequence.RGBFade, false)
	sequence.FadeOn = GetFadeOnValues(MAX_DMX_BRIGHTNESS, sequence.RGBSize)
	sequence.FadeDown = GetFadeValues(sequence.RGBNumberStepsInFade, MAX_DMX_BRIGHTNESS, MIN_DMX_BRIGHTNESS, sequence.RGBFade, true)
	sequence.FadeOff = GetFadeOnValues(MIN_DMX_BRIGHTNESS, sequence.RGBSize)
}

// GetFadeValues calculates a slice of faded integer values optimized for DMX ranges (0-255).
//
// Created by: Google AI
// Version: 2.3.0 (Isolated Window Scaling Fix)
func GetFadeValues(noCoordinates int, from int, too int, fade int, reverse bool) []int {
	// Guard edge cases to prevent division by zero or empty outputs
	if noCoordinates <= 0 {
		return nil
	}
	if noCoordinates == 1 {
		if !reverse && MAX_DMX_BRIGHTNESS >= from {
			return []int{from}
		} else if reverse && MAX_DMX_BRIGHTNESS >= from {
			return []int{from}
		}
		return nil
	}

	// Map fade levels to slope exponents using an array lookup
	slopes := [...]float64{0, 1, 1.5, 2, 3, 4, 5, 7, 10, 15, 30}
	var slope float64
	if fade >= 0 && fade < len(slopes) {
		slope = slopes[fade]
	}

	out := make([]int, 0, noCoordinates)
	maxIdx := float64(noCoordinates - 1)
	addedFrom := false

	if !reverse {
		// Target Fix: If a custom sub-ceiling is specified, stretch the curve smoothly
		if too < MAX_DMX_BRIGHTNESS {
			fromF := float64(from)
			delta := float64(too) - fromF
			for i := 0; i < noCoordinates; i++ {
				x := (float64(i) / 2.0) / maxIdx
				y := math.Pow(math.Sin(x*math.Pi), slope)
				dmx := int(fromF + (delta * y) + 0.5)

				if dmx > MAX_DMX_BRIGHTNESS {
					dmx = MAX_DMX_BRIGHTNESS
				}
				if dmx < 0 {
					dmx = 0
				}
				out = append(out, dmx)
			}
			return out
		}

		// --- Original Fade up mode (Untouched for 0-255 sweeps) ---
		for i := 0; i < noCoordinates; i++ {
			x := (float64(i) / 2.0) / maxIdx
			y := math.Pow(math.Sin(x*math.Pi), slope)
			dmx := int(MAX_DMX_BRIGHTNESS * y)

			if dmx > MAX_DMX_BRIGHTNESS {
				dmx = MAX_DMX_BRIGHTNESS
			}

			if dmx < from {
				addedFrom = true
				continue
			}

			if addedFrom && len(out) == 0 {
				out = append(out, from)
			}

			out = append(out, dmx)
		}

		if len(out) == 0 && addedFrom {
			out = append(out, from)
		}

	} else {
		// Target Fix: If fading down to a custom sub-floor, stretch the curve smoothly
		if from < MAX_DMX_BRIGHTNESS || too > 0 {
			fromF := float64(from)
			delta := fromF - float64(too)
			for i := 0; i < noCoordinates; i++ {
				x := (float64(i) / 2.0) / maxIdx
				y := math.Pow(math.Sin(x*math.Pi), slope)
				dmx := int(float64(too) + (delta * (1.0 - y)) + 0.5)

				if dmx > MAX_DMX_BRIGHTNESS {
					dmx = MAX_DMX_BRIGHTNESS
				}
				if dmx < 0 {
					dmx = 0
				}
				out = append(out, dmx)
			}
			return out
		}

		// --- Original Fade down mode (Untouched for 255-0 sweeps) ---
		for i := noCoordinates - 1; i >= 0; i-- {
			x := (float64(i) / 2.0) / maxIdx
			y := math.Pow(math.Sin(x*math.Pi), slope)
			dmx := int(MAX_DMX_BRIGHTNESS * y)

			if dmx > MAX_DMX_BRIGHTNESS {
				dmx = MAX_DMX_BRIGHTNESS
			}

			if dmx > from {
				addedFrom = true
				continue
			}

			if addedFrom && len(out) == 0 {
				out = append(out, from)
			}

			if dmx < too {
				break
			}
			out = append(out, dmx)
		}

		if len(out) == 0 && addedFrom {
			out = append(out, from)
		}
	}

	return out
}

func GetFadeOnValues(brightness int, fadeOnTime int) []int {

	out := []int{}

	var x int

	for x = 0; x < fadeOnTime; x++ {
		out = append(out, brightness)
	}

	return out
}

func FindSensitivity(soundGain float32) int {

	in := fmt.Sprintf("%f", soundGain)

	switch in {
	case "-0.040000":
		return 0
	case "-0.030000":
		return 1
	case "-0.020000":
		return 2
	case "-0.010000":
		return 3
	case "0.000000":
		return 4
	case "0.010000":
		return 5
	case "0.020000":
		return 6
	case "0.030000":
		return 7
	case "0.040000":
		return 8
	case "0.050000":
		return 9
	case "0.060000":
		return 10
	case "0.070000":
		return 11
	case "0.080000":
		return 12
	case "0.090000":
		return 13
	}

	return 99
}

// Used to convert a speed to a millisecond time.
func SetSpeed(commandSpeed int) (Speed time.Duration) {
	if commandSpeed == 0 {
		Speed = 3500
	}
	if commandSpeed == 1 {
		Speed = 3000
	}
	if commandSpeed == 2 {
		Speed = 2500
	}
	if commandSpeed == 3 {
		Speed = 1800
	}
	if commandSpeed == 4 {
		Speed = 1500
	}
	if commandSpeed == 5 {
		Speed = 1000
	}
	if commandSpeed == 6 {
		Speed = 750
	}
	if commandSpeed == 7 {
		Speed = 500
	}
	if commandSpeed == 8 {
		Speed = 250
	}
	if commandSpeed == 9 {
		Speed = 150
	}
	if commandSpeed == 10 {
		Speed = 125
	}
	if commandSpeed == 11 {
		Speed = 100
	}
	if commandSpeed == 12 {
		Speed = 50
	}
	return Speed * time.Millisecond
}

func GetSize(size int) int {

	switch size {
	case 1:
		return 1
	case 2:
		return 5
	case 3:
		return 15
	case 4:
		return 25
	case 5:
		return 35
	case 6:
		return 45
	case 7:
		return 55
	case 8:
		return 65
	case 9:
		return 75
	case 10:
		return 85
	}
	return 0
}

func FormatLabel(label string) string {
	// replace any spaces with new lines.
	// new lines are represented by a dot in code beneath us.
	return strings.Replace(label, " ", ".", -1)
}

func newColorPicker() []ColorPicker {

	colors := []ColorPicker{

		{ID: 0, X: 0, Y: 0, Name: "Red", Code: 0x48, Color: colors.Red},
		{ID: 1, X: 1, Y: 0, Name: "Orange", Code: 0x09, Color: colors.Orange},
		{ID: 2, X: 2, Y: 0, Name: "Yellow", Code: 0x0d, Color: colors.Yellow},
		{ID: 3, X: 3, Y: 0, Name: "Green", Code: 0x4C, Color: colors.Green},
		{ID: 4, X: 4, Y: 0, Name: "Cyan", Code: 0x25, Color: colors.Cyan},
		{ID: 5, X: 5, Y: 0, Name: "Blue", Code: 0x4f, Color: colors.Blue},
		{ID: 6, X: 6, Y: 0, Name: "Purple", Code: 0x32, Color: colors.Purple},
		{ID: 7, X: 7, Y: 0, Name: "Magenta", Code: 0x35, Color: colors.Magenta},

		{ID: 8, X: 0, Y: 1, Name: "Crimson", Code: 0x38, Color: colors.Crimson},
		{ID: 9, X: 1, Y: 1, Name: "Dark Orange", Code: 0x0a, Color: colors.DarkOrange},
		{ID: 10, X: 2, Y: 1, Name: "Gold", Code: 0x61, Color: colors.Gold},
		{ID: 11, X: 3, Y: 1, Name: "Forest Green", Code: 0x1b, Color: colors.ForestGreen},
		{ID: 12, X: 4, Y: 1, Name: "Aqua", Code: 0x20, Color: colors.Aqua},
		{ID: 13, X: 5, Y: 1, Name: "Sky Blue", Code: 0x25, Color: colors.SkyBlue},
		{ID: 14, X: 6, Y: 1, Name: "Dark Purple", Code: 0x32, Color: colors.DarkPurple},
		{ID: 15, X: 7, Y: 1, Name: "Pink", Code: 0x34, Color: colors.Pink},

		{ID: 16, X: 0, Y: 2, Name: "Salmon", Code: 0x6b, Color: colors.Salmon},
		{ID: 17, X: 1, Y: 2, Name: "Light Orange", Code: 0x0c, Color: colors.LightOrange},
		{ID: 18, X: 2, Y: 2, Name: "Olive", Code: 0x10, Color: colors.Olive},
		{ID: 19, X: 3, Y: 2, Name: "Lawn Green", Code: 0x13, Color: colors.LawnGreen},
		{ID: 20, X: 4, Y: 2, Name: "Teal", Code: 0x44, Color: colors.Teal},
		{ID: 21, X: 5, Y: 2, Name: "Light Blue", Code: 0x20, Color: colors.LightBlue},
		{ID: 22, X: 6, Y: 2, Name: "Violet", Code: 0x5e, Color: colors.Violet},
		{ID: 23, X: 7, Y: 2, Name: "White", Code: 0x03, Color: colors.White},
	}

	return colors
}

func GetLaunchPadCodeByRGBColor(selectedColor color.RGBA) byte {

	colors := newColorPicker()
	if debug {
		fmt.Printf("Selected Color %+v\n", selectedColor)
	}
	for _, color := range colors {

		if selectedColor == color.Color {
			if debug {
				fmt.Printf("Color Name %s Code %x\n", color.Name, color.Code)
			}
			return color.Code
		}
	}
	return 0

}

func GetIDfromCoordinates(X int, Y int) int {

	colors := newColorPicker()

	for _, color := range colors {

		if color.X == X && color.Y == Y {
			return color.ID
		}
	}
	return 0
}

func GetColor(X int, Y int) ColorPicker {

	colors := newColorPicker()

	for _, color := range colors {

		if color.X == X && color.Y == Y {
			return color
		}
	}
	return ColorPicker{}
}

func ClearOverrides(override Override) Override {

	override.Shutter = false
	override.SignalOverrideStrobe = false
	override.Strobe = false
	override.StrobeSpeed = override.StartingStrobeSpeed
	override.SignalOverrideSpeed = false
	override.OverrideSpeed = false
	override.Speed = override.StartingSpeed
	override.SignalOverrideProgramSpeed = false
	override.SignalOverrideProgram = false
	override.OverrideProgramSpeed = false
	override.OverrideProgram = false
	override.ProgramSpeed = override.StartingProgramSpeed
	override.SignalOverrideShift = false
	override.OverrideShift = false
	override.Shift = override.StartingShift
	override.SignalOverrideSize = false
	override.OverrideSize = false
	override.Size = override.StartingSize
	override.SignalOverrideFade = false
	override.OverrideFade = false
	override.Fade = override.StartingFade
	override.SignalOverrideRotateSpeed = false
	override.OverrideRotateSpeed = false
	override.Rotate = override.StartingRotateSpeed
	override.SignalOverrideColor = false
	override.OverrideColors = false
	override.Color = override.StartingColor
	override.SignalOverrideGobo = false
	override.OverrideGobo = false
	override.Gobo = override.StartingGobo

	return override
}

// Helper in pkg/common/common.go:
func UpdateButtonPanTilt(X int, Y int, pan uint8, tilt uint8, col color.RGBA, brightness int, guiButtons chan ALight) {
	if guiButtons == nil || X < 0 || X > 7 || Y < 0 || Y > 7 {
		return
	}
	select {
	case guiButtons <- ALight{
		Button:        Button{X: X, Y: Y + 1},
		UpdatePanTilt: true,
		Pan:           pan,
		Tilt:          tilt,
		Red:           col.R,
		Green:         col.G,
		Blue:          col.B,
		Brightness:    brightness,
	}:
	default:
		// Non-blocking drop if UI queue is saturated during rapid sweeps
	}
}

type ChaserBeamState struct {
	Active     bool
	Color      FixtureColor
	Brightness int // 0..255
}

var (
	chaserBeamMu    sync.RWMutex
	chaserBeamState [8]ChaserBeamState
)

func SetChaserBeamState(fixtureNumber int, active bool, col color.RGBA, brightness int) {
	if fixtureNumber < 0 || fixtureNumber >= len(chaserBeamState) {
		return
	}
	chaserBeamMu.Lock()
	chaserBeamState[fixtureNumber] = ChaserBeamState{
		Active: active,
		Color: FixtureColor{
			RGBColor: color.RGBA{R: col.R, G: col.G, B: col.B, A: col.A},
		},
		Brightness: brightness,
	}
	chaserBeamMu.Unlock()
}

func GetChaserBeamState(fixtureNumber int) ChaserBeamState {
	if fixtureNumber < 0 || fixtureNumber >= len(chaserBeamState) {
		return ChaserBeamState{}
	}
	chaserBeamMu.RLock()
	defer chaserBeamMu.RUnlock()
	return chaserBeamState[fixtureNumber]
}

func ClearChaserBeamState() {
	chaserBeamMu.Lock()
	chaserBeamState = [8]ChaserBeamState{}
	chaserBeamMu.Unlock()
}

type ScannerRadarState struct {
	Pan, Tilt      uint8
	GoboIcon       string
	ScannerColor   color.RGBA
	ScannerBright  int
	ChaserActive   bool
	ChaserColor    color.RGBA
	ChaserBright   int
	ChaserGoboIcon string
}

var (
	radarMu    sync.Mutex
	radarState [8]ScannerRadarState
)

func UpdateScannerRadarPositionAndPush(fixtureNumber int, seqNumber int, pan, tilt uint8, col color.RGBA, bright int, goboIcon string, guiButtons chan ALight) {
	if fixtureNumber < 0 || fixtureNumber >= 8 {
		return
	}
	radarMu.Lock()
	radarState[fixtureNumber].Pan = pan
	radarState[fixtureNumber].Tilt = tilt
	radarState[fixtureNumber].GoboIcon = goboIcon
	radarState[fixtureNumber].ScannerColor = col
	radarState[fixtureNumber].ScannerBright = bright
	st := radarState[fixtureNumber]
	radarMu.Unlock()

	pushRadarDot(fixtureNumber, seqNumber, st, guiButtons)
}

func UpdateScannerRadarGoboAndPush(fixtureNumber int, seqNumber int, goboIcon string, guiButtons chan ALight) {
	if fixtureNumber < 0 || fixtureNumber >= 8 {
		return
	}
	radarMu.Lock()
	radarState[fixtureNumber].GoboIcon = goboIcon
	st := radarState[fixtureNumber]
	radarMu.Unlock()

	pushRadarDot(fixtureNumber, seqNumber, st, guiButtons)
}

func UpdateChaserBeamRadarAndPush(fixtureNumber int, scannerSeqNumber int, active bool, col color.RGBA, bright int, goboIcon string, guiButtons chan ALight) {
	if fixtureNumber < 0 || fixtureNumber >= 8 {
		return
	}
	radarMu.Lock()
	radarState[fixtureNumber].ChaserActive = active
	radarState[fixtureNumber].ChaserColor = col
	radarState[fixtureNumber].ChaserBright = bright
	radarState[fixtureNumber].ChaserGoboIcon = goboIcon
	st := radarState[fixtureNumber]
	radarMu.Unlock()

	pushRadarDot(fixtureNumber, scannerSeqNumber, st, guiButtons)
}

func pushRadarDot(fixtureNumber int, seqNumber int, st ScannerRadarState, guiButtons chan ALight) {
	if guiButtons == nil || IsRowPanTiltHidden(seqNumber) {
		return
	}
	col, bright, gobo := st.ScannerColor, st.ScannerBright, st.GoboIcon
	if st.ChaserActive {
		col, bright = st.ChaserColor, st.ChaserBright
		if st.ChaserGoboIcon != "" {
			gobo = st.ChaserGoboIcon
		}
	}
	guiButtons <- ALight{
		Button:        Button{X: fixtureNumber, Y: seqNumber + 1},
		UpdatePanTilt: true,
		Pan:           st.Pan,
		Tilt:          st.Tilt,
		GoboIcon:      gobo,
		Red:           uint8(col.R),
		Green:         uint8(col.G),
		Blue:          uint8(col.B),
		Brightness:    bright,
	}
}

var (
	panTiltHiddenMu sync.RWMutex
	panTiltHidden   [8]bool
)

func IsRowPanTiltHidden(sequenceNumber int) bool {
	if sequenceNumber < 0 || sequenceNumber >= len(panTiltHidden) {
		return false
	}
	panTiltHiddenMu.RLock()
	defer panTiltHiddenMu.RUnlock()
	return panTiltHidden[sequenceNumber]
}

func HideBeamRadar(sequenceNumber int, guiButtons chan ALight) {
	if guiButtons == nil || sequenceNumber < 0 || sequenceNumber > 7 {
		return
	}
	panTiltHiddenMu.Lock()
	panTiltHidden[sequenceNumber] = true
	panTiltHiddenMu.Unlock()

	for x := 0; x < 8; x++ {
		guiButtons <- ALight{
			Button:      Button{X: x, Y: sequenceNumber + 1},
			HidePanTilt: true,
		}
	}
}

func ShowBeamRadar(sequenceNumber int, guiButtons chan ALight) {
	if sequenceNumber < 0 || sequenceNumber >= len(panTiltHidden) {
		return
	}
	panTiltHiddenMu.Lock()
	panTiltHidden[sequenceNumber] = false
	panTiltHiddenMu.Unlock()
}
