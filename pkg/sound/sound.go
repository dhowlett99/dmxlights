// Copyright (C) 2022,2023 dhowlett99.
// This is the dmxlights sound trigger system.
// Implemented directly using Apple CoreAudio / AudioToolbox.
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

/*
#cgo darwin LDFLAGS: -framework AudioToolbox -framework CoreAudio -framework CoreFoundation

#include <AudioToolbox/AudioToolbox.h>
#include <stdlib.h>

AudioQueueRef createCoreAudioInputQueue(double sampleRate, UInt32 framesPerBuffer, const char *deviceUID, uintptr_t handle, OSStatus *outStatus);
OSStatus startCoreAudioQueue(AudioQueueRef queue);
void stopAndDisposeCoreAudioQueue(AudioQueueRef queue);
char *listCoreAudioInputDevices(void);
*/
import "C"

import (
	"fmt"
	"runtime/cgo"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/dhowlett99/dmxlights/pkg/colors"
	"github.com/dhowlett99/dmxlights/pkg/common"
)

const debug = false

const sampleRate = 44100

var gainSelected = 4
var gainCounters = make([]int, 10)

type SoundConfig struct {
	deviceName      string
	availableInputs []string
	deviceUIDs      map[string]string
	queue           C.AudioQueueRef
	audioCh         chan []float32
	handle          cgo.Handle
	mu              sync.Mutex
	SoundTriggers   []*common.Trigger
	gainSelected    int
	gainCounters    []int
	stopChannel     chan bool
}

//export goAudioInputCallback
func goAudioInputCallback(handle C.uintptr_t, samples *C.float, count C.int) {
	if count <= 0 || samples == nil {
		return
	}
	h := cgo.Handle(handle)
	sc, ok := h.Value().(*SoundConfig)
	if !ok || sc == nil || sc.audioCh == nil {
		return
	}

	n := int(count)
	cSlice := unsafe.Slice((*float32)(unsafe.Pointer(samples)), n)
	buf := make([]float32, n)
	copy(buf, cSlice)

	select {
	case sc.audioCh <- buf:
	default:
		// Drop buffer if consumer is momentarily busy rather than stalling CoreAudio thread.
	}
}

func NewSoundTrigger(channels common.Channels, guiButtons chan common.ALight, eventsForLaunchpad chan common.ALight) *SoundConfig {

	soundConfig := SoundConfig{}
	soundConfig.stopChannel = make(chan bool)
	soundConfig.gainSelected = gainSelected
	soundConfig.gainCounters = gainCounters
	soundConfig.SoundTriggers = channels.SoundTriggers
	soundConfig.deviceUIDs = make(map[string]string)

	soundConfig.getAvailableInputs()

	defaultDevice := "Built-in Microphone"
	if len(soundConfig.availableInputs) > 0 {
		defaultDevice = soundConfig.availableInputs[0]
	}
	soundConfig.StartSoundConfig(defaultDevice, guiButtons, eventsForLaunchpad)

	return &soundConfig

}

