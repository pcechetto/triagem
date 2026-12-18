package server

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/report"
)

var (
	alertToken    = strings.Repeat("a", 64)
	downloadToken = strings.Repeat("b", 64)
	t0            = time.Date(2026, 12, 18, 15, 10, 0, 0, time.UTC)
)

// clock is a time source the tests move by hand.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *clock) add(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type fixture struct {
	*Server
	dir  string
	clk  *clock
	logs *safeBuffer
}

type safeBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *safeBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

func writeFile(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func newFixture(t *testing.T, change func(*Config)) fixture {
	t.Helper()
	secrets, dir, clk, logs := t.TempDir(), t.TempDir(), &clock{t: t0}, &safeBuffer{}
	cfg := Config{
		Collect: func(_ context.Context, tg Target) (*evidence.Package, error) {
			return evidence.NewPackage("pod", tg.Namespace+"/"+tg.Name, clk.now()), nil
		},
		Dir: dir, Location: time.UTC,
		AlertTokenFile: writeFile(t, filepath.Join(secrets, "alert"), alertToken+"\n"),
		ReadTokenFile:  writeFile(t, filepath.Join(secrets, "read"), downloadToken),
		Keep:           10, MaxAge: 24 * time.Hour, Cooldown: 30 * time.Minute, Timeout: 5 * time.Second,
		Workers: 1, QueueSize: 10, Log: slog.New(slog.NewJSONHandler(logs, nil)), Now: clk.now,
	}
	if change != nil {
		change(&cfg)
	}
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return fixture{s, dir, clk, logs}
}

func (f fixture) do(method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.Handler().ServeHTTP(w, r)
	return w
}

// drain does the queued collections in the test goroutine.
func (f fixture) drain() {
	for {
		select {
		case a := <-f.queue.jobs:
			f.queue.done(a, f.collect(context.Background(), a))
		default:
			return
		}
	}
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("response is not JSON: %v\n%s", err, w.Body)
	}
	return v
}

