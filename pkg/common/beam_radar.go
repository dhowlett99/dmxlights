// Copyright (C) 2022,2023,2024,2025,2026 dhowlett99.
// This is the dmxlights beam radar functions.
// It generates a representation of the scanner position inside a button.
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
// along with this program.  If not, see <http://www.gnu.org/licenses/>.package common

package common

import (
	"image/color"
	"sync"
)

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
	radarMu       sync.RWMutex
	radarState    [MAX_NUMBER_OF_CHANNELS]ScannerRadarState
	panTiltHidden [MAX_NUMBER_OF_CHANNELS]bool
)

func updateRadarState(fixtureNumber int, seqNumber int, guiButtons chan ALight, mutate func(*ScannerRadarState)) {
	if fixtureNumber < 0 || fixtureNumber >= len(radarState) {
		return
	}
	radarMu.Lock()
	mutate(&radarState[fixtureNumber])
	st := radarState[fixtureNumber]
	radarMu.Unlock()

	pushRadarDot(fixtureNumber, seqNumber, st, guiButtons)
}

func UpdateScannerRadarPositionAndPush(fixtureNumber int, seqNumber int, pan, tilt uint8, col color.RGBA, bright int, goboIcon string, guiButtons chan ALight) {
	updateRadarState(fixtureNumber, seqNumber, guiButtons, func(st *ScannerRadarState) {
		st.Pan = pan
		st.Tilt = tilt
		st.GoboIcon = goboIcon
		st.ScannerColor = col
		st.ScannerBright = bright
	})
}

func UpdateScannerRadarGoboAndPush(fixtureNumber int, seqNumber int, goboIcon string, guiButtons chan ALight) {
	updateRadarState(fixtureNumber, seqNumber, guiButtons, func(st *ScannerRadarState) {
		st.GoboIcon = goboIcon
	})
}

func UpdateChaserBeamRadarAndPush(fixtureNumber int, scannerSeqNumber int, active bool, col color.RGBA, bright int, goboIcon string, guiButtons chan ALight) {
	updateRadarState(fixtureNumber, scannerSeqNumber, guiButtons, func(st *ScannerRadarState) {
		st.ChaserActive = active
		st.ChaserColor = col
		st.ChaserBright = bright
		st.ChaserGoboIcon = goboIcon
	})
}

func sendPanTiltLight(x int, seqNumber int, pan, tilt uint8, gobo string, col color.RGBA, bright int, guiButtons chan ALight) {
	if guiButtons == nil {
		return
	}
	select {
	case guiButtons <- ALight{
		Button:        Button{X: x, Y: seqNumber + 1},
		UpdatePanTilt: true,
		Pan:           pan,
		Tilt:          tilt,
		GoboIcon:      gobo,
		Red:           col.R,
		Green:         col.G,
		Blue:          col.B,
		Brightness:    bright,
	}:
	default:
	}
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
	sendPanTiltLight(fixtureNumber, seqNumber, st.Pan, st.Tilt, gobo, col, bright, guiButtons)
}

func IsRowPanTiltHidden(sequenceNumber int) bool {
	if sequenceNumber < 0 || sequenceNumber >= len(panTiltHidden) {
		return false
	}
	radarMu.RLock()
	defer radarMu.RUnlock()
	return panTiltHidden[sequenceNumber]
}

func HideBeamRadar(sequenceNumber int, guiButtons chan ALight) {
	if guiButtons == nil || sequenceNumber < 0 || sequenceNumber >= len(panTiltHidden) {
		return
	}
	radarMu.Lock()
	panTiltHidden[sequenceNumber] = true
	radarMu.Unlock()

	for x := 0; x < len(radarState); x++ {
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
	radarMu.Lock()
	panTiltHidden[sequenceNumber] = false
	radarMu.Unlock()
}
