package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Commands the page may send. The script owns what each one does.
// allowedCommands: plain script commands the page may send (Q-Link edits, banks and modes have
// their own routes below). qedit opens the MPC's Q-Link Edit screen.
var allowedCommands = map[string]bool{"qedit": true}

// qlinkCommand turns a Q-Link edit from the page into a script command, or "" if it isn't one.
//
//	a=qset&q=<0-15>&v=<0-1>        -> "qset <q> <hi> <lo>"   (v as 0-1000, split into bytes)
//	a=qtwist&q=<0-15>&n=<-127-127> -> "qtwist <q> <n+128>"
//	a=qtouch&q=<0-15>              -> "qtouch <q>"           (a touch of the knob, as Learn takes it)
//
// The script's bridge reads numbers 0-255 only, hence the encoding.
func qlinkCommand(req *http.Request) (string, error) {
	action := strings.TrimSpace(req.FormValue("a"))
	if action != "qset" && action != "qtwist" && action != "qtouch" {
		return "", nil
	}
	q, err := strconv.Atoi(req.FormValue("q"))
	if err != nil || q < 0 || q > 15 {
		return "", errors.New("q must be 0-15")
	}
	if action == "qtouch" {
		return fmt.Sprintf("qtouch %d", q), nil
	}
	if action == "qset" {
		v, err := strconv.ParseFloat(req.FormValue("v"), 64)
		if err != nil || math.IsNaN(v) || v < 0 || v > 1 {
			return "", errors.New("v must be 0-1")
		}
		m := int(math.Round(v * 1000))
		return fmt.Sprintf("qset %d %d %d", q, m/256, m%256), nil
	}
	n, err := strconv.Atoi(req.FormValue("n"))
	if err != nil || n < -127 || n > 127 || n == 0 {
		return "", errors.New("n must be -127-127, not 0")
	}
	return fmt.Sprintf("qtwist %d %d", q, n+128), nil
}

// midiPortName is Sidekick's own MIDI port's name; the script's .ini binds to it.
const midiPortName = "MPC Sidekick"

// MidiOut is Sidekick's own MIDI port (midi_linux.go); nil when there is none.
type MidiOut interface {
	CC(ch, cc, val byte) error
}

// The Q-Link bindings the script makes on that port (MpcSidekick.lua, nativeQlinks):
// relative turns on channel 1, absolute positions on channel 2, CC 20+q for Q-Link q.
const (
	turnChannel = 0
	posChannel  = 1
	qlinkCC0    = 20
)

// Ways to turn a Q-Link, best first (docs/adapter-design.md):
//
//	native: CCs on Sidekick's MIDI port, bound by the script: the MPC turns the Q-Link
//	        exactly like its own knob, in any bank, without changing the bank.
//	panel:  the add-in touches and turns the real knob, selecting its bank first.
//	twist:  the script's Twist(), which steps some parameters coarsely or not at all.
const (
	routeNative = "native"
	routePanel  = "panel"
	routeTwist  = "twist"
)

// turnRoute picks the best route that is available now.
func (r *Relay) turnRoute() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.turnRouteLocked()
}

func (r *Relay) turnRouteLocked() string {
	if r.Midi != nil && r.nativeQlinks && time.Since(r.modTime) < panelStaleAfter {
		return routeNative
	}
	if r.panelCanTurn && time.Since(r.panelMod) < panelStaleAfter {
		return routePanel
	}
	return routeTwist
}