func TestAlertmanager(t *testing.T) {
	body, err := os.ReadFile("testdata/alertmanager.json")
	if err != nil {
		t.Fatal(err)
	}
	f := newFixture(t, nil)
	w := f.do("POST", "/v1/alertmanager", alertToken, string(body))
	if w.Code != http.StatusAccepted {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	resp := decode[response](t, w)
	if len(resp.Accepted) != 2 || resp.Accepted[0].Target != "pod shop/api-7c9f8d6b5-x2k4q" || resp.Accepted[1].Target != "deploy shop/web" {
		t.Errorf("accepted = %+v", resp.Accepted)
	}
	if len(resp.Skipped) != 3 ||
		!strings.Contains(resp.Skipped[0].Reason, "this workload") || // second pod of the same Deployment
		resp.Skipped[1].Reason != "alert is not firing" ||
		!strings.Contains(resp.Skipped[2].Reason, "no target in the labels") {
		t.Errorf("skipped = %+v", resp.Skipped)
	}

	f.drain()
	list := decode[struct{ Packages []entry }](t, f.do("GET", "/v1/packages", downloadToken, "")).Packages
	if len(list) != 2 {
		t.Fatalf("packages = %+v", list)
	}
	var name string
	for _, e := range list {
		if e.Alert == "KubePodCrashLooping" && e.Source == "alertmanager" {
			name = e.Name
		}
	}
	ev, err := os.ReadFile(filepath.Join(f.dir, name, "evidence.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p evidence.Package
	if err := json.Unmarshal(ev, &p); err != nil {
		t.Fatal(err)
	}
	tr := p.Trigger
	if tr == nil || tr.ID != "a1b2c3d4e5f60718" || !tr.ReceivedAt.Equal(t0) || tr.StartsAt == nil || tr.Labels["severity"] != "warning" {
		t.Errorf("trigger = %+v", tr)
	}
	summary, _ := os.ReadFile(filepath.Join(f.dir, name, "summary.md"))
	if !strings.Contains(string(summary), "Triggered by: alertmanager, alert `KubePodCrashLooping`") {
		t.Errorf("summary.md without the alert:\n%s", summary)
	}
	for what, s := range map[string]string{"evidence.json": string(ev), "summary.md": string(summary), "log": f.logs.String()} {
		if strings.Contains(s, "leaked") || strings.Contains(s, alertToken) || strings.Contains(s, downloadToken) {
			t.Errorf("%s has a credential:\n%s", what, s)
		}
	}
}

func TestTargetFromLabels(t *testing.T) {
	cases := []struct {
		name   string
		labels map[string]string
		want   string // empty: no target
	}{
		{"pod", map[string]string{"namespace": "shop", "pod": "api-1"}, "pod shop/api-1"},
		{"pod wins over node", map[string]string{"namespace": "shop", "pod": "api-1", "node": "n1"}, "pod shop/api-1"},
		{"exported labels win", map[string]string{"namespace": "monitoring", "pod": "exporter-0", "exported_namespace": "shop", "exported_pod": "api-1"}, "pod shop/api-1"},
		{"deployment with the exporter's pod", map[string]string{"namespace": "shop", "deployment": "web", "pod": "kube-state-metrics-0"}, "deploy shop/web"},
		{"node with the exporter's pod", map[string]string{"namespace": "monitoring", "node": "n1", "pod": "prom-kube-state-metrics-1"}, "node n1"},
		{"the exporter itself", map[string]string{"namespace": "monitoring", "pod": "kube-state-metrics-0"}, "pod monitoring/kube-state-metrics-0"},
		{"node", map[string]string{"node": "worker-1.example"}, "node worker-1.example"},
		{"pod without namespace", map[string]string{"pod": "api-1"}, ""},
		{"nothing", map[string]string{"severity": "none"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := targetFromLabels(c.labels)
			if ok != (c.want != "") || ok && got.String() != c.want {
				t.Errorf("target = %v %v, want %q", got, ok, c.want)
			}
		})
	}
}

func TestGeneric(t *testing.T) {
	cases := []struct {
		name, body string
		status     int
		want       string
	}{
		{"namespace and name", `{"target":"shop/api","alert":"High error rate","id":"42"}`, 202, "auto shop/api"},
		{"separate namespace", `{"target":"api","namespace":"shop","kind":"deploy"}`, 202, "deploy shop/api"},
		{"name only", `{"target":"api"}`, 202, "auto api"},
		{"node", `{"target":"worker-1","kind":"node"}`, 202, "node worker-1"},
		{"node with namespace", `{"target":"shop/worker-1","kind":"node"}`, 400, ""},
		{"macro not expanded", `{"target":"{HOST.NAME}"}`, 400, ""},
		{"path in the name", `{"target":"shop/../secrets"}`, 400, ""},
		{"path in the namespace", `{"target":"api","namespace":"../x"}`, 400, ""},
		{"namespace conflict", `{"target":"shop/api","namespace":"other"}`, 400, ""},
		{"unknown kind", `{"target":"shop/api","kind":"secret"}`, 400, ""},
		{"empty", `{}`, 400, ""},
		{"not JSON", `target=api`, 400, ""},
		{"too big", `{"target":"` + strings.Repeat("a", maxBody) + `"}`, 413, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newFixture(t, nil).do("POST", "/v1/collect", alertToken, c.body)
			if w.Code != c.status {
				t.Fatalf("status %d, want %d: %s", w.Code, c.status, w.Body)
			}
			if c.want != "" {
				if r := decode[response](t, w); len(r.Accepted) != 1 || r.Accepted[0].Target != c.want {
					t.Errorf("response = %+v", r)
				}
			}
		})
	}
}

func TestAuth(t *testing.T) {
	f := newFixture(t, nil)
	valid := `{"target":"shop/api"}`
	cases := []struct {
		name, method, path, token string
		status                    int
	}{
		{"alert without token", "POST", "/v1/collect", "", 401},
		{"alert with wrong token", "POST", "/v1/collect", strings.Repeat("c", 64), 401},
		{"alert with the read token", "POST", "/v1/collect", downloadToken, 401},
		{"alertmanager with the read token", "POST", "/v1/alertmanager", downloadToken, 401},
		{"list without token", "GET", "/v1/packages", "", 401},
		{"list with the alert token", "GET", "/v1/packages", alertToken, 401},
		{"download with the alert token", "GET", "/v1/packages/20261218T151000Z_pod_shop_api", alertToken, 401},
		{"part of the token", "GET", "/v1/packages", downloadToken[:40], 401},
		{"list", "GET", "/v1/packages", downloadToken, 200},
		{"alert", "POST", "/v1/collect", alertToken, 202},
		{"health needs none", "GET", "/healthz", "", 200},
		{"ready needs none", "GET", "/readyz", "", 200},
		{"wrong method", "DELETE", "/v1/packages", downloadToken, 405},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if w := f.do(c.method, c.path, c.token, valid); w.Code != c.status {
				t.Errorf("status %d, want %d: %s", w.Code, c.status, w.Body)
			}
		})
	}
	if n := len(f.queue.jobs); n != 1 {
		t.Errorf("%d collections queued, want only the authorized one", n)
	}
	r := httptest.NewRequest("GET", "/v1/packages", nil)
	r.SetBasicAuth("x", downloadToken)
	w := httptest.NewRecorder()
	if f.Handler().ServeHTTP(w, r); w.Code != 401 {
		t.Errorf("Basic accepted: %d", w.Code)
	}
}

