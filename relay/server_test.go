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
	"runtime"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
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
	AgeMs  *int64          `json:"age_ms"`
	State  json.RawMessage `json:"state"`
	Routes json.RawMessage `json:"routes"`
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
	if res, _ := postCmd(srv, "new"); res.StatusCode != http.StatusBadRequest {
		t.Fatalf("new (create track) is no longer allowed: %v", res.Status)
	}
	for _, q := range []string{"3"} {
		res, err := http.PostForm(srv.URL+"/cmd", url.Values{"a": {"qtwist"}, "q": {q}, "n": {"4"}})
		if err != nil || res.StatusCode != http.StatusOK {
			t.Fatalf("qtwist: %v %v", err, res.Status)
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
	for i, want := range []string{"qtwist"} {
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
	for _, a := range []string{"bank-next", "bank-3", "mode-15"} {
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
	if strings.Contains(string(script), "qlink") {
		t.Fatalf("panel commands leaked into the script's file: %q", script)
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

type fakeMidi struct{ sent [][3]byte }

func (f *fakeMidi) CC(ch, cc, val byte) error {
	f.sent = append(f.sent, [3]byte{ch, cc, val})
	return nil
}

func postTurn(t *testing.T, srv *httptest.Server, f url.Values) (int, string) {
	t.Helper()
	f.Set("a", "turn")
	res, err := http.PostForm(srv.URL+"/cmd", f)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestTurnPicksTheBestRoute(t *testing.T) {
	r, srv := newTestServer(t)
	turn := url.Values{"q": {"7"}, "n": {"-70"}, "bank": {"2"}, "knob": {"4"}}

	// Nothing available: the script's Twist.
	if code, body := postTurn(t, srv, turn); code != 200 || body != `{"via":"twist"}` {
		t.Fatalf("no routes: %d %s", code, body)
	}
	b, _ := os.ReadFile(filepath.Join(r.Dir, "cmd"))
	if !strings.HasSuffix(strings.TrimSpace(string(b)), " qtwist 7 58") {
		t.Fatalf("cmd = %q", b)
	}

	// The add-in can select banks: it turns the knob.
	os.WriteFile(filepath.Join(r.Dir, "panel.json"), []byte(`{"bank":1,"can_select_bank":true}`), 0o644)
	r.Refresh()
	if code, body := postTurn(t, srv, turn); code != 200 || body != `{"via":"panel"}` {
		t.Fatalf("panel: %d %s", code, body)
	}
	b, _ = os.ReadFile(filepath.Join(r.Dir, "panel-cmd"))
	if !strings.HasSuffix(strings.TrimSpace(string(b)), " qlink turn 2 4 -70") {
		t.Fatalf("panel-cmd = %q", b)
	}

	// A MIDI port and the script's bindings: native, in chunks of at most 63.
	m := &fakeMidi{}
	r.Midi = m
	os.WriteFile(filepath.Join(r.Dir, "state.json"), []byte(`{"qlinks":[],"caps":{"native_qlinks":true}}`), 0o644)
	r.Refresh()
	if code, body := postTurn(t, srv, turn); code != 200 || body != `{"via":"native"}` {
		t.Fatalf("native: %d %s", code, body)
	}
	if want := [][3]byte{{0, 27, 65}, {0, 27, 121}}; fmt.Sprint(m.sent) != fmt.Sprint(want) {
		t.Fatalf("sent %v, want %v", m.sent, want)
	}
	s := getState(t, srv)
	if !strings.Contains(string(s.Routes), `"qlink.turn":"native"`) {
		t.Fatalf("routes = %s", s.Routes)
	}

	// via forces a route; bad input is refused.
	if code, body := postTurn(t, srv, url.Values{"q": {"7"}, "n": {"1"}, "via": {"twist"}}); code != 200 || body != `{"via":"twist"}` {
		t.Fatalf("forced: %d %s", code, body)
	}
	for _, f := range []url.Values{{"q": {"16"}, "n": {"1"}}, {"q": {"1"}, "n": {"0"}}, {"q": {"1"}, "n": {"128"}}, {"q": {"1"}, "n": {"1"}, "via": {"x"}}} {
		if code, _ := postTurn(t, srv, f); code != http.StatusBadRequest {
			t.Fatalf("%v: want 400, got %d", f, code)
		}
	}
}

func TestPosNeedsTheNativeRoute(t *testing.T) {
	r, srv := newTestServer(t)
	pos := url.Values{"a": {"pos"}, "q": {"3"}, "v": {"0.5"}}
	res, _ := http.PostForm(srv.URL+"/cmd", pos)
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("want 409 without the port, got %d", res.StatusCode)
	}
	m := &fakeMidi{}
	r.Midi = m
	os.WriteFile(filepath.Join(r.Dir, "state.json"), []byte(`{"caps":{"native_qlinks":true}}`), 0o644)
	r.Refresh()
	res, _ = http.PostForm(srv.URL+"/cmd", pos)
	if res.StatusCode != 200 || fmt.Sprint(m.sent) != "[[1 23 64]]" {
		t.Fatalf("got %d, sent %v", res.StatusCode, m.sent)
	}
}

func TestTrackSetting(t *testing.T) {
	esc := func(s string) string {
		return strings.NewReplacer(`"`, "&quot;", "\n", "&#10;").Replace(s)
	}
	entry := func(name string, typ int, track bool) string {
		return fmt.Sprintf("{\n \"type\": %d,\n \"deviceName\": \"%s\",\n \"deviceId\": \"129-0\",\n \"track\": %t,\n \"global\": false\n}", typ, name, track)
	}
	settings := func(entries ...string) []byte {
		return []byte(`<VALUE name="Devices" val="` + esc("{\"value0\": ["+strings.Join(entries, ",")+"]}") + `"/>`)
	}
	cases := []struct {
		in   []byte
		want string
	}{
		{settings(entry("MPC Sidekick", 0, false)), "off"},
		{settings(entry("MPC Sidekick", 0, true)), "on"},
		{settings(entry("Other", 0, false)), "on"},        // no entry: the MPC's default
		{settings(entry("MPC Sidekick", 1, false)), "on"}, // an output entry doesn't count
		{settings(entry("MPC Sidekick", 1, true), entry("MPC Sidekick", 0, false)), "off"},
	}
	for i, c := range cases {
		if got := trackSetting(c.in); got != c.want {
			t.Errorf("case %d: got %q, want %q", i, got, c.want)
		}
	}
}

func TestUninstalledNeedsBothGone(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "addin.manifest"), nil, 0o644)
	os.WriteFile(filepath.Join(d, "sidekick"), nil, 0o755)
	if uninstalled(d) {
		t.Fatal("installed folder read as uninstalled")
	}
	os.Remove(filepath.Join(d, "sidekick")) // mid-upgrade: binary replaced
	if uninstalled(d) {
		t.Fatal("upgrade read as uninstall")
	}
	os.Remove(filepath.Join(d, "addin.manifest"))
	if !uninstalled(d) {
		t.Fatal("uninstall not seen")
	}
}

func TestWatchFilesSignalsOnReplace(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := watchFiles(ctx, dir, []string{"state.json"}, time.Hour)
	os.WriteFile(filepath.Join(dir, "state.json.tmp"), []byte("{}"), 0o644)
	os.Rename(filepath.Join(dir, "state.json.tmp"), filepath.Join(dir, "state.json"))
	select {
	case <-ch:
	case <-time.After(2 * time.Second):
		if runtime.GOOS == "linux" {
			t.Fatal("no signal after replacing state.json")
		}
	}
}

func TestCPUMeterAveragesAWindow(t *testing.T) {
	var m cpuMeter
	t0 := time.Unix(0, 0)
	if _, ok := m.percent(t0, 0); ok {
		t.Fatal("no figure before a full window")
	}
	if _, ok := m.percent(t0.Add(cpuWindow/2), 10*time.Millisecond); ok {
		t.Fatal("no figure before a full window")
	}
	if p, ok := m.percent(t0.Add(cpuWindow), cpuWindow/100); !ok || p < 0.99 || p > 1.01 {
		t.Fatalf("got %v %v, want 1%%", p, ok)
	}
}

func TestStateCarriesThePageVersion(t *testing.T) {
	r, srv := newTestServer(t)
	r.WebVersion = "abc123"
	res, err := http.Get(srv.URL + "/state")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var s struct{ Web string }
	json.NewDecoder(res.Body).Decode(&s)
	if s.Web != "abc123" {
		t.Fatalf("web %q", s.Web)
	}
	if v := webVersion(fstest.MapFS{"index.html": {Data: []byte("x")}}); len(v) != 12 {
		t.Fatalf("webVersion %q", v)
	}
}

func TestCleanUpRemovesTheRelaysOwnFilesAndTheEmptyAddinFolder(t *testing.T) {
	addin := filepath.Join(t.TempDir(), "sidekick")
	shm := filepath.Join(t.TempDir(), "mpc-sidekick")
	os.MkdirAll(addin, 0o755)
	os.MkdirAll(shm, 0o755)
	for _, f := range []string{"pairs.json", "pairing-forget"} {
		os.WriteFile(filepath.Join(addin, f), []byte("x"), 0o600)
	}
	os.WriteFile(filepath.Join(shm, "state.json"), []byte("{}"), 0o644)
	cleanUp(shm, addin)
	for _, d := range []string{addin, shm} {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Fatalf("%s is still there", d)
		}
	}
	// A folder with someone else's file in it stays.
	os.MkdirAll(addin, 0o755)
	os.WriteFile(filepath.Join(addin, "theirs.txt"), []byte("x"), 0o644)
	cleanUp(shm, addin)
	if _, err := os.Stat(filepath.Join(addin, "theirs.txt")); err != nil {
		t.Fatal("a file Sidekick didn't make was removed")
	}
}

func TestProtectRefusesOtherSites(t *testing.T) {
	h := protect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok") }))
	try := func(method, host string, header bool) int {
		req := httptest.NewRequest(method, "http://"+host+"/cmd", strings.NewReader("a=bank-next"))
		if header {
			req.Header.Set("X-Sidekick", "1")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if try("POST", "192.168.1.196:6740", true) != 200 || try("GET", "192.168.1.196:6740", false) != 200 {
		t.Fatal("the page's own requests pass")
	}
	if try("POST", "192.168.1.196:6740", false) != 403 {
		t.Fatal("a POST without the header (a form on another site) is refused")
	}
	if try("GET", "evil.example:6740", false) != 421 {
		t.Fatal("another site's domain name pointed at the MPC is refused")
	}
	for _, ok := range []string{"localhost:6740", "[::1]:6740", "mpc-live-iii.local:6740"} {
		if try("GET", ok, false) != 200 {
			t.Fatalf("%s should pass", ok)
		}
	}
}

func TestRangeCommand(t *testing.T) {
	form := func(kv string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/cmd", strings.NewReader(kv))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return req
	}
	for in, want := range map[string]string{
		"q=1&t=1&k=p&lo=0&hi=950&flip=1&curve=1": "qlink learn span 1 1 p 0 950 1 1",
		"q=16&t=8&k=i&lo=-&hi=1000":              "qlink learn span 16 8 i - 1000 - -",
	} {
		got, err := rangeCommand(form(in))
		if err != nil || got != want {
			t.Errorf("%s: got %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"q=0&t=1&k=p", "q=1&t=9&k=p", "q=1&t=1&k=x", "q=1&t=1&k=p&hi=1001", "q=1&t=1&k=p&flip=2", "q=1&t=1&k=p&curve=3"} {
		if _, err := rangeCommand(form(bad)); err == nil {
			t.Errorf("%s: accepted", bad)
		}
	}
	// Go's form parser drops a pair with a ';' in it: the field falls back to "keep", nothing gets through.
	if got, _ := rangeCommand(form("q=1&t=1&k=p&lo=1;rm")); strings.Contains(got, "rm") {
		t.Errorf("injected: %q", got)
	}
}

// A tap on a Q-Link sends two commands at once (its bank, and which Q-Link to report): both must land.
func TestCommandsSentAtOnce(t *testing.T) {
	r := NewRelay(t.TempDir())
	const n = 24 // under keepCommands, so the file holds them all
	errs := make(chan error, n)
	for i := range n {
		go func() {
			_, err := r.EnqueuePanel(fmt.Sprintf("qlink learn select %d", i))
			errs <- err
		}()
	}
	for range n {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	b, err := os.ReadFile(r.panelCmds.path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != n {
		t.Fatalf("%d commands in the file, want %d", len(lines), n)
	}
	last := int64(0)
	for _, l := range lines {
		seq, _ := strconv.ParseInt(strings.Fields(l)[0], 10, 64)
		if seq <= last {
			t.Fatalf("out of order: %d after %d", seq, last)
		}
		last = seq
	}
}
