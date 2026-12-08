package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T) (*Relay, *httptest.Server) {
	t.Helper()
	r := NewRelay(t.TempDir())
	web, err := fs.Sub(webFS, "web")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(r.Handler(web))
	t.Cleanup(srv.Close)
	return r, srv
}

type stateResp struct {
	AgeMs *int64          `json:"age_ms"`
	State json.RawMessage `json:"state"`
}

func getState(t *testing.T, srv *httptest.Server) stateResp {
	t.Helper()
	res, err := http.Get(srv.URL + "/state")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var s stateResp
	if err := json.NewDecoder(res.Body).Decode(&s); err != nil {
		t.Fatalf("state is not JSON: %v", err)
	}
	return s
}

func postCmd(srv *httptest.Server, action string) (*http.Response, error) {
	return http.PostForm(srv.URL+"/cmd", url.Values{"a": {action}})
}

func TestStateMissing(t *testing.T) {
	_, srv := newTestServer(t)
	s := getState(t, srv)
	if s.AgeMs != nil || string(s.State) != "null" {
		t.Fatalf("want null state, got age=%v state=%s", s.AgeMs, s.State)
	}
}

func TestStateServesScriptJSON(t *testing.T) {
	r, srv := newTestServer(t)
	want := `{"mode":"Main","qlinks":[]}`
	os.WriteFile(filepath.Join(r.Dir, "state.json"), []byte(want), 0o644)
	s := getState(t, srv)
	if string(s.State) != want || s.AgeMs == nil {
		t.Fatalf("got state=%s age=%v", s.State, s.AgeMs)
	}
}

func TestStateFallsBackToLastGoodOnPartialWrite(t *testing.T) {
	r, srv := newTestServer(t)
	p := filepath.Join(r.Dir, "state.json")
	os.WriteFile(p, []byte(`{"mode":"Good"}`), 0o644)
	getState(t, srv)
	os.WriteFile(p, []byte(`{"mode":"Ha`), 0o644) // torn write
	if s := getState(t, srv); string(s.State) != `{"mode":"Good"}` {
		t.Fatalf("want last good copy, got %s", s.State)
	}
}

func TestCmdWhitelist(t *testing.T) {
	_, srv := newTestServer(t)
	for _, a := range []string{"", "rm -rf /", "NEXT", "next; reboot", "prev", "next", "bank1", "bank-0", "bank-5", "mode-0", "mode-16", "qlink next", "raw 90 00 7f"} {
		res, err := postCmd(srv, a)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%q: want 400, got %d", a, res.StatusCode)
		}
	}
	res, _ := http.Get(srv.URL + "/cmd?a=next")
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET /cmd: want 405, got %d", res.StatusCode)
	}
}

func TestCmdFileFormatAndOrdering(t *testing.T) {
	r, srv := newTestServer(t)
	for _, a := range []string{"new"} {
		res, err := postCmd(srv, a)
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("%s: %v %v", a, err, res.Status)
		}
	}
	b, err := os.ReadFile(filepath.Join(r.Dir, "cmd"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 1 {
		t.Fatalf("want 1 line, got %q", lines)
	}
	var prev int64
	for i, want := range []string{"new"} {
		var seq int64
		var action string
		if _, err := fmt.Sscan(lines[i], &seq, &action); err != nil || action != want || seq <= prev {
			t.Fatalf("line %d = %q", i, lines[i])
		}
		prev = seq
	}
}

func TestCmdQueueIsBounded(t *testing.T) {
	r, _ := newTestServer(t)
	for i := 0; i < keepCommands+10; i++ {
		if _, err := r.Enqueue("new"); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(filepath.Join(r.Dir, "cmd"))
	if n := strings.Count(string(b), "\n"); n != keepCommands {
		t.Fatalf("want %d lines, got %d", keepCommands, n)
	}
}

func TestServesPage(t *testing.T) {
	_, srv := newTestServer(t)
	res, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want %q", got, "no-store")
	}
	buf := new(strings.Builder)
	if _, err := io.Copy(buf, res.Body); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "<title>MPC Sidekick</title>") {
		t.Fatal("page not served")
	}
}

func TestEventsPushesChanges(t *testing.T) {
	r, srv := newTestServer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go r.Watch(ctx, 5*time.Millisecond)

	p := filepath.Join(r.Dir, "state.json")
	os.WriteFile(p, []byte(`{"mode":"One"}`), 0o644)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/events", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content-type %q", ct)
	}
	events := make(chan string, 8)
	go func() {
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			if line := sc.Text(); strings.HasPrefix(line, "data: ") {
				events <- strings.TrimPrefix(line, "data: ")
			}
		}
	}()
	next := func() stateResp {
		t.Helper()
		select {
		case e := <-events:
			var s stateResp
			if err := json.Unmarshal([]byte(e), &s); err != nil {
				t.Fatalf("bad event %q", e)
			}
			return s
		case <-time.After(500 * time.Millisecond):
			t.Fatal("no event within 500ms")
		}
		return stateResp{}
	}
	if s := next(); string(s.State) != `{"mode":"One"}` {
		t.Fatalf("first event %s", s.State)
	}
	start := time.Now()
	os.WriteFile(p, []byte(`{"mode":"Two"}`), 0o644)
	if s := next(); string(s.State) != `{"mode":"Two"}` {
		t.Fatalf("change event %s", s.State)
	}
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Fatalf("push took %v", d)
	}
}

