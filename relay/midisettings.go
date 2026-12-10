package main

// Whether the MPC routes Sidekick's MIDI input to the current track ("Track" in Preferences >
// MIDI). The MPC keeps per-device options in MPC.settings, as JSON escaped inside XML, and
// matches them by device name (docs/findings/FINDINGS.md). Read only: Sidekick never writes
// Akai's settings; the page asks the user to turn Track off instead.

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const mpcSettings = "/data/Settings/MPC/MPC.settings"

var (
	unescape = strings.NewReplacer("&quot;", `"`, "&#10;", "\n", "&amp;", "&")
	deviceRE = regexp.MustCompile(`\{[^{}]*"deviceName":\s*"` + regexp.QuoteMeta(midiPortName) + `"[^{}]*\}`)
	trackRE  = regexp.MustCompile(`"track":\s*(true|false)`)
	inputRE  = regexp.MustCompile(`"type":\s*0`)
)

// trackSetting: "on" or "off" for Sidekick's MIDI input, "" when unknown (no settings file).
// With no saved entry the MPC's default applies, which is on.
func trackSetting(settings []byte) string {
	text := unescape.Replace(string(settings))
	for _, m := range deviceRE.FindAllString(text, -1) {
		if !inputRE.MatchString(m) {
			continue
		}
		if t := trackRE.FindStringSubmatch(m); t != nil {
			if t[1] == "true" {
				return "on"
			}
			return "off"
		}
	}
	return "on"
}

// WatchMidiSettings re-reads the setting whenever the MPC saves its settings, while the
// relay has its MIDI port. `fallback` is the poll interval where inotify is unavailable.
func (r *Relay) WatchMidiSettings(path string, fallback time.Duration) {
	ch := watchFiles(context.Background(), filepath.Dir(path), []string{filepath.Base(path)}, fallback)
	for ok := true; ok; _, ok = <-ch {
		state := ""
		if b, err := os.ReadFile(path); err == nil && r.Midi != nil {
			state = trackSetting(b)
		}
		r.mu.Lock()
		changed := state != r.midiTrack
		r.midiTrack = state
		if changed {
			close(r.changed)
			r.changed = make(chan struct{})
		}
		r.mu.Unlock()
	}
}
