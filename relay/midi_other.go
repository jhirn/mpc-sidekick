//go:build !linux

package main

import "errors"

// OpenMidiPort: ALSA only; elsewhere (development) the relay runs without the port.
func OpenMidiPort() (MidiOut, error) { return nil, errors.New("no ALSA sequencer on this OS") }