func TestPanelCommandsGoToPanelFile(t *testing.T) {
	r, srv := newTestServer(t)
	for _, a := range []string{"bank-next", "bank-3", "new", "mode-15"} {
		res, err := postCmd(srv, a)
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("%s: %v %v", a, err, res.Status)
		}
		res.Body.Close()
	}
	panel, _ := os.ReadFile(filepath.Join(r.Dir, "panel-cmd"))
	lines := strings.Split(strings.TrimSpace(string(panel)), "\n")
	if len(lines) != 3 || !strings.HasSuffix(lines[0], " qlink next") || !strings.HasSuffix(lines[1], " qlink bank 3") ||
		!strings.HasSuffix(lines[2], " qlink mode 15") {
		t.Fatalf("panel-cmd = %q", panel)
	}
	script, _ := os.ReadFile(filepath.Join(r.Dir, "cmd"))
	if !strings.HasSuffix(strings.TrimSpace(string(script)), " new") || strings.Contains(string(script), "qlink") {
		t.Fatalf("cmd = %q", script)
	}
}

func TestStateIncludesPanel(t *testing.T) {
	r, srv := newTestServer(t)
	p := filepath.Join(r.Dir, "panel.json")
	os.WriteFile(p, []byte(`{"version":"0.3.0","bank":3,"can_select_bank":true,"mode":14,"can_select_mode":true,"reads":5}`), 0o644)
	var s struct {
		Panel *panelStatus `json:"panel"`
	}
	res, err := http.Get(srv.URL + "/state")
	if err != nil {
		t.Fatal(err)
	}
	json.NewDecoder(res.Body).Decode(&s)
	res.Body.Close()
	if s.Panel == nil || s.Panel.Bank == nil || *s.Panel.Bank != 3 || !s.Panel.CanSelectBank ||
		s.Panel.Mode == nil || *s.Panel.Mode != 14 || !s.Panel.CanSelectMode {
		t.Fatalf("panel = %+v", s.Panel)
	}

	old := time.Now().Add(-2 * panelStaleAfter) // the add-in stopped writing
	os.Chtimes(p, old, old)
	res, _ = http.Get(srv.URL + "/state")
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(b), `"panel":null`) {
		t.Fatalf("stale panel still served: %s", b)
	}
}

func TestQLinkEditsBecomeScriptCommands(t *testing.T) {
	r, srv := newTestServer(t)
	for _, f := range []url.Values{
		{"a": {"qset"}, "q": {"3"}, "v": {"0.5"}},
		{"a": {"qtwist"}, "q": {"15"}, "n": {"-4"}},
	} {
		res, err := http.PostForm(srv.URL+"/cmd", f)
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("%v: %v %v", f, err, res.Status)
		}
		res.Body.Close()
	}
	b, _ := os.ReadFile(filepath.Join(r.Dir, "cmd"))
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 || !strings.HasSuffix(lines[0], " qset 3 1 244") || !strings.HasSuffix(lines[1], " qtwist 15 124") {
		t.Fatalf("cmd = %q", b)
	}
	for _, f := range []url.Values{
		{"a": {"qset"}, "q": {"16"}, "v": {"0.5"}},
		{"a": {"qset"}, "q": {"1"}, "v": {"1.5"}},
		{"a": {"qset"}, "q": {"1"}, "v": {"NaN"}},
		{"a": {"qtwist"}, "q": {"1"}, "n": {"0"}},
		{"a": {"qtwist"}, "q": {"1"}, "n": {"200"}},
	} {
		res, err := http.PostForm(srv.URL+"/cmd", f)
		if err != nil || res.StatusCode != http.StatusBadRequest {
			t.Fatalf("%v: want 400, got %v %v", f, err, res.Status)
		}
		res.Body.Close()
	}
}

func TestKnobTurnsGoToPanelFile(t *testing.T) {
	r, srv := newTestServer(t)
	res, err := http.PostForm(srv.URL+"/cmd", url.Values{"a": {"knob"}, "bank": {"2"}, "knob": {"4"}, "n": {"-7"}})
	if err != nil || res.StatusCode != http.StatusOK {
		t.Fatalf("%v %v", err, res.Status)
	}
	res.Body.Close()
	b, _ := os.ReadFile(filepath.Join(r.Dir, "panel-cmd"))
	if !strings.HasSuffix(strings.TrimSpace(string(b)), " qlink turn 2 4 -7") {
		t.Fatalf("panel-cmd = %q", b)
	}
	for _, f := range []url.Values{
		{"a": {"knob"}, "bank": {"5"}, "knob": {"1"}, "n": {"1"}},
		{"a": {"knob"}, "bank": {"1"}, "knob": {"0"}, "n": {"1"}},
		{"a": {"knob"}, "bank": {"1"}, "knob": {"1"}, "n": {"0"}},
		{"a": {"knob"}, "bank": {"1"}, "knob": {"1"}, "n": {"128"}},
	} {
		res, err := http.PostForm(srv.URL+"/cmd", f)
		if err != nil || res.StatusCode != http.StatusBadRequest {
			t.Fatalf("%v: want 400, got %v %v", f, err, res.Status)
		}
		res.Body.Close()
	}
}