func TestTokenRotation(t *testing.T) {
	f := newFixture(t, nil)
	next := strings.Repeat("d", 64)
	writeFile(t, f.cfg.ReadTokenFile, next)
	if a, b := f.do("GET", "/v1/packages", downloadToken, "").Code, f.do("GET", "/v1/packages", next, "").Code; a != 401 || b != 200 {
		t.Errorf("after the change: old token %d, new token %d", a, b)
	}
	// Equal tokens would give the monitoring tool access to the logs.
	writeFile(t, f.cfg.ReadTokenFile, alertToken)
	if c := f.do("GET", "/v1/packages", alertToken, "").Code; c != 500 {
		t.Errorf("equal tokens accepted: %d", c)
	}
}

func TestNewRefusesBadTokens(t *testing.T) {
	d := t.TempDir()
	good, other := writeFile(t, filepath.Join(d, "good"), alertToken), writeFile(t, filepath.Join(d, "same"), alertToken)
	short := writeFile(t, filepath.Join(d, "short"), "short")
	base := Config{Dir: t.TempDir(), Keep: 1, MaxAge: 1, Timeout: 1, Workers: 1, QueueSize: 1}
	for name, files := range map[string][2]string{
		"none": {"", ""}, "missing file": {good, filepath.Join(d, "nope")}, "short": {good, short}, "equal": {good, other},
	} {
		cfg := base
		cfg.AlertTokenFile, cfg.ReadTokenFile = files[0], files[1]
		if _, err := New(cfg); err == nil {
			t.Errorf("%s: server created", name)
		} else if strings.Contains(err.Error(), alertToken) {
			t.Errorf("%s: token in the error: %v", name, err)
		}
	}
}

func TestQueue(t *testing.T) {
	failNext := true
	f := newFixture(t, func(c *Config) {
		c.QueueSize = 1
		ok := c.Collect
		c.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
			if failNext {
				failNext = false
				return nil, errors.New("not found")
			}
			return ok(ctx, tg)
		}
	})
	post := func(target string) int {
		w := f.do("POST", "/v1/collect", alertToken, `{"target":"`+target+`"}`)
		if r := (decode[response](t, w)); w.Code == 202 && len(r.Accepted) == 0 {
			return 0 // answered, but skipped
		}
		return w.Code
	}
	step := func(what, target string, want int) {
		t.Helper()
		if got := post(target); got != want {
			t.Errorf("%s: got %d, want %d", what, got, want)
		}
	}
	step("first", "shop/api-7c9f8d6b5-x2k4q", 202)
	step("same workload, waiting", "shop/api-7c9f8d6b5-zzzzz", 0)
	step("queue full", "shop/other", 503)
	f.drain() // fails
	step("after a failure", "shop/api-7c9f8d6b5-x2k4q", 202)
	f.drain()
	f.clk.add(29 * time.Minute)
	step("in the cooldown", "shop/api", 0)
	step("same name, other namespace", "bank/api", 202)
	f.drain()
	f.clk.add(2 * time.Minute)
	step("after the cooldown", "shop/api", 202)
	if n := f.queue.close(); n != 1 {
		t.Errorf("close lost %d, want 1", n)
	}
	step("closed", "shop/new", 503)
}

func TestPanicDoesNotStopTheServer(t *testing.T) {
	f := newFixture(t, func(c *Config) {
		c.Collect = func(context.Context, Target) (*evidence.Package, error) { panic("unexpected") }
	})
	f.do("POST", "/v1/collect", alertToken, `{"target":"shop/api"}`)
	f.drain()
	if !strings.Contains(f.logs.String(), "collection panicked") {
		t.Error("panic not logged")
	}
}

