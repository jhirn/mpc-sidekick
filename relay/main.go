// sidekick: the relay that runs on the MPC (over root SSH) and serves the
// Q-Link display to a browser on the LAN. See docs/architecture.md.
package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

//go:embed web
var webFS embed.FS

var version = "dev" // set with -ldflags "-X main.version=…"

func main() {
	addr := flag.String("addr", ":6740", "listen address (LAN-visible by default; no auth)")
	dir := flag.String("dir", "/dev/shm/mpc-sidekick", "tmpfs folder shared with MpcSidekick.lua")
	pairing := flag.Bool("pairing", false, "browsers must pair with a code shown on the MPC's screen")
	pairForget := flag.Bool("pairing-forget", false, "with -pairing: keep pairings in -dir (tmpfs), so a reboot unpairs everyone")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		log.SetFlags(0)
		log.Print(version)
		return
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		log.Fatal(err)
	}
	web, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}

	r := NewRelay(*dir)
	r.WebVersion = webVersion(web)
	if m, err := OpenMidiPort(); err != nil {
		log.Printf("no MIDI port (%v): Q-Links turn through the add-in or the script", err)
	} else {
		r.Midi = m
		log.Printf("MIDI port %q open", midiPortName)
	}
	go r.Watch(context.Background(), 10*time.Millisecond)
	go r.WatchMidiSettings(mpcSettings, 5*time.Second)
	go WatchUninstall(*dir, 2*time.Second)
	log.Printf("sidekick %s listening on %s, sharing %s", version, *addr, *dir)
	var handler http.Handler = r.Handler(web)
	if *pairing {
		path, kept := pairsPath(*dir), "kept across reboots"
		if *pairForget {
			path, kept = filepath.Join(*dir, "pairs.json"), "forgotten at the next reboot"
		}
		handler = r.withPairing(handler, path)
		log.Printf("pairing on: browsers pair with a code shown on the MPC; pairings are %s", kept)
	}
	log.Fatal(http.ListenAndServe(*addr, handler))
}

// webVersion fingerprints the page the relay serves. /state carries it, and an open page
// reloads itself when it changes (after a deploy), so it never keeps running old code.
func webVersion(web fs.FS) string {
	b, err := fs.ReadFile(web, "index.html")
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:6])
}
