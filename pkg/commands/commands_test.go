package commands

import (
	"reflect"
	"testing"
	"time"

	"github.com/dhowlett99/dmxlights/pkg/common"
	"github.com/dhowlett99/dmxlights/pkg/fixture"
)

func TestListenCommandChannelAndWait_UpdateFixturesExceedingEight(t *testing.T) {
	// Build a fixtures config where Group 1 has 12 fixtures across Universe 1 and Universe 2
	oneColorChannels := []fixture.Channel{{Name: "Red1"}}
	var list []fixture.Fixture
	for i := 1; i <= 6; i++ {
		list = append(list, fixture.Fixture{
			Name:     "U1 Fixture",
			Number:   i,
			Group:    1,
			Universe: 1,
			Channels: oneColorChannels,
		})
	}
	for i := 7; i <= 12; i++ {
		list = append(list, fixture.Fixture{
			Name:     "U2 Fixture",
			Number:   i,
			Group:    1,
			Universe: 2,
			Channels: oneColorChannels,
		})
	}
	fixturesConfig := &fixture.Fixtures{Fixtures: list}

	// Simulate a sequence initialized with the legacy 8-fixture slice sizes
	seq := common.Sequence{
		Number:         0,
		Label:          "uplighters",
		NumberFixtures: 8,
		FixtureState:   make([]common.FixtureState, 8),
		ScannerGobo:    make(map[int]int),
	}

	// Allocate StaticColors with length 8 using its actual field type
	staticColorsField := reflect.ValueOf(&seq).Elem().FieldByName("StaticColors")
	if staticColorsField.IsValid() && staticColorsField.Kind() == reflect.Slice {
		staticColorsField.Set(reflect.MakeSlice(staticColorsField.Type(), 8, 8))
	}

	// Initialize all slice fields in common.Channels to length 1 with buffered channels
	var channels common.Channels
	channelsVal := reflect.ValueOf(&channels).Elem()
	for i := 0; i < channelsVal.NumField(); i++ {
		field := channelsVal.Field(i)
		if !field.CanSet() || field.Kind() != reflect.Slice {
			continue
		}
		sliceVal := reflect.MakeSlice(field.Type(), 1, 1)
		elem := sliceVal.Index(0)
		switch elem.Kind() {
		case reflect.Chan:
			elem.Set(reflect.MakeChan(elem.Type(), 1))
		case reflect.Ptr:
			ptrVal := reflect.New(elem.Type().Elem())
			if ptrVal.Elem().Kind() == reflect.Struct {
				chField := ptrVal.Elem().FieldByName("Channel")
				if chField.IsValid() && chField.CanSet() && chField.Kind() == reflect.Chan {
					chField.Set(reflect.MakeChan(chField.Type(), 1))
				}
			}
			elem.Set(ptrVal)
		case reflect.Struct:
			chField := elem.FieldByName("Channel")
			if chField.IsValid() && chField.CanSet() && chField.Kind() == reflect.Chan {
				chField.Set(reflect.MakeChan(chField.Type(), 1))
			}
		}
		field.Set(sliceVal)
	}

	// Send UpdateFixturesConfig over CommandChannels[0]
	channels.CommandChannels[0] <- common.Command{
		Action: common.UpdateFixturesConfig,
		Args: []common.Arg{
			{Name: "Fixtures", Value: fixturesConfig},
		},
	}

	// Should dynamically grow FixtureState & StaticColors to 12 without panicking
	updatedSeq := ListenCommandChannelAndWait(
		0,
		10*time.Millisecond,
		seq,
		channels,
		fixturesConfig,
	)

	if updatedSeq.NumberFixtures != 12 {
		t.Errorf("updatedSeq.NumberFixtures = %d, want 12", updatedSeq.NumberFixtures)
	}
	if len(updatedSeq.FixtureState) < 12 {
		t.Errorf("len(updatedSeq.FixtureState) = %d, want >= 12", len(updatedSeq.FixtureState))
	}
	if len(updatedSeq.StaticColors) < 12 {
		t.Errorf("len(updatedSeq.StaticColors) = %d, want >= 12", len(updatedSeq.StaticColors))
	}
	if updatedSeq.ScannerGobo[11] != 1 {
		t.Errorf("updatedSeq.ScannerGobo[11] = %d, want 1", updatedSeq.ScannerGobo[11])
	}
}
