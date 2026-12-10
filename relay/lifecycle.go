package main

// Cleaning up after an uninstall. Open MPC's uninstaller removes the addin's own folder and
// its LD_PRELOAD entry, but has no hook for what Sidekick leaves elsewhere: the controller
// script the add-in copies into the MPC's Devices folder, the shared tmpfs folder, the log,
// and this process with its MIDI port. The relay outlives the uninstall, so it does it.

import (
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
func cleanUp(shmDir string) {
	for _, root := range userRoots {
		dev := filepath.Join(root, "MPC Documents", "Devices", scriptName)
		for _, ext := range []string{".lua", ".ini"} {
			os.Remove(filepath.Join(dev, scriptName+ext))
		}
		os.Remove(dev) // only if empty
	}
	for _, f := range []string{"state.json", "state.json.tmp", "cmd", "panel-cmd", "panel-dev-cmd", "panel.json", "panel.json.tmp", "panel-mode", "panel.trace"} {
		os.Remove(filepath.Join(shmDir, f))
	}
	os.Remove(shmDir)
	os.Remove(relayLog)
}

// WatchUninstall checks every few seconds whether the addin was uninstalled (twice in a row,
// to be sure) and then cleans up and exits. It does nothing unless the relay runs from an
// installed addin folder (the manifest is there when it starts).
func WatchUninstall(shmDir string, every time.Duration) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	addinDir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(addinDir, "addin.manifest")); err != nil {
		return
	}
	seen := 0
	for range time.Tick(every) {
		if !uninstalled(addinDir) {
			seen = 0
			continue
		}
		if seen++; seen < 2 {
			continue
		}
		log.Printf("the addin was uninstalled: removing the controller script and runtime files, and exiting")
		cleanUp(shmDir)
		os.Exit(0)
	}
}
