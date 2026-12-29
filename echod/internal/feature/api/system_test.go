package api

import (
	"slices"
	"testing"

	esphome "github.com/ygelfand/go-esphome-device"
)

func TestSystemOf(t *testing.T) {
	for info, want := range map[string]string{
		"Home Assistant 2026.12.1": HomeAssistant,
		"ioBroker.assistant":       IoBroker,
		"iobroker":                 IoBroker,
		"":                         HomeAssistant,
		"aioesphomeapi":            HomeAssistant,
	} {
		if got := systemOf(info); got != want {
			t.Errorf("systemOf(%q) = %q, want %q", info, got, want)
		}
	}
}

// What is connected is named, both when both are; once none is, the one that left last is.
func TestSystemsNamesWhatIsConnected(t *testing.T) {
	s := newSystems()
	want := func(when string, names ...string) {
		t.Helper()
		if got := s.names(); !slices.Equal(got, names) {
			t.Errorf("%s: %q, want %q", when, got, names)
		}
	}
	iob, ha, ha2 := &esphome.Conn{}, &esphome.Conn{}, &esphome.Conn{}
	want("nothing yet", HomeAssistant)
	s.joined(iob, IoBroker)
	want("ioBroker alone", IoBroker)
	s.joined(ha, HomeAssistant)
	s.joined(ha2, HomeAssistant)
	want("both", HomeAssistant, IoBroker)
	s.ConnClosed(ha)
	s.ConnClosed(ha2)
	want("ioBroker left", IoBroker)
	s.ConnClosed(&esphome.Conn{}) // one that never asked for the states
	s.ConnClosed(iob)
	want("none left", IoBroker)
}
