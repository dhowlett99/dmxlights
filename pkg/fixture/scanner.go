// Copyright (C) 2022,2023,2024,2025 dhowlett99.
// This is the dmxlights scanner fixture code.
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

package fixture

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/dmx"
)

func playScanner(fixtureNumber int, cmd common.FixtureCommand, fixtures *Fixtures, eventsForLaunchpad chan common.ALight, guiButtons chan common.ALight, dmxController *dmx.ControllerConfig, dmxInterfacePresent bool) (lastColor common.FixtureColor) {

	if debug {
		fmt.Printf("Fixture:%d playScanner\n", fixtureNumber)
	}

	// Find the fixture
	fixture := cmd.ScannerPosition.Fixtures[fixtureNumber]

	if fixture.Enabled {

		if debug {
			fmt.Printf("Fixture:%d Play Scanner \n", fixtureNumber)
		}

		// In the case of a scanner, they usually have a shutter and a master dimmer to control the brightness
		// of the lamp. Problem is we can't use the shutter for the control of the overall brightness and the
		// master for the master dimmmer like we do with RGB fixture. The shutter noramlly is more of a switch
		// eg. Open , Closed , Strobe etc. If I want to slow fade through a set of scanners I need to use the
		// brightness for control. Which means I need to combine the master and the control brightness
		// at this stage.
		scannerBrightness := int(math.Round((float64(fixture.Brightness) / 100) * (float64(cmd.Master) / 2.55)))
		// Tell the scanner what to do.
		lastColor = MapFixtures(false, cmd.ScannerChaser, cmd.RotateRunning, cmd.SequenceNumber, fixtureNumber, fixture.ScannerColor, fixture.ScannerColor, fixture.Pan, fixture.Tilt,
			fixture.Shutter, cmd.Rotate, cmd.Program, cmd.ProgramSpeed, cmd.ScannerGobo, cmd.ScannerColor, fixtures, cmd.Blackout, cmd.Master, scannerBrightness, cmd.Music, cmd.Strobe, cmd.StrobeSpeed, dmxController, dmxInterfacePresent)

		// Update the scanner visualiser.
		beamColor := getScannerBeamColor(cmd.SequenceNumber, fixtureNumber, cmd.ScannerColor, fixtures)
		goboIcon := getScannerGoboIcon(cmd.SequenceNumber, fixtureNumber, cmd.ScannerGobo, fixtures)
		common.UpdateChaserBeamRadarAndPush(fixtureNumber, common.GlobalScannerSequenceNumber, true, beamColor, scannerBrightness, goboIcon, guiButtons)

		common.UpdateScannerRadarPositionAndPush(fixtureNumber, cmd.SequenceNumber, uint8(fixture.Pan), uint8(fixture.Tilt), beamColor, scannerBrightness, goboIcon, guiButtons)

		// Scanner is rotating, work out what to do with the launchpad lamps and GUI Pan/Tilt radar dot.
		if !cmd.Hidden {

			// Every quarter turn, display a color on the Launchpad hardware (GUI uses the Pan/Tilt dot instead).
			howOftern := cmd.NumberSteps / 4
			if howOftern != 0 {
				if cmd.Step%howOftern == 0 {
					// We're not in chase mode so use the color generated in the pattern generator.common.
					common.LightLamp(common.Button{X: fixtureNumber, Y: cmd.SequenceNumber}, fixture.Color, cmd.Master, eventsForLaunchpad, nil)
				}
			}

		}
	} else {
		// This scanner is disabled, shut it off.
		lastColor = MapFixtures(false, false, false, cmd.SequenceNumber, fixtureNumber, colors.Black, colors.Black, 0, 0, 0, 0, 0, 0, 0, 0, fixtures, false, 0, 0, 0, false, 0, dmxController, dmxInterfacePresent)
	}

	return lastColor
}

func getScannerBeamColor(sequenceNumber int, fixtureNumber int, scannerColor int, fixturesConfig *Fixtures) color.RGBA {
	if fixturesConfig == nil || scannerColor <= 0 {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}

	for _, f := range fixturesConfig.Fixtures {
		if f.Group != sequenceNumber+1 || f.Number != fixtureNumber+1 {
			continue
		}

		for _, ch := range f.Channels {
			if strings.EqualFold(strings.TrimSpace(ch.Name), "Color") {
				for _, setting := range ch.Settings {
					if setting.Number == scannerColor {
						c := common.GetRGBColorByName(setting.Name)
						return color.RGBA{R: uint8(c.R), G: uint8(c.G), B: uint8(c.B), A: 255}
					}
				}
				return color.RGBA{R: 255, G: 255, B: 255, A: 255}
			}
		}
	}

	return color.RGBA{R: 255, G: 255, B: 255, A: 255}
}

func getScannerGoboIcon(sequenceNumber int, fixtureNumber int, scannerGobo int, fixturesConfig *Fixtures) string {
	if fixturesConfig == nil || scannerGobo <= 0 {
		return ""
	}

	for _, f := range fixturesConfig.Fixtures {
		if f.Group != sequenceNumber+1 || f.Number != fixtureNumber+1 {
			continue
		}

		for _, ch := range f.Channels {
			chName := strings.ToLower(strings.TrimSpace(ch.Name))
			if strings.Contains(chName, "gobo") || strings.Contains(chName, "color") {
				for _, setting := range ch.Settings {
					if setting.Number == scannerGobo && setting.Gobo != "" && setting.Gobo != "None" {
						return setting.Gobo
					}
				}
			}
		}
	}

	return ""
}
