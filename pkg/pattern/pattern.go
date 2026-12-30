// Copyright (C) 2022,2023,2024 dhowlett99.
// This is the dmxlights pattern generator it is attached to a fixture and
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

package pattern

import (
	"fmt"
	"image/color"
	"math"

	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
)

const debug = false

const (
	full = 255
)

func clampDMX(v int) int {
	if v < common.MIN_DMX_BRIGHTNESS {
		return common.MIN_DMX_BRIGHTNESS
	}
	if v > common.MAX_DMX_BRIGHTNESS {
		return common.MAX_DMX_BRIGHTNESS
	}
	return v
}

func MakeSingleFixtureChase(colors []color.RGBA) common.Pattern {

	if debug {
		fmt.Printf("MakeSingleFixtureChase with colors %+v\n", colors)
	}

	steps := []common.Step{}
	for _, color := range colors {
		fixture := common.Fixture{
			MasterDimmer: full,
			Enabled:      true,
			Color:        color,
		}
		fixtures := make(map[int]common.Fixture)
		// Create identical four fixtures
		fixtures[0] = fixture
		fixtures[1] = fixture
		fixtures[2] = fixture
		fixtures[3] = fixture
		step := common.Step{
			Fixtures: fixtures,
		}
		steps = append(steps, step)
	}

	single := common.Pattern{
		Name:   "Single",
		Number: 0,
		Label:  "Single.Chase",
		Steps:  steps,
	}
	return single
}

func MakePatterns(numberFixtures int) []common.Pattern {

	if debug {
		fmt.Printf("MakePatterns for %d fixtures\n", numberFixtures)
	}

	Patterns := make([]common.Pattern, 8)

	// Generate Patterns.
	Patterns[0] = generateChasePattern(numberFixtures)
	Patterns[1] = generateFlashPattern(numberFixtures)
	Patterns[2] = generateRgbChasePattern(numberFixtures)
	Patterns[3] = generatePairsPattern(numberFixtures)
	Patterns[4] = generateInwardChasePattern(numberFixtures)
	Patterns[5] = generateColorChasePattern(numberFixtures)
	Patterns[6] = generateMultiColorChasePattern(8)
	Patterns[7] = generateVuChasePattern(numberFixtures)

	return Patterns

}

// Storage for scanner values.
type scanner struct {
	values []int
}

