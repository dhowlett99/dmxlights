// Copyright (C) 2022,2023,2024 dhowlett99.
// This is the dmxlights main sequencers calculate position front end functions.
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

package sequence

import (
	"fmt"

	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/position"
)

func calculatePositions(sequence *common.Sequence, steps []common.Step) (map[int]common.Position, map[int]map[int]common.Position) {

	if debug {
		fmt.Printf("calculatePositions() \n")
	}

	// Setup vars.
	rgbPositions := make(map[int]common.Position)
	scannerPositions := make(map[int]map[int]common.Position, sequence.NumberFixtures)

	// Calculate positions from steps.
	if sequence.Type == "scanner" {
		scannerPositions = calculateScannerPositions(sequence, steps)
	}
	// Calculate RGB positions.
	if sequence.Type == "rgb" {
		rgbPositions = calculateRGBPositions(sequence, steps)
	}

	return rgbPositions, scannerPositions
}

func calculateRGBPositions(sequence *common.Sequence, steps []common.Step) map[int]common.Position {

	if debug {
		fmt.Printf("calculateRGBPositions: \n")
	}

	// Calculate fade curve values.
	common.CalculateFadeValues(sequence)
	// Calulate positions for each RGB fixture.
	sequence.Optimisation = true
	var numberSteps int
	fadeColors, totalNumberOfSteps := position.CalculatePositions(steps, *sequence, common.IS_RGB)
	rgbPositions, numberSteps := position.AssemblePositions(fadeColors, sequence.NumberFixtures, totalNumberOfSteps, sequence.FixtureState, sequence.Optimisation)
	sequence.NumberSteps = numberSteps

	return rgbPositions
}

func calculateScannerPositions(sequence *common.Sequence, steps []common.Step) map[int]map[int]common.Position {

	if debug {
		fmt.Printf("calculateScannerPositions: \n")
	}

	if debug {
		fmt.Printf("Scanner Steps\n")
		for stepNumber, step := range sequence.ScannerSteps {
			fmt.Printf("Scanner Steps %+v\n", stepNumber)
			for _, fixture := range step.Fixtures {
				fmt.Printf("Fixture %+v\n", fixture)
			}
		}
	}

	scannerPositions := make(map[int]map[int]common.Position, sequence.NumberFixtures)

	for fixture := 0; fixture < sequence.NumberFixtures; fixture++ {
		seq := *sequence
		seq.FadeUp = []int{255}
		seq.FadeDown = []int{0}
		seq.Optimisation = true
		seq.Reverse = sequence.Reverse != sequence.FixtureState[fixture].ScannerPatternReversed

		fadeColors, totalNumberOfSteps := position.CalculatePositions(steps, seq, common.IS_SCANNER)
		positions, numberSteps := position.AssemblePositions(fadeColors, seq.NumberFixtures, totalNumberOfSteps, seq.FixtureState, seq.Optimisation)
		sequence.NumberSteps = numberSteps

		scannerPositions[fixture] = make(map[int]common.Position, 9)
		for positionNumber, pos := range positions {
			scannerPositions[fixture][positionNumber] = pos
		}
	}

	return scannerPositions
}
