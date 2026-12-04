package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Commands the page may send. The script owns what each one does.
var allowedCommands = map[string]bool{"prev": true, "next": true, "new": true,
	"bank1": true, "bank2": true, "bank3": true, "bank4": true}

const keepCommands = 32

// Relay shares a tmpfs folder with MpcSidekick.lua:
//
//	state.json  written by the script (atomic rename). Watched here and pushed to
//	            browsers as Server-Sent Events (GET /events); GET /state is the
//	            polling fallback.
//	cmd         written here: one "<seq> <action>" per line, newest last, last 32 kept.
//	            The script remembers the highest seq it ran, so the file is never
//	            truncated by two writers and nothing is replayed after a reload.
type Relay struct {
	Dir string

	mu      sync.Mutex
	seq     int64
	queue   []string
	latest  []byte        // last valid state.json
	modTime time.Time     // its mtime
	seenMod time.Time     // mtime of the last read attempt
	seenLen int64         // size of the last read attempt
	changed chan struct{} // closed (and replaced) whenever latest changes
}

// NewRelay starts seq from wall-clock ms so a relay restart never reuses a
// number the script has already executed.
func NewRelay(dir string) *Relay {
	return &Relay{Dir: dir, seq: time.Now().UnixMilli(), changed: make(chan struct{})}
}

func (r *Relay) statePath() string { return filepath.Join(r.Dir, "state.json") }
func (r *Relay) cmdPath() string   { return filepath.Join(r.Dir, "cmd") }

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

// Refresh re-reads state.json if its mtime or size moved. A torn or invalid read
// keeps the previous good copy. Returns true when the served state changed.
func (r *Relay) Refresh() bool {
	fi, err := os.Stat(r.statePath())
	if err != nil {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if fi.ModTime().Equal(r.seenMod) && fi.Size() == r.seenLen {
		return false
	}
	b, err := os.ReadFile(r.statePath())
	if err != nil || !json.Valid(b) {
		return false // retry on the next look; seen* stays put
	}
	r.seenMod, r.seenLen = fi.ModTime(), fi.Size()
	r.modTime = fi.ModTime()
	if string(b) == string(r.latest) {
		return false // heartbeat rewrite, nothing new to push
	}
	r.latest = b
	close(r.changed)
	r.changed = make(chan struct{})
	return true
}

// Watch polls state.json's metadata (tmpfs, so a stat is cheap) and wakes
// /events subscribers on every change.
func (r *Relay) Watch(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.Refresh()
		}
	}
}

func (r *Relay) snapshot() (payload []byte, changed <-chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.latest == nil {
		return []byte(`{"age_ms":null,"state":null}`), r.changed
	}
	age := time.Since(r.modTime).Milliseconds()
	return fmt.Appendf(nil, `{"age_ms":%d,"state":%s}`, age, r.latest), r.changed
}

// GET /state -> {"age_ms":N,"state":{...}} or {"age_ms":null,"state":null}
func (r *Relay) handleState(w http.ResponseWriter, _ *http.Request) {
	r.Refresh()
	b, _ := r.snapshot()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Access-Control-Allow-Origin", "*")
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
	w.Header().Set("Access-Control-Allow-Origin", "*")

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
	w.Header().Set("Access-Control-Allow-Origin", "*")
	switch req.Method {
	case http.MethodOptions:
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		return
	case http.MethodPost:
	default:
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}

	action := strings.TrimSpace(req.FormValue("a"))
	if !allowedCommands[action] {
		http.Error(w, "unknown command", http.StatusBadRequest)
		return
	}
	seq, err := r.Enqueue(action)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Printf("cmd %d %s", seq, action)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"seq":%d}`, seq)
}

// Enqueue appends an action and atomically rewrites the command file.
func (r *Relay) Enqueue(action string) (int64, error) {
	r.mu.Lock()
	r.seq++
	seq := r.seq
	r.queue = append(r.queue, fmt.Sprintf("%d %s", seq, action))
	if len(r.queue) > keepCommands {
		r.queue = r.queue[len(r.queue)-keepCommands:]
	}
	data := strings.Join(r.queue, "\n") + "\n"
	r.mu.Unlock()

	tmp := r.cmdPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(data), 0o644); err != nil {
		return 0, err
	}
	return seq, os.Rename(tmp, r.cmdPath())
}