// handleTurn: a=turn&q=<0-15>&n=<-127-127, not 0>[&bank=<1-4>&knob=<1-4>][&via=<route>].
// bank and knob (where Q-Link q sits for the current layout) are needed for the panel route;
// via forces a route (for measuring). Answers {"via":"<route used>"}.
func (r *Relay) handleTurn(w http.ResponseWriter, req *http.Request) {
	q, err1 := strconv.Atoi(req.FormValue("q"))
	n, err2 := strconv.Atoi(req.FormValue("n"))
	if err1 != nil || err2 != nil || q < 0 || q > 15 || n < -127 || n > 127 || n == 0 {
		http.Error(w, "q must be 0-15, n -127-127 and not 0", http.StatusBadRequest)
		return
	}
	bank, _ := strconv.Atoi(req.FormValue("bank"))
	knob, _ := strconv.Atoi(req.FormValue("knob"))
	via := req.FormValue("via")
	if via == "" {
		via = r.turnRoute()
	}
	if via == routePanel && (bank < 1 || bank > 4 || knob < 1 || knob > 4) {
		via = routeTwist
	}
	var err error
	switch via {
	case routeNative:
		if r.Midi == nil {
			http.Error(w, "no MIDI port", http.StatusConflict)
			return
		}
		// Relative CC: 1-63 clockwise, 65-127 counter-clockwise (two's complement), as many as needed.
		for n != 0 && err == nil {
			s := max(-63, min(63, n))
			err = r.Midi.CC(turnChannel, byte(qlinkCC0+q), byte((s+128)%128))
			n -= s
		}
	case routePanel:
		_, err = r.EnqueuePanel(fmt.Sprintf("qlink turn %d %d %d", bank, knob, n))
	case routeTwist:
		_, err = r.Enqueue(fmt.Sprintf("qtwist %d %d", q, n+128))
	default:
		http.Error(w, "via must be native, panel or twist", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"via":%q}`, via)
}

// handlePos: a=pos&q=<0-15>&v=<0-1> sets Q-Link q to a position across its own range
// (native route only: 0-127 on the absolute binding).
func (r *Relay) handlePos(w http.ResponseWriter, req *http.Request) {
	q, err1 := strconv.Atoi(req.FormValue("q"))
	v, err2 := strconv.ParseFloat(req.FormValue("v"), 64)
	if err1 != nil || err2 != nil || q < 0 || q > 15 || math.IsNaN(v) || v < 0 || v > 1 {
		http.Error(w, "q must be 0-15, v 0-1", http.StatusBadRequest)
		return
	}
	if r.turnRoute() != routeNative {
		http.Error(w, "needs the native route", http.StatusConflict)
		return
	}
	if err := r.Midi.CC(posChannel, byte(qlinkCC0+q), byte(math.Round(v*127))); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"via":"native"}`)
}

func init() { panelCommands["learn-select-0"] = "qlink learn select 0" }

// learn-clear-<1-16>: remove every assignment from that Q-Link; learn-momentary-<1-16>-<0-2>: its
// Momentary setting (MPC OS 3.11, a learnable mode).
func init() {
	for q := 1; q <= 16; q++ {
		panelCommands[fmt.Sprintf("learn-clear-%d", q)] = fmt.Sprintf("qlink learn clear %d", q)
		// learn-select-<q>: the add-in reports that Q-Link's assignments (learn-select-0: none)
		panelCommands[fmt.Sprintf("learn-select-%d", q)] = fmt.Sprintf("qlink learn select %d", q)
		// learn-toggle-<q>-<target 1-8>-<0-2>: an assignment's Toggle: off, toggle, trigger max
		// learn-remove-<q>-<target 1-8>: remove that assignment
		for t := 1; t <= 8; t++ {
			panelCommands[fmt.Sprintf("learn-remove-%d-%d", q, t)] = fmt.Sprintf("qlink learn remove %d %d", q, t)
			for v := 0; v <= 2; v++ {
				panelCommands[fmt.Sprintf("learn-toggle-%d-%d-%d", q, t, v)] = fmt.Sprintf("qlink learn toggle %d %d %d", q, t, v)
			}
		}
		// learn-momentary-<q>-<0-2>: off, back to where it was, back to the minimum, on release
		for v := 0; v <= 2; v++ {
			panelCommands[fmt.Sprintf("learn-momentary-%d-%d", q, v)] = fmt.Sprintf("qlink learn momentary %d %d", q, v)
		}
	}
}

