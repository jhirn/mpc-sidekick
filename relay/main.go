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
	"time"
)

//go:embed web
var webFS embed.FS

var version = "dev" // set with -ldflags "-X main.version=…"

func main() {
	addr := flag.String("addr", ":6740", "listen address (LAN-visible by default; no auth)")
	dir := flag.String("dir", "/dev/shm/mpc-sidekick", "tmpfs folder shared with MpcSidekick.lua")
	tlsDir := flag.String("tls", "", "folder for this MPC's certificate authority; serve HTTPS too when set")
	forceHTTPS := flag.Bool("force-https", false, "with -tls: redirect plain HTTP to HTTPS instead of serving it")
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
	auth := &authStore{path: authPath(*dir)}
	mux := http.NewServeMux()
	mux.HandleFunc("/auth", auth.handle)
	mux.HandleFunc("/auth/", auth.handle)
	mux.Handle("/", r.Handler(web))
	handler := auth.guard(mux)
	if *tlsDir == "" {
		log.Printf("sidekick %s listening on http://%s, sharing %s", version, *addr, *dir)
		log.Fatal(http.ListenAndServe(*addr, handler))
	}
	r.HTTPS = true
	ca, err := loadOrCreateCA(*tlsDir)
	if err != nil {
		log.Fatalf("certificate authority in %s: %v", *tlsDir, err)
	}
	mux.HandleFunc("/ca.crt", ca.handleCA)
	plain := "plain HTTP too"
	if *forceHTTPS {
		plain = "plain HTTP redirects"
	}
	log.Printf("sidekick %s listening on https://%s (%s), sharing %s", version, *addr, plain, *dir)
	log.Fatal(serveHTTPS(*addr, ca, handler, *forceHTTPS))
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