// GenerateScannerPattern takes an array of Coordinates and turns them into a pattern
// which is the starting point for all scanner sequence steps.
func GenerateScannerPattern(Coordinates []Coordinate, NumberFixtures int, requestedShift int, chase bool, scannerState []common.FixtureState) common.Pattern {

	const maxScannerSlots = 8
	if NumberFixtures > maxScannerSlots {
		NumberFixtures = maxScannerSlots
	}

	NumberCoordinates := len(Coordinates)
	if NumberCoordinates == 0 {
		return common.Pattern{}
	}

	if debug {
		fmt.Printf("Number Fixtures %d\n", NumberFixtures)
		fmt.Printf("Number Coordinates %d\n", NumberCoordinates)
	}

	// Storage space for the fixtures
	scanners := []scanner{}

	// First generate the values for all posible fixtures ie assune 8 scanner, split into two pieces.
	// This because we can only shift by four quaters of the scan.
	// First four,
	for fixture := 0; fixture < 4; fixture++ {

		// new scanner
		s := scanner{}

		actualShift := (NumberCoordinates / 4) * requestedShift

		shift := fixture * actualShift

		if shift == NumberCoordinates {
			shift = 0
		}

		if shift == NumberCoordinates+NumberCoordinates/2 {
			shift = NumberCoordinates / 2
		}

		if shift == (NumberCoordinates*2)+(NumberCoordinates/4) {
			shift = NumberCoordinates / 4
		}
		for Coordinate := shift; Coordinate < NumberCoordinates; Coordinate++ {
			s.values = append(s.values, Coordinate)
		}
		for Coordinate := 0; Coordinate < shift; Coordinate++ {
			s.values = append(s.values, Coordinate)
		}

		// append the scanner to the list of scanners.
		scanners = append(scanners, s)
	}

	// Second four.
	// But the same four quaters as the first pass.
	for fixture := 0; fixture < 4; fixture++ {

		// new scanner
		s := scanner{}

		actualShift := (NumberCoordinates / 4) * requestedShift

		shift := fixture * actualShift

		if shift == NumberCoordinates {
			shift = 0
		}

		if shift == NumberCoordinates+NumberCoordinates/2 {
			shift = NumberCoordinates / 2
		}

		if shift == (NumberCoordinates*2)+(NumberCoordinates/4) {
			shift = NumberCoordinates / 4
		}
		for Coordinate := shift; Coordinate < NumberCoordinates; Coordinate++ {
			s.values = append(s.values, Coordinate)
		}
		for Coordinate := 0; Coordinate < shift; Coordinate++ {
			s.values = append(s.values, Coordinate)
		}

		// append the scanner to the list of scanners.
		scanners = append(scanners, s)
	}

	if debug {
		for scannerNumber, scanner := range scanners {
			fmt.Printf("%dscanner %+v\n", scannerNumber, scanner)
		}
	}

	// Last phase is to create the actaual steps for the pattern.

	// First create the actual pattern.
	pattern := common.Pattern{}
	// And then the array for the steps.
	steps := []common.Step{}

	// Now create the steps in the pattern.
	// Now using the actual number of scanners.
	for stepNumber := 0; stepNumber < NumberCoordinates; stepNumber++ {

		// Make space for the fixtures.
		fixtures := make(map[int]common.Fixture)

		// Now add the fixtures.
		for fixture := 0; fixture < NumberFixtures; fixture++ {

			newFixture := common.Fixture{
				MasterDimmer: full,
				Enabled:      true,
				Brightness:   full,
				Shutter:      full,
				// Apply a color to represent each position in the pattern.
				Color:        common.GetColorButtonsArray(scanners[fixture].values[stepNumber]),
				Pan:          Coordinates[scanners[fixture].values[stepNumber]].Pan,
				Tilt:         Coordinates[scanners[fixture].values[stepNumber]].Tilt,
				ScannerColor: colors.White, // White
				Gobo:         0,            // First gobo is usually open,
				// TODO find correct gobo and shutter values from the config.
			}
			fixtures[fixture] = newFixture
		}

		newStep := common.Step{
			Fixtures: fixtures,
		}
		steps = append(steps, newStep)
		pattern.Steps = steps
	}

	return pattern
}

type Coordinate struct {
	Tilt int
	Pan  int
}

func GetNumberEnabledScanners(scannerState []common.FixtureState, numberOfFixtures int) int {

	var getNumberEnabledScanners int
	for fixture := 0; fixture < numberOfFixtures; fixture++ {
		if scannerState[fixture].Enabled {
			getNumberEnabledScanners++
		}
	}
	if debug {
		fmt.Printf("getNumberEnabledScanners %d\n", getNumberEnabledScanners)
	}
	return getNumberEnabledScanners
}

func makeEnabledScannerList(scannerState map[int]common.FixtureState, NumberCoordinates int, numberEnabledScanners, numberScanners int) []int {

	enabledScannerList := []int{}

	size := findStepSize(NumberCoordinates, numberEnabledScanners)

	for fixture := 0; fixture < numberScanners; fixture++ {
		if scannerState[fixture].Enabled {
			for s := 0; s < size; s++ {
				enabledScannerList = append(enabledScannerList, fixture)
			}
		}
	}

	if debug {
		fmt.Printf("makeEnabledScannerList %d\n", enabledScannerList)
	}
	return enabledScannerList
}

