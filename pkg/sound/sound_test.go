// Copyright (C) 2022,2023 dhowlett99.
// This is the dmxlights sound trigger test code.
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

package sound

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/gordonklaus/portaudio"
)

func Test_findLargest(t *testing.T) {

	type args struct {
		values []int
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{
			name: "test1",
			args: args{
				values: []int{119, 7, 0, 0},
			},
			want: 1,
		},
		{
			name: "test2",
			args: args{
				values: []int{12342, 7293, 4930, 3378, 2364, 1661, 1124, 732, 489, 309},
			},
			want: 9,
		},
		{
			name: "all zeros returns index 0",
			args: args{
				values: []int{0, 0, 0, 0},
			},
			want: 0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			soundConfig := SoundConfig{}
			if got := soundConfig.findGain(tt.args.values); got != tt.want {
				t.Errorf("findGain() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSoundConfig_EnableSoundTrigger(t *testing.T) {

	type fields struct {
		deviceName      string
		availableInputs []string
		stream          *portaudio.Stream
		SoundTriggers   []*common.Trigger
		gainSelected    int
		gainCounters    []int
		inputChannels   []*portaudio.HostApiInfo
		stopChannel     chan bool
	}
	type args struct {
		name         string
		channel      chan common.Command
		switchNumber int
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []common.Trigger
		wantErr bool
	}{
		{
			name: "enable first trigger",
			args: args{
				name:         "switch1",
				channel:      nil,
				switchNumber: 1,
			},
			fields: fields{
				SoundTriggers: []*common.Trigger{
					{
						Name:  "sequence0",
						State: true,
					},
					{
						Name:  "sequence1",
						State: true,
					},
					{
						Name:  "sequence2",
						State: true,
					},
					{
						Name:  "switch0",
						State: false,
					},
					{
						Name:  "switch1",
						State: false,
					},
				},
			},
			want: []common.Trigger{
				{Name: "sequence0", State: true, Gain: 0, Channel: nil},
				{Name: "sequence1", State: true, Gain: 0, Channel: nil},
				{Name: "sequence2", State: true, Gain: 0, Channel: nil},
				{Name: "switch0", State: false, Gain: 0, Channel: nil},
				{Name: "switch1", State: true, Gain: 0, Channel: nil},
			},
			wantErr: false,
		},
		{
			name: "missing trigger returns error",
			args: args{
				name: "nonexistent",
			},
			fields: fields{
				SoundTriggers: []*common.Trigger{
					{Name: "sequence0", State: false},
				},
			},
			want: []common.Trigger{
				{Name: "sequence0", State: false, Gain: 0, Channel: nil},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			soundConfig := &SoundConfig{
				deviceName:      tt.fields.deviceName,
				availableInputs: tt.fields.availableInputs,
				SoundTriggers:   tt.fields.SoundTriggers,
				gainSelected:    tt.fields.gainSelected,
				gainCounters:    tt.fields.gainCounters,
				stopChannel:     tt.fields.stopChannel,
			}

			err := soundConfig.EnableSoundTrigger(tt.args.name)
			if (err != nil) != tt.wantErr {
				t.Errorf("EnableSoundTrigger() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Resolve the pointers.
			triggers := []common.Trigger{}
			for _, trigger := range soundConfig.SoundTriggers {
				triggers = append(triggers, *trigger)
			}

			if !reflect.DeepEqual(triggers, tt.want) {
				t.Errorf("SoundConfig.EnableSoundTrigger() got = %+v, want %+v", triggers, tt.want)
			}
		})
	}
}

func TestSoundConfig_DisableSoundTrigger(t *testing.T) {

	type fields struct {
		deviceName      string
		availableInputs []string
		stream          *portaudio.Stream
		SoundTriggers   []*common.Trigger
		gainSelected    int
		gainCounters    []int
		inputChannels   []*portaudio.HostApiInfo
		stopChannel     chan bool
	}
	type args struct {
		name string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    []common.Trigger
		wantErr bool
	}{
		{
			name: "disable switch1 trigger",
			args: args{
				name: "switch1",
			},
			fields: fields{
				SoundTriggers: []*common.Trigger{
					{
						Name:  "sequence0",
						State: true,
					},
					{
						Name:  "sequence1",
						State: true,
					},
					{
						Name:  "sequence2",
						State: true,
					},
					{
						Name:  "switch0",
						State: false,
					},
					{
						Name:  "switch1",
						State: true,
					},
				},
			},
			want: []common.Trigger{
				{Name: "sequence0", State: true, Gain: 0},
				{Name: "sequence1", State: true, Gain: 0},
				{Name: "sequence2", State: true, Gain: 0},
				{Name: "switch0", State: false, Gain: 0},
				{Name: "switch1", State: false, Gain: 0},
			},
			wantErr: false,
		},
		{
			name: "missing trigger returns error",
			args: args{
				name: "nonexistent",
			},
			fields: fields{
				SoundTriggers: []*common.Trigger{
					{Name: "sequence0", State: true},
				},
			},
			want: []common.Trigger{
				{Name: "sequence0", State: true, Gain: 0},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			soundConfig := &SoundConfig{
				deviceName:      tt.fields.deviceName,
				availableInputs: tt.fields.availableInputs,
				SoundTriggers:   tt.fields.SoundTriggers,
				gainSelected:    tt.fields.gainSelected,
				gainCounters:    tt.fields.gainCounters,
				stopChannel:     tt.fields.stopChannel,
			}

			err := soundConfig.DisableSoundTrigger(tt.args.name)
			if (err != nil) != tt.wantErr {
				t.Errorf("DisableSoundTrigger() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Resolve the pointers.
			triggers := []common.Trigger{}
			for _, trigger := range soundConfig.SoundTriggers {
				triggers = append(triggers, *trigger)
			}

			if !reflect.DeepEqual(triggers, tt.want) {
				t.Errorf("SoundConfig.DisableSoundTrigger() got = %+v, want %+v", triggers, tt.want)
			}
		})
	}
}

func TestSoundConfig_GetSoundTriggerState(t *testing.T) {
	sc := &SoundConfig{
		SoundTriggers: []*common.Trigger{
			{Name: "sequence0", State: true},
			{Name: "switch0", State: false},
		},
	}

	if !sc.GetSoundTriggerState("sequence0") {
		t.Errorf("expected sequence0 state to be true")
	}
	if sc.GetSoundTriggerState("switch0") {
		t.Errorf("expected switch0 state to be false")
	}
	if sc.GetSoundTriggerState("unknown") {
		t.Errorf("expected unknown trigger state to be false")
	}
}

func TestSoundConfig_DeviceGetters(t *testing.T) {
	inputs := []string{"Built-in Microphone", "USB Audio Interface"}
	sc := &SoundConfig{
		deviceName:      "Built-in Microphone",
		availableInputs: inputs,
	}

	if got := sc.GetDeviceName(); got != "Built-in Microphone" {
		t.Errorf("GetDeviceName() = %q, want %q", got, "Built-in Microphone")
	}
	if got := sc.GetSoundConfig(); !reflect.DeepEqual(got, inputs) {
		t.Errorf("GetSoundConfig() = %v, want %v", got, inputs)
	}
}

func TestSoundConfig_reportLevels(t *testing.T) {
	// Save and restore package-level gainCounters.
	orig := append([]int(nil), gainCounters...)
	defer func() {
		copy(gainCounters, orig)
	}()

	for i := range gainCounters {
		gainCounters[i] = 0
	}

	sc := &SoundConfig{}

	// Below gain[0] (0.11): no counters incremented.
	sc.reportLevels(0.05)
	for i, c := range gainCounters {
		if c != 0 {
			t.Errorf("after level 0.05, gainCounters[%d] = %d, want 0", i, c)
		}
	}

	// Between gain[2] (0.13) and gain[3] (0.14): buckets 0, 1, 2 increment.
	sc.reportLevels(0.135)
	wantMid := []int{1, 1, 1, 0, 0, 0, 0, 0, 0, 0}
	if !reflect.DeepEqual(gainCounters, wantMid) {
		t.Errorf("after level 0.135, gainCounters = %v, want %v", gainCounters, wantMid)
	}

	// Above gain[9] (0.20): all 10 buckets increment.
	sc.reportLevels(0.25)
	wantHigh := []int{2, 2, 2, 1, 1, 1, 1, 1, 1, 1}
	if !reflect.DeepEqual(gainCounters, wantHigh) {
		t.Errorf("after level 0.25, gainCounters = %v, want %v", gainCounters, wantHigh)
	}
}

func TestSoundConfig_filter(t *testing.T) {
	sc := &SoundConfig{}
	got := sc.filter(800)

	// Expected alpha for 800 Hz cutoff at 44100 Hz sample rate: dt / (RC + dt) ~= 0.10233
	want := float32(0.10233)
	if math.Abs(float64(got-want)) > 0.0005 {
		t.Errorf("filter(800) = %v, want ~%v", got, want)
	}
}

func TestSoundConfig_AutomaticGainControl(t *testing.T) {
	origCounters := append([]int(nil), gainCounters...)
	origSelected := gainSelected
	defer func() {
		copy(gainCounters, origCounters)
		gainSelected = origSelected
	}()

	for i := range gainCounters {
		gainCounters[i] = 0
	}
	gainSelected = 0

	sc := &SoundConfig{
		stopChannel: make(chan bool, 1),
	}

	// Simulate incoming audio peaks: 3 hits above 0.11 (bucket 0) and 1 peak at 0.145 (buckets 0..3).
	sc.reportLevels(0.115)
	sc.reportLevels(0.115)
	sc.reportLevels(0.145)

	// Start the AGC background loop and wait just past its 3-second tick.
	go sc.gainChecker()
	defer sc.StopSoundConfig()

	time.Sleep(3150 * time.Millisecond)

	// Bucket 3 (threshold 0.14) had the lowest non-zero count (1), so gainSelected should become 3.
	if gainSelected != 3 {
		t.Errorf("gainSelected = %d, want 3", gainSelected)
	}

	// All gainCounters should be reset to 0 after the AGC cycle.
	for i, c := range gainCounters {
		if c != 0 {
			t.Errorf("gainCounters[%d] = %d after AGC tick, want 0", i, c)
		}
	}
}