// Commands for the panel add-in (addin/panel.c): page action -> panel-cmd line.
var panelCommands = map[string]string{
	"bank-next":               "qlink next",
	"bank-prev":               "qlink prev",
	"bank-1":                  "qlink bank 1",
	"bank-2":                  "qlink bank 2",
	"bank-3":                  "qlink bank 3",
	"bank-4":                  "qlink bank 4",
	"learn-on":                "qlink learn on",
	"learn-off":               "qlink learn off",
	"learn-add-on":            "qlink learn add on",
	"learn-add-off":           "qlink learn add off",
	"learn-range-on":          "qlink learn range on",
	"learn-range-off":         "qlink learn range off",
	"learn-behaviour-none":    "qlink learn behaviour none",
	"learn-behaviour-toggle":  "qlink learn behaviour toggle",
	"learn-behaviour-trigger": "qlink learn behaviour trigger",
	"page-next":               "qlink page next",
	"page-prev":               "qlink page prev",
	"mode-1":                  "qlink mode 1",
	"mode-2":                  "qlink mode 2",
	"mode-3":                  "qlink mode 3",
	"mode-4":                  "qlink mode 4",
	"mode-5":                  "qlink mode 5",
	"mode-6":                  "qlink mode 6",
	"mode-7":                  "qlink mode 7",
	"mode-8":                  "qlink mode 8",
	"mode-9":                  "qlink mode 9",
	"mode-10":                 "qlink mode 10",
	"mode-11":                 "qlink mode 11",
	"mode-12":                 "qlink mode 12",
	"mode-13":                 "qlink mode 13",
	"mode-14":                 "qlink mode 14",
	"mode-15":                 "qlink mode 15",
}

// The add-in rewrites panel.json every second; older than this, it isn't running.
const panelStaleAfter = 3 * time.Second

// panel.json goes to the page as the add-in writes it, so a new field needs no relay change,
// except these: counters and the write time change every second and would push an update
// each time.
var panelChurn = []string{"reads", "writes", "injected", "delivered", "pending", "polls_hooked", "t"}

// What the page reads from panel.json (documentation and tests; the relay passes it through).
type panelStatus struct {
	Version       string `json:"version"`
	Firmware      string `json:"firmware"`
	Tested        bool   `json:"tested"`
	Bank          *int   `json:"bank"`
	BankLayout    string `json:"bank_layout"` // MPC's own (3.11): row, row-down, column, column-up
	CanSelectBank bool   `json:"can_select_bank"`
	Mode          *int   `json:"mode"`
	ModeExact     bool   `json:"mode_exact"` // the add-in reads the mode from MPC's own setter (MPC OS 3.11)
	CanSelectMode bool   `json:"can_select_mode"`
	StepSeq       *struct {
		Bar   int `json:"bar"`
		Page  int `json:"page"`
		Pages int `json:"pages"`
	} `json:"step_seq,omitempty"` // the bar the step sequencer edits (MPC OS 3.11)
}

const keepCommands = 32

// Relay shares a tmpfs folder with MpcSidekick.lua:
//
//	state.json  written by the script (atomic rename). Watched here and pushed to
//	            browsers as Server-Sent Events (GET /events); GET /state is the
//	            polling fallback.
//	cmd         written here: one "<seq> <action>" per line, newest last, last 32 kept.
//	            The script remembers the highest seq it ran, so the file is never
//	            truncated by two writers and nothing is replayed after a reload.
//
// and with the panel add-in, which runs inside the MPC app:
//
//	panel.json  its status (bank, what it can do), rewritten every second.
//	panel-cmd   written here, in the same format as cmd.
type Relay struct {
	Dir  string
	Midi MidiOut // Sidekick's own MIDI port, or nil

	mu           sync.Mutex
	cmds         cmdFile
	panelCmds    cmdFile
	panel        []byte    // filtered panel.json, or nil
	panelMod     time.Time // its mtime
	cpu          cpuMeter
	WebVersion   string        // fingerprint of the page served (main.webVersion)
	panelCanTurn bool          // the add-in may select banks (and so turn knobs)
	nativeQlinks bool          // the script bound the Q-Links to Sidekick's MIDI port
	midiTrack    string        // "on"/"off": the MPC routes Sidekick's MIDI input to the track; "" unknown
	latest       []byte        // last valid state.json
	modTime      time.Time     // its mtime
	changed      chan struct{} // closed (and replaced) whenever latest changes
}

// NewRelay starts seq from wall-clock ms so a relay restart never reuses a
// number the script has already executed.
func NewRelay(dir string) *Relay {
	now := time.Now().UnixMilli()
	return &Relay{
		Dir:       dir,
		cmds:      cmdFile{path: filepath.Join(dir, "cmd"), seq: now},
		panelCmds: cmdFile{path: filepath.Join(dir, "panel-cmd"), seq: now},
		changed:   make(chan struct{}),
	}
}

func (r *Relay) statePath() string { return filepath.Join(r.Dir, "state.json") }
func (r *Relay) panelPath() string { return filepath.Join(r.Dir, "panel.json") }