func findStepSize(NumberCoordinates int, numberEnabledScanners int) int {
	if numberEnabledScanners <= 0 {
		return 0
	}

	actualNumberCoodinates := float64(NumberCoordinates)
	acutalnumberEnabledScanners := float64(numberEnabledScanners)

	return int(math.Round(actualNumberCoodinates / acutalnumberEnabledScanners))
}

func CircleGenerator(radius int, NumberCoordinates int, posX float64, posY float64) (out []Coordinate) {
	if NumberCoordinates <= 0 {
		return out
	}
	for i := range NumberCoordinates {
		theta := float64(i) * 360.0 / float64(NumberCoordinates)
		n := Coordinate{}
		n.Tilt, n.Pan = circleXY(float64(radius), theta, posX, posY)
		out = append(out, n)
	}
	if debug {
		for _, cood := range out {
			fmt.Printf("%d,%d\n", cood.Pan, cood.Tilt)
		}
	}

	return out
}

// ScanGeneratorSweep creates a smooth, continuous pendulum arc sweep across Pan
// with a subtle vertical Tilt dip, looping seamlessly back to its start point.
func ScanGeneratorSweep(size float64, numberCoordinates float64, posX float64, posY float64) (out []Coordinate) {
	count := int(numberCoordinates)
	if count <= 0 {
		return out
	}

	ampX := size
	if ampX > float64(common.SCANNER_MID_POINT) {
		ampX = float64(common.SCANNER_MID_POINT)
	}
	// Subtle vertical arc (25% of horizontal sweep amplitude) so the beam dips at the center.
	ampY := ampX * 0.25

	for i := range count {
		theta := (float64(i) / float64(count)) * 2 * math.Pi
		pan := posY - ampX*math.Cos(theta)
		tilt := posX + ampY*math.Cos(2*theta)

		out = append(out, Coordinate{
			Pan:  clampDMX(int(math.Round(pan))),
			Tilt: clampDMX(int(math.Round(tilt))),
		})
	}
	return out
}

// ScanGeneratorFigure8 generates a continuous figure-8 sweep centered at (posX=Tilt, posY=Pan).
func ScanGeneratorFigure8(radius int, numberCoordinates int, posX float64, posY float64) (out []Coordinate) {
	if numberCoordinates <= 0 {
		return out
	}
	r := float64(radius)
	for i := range numberCoordinates {
		theta := (float64(i) / float64(numberCoordinates)) * 2 * math.Pi
		pan := posY + r*math.Sin(theta)
		tilt := posX + (r*0.5)*math.Sin(2*theta)

		out = append(out, Coordinate{
			Pan:  clampDMX(int(math.Round(pan))),
			Tilt: clampDMX(int(math.Round(tilt))),
		})
	}
	return out
}

// ScanGeneratorDiamond generates a 4-corner diamond path centered at (posX=Tilt, posY=Pan).
func ScanGeneratorDiamond(size float64, numberCoordinates float64, posX float64, posY float64) (out []Coordinate) {
	count := int(numberCoordinates)
	if count <= 0 {
		return out
	}

	r := size
	if r > float64(common.SCANNER_MID_POINT) {
		r = float64(common.SCANNER_MID_POINT)
	}

	// Top, Right, Bottom, Left vertices (Pan, Tilt).
	vertices := [4][2]float64{
		{posY, posX - r},
		{posY + r, posX},
		{posY, posX + r},
		{posY - r, posX},
	}

	for i := range count {
		pos := (float64(i) / float64(count)) * 4.0
		edge := int(pos) % 4
		t := pos - math.Floor(pos)

		start := vertices[edge]
		end := vertices[(edge+1)%4]

		pan := start[0] + (end[0]-start[0])*t
		tilt := start[1] + (end[1]-start[1])*t

		out = append(out, Coordinate{
			Pan:  clampDMX(int(math.Round(pan))),
			Tilt: clampDMX(int(math.Round(tilt))),
		})
	}
	return out
}