func TestPrune(t *testing.T) {
	f := newFixture(t, func(c *Config) { c.Keep = 2 })
	for _, n := range []string{
		"20261218T150000Z_pod_shop_a", "20261218T140000Z_pod_shop_b", "20261218T130000Z_pod_shop_c", // over the count
		"notes", "20261201T000000Z_backup", // not packages
	} {
		if err := os.Mkdir(filepath.Join(f.dir, n), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(f.dir, "20261201T000000Z_pod_shop_file"), "x")
	check := func(what string, gone ...string) {
		t.Helper()
		removed, err := f.store.prune()
		if err != nil || strings.Join(removed, " ") != strings.Join(gone, " ") {
			t.Errorf("%s: removed %v (%v), want %v", what, removed, err, gone)
		}
	}
	check("count", "20261218T130000Z_pod_shop_c")
	f.clk.add(23*time.Hour + 30*time.Minute) // a is 23h40 old, b is 24h40
	check("age", "20261218T140000Z_pod_shop_b")
	for _, n := range []string{"notes", "20261201T000000Z_backup", "20261201T000000Z_pod_shop_file"} {
		if _, err := os.Stat(filepath.Join(f.dir, n)); err != nil {
			t.Errorf("%s is not a package and was removed", n)
		}
	}
}

func TestOpenRemovesHalfWritten(t *testing.T) {
	dir := t.TempDir()
	left := filepath.Join(dir, report.TempPrefix+"123")
	if err := os.Mkdir(left, 0o700); err != nil {
		t.Fatal(err)
	}
	newFixture(t, func(c *Config) { c.Dir = dir })
	if _, err := os.Stat(left); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("half-written package kept: %v", err)
	}
}

func TestDownload(t *testing.T) {
	f := newFixture(t, func(c *Config) {
		c.Collect = func(context.Context, Target) (*evidence.Package, error) {
			p := evidence.NewPackage("pod", "shop/api", t0)
			p.AddFile("logs/app.log", []byte("line\n"))
			return p, nil
		}
	})
	outside := writeFile(t, filepath.Join(t.TempDir(), "secret"), "outside")
	f.do("POST", "/v1/collect", alertToken, `{"target":"shop/api"}`)
	f.drain()
	const name = "20261218T151000Z_pod_shop_api"
	// A link inside the package and one in place of a package must not be followed.
	if err := os.Symlink(outside, filepath.Join(f.dir, name, "raw", "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(f.dir, "20261218T151000Z_pod_shop_link")); err != nil {
		t.Fatal(err)
	}

	w := f.do("GET", "/v1/packages/"+name, downloadToken, "")
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Disposition"), name+".tar.gz") {
		t.Fatalf("status %d, headers %v", w.Code, w.Header())
	}
	gz, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(tr)
		files[h.Name] = string(b)
		if h.Mode&0o077 != 0 {
			t.Errorf("%s readable by others: %o", h.Name, h.Mode)
		}
	}
	for _, want := range []string{"/", "/evidence.json", "/summary.md", "/raw/logs/app.log"} {
		if _, ok := files[name+want]; !ok {
			t.Errorf("archive without %s: %v", want, files)
		}
	}
	if len(files) != 6 { // the 4 above, raw/ and raw/logs/
		t.Errorf("unexpected files: %v", files)
	}

	for _, bad := range []string{
		"20261218T151000Z_pod_shop_none", "20261218T151000Z_pod_shop_link", "..%2F..%2Fetc%2Fpasswd", "%2e%2e",
		name + "%2F..%2F..", name + "%2Fraw", "notes",
	} {
		if w := f.do("GET", "/v1/packages/"+bad, downloadToken, ""); w.Code == 200 || strings.Contains(w.Body.String(), "outside") {
			t.Errorf("%s: status %d %s", bad, w.Code, w.Body)
		}
	}
}

// TestRun covers the real server: it collects, waits for the collection in
// progress when told to stop and returns.
func TestRun(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	f := newFixture(t, func(c *Config) {
		ok := c.Collect
		c.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
			close(started)
			<-release
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return ok(ctx, tg)
		}
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	ended := make(chan error, 1)
	go func() { ended <- f.Run(ctx, ln) }()

	req, _ := http.NewRequest("POST", "http://"+ln.Addr().String()+"/v1/collect", strings.NewReader(`{"target":"shop/api"}`))
	req.Header.Set("Authorization", "Bearer "+alertToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 202 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	<-started
	stop()
	select {
	case err := <-ended:
		t.Fatalf("stopped with a collection in progress: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("did not stop")
	}
	if n, _ := f.store.names(); len(n) != 1 {
		t.Errorf("packages after the stop: %v", n)
	}
}