// Handler wires the page and the API.
func (r *Relay) Handler(web fs.FS) http.Handler {
	mux := http.NewServeMux()
	files := http.FileServer(http.FS(web))
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, req)
	}))
	mux.HandleFunc("/state", r.handleState)
	mux.HandleFunc("/events", r.handleEvents)
	mux.HandleFunc("/cmd", r.handleCmd)
	return mux
}

// Refresh re-reads state.json and panel.json if they moved. Returns true when what
// is served changed.
func (r *Relay) Refresh() bool {
	a := r.refreshState()
	b := r.refreshPanel()
	if a || b {
		r.mu.Lock()
		close(r.changed)
		r.changed = make(chan struct{})
		r.mu.Unlock()
	}
	return a || b
}

func (r *Relay) refreshPanel() bool {
	fi, err := os.Stat(r.panelPath())
	if err != nil {
		return false
	}
	b, err := os.ReadFile(r.panelPath())
	r.mu.Lock()
	defer r.mu.Unlock()
	var p map[string]json.RawMessage
	if err != nil || json.Unmarshal(b, &p) != nil {
		return false
	}
	r.panelMod = fi.ModTime()
	r.panelCanTurn = string(p["can_select_bank"]) == "true"
	for _, k := range panelChurn {
		delete(p, k)
	}
	out, _ := json.Marshal(p) // keys sorted: same content, same bytes
	if string(out) == string(r.panel) {
		return false
	}
	r.panel = out
	return true
}

// refreshState re-reads state.json and keeps it if it is new. A torn or invalid read
// keeps the previous good copy. Contents, not mtime, decide: two writes within one
// kernel clock tick share an mtime.
func (r *Relay) refreshState() bool {
	fi, err := os.Stat(r.statePath())
	if err != nil {
		return false
	}
	b, err := os.ReadFile(r.statePath())
	r.mu.Lock()
	defer r.mu.Unlock()
	if err != nil || !json.Valid(b) {
		return false // retry on the next change
	}
	r.modTime = fi.ModTime()
	if string(b) == string(r.latest) {
		return false // heartbeat rewrite, nothing new to push
	}
	r.latest = b
	var caps struct {
		Caps struct {
			NativeQlinks bool `json:"native_qlinks"`
		} `json:"caps"`
	}
	json.Unmarshal(b, &caps)
	r.nativeQlinks = caps.Caps.NativeQlinks
	return true
}

// Watch re-reads state.json and panel.json whenever one is replaced, and wakes /events
// subscribers on every change. `fallback` is the poll interval where inotify is unavailable.
func (r *Relay) Watch(ctx context.Context, fallback time.Duration) {
	ch := watchFiles(ctx, r.Dir, []string{"state.json", "panel.json"}, fallback)
	r.Refresh()
	for range ch {
		r.Refresh()
	}
}

func (r *Relay) snapshot() (payload []byte, changed <-chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	panel := []byte("null")
	if r.panel != nil && time.Since(r.panelMod) < panelStaleAfter {
		panel = r.panel
	}
	routes := fmt.Sprintf(`{"qlink.turn":%q}`, r.turnRouteLocked())
	midi := "null"
	if r.midiTrack != "" {
		midi = fmt.Sprintf(`{"track":%q}`, r.midiTrack)
	}
	cpu := "null"
	if pct, ok := r.cpu.percent(time.Now(), cpuTime()); ok {
		cpu = fmt.Sprintf(`{"relay":%.1f}`, pct)
	}
	if r.latest == nil {
		return fmt.Appendf(nil, `{"age_ms":null,"state":null,"panel":%s,"routes":%s,"midi":%s,"cpu":%s,"web":%q}`, panel, routes, midi, cpu, r.WebVersion), r.changed
	}
	age := time.Since(r.modTime).Milliseconds()
	return fmt.Appendf(nil, `{"age_ms":%d,"state":%s,"panel":%s,"routes":%s,"midi":%s,"cpu":%s,"web":%q}`, age, r.latest, panel, routes, midi, cpu, r.WebVersion), r.changed
}

// GET /state -> {"age_ms":N,"state":{...},"panel":{...}}; state and panel can be null.
func (r *Relay) handleState(w http.ResponseWriter, _ *http.Request) {
	r.Refresh()
	b, _ := r.snapshot()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b)
}

// HeartbeatEvery is how often /events re-sends the state even without a change,
// so the page can show staleness and notice dead connections.
var HeartbeatEvery = time.Second