// posY runs from 0 to 255 and starts in the centre at 127.
// The goal here is to return the start and stop values for the scanner pattern generators
// so that we can pan the pattern from left to right.
func findStart(posY int, maxDMX int) (start float64, stop float64) {

	if posY == common.CENTER_DMX_BRIGHTNESS {
		start = 0
		stop = common.MAX_DMX_BRIGHTNESS
		return start, stop
	}
	if posY < common.CENTER_DMX_BRIGHTNESS {
		in := []int{posY}
		out := scaleBetween(in, 1, maxDMX, 0, maxDMX)
		start = common.MIN_DMX_BRIGHTNESS
		stop = float64(out[0]) * 2
	}
	if posY > common.CENTER_DMX_BRIGHTNESS {
		in := []int{posY / 2}
		out := scaleBetween(in, 0, maxDMX-1, 0, maxDMX)
		start = float64(out[0]) * 2
		stop = common.MAX_DMX_BRIGHTNESS
	}
	return start, stop
}

func scaleBetween(unscaledNum []int, minAllowed int, maxAllowed int, min int, max int) (out []int) {
	if max == min {
		for range unscaledNum {
			out = append(out, minAllowed)
		}
		return out
	}
	for _, number := range unscaledNum {
		arg := (maxAllowed-minAllowed)*(number-min)/(max-min) + minAllowed
		out = append(out, arg)
	}
	return out
}

func ScanGenerateSawTooth(size float64, frequency float64, numberCoordinates float64, posX float64, posY float64) (out []Coordinate) {

	var y float64
	var x float64

	size = size * 2
	if size > common.MAX_DMX_BRIGHTNESS {
		size = common.MAX_DMX_BRIGHTNESS
	}

	lift := (common.MAX_DMX_BRIGHTNESS - size) / 2

	start, stop := findStart(int(posY), 127)

	for y = start; y < stop; y += float64(255 / numberCoordinates) {
		n := Coordinate{}
		x = traingle(y, size, frequency)
		n.Tilt = clampDMX(int(x) + int(lift) - 127 + int(posX))
		n.Pan = clampDMX(int(y))
		out = append(out, n)
	}
	return out
}

// traingle creates a symmetrical triangle
func traingle(y float64, size float64, freq float64) float64 {
	arg := math.Round(y/freq) - (y / freq)
	x := size * 2 * math.Abs(arg)
	return x
}

func ScanGeneratorUpDown(size float64, NumberCoordinates float64, posX float64, posY float64) (out []Coordinate) {
	pan := posY
	size = size * 2

	if size > 255 {
		size = 255
	}

	lift := (common.MAX_DMX_BRIGHTNESS - size) / 2
	count := int(NumberCoordinates)
	if count <= 0 {
		return out
	}

	for i := range count {
		tilt := float64(i) * (size / float64(count))
		n := Coordinate{}
		n.Tilt = clampDMX(int(tilt) + int(lift) - 127 + int(posX))
		n.Pan = clampDMX(int(pan))
		out = append(out, n)
	}
	return out
}

func ScanGeneratorLeftRight(size float64, NumberCoordinates float64, posX float64, posY float64) (out []Coordinate) {
	tilt := posX
	size = size * 2

	if size > 255 {
		size = 255
	}

	lift := (common.MAX_DMX_BRIGHTNESS - size) / 2
	count := int(NumberCoordinates)
	if count <= 0 {
		return out
	}

	for i := range count {
		pan := float64(i) * (size / float64(count))
		n := Coordinate{}
		n.Tilt = clampDMX(int(tilt))
		n.Pan = clampDMX(int(pan) + int(lift) - 127 + int(posY))
		out = append(out, n)
	}
	return out
}

func circleXY(radius float64, theta float64, posX float64, posY float64) (int, int) {
	// Convert angle to radians
	theta = (theta - 90) * math.Pi / 180
	// Adding the raduis always positions the circle so no we don't get any negitive numbers.
	x := clampDMX(int(radius*math.Cos(theta) + posX))
	y := clampDMX(int(-radius*math.Sin(theta) + posY))
	return x, y
}