func (soundConfig *SoundConfig) StartSoundConfig(deviceName string, guiButtons chan common.ALight, eventsForLaunchpad chan common.ALight) {

	if debug {
		fmt.Printf("Starting CoreAudio Sound System\n")
	}

	soundConfig.mu.Lock()
	soundConfig.deviceName = deviceName
	soundConfig.audioCh = make(chan []float32, 16)
	soundConfig.handle = cgo.NewHandle(soundConfig)
	uid := soundConfig.deviceUIDs[deviceName]
	handle := soundConfig.handle
	audioCh := soundConfig.audioCh
	stopCh := soundConfig.stopChannel
	soundConfig.mu.Unlock()

	go func() {
		defer func() {
			soundConfig.mu.Lock()
			if soundConfig.queue != nil {
				C.stopAndDisposeCoreAudioQueue(soundConfig.queue)
				soundConfig.queue = nil
			}
			soundConfig.mu.Unlock()
			handle.Delete()
		}()

		const bufferFrames = 128
		out := make([]float32, bufferFrames)
		gain := []float32{0.05, 0.06, 0.07, 0.08, 0.09, 0.1, 0.11, 0.12, 0.13, 0.14, 0.15}

		var cUID *C.char
		if deviceName != "" && deviceName != "Built-in Microphone" && uid != "" {
			cUID = C.CString(uid)
			defer C.free(unsafe.Pointer(cUID))
		}

		var status C.OSStatus
		q := C.createCoreAudioInputQueue(C.double(sampleRate), C.UInt32(bufferFrames), cUID, C.uintptr_t(handle), &status)
		if status != 0 || q == nil {
			fmt.Printf("error: coreaudio: failed to create input queue for %s (status %d)\n", deviceName, int(status))
			return
		}

		soundConfig.mu.Lock()
		soundConfig.queue = q
		soundConfig.mu.Unlock()

		// Start listening on the microphone input.
		if startStatus := C.startCoreAudioQueue(q); startStatus != 0 {
			fmt.Printf("error: coreaudio: failed to start queue (status %d)\n", int(startStatus))
			return
		}

		numSamples := 10

		// Start the thread that reports the gain.
		go soundConfig.gainChecker()

		for {
			var in []float32

			// We need a way to shutdown the sound trigger subsystem when we switch
			// audio inputs in the settings dialog box.
			select {
			case <-stopCh:
				return
			case in = <-audioCh:
			}

			if len(in) < numSamples {
				continue
			}

			// Implement a 800Hz low pass filter.
			cutoff := float32(800)

			// Now loop getting beats from CoreAudio.
			for i := 1; i < numSamples; i++ {

				out[i] = in[i-1] + soundConfig.filter(cutoff)*in[i] - in[i-1]

				// Tell the automatic gain control what level we're at.
				soundConfig.reportLevels(out[i])

				soundConfig.mu.Lock()
				selectedGain := gainSelected
				var triggerGain float32
				if len(soundConfig.SoundTriggers) > 0 {
					triggerGain = soundConfig.SoundTriggers[0].Gain
				}
				soundConfig.mu.Unlock()

				// Allow fine adjustment.
				actualGain := gain[selectedGain] + triggerGain

				if out[i] > actualGain {

					cmd := common.Command{}

					// Snapshot active trigger channels under lock so we don't hold mu while sending.
					soundConfig.mu.Lock()
					type activeTrigger struct {
						name string
						idx  int
						ch   chan common.Command
					}
					var active []activeTrigger
					for triggerNumber, trigger := range soundConfig.SoundTriggers {
						if trigger.State {
							active = append(active, activeTrigger{
								name: trigger.Name,
								idx:  triggerNumber,
								ch:   trigger.Channel,
							})
						}
					}
					soundConfig.mu.Unlock()

					for _, trig := range active {
						if debug {
							fmt.Printf("SOUND Trying to send to %s %d\n", trig.name, trig.idx)
						}
						// Update status bar.
						common.LightLamp(common.Button{X: 0, Y: -1}, colors.Magenta, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)

						select {
						case trig.ch <- cmd:
						case <-time.After(1000 * time.Millisecond):
							continue
						}
					}
					// A short delay stops a sequence being overwhelmed by trigger events.
					time.Sleep(time.Millisecond * 10)
					common.LightLamp(common.Button{X: 0, Y: -1}, colors.White, common.MAX_DMX_BRIGHTNESS, eventsForLaunchpad, guiButtons)
				}
			}
		}
	}()
}

func (soundConfig *SoundConfig) GetDeviceName() string {
	return soundConfig.deviceName
}

// EnableSoundTrigger  - Register the Trigger.
func (soundConfig *SoundConfig) EnableSoundTrigger(name string) error {

	soundConfig.mu.Lock()

	// Step through the existing sound triggers and find the one we want to enable.
	for triggerNumber, trigger := range soundConfig.SoundTriggers {
		if trigger.Name == name {
			if debug {
				fmt.Printf("Enable trigger number %d name %s\n", triggerNumber, trigger.Name)
			}
			soundConfig.SoundTriggers[triggerNumber].State = true
			soundConfig.mu.Unlock()
			return nil
		}
	}

	soundConfig.mu.Unlock()

	return fmt.Errorf("sound trigger %s not found", name)
}

// DisableSoundTrigger  - Disable the Trigger.
func (soundConfig *SoundConfig) DisableSoundTrigger(name string) error {

	soundConfig.mu.Lock()
	// Step through the existing sound triggers and find the one we want to disable.
	for triggerNumber, trigger := range soundConfig.SoundTriggers {
		if trigger.Name == name {
			soundConfig.SoundTriggers[triggerNumber].State = false
			soundConfig.mu.Unlock()
			return nil
		}
	}

	soundConfig.mu.Unlock()

	return fmt.Errorf("sound trigger %s not found", name)
}