// GET /events -> text/event-stream; one "data: <same JSON as /state>" per change.
func (r *Relay) handleEvents(w http.ResponseWriter, req *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")

	heartbeat := time.NewTicker(HeartbeatEvery)
	defer heartbeat.Stop()

	r.Refresh()
	payload, changed := r.snapshot()
	fmt.Fprint(w, "retry: 1000\n")
	for {
		if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
			return
		}
		flusher.Flush()
		select {
		case <-req.Context().Done():
			return
		case <-changed:
		case <-heartbeat.C:
			r.Refresh()
		}
		payload, changed = r.snapshot()
	}
}

// POST /cmd with a=<action> -> {"seq":N}
func (r *Relay) handleCmd(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	action := strings.TrimSpace(req.FormValue("a"))
	var seq int64
	qcmd, err := qlinkCommand(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	switch action { // sent many times a second while dragging: not logged
	case "turn":
		r.handleTurn(w, req)
		return
	case "pos":
		r.handlePos(w, req)
		return
	}
	if qcmd != "" {
		// Sent many times a second while dragging: not logged.
		seq, err = r.Enqueue(qcmd)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"seq":%d}`, seq)
		return
	}
	if action == "learn-span" {
		cmd, err := rangeCommand(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		seq, err = r.EnqueuePanel(cmd)
	} else if panelCmd, ok := panelCommands[action]; ok {
		seq, err = r.EnqueuePanel(panelCmd)
	} else if allowedCommands[action] {
		seq, err = r.Enqueue(action)
	} else {
		http.Error(w, "unknown command", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("cmd %d %s", seq, action)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"seq":%d}`, seq)
}

// rangeCommand: an assignment's Parameter Range or Control Input, from the page.
//
//	a=learn-span&q=<1-16>&t=<1-8>&k=<p|i>&lo=<0-1000|->&hi=<0-1000|->&flip=<0|1|->&curve=<0|1|2|->
//
// lo and hi are thousandths of the range; "-" (or nothing) keeps the MPC's value. flip and curve
// (0 linear, 1 logarithmic, 2 exponential) are for the Parameter Range only.
func rangeCommand(req *http.Request) (string, error) {
	num := func(key string, lo, hi int, keep bool) (string, error) {
		v := strings.TrimSpace(req.FormValue(key))
		if keep && (v == "" || v == "-") {
			return "-", nil
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < lo || n > hi {
			return "", fmt.Errorf("%s must be %d-%d", key, lo, hi)
		}
		return strconv.Itoa(n), nil
	}
	q, err := num("q", 1, 16, false)
	if err != nil {
		return "", err
	}
	t, err := num("t", 1, 8, false)
	if err != nil {
		return "", err
	}
	k := req.FormValue("k")
	if k != "p" && k != "i" {
		return "", errors.New("k must be p or i")
	}
	parts := []string{"qlink learn span", q, t, k}
	for _, f := range []struct {
		key    string
		lo, hi int
	}{{"lo", 0, 1000}, {"hi", 0, 1000}, {"flip", 0, 1}, {"curve", 0, 2}} {
		v, err := num(f.key, f.lo, f.hi, true)
		if err != nil {
			return "", err
		}
		parts = append(parts, v)
	}
	return strings.Join(parts, " "), nil
}

// cmdFile is one command file: "<seq> <command>" per line, newest last, with the
// last keepCommands kept. Only the relay writes it, always by rename.
type cmdFile struct {
	mu    sync.Mutex // held until the file is written: two commands sent at once both land, in order
	path  string
	seq   int64
	queue []string
}

// Enqueue appends an action for the script.
func (r *Relay) Enqueue(action string) (int64, error) { return r.cmds.enqueue(action) }

// EnqueuePanel appends a command for the panel add-in.
func (r *Relay) EnqueuePanel(cmd string) (int64, error) { return r.panelCmds.enqueue(cmd) }

func (f *cmdFile) enqueue(line string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seq++
	seq := f.seq
	f.queue = append(f.queue, fmt.Sprintf("%d %s", seq, line))
	if len(f.queue) > keepCommands {
		f.queue = f.queue[len(f.queue)-keepCommands:]
	}
	data := strings.Join(f.queue, "\n") + "\n"

	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, []byte(data), 0o644); err != nil {
		return 0, err
	}
	return seq, os.Rename(tmp, f.path)
}
