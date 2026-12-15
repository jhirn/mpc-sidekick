package main

// Cleaning up after an uninstall. Open MPC's uninstaller removes the addin's own folder and
// its LD_PRELOAD entry, but has no hook for what Sidekick leaves elsewhere: the controller
// script the add-in copies into the MPC's Devices folder, the shared tmpfs folder, the log,
// and this process with its MIDI port. The relay outlives the uninstall, so it does it.

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Where the add-in copies the controller script (addin/panel.c USER_ROOTS, SCRIPT_NAME).
var userRoots = []string{"/nvme", "/storage", "/data/UserData", "/sdcard"}

const (
	scriptName = "MpcSidekick"
	relayLog   = "/tmp/sidekick.log" // tools/mpc-relay.sh
)

// uninstalled: the addin folder has lost both its manifest and the relay binary. An upgrade
// replaces them but never leaves both missing.
func uninstalled(addinDir string) bool {
	_, err1 := os.Stat(filepath.Join(addinDir, "addin.manifest"))
	_, err2 := os.Stat(filepath.Join(addinDir, "sidekick"))
	return os.IsNotExist(err1) && os.IsNotExist(err2)
}

// cleanUp removes only what Sidekick put there: the script's two files (and their folder if
// that leaves it empty), the shared folder's files, and the log.
func cleanUp(shmDir, addinDir string) {
	// What the relay itself keeps in the addin folder: the uninstaller leaves the folder when
	// it finds files it didn't install, so remove them, then the folder if that empties it.
	for _, f := range []string{"pairs.json", "pairs.json.tmp", "pairing-mode", "pairing-forget", "https-only"} {
		os.Remove(filepath.Join(addinDir, f))
	}
	os.Remove(addinDir) // only if empty
	for _, root := range userRoots {
		dev := filepath.Join(root, "MPC Documents", "Devices", scriptName)
		for _, ext := range []string{".lua", ".ini"} {
			os.Remove(filepath.Join(dev, scriptName+ext))
		}
		os.Remove(dev) // only if empty
	}
	for _, f := range []string{"state.json", "state.json.tmp", "cmd", "panel-cmd", "panel-dev-cmd", "panel.json", "panel.json.tmp", "panel-mode", "panel.trace", "pairs.json", "pairs.json.tmp"} {
		os.Remove(filepath.Join(shmDir, f))
	}
	os.Remove(shmDir)
	os.Remove(relayLog)
}

// WatchUninstall waits for the addin folder to lose its files, confirms the uninstall twice
// `settle` apart, then cleans up and exits. It does nothing unless the relay runs from an
// installed addin folder (the manifest is there when it starts).
func WatchUninstall(shmDir string, settle time.Duration) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	addinDir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(addinDir, "addin.manifest")); err != nil {
		return
	}
	ch := watchFiles(context.Background(), addinDir, []string{"addin.manifest", "sidekick"}, settle)
	for {
		_, open := <-ch
		if confirmed(addinDir, settle) {
			log.Printf("the addin was uninstalled: removing the controller script and runtime files, and exiting")
			cleanUp(shmDir, addinDir)
			os.Exit(0)
		}
		if !open { // the folder was replaced (an upgrade): watch the new one
			ch = watchFiles(context.Background(), addinDir, []string{"addin.manifest", "sidekick"}, settle)
		}
	}
}

// confirmed: uninstalled now and still `settle` later.
func confirmed(addinDir string, settle time.Duration) bool {
	if !uninstalled(addinDir) {
		return false
	}
	time.Sleep(settle)
	return uninstalled(addinDir)
}