// DisableAllSoundTriggers - Disable all sound triggers.
func (soundConfig *SoundConfig) DisableAllSoundTriggers() {
	soundConfig.mu.Lock()
	defer soundConfig.mu.Unlock()
	for i := range soundConfig.SoundTriggers {
		soundConfig.SoundTriggers[i].State = false
	}
}

// GetSoundTriggerState  - What state is this trigger in ?
func (soundConfig *SoundConfig) GetSoundTriggerState(name string) bool {

	soundConfig.mu.Lock()

	// Step through the existing sound triggers and find the one we want to find the status of.
	for triggerNumber, trigger := range soundConfig.SoundTriggers {
		if trigger.Name == name {
			if soundConfig.SoundTriggers[triggerNumber].State {
				soundConfig.mu.Unlock()
				return soundConfig.SoundTriggers[triggerNumber].State
			}
		}
	}
	soundConfig.mu.Unlock()
	return false
}

func (soundConfig *SoundConfig) getAvailableInputs() {
	soundConfig.availableInputs = nil
	if soundConfig.deviceUIDs == nil {
		soundConfig.deviceUIDs = make(map[string]string)
	}

	raw := C.listCoreAudioInputDevices()
	if raw == nil {
		return
	}
	defer C.free(unsafe.Pointer(raw))

	lines := strings.Split(strings.TrimSpace(C.GoString(raw)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			name, uid := parts[0], parts[1]
			fmt.Printf("device %s\n", name)
			soundConfig.availableInputs = append(soundConfig.availableInputs, name)
			soundConfig.deviceUIDs[name] = uid
		}
	}
}

func (soundConfig *SoundConfig) StopSoundConfig() {

	if debug {
		fmt.Printf("Stop sound config\n")
	}
	// Send a signal for the current sound triggers to stop.
	soundConfig.stopChannel <- true

}

func (soundConfig *SoundConfig) GetSoundConfig() []string {
	if debug {
		fmt.Printf("sound config avail ins %s\n", soundConfig.availableInputs)
	}
	return soundConfig.availableInputs
}

func (soundConfig *SoundConfig) gainChecker() {
	for {
		timer1 := time.NewTimer(3 * time.Second)
		select {
		case <-soundConfig.stopChannel:
			timer1.Stop()
			return
		case <-timer1.C:
		}

		if debug {
			fmt.Printf(">>>> I AM CHECKING THE GAIN \n")
		}

		soundConfig.mu.Lock()

		// Calculate the gain.
		gain := soundConfig.findGain(gainCounters)

		// Reset the counters.
		for index := range gainCounters {
			gainCounters[index] = 0
		}
		gainSelected = gain

		soundConfig.mu.Unlock()
	}
}

// findGain determines which counter has the smallest non-zero value
// and returns the highest matching element number i.e. what gain.
func (soundConfig *SoundConfig) findGain(values []int) int {
	min := 0
	bestIdx := 0
	for i, v := range values {
		if v == 0 { // exclude the empty counters to find peak.
			continue
		}
		if min == 0 || v <= min {
			min = v
			bestIdx = i
		}
	}
	return bestIdx
}

func (soundConfig *SoundConfig) reportLevels(level float32) {

	gain := []float32{
		// Peak  Gain Set.
		0.11, // 0.05
		0.12, // 0.06
		0.13, // 0.07
		0.14, // 0.08
		0.15, // 0.09
		0.16, // 0.10
		0.17, // 0.11
		0.18, // 0.12
		0.19, // 0.13
		0.20, // 0.14
		0.21, // 0.15
	}

	soundConfig.mu.Lock()
	defer soundConfig.mu.Unlock()
	for i := 0; i < 10; i++ {
		if level > gain[i] {
			gainCounters[i]++
		}
	}
}

func (soundConfig *SoundConfig) filter(cutofFreq float32) float32 {
	M_PI := float32(3.14159265358979323846264338327950288)
	RC := float32(1.0 / (cutofFreq * 2 * M_PI))
	dt := float32(1.0 / sampleRate) // SAMPLE_RATE
	alpha := dt / (RC + dt)

	return alpha
}
