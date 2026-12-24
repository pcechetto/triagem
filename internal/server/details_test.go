package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/report"
)

func TestNewRefusesBadLimits(t *testing.T) {
	good := newFixture(t, nil).cfg
	good.Dir = t.TempDir()
	for name, change := range map[string]func(*Config){
		"keep": func(c *Config) { c.Keep = 0 }, "age": func(c *Config) { c.MaxAge = 0 }, "size": func(c *Config) { c.MaxSize = 0 },
		"cooldown": func(c *Config) { c.Cooldown = -1 }, "timeout": func(c *Config) { c.Timeout = 0 },
		"workers": func(c *Config) { c.Workers = 0 }, "queue": func(c *Config) { c.QueueSize = 0 },
	} {
		cfg := good
		change(&cfg)
		if _, err := New(cfg); err == nil || !strings.Contains(err.Error(), "limits") {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The smallest that is accepted. Without a cooldown each alert is collected.
	good.Keep, good.MaxAge, good.MaxSize, good.Cooldown, good.Timeout, good.Workers, good.QueueSize = 1, 1, 1, 0, 1, 1, 1
	if _, err := New(good); err != nil {
		t.Errorf("the smallest limits: %v", err)
	}
	for _, files := range [][2]string{{"cert", ""}, {"", "key"}} {
		cfg := good
		cfg.TLSCert, cfg.TLSKey = files[0], files[1]
		if _, err := New(cfg); err == nil || !strings.Contains(err.Error(), "TLS") {
			t.Errorf("TLS with %v: %v", files, err)
		}
	}
}

// Only the scheme Bearer, and only the whole token.
func TestBearer(t *testing.T) {
	for header, want := range map[string]bool{
		"Bearer " + alertToken: true, "bearer " + alertToken: true, "Bearer  " + alertToken + " ": true,
		"Token " + alertToken: false, "Basic " + alertToken: false, alertToken: false, "Bearer": false, "Bearer ": false, "": false,
		"Bearer " + alertToken + "x": false,
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("Authorization", header)
		if got := bearer(r, alertToken); got != want {
			t.Errorf("%q: %t", header, got)
		}
	}
	dir := t.TempDir()
	for n, ok := range map[int]bool{minToken - 1: false, minToken: true} {
		v, err := readToken("alert", writeFile(t, filepath.Join(dir, fmt.Sprint(n)), strings.Repeat("a", n)+"\n"))
		if (err == nil) != ok || ok && len(v) != n {
			t.Errorf("%d characters: %q, %v", n, v, err)
		}
	}
}

// A restart keeps the packages: only what was being written goes away.
func TestOpenKeepsThePackages(t *testing.T) {
	dir := t.TempDir()
	const name = "20261218T140000Z_pod_shop_a"
	for _, d := range []string{name, "notes", report.TempPrefix + "1", report.TempPrefix + "2"} {
		if err := os.Mkdir(filepath.Join(dir, d), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(dir, report.TempPrefix+"file"), "x")
	f := newFixture(t, func(c *Config) { c.Dir = dir })
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if want := []string{report.TempPrefix + "file", name, "notes"}; !slices.Equal(got, want) || !f.store.exists(name) {
		t.Errorf("left %q, want %q", got, want)
	}
}

func TestSizes(t *testing.T) {
	f := newFixture(t, nil)
	const name = "20261218T140000Z_pod_shop_a"
	if err := os.MkdirAll(filepath.Join(f.dir, name, "raw"), 0o700); err != nil {
		t.Fatal(err)
	}
	for file, size := range map[string]int{"empty": 0, "one": 1, "block": 4096, "more": 4097, "raw/three": 3*4096 - 1} {
		writeFile(t, filepath.Join(f.dir, name, file), strings.Repeat("x", size))
	}
	// Blocks: 2 folders, 1 for the empty file, 1, 1, 2 and 3.
	if got := f.store.size(name); got != 10*4096 {
		t.Errorf("size %d, want %d", got, 10*4096)
	}
	if got := f.store.size("20261218T140000Z_pod_shop_none"); got != 0 {
		t.Errorf("size of what is gone: %d", got)
	}

	pod := evidence.NewPackage("pod", "shop/a", t0)
	pod.AddFile("a", make([]byte, 10))
	pod.AddFile("b", make([]byte, 5))
	dep := evidence.NewPackage("deploy", "shop/a", t0)
	dep.AddFile("c", make([]byte, 100))
	dep.AddSubpackage("pods/a", pod)
	dep.AddSubpackage("pods/b", pod)
	if got := rawSize(dep); got != 130 {
		t.Errorf("raw size %d, want 130", got)
	}
}

// No space, and no older package to remove: the error is the answer.
func TestNoSpaceAndNoPackage(t *testing.T) {
	f := newFixture(t, nil)
	tries := 0
	f.store.save = func(string, *evidence.Package, *time.Location) (string, error) {
		if tries++; tries > 1 {
			panic("tried again without removing anything")
		}
		return "", syscall.ENOSPC
	}
	name, removed, err := f.store.write(evidence.NewPackage("pod", "shop/a", t0))
	if name != "" || len(removed) != 0 || !errors.Is(err, syscall.ENOSPC) {
		t.Errorf("%q, removed %v, %v", name, removed, err)
	}
}

func TestPruneAtTheLimits(t *testing.T) {
	const a, b = "20261218T150000Z_pod_shop_a", "20261218T140000Z_pod_shop_b"
	f := newFixture(t, func(c *Config) { c.MaxSize = 4 * 4096 }) // two packages of a folder and a file
	f.addPackage(t, a, 1)
	f.addPackage(t, b, 1)
	f.clk.t = time.Date(2026, 12, 19, 14, 0, 0, 0, time.UTC) // b is 24 h old
	if f.prune(); strings.Contains(f.logs.String(), "removed") {
		t.Errorf("removed at the limit:\n%s", f.logs)
	}
	f.clk.add(time.Second)
	if f.prune(); !strings.Contains(f.logs.String(), `"msg":"old packages removed","packages":["`+b+`"]`) {
		t.Errorf("not in the log:\n%s", f.logs)
	}
	if err := os.RemoveAll(f.dir); err != nil {
		t.Fatal(err)
	}
	f.store.root.Close()
	if f.prune(); !strings.Contains(f.logs.String(), "removing old packages") {
		t.Errorf("failure not in the log:\n%s", f.logs)
	}
}

func TestAlertsOfOnePackageLimit(t *testing.T) {
	f := newFixture(t, nil)
	const name = "20261218T140000Z_node_n1"
	f.addPackage(t, name, 1)
	var full evidence.Alerts
	for i := range maxAlerts - 1 {
		full.Alerts = append(full.Alerts, evidence.CoveredAlert{Kind: "pod", Target: "shop/api", Alert: fmt.Sprintf("alert-%d", i)})
	}
	b, err := json.Marshal(full)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(f.dir, name, evidence.AlertsFile), string(b))
	add := func(alert string) error { return f.store.addAlert(name, podAlert(alert, "api", t0)) }
	if err := add("the last one"); err != nil {
		t.Errorf("at the limit: %v", err)
	}
	if err := add("one more"); err == nil {
		t.Error("over the limit")
	}
	if err := add("alert-0"); err != nil { // it is already there
		t.Error(err)
	}
	if as, err := f.store.alerts(name); err != nil || len(as) != maxAlerts {
		t.Errorf("%d alerts, %v", len(as), err)
	}
}

// The count of the alerts held limits what a workload keeps in memory.
func TestHeldCount(t *testing.T) {
	q, _, _, take := queueWith(t, 10, 30*time.Minute)
	offers(t, q, podAlert("Down", podA, t0), accepted)
	offers(t, q, podAlert("Down", podB, t0), held)
	offers(t, q, podAlert("Down", podC, t0), held)
	offers(t, q, podAlert("Down", "api", t0), held)
	for i, left := range []int{2, 1, 0} {
		if next, _ := q.done(take(), release); next == nil || q.held != left {
			t.Fatalf("%d: next %+v, %d held, want %d", i, next, q.held, left)
		}
	}
	if next, _ := q.done(take(), cool); next != nil || q.held != 0 {
		t.Errorf("next %+v, %d held", next, q.held)
	}
}

// Of the alerts held, the ones about what the package of the workload already answers
// are left behind, and the others stay in the count, with those of other workloads.
func TestHeldAlertAlreadyAnswered(t *testing.T) {
	q, clk, _, take := queueWith(t, 10, 30*time.Minute)
	offers(t, q, podAlert("Down", podA, t0), accepted)
	q.done(take(), cool)
	offers(t, q, podAlert("Down", "web-0", t0), accepted)
	offers(t, q, podAlert("Down", "web-1", t0), accepted) // of a StatefulSet: each pod is its own workload
	take()
	take()
	clk.add(10 * time.Minute)
	offers(t, q, podAlert("Restarts", podA, clk.now()), accepted)
	a := take()
	offers(t, q, podAlert("Down", podB, clk.now()), held)
	offers(t, q, podAlert("Pending", podC, clk.now()), held)
	offers(t, q, podAlert("Pending", "api", clk.now()), held)
	q.held += 5 // as if other workloads had 5
	if next, _ := q.done(a, release); next == nil || next.target.Name != podC || q.held != 6 {
		t.Fatalf("next %+v, %d held, want 6", next, q.held)
	}
}

func TestAnswerToAnAlert(t *testing.T) {
	f := newFixture(t, nil)
	send := func(alert string) response {
		return decode[response](t, f.do("POST", "/v1/collect", alertToken, `{"target":"shop/api","alert":"`+alert+`"}`))
	}
	if r := send("Down"); len(r.Accepted) != 1 || r.Accepted[0].Reason != "" {
		t.Errorf("collected now: %+v", r)
	}
	f.drain()
	f.clk.add(2 * time.Minute)
	if r := send("Restarts"); len(r.Accepted) != 1 || !strings.Contains(r.Accepted[0].Reason, "collected in 3m0s") {
		t.Errorf("collected later: %+v", r)
	}
	if logs := f.logs.String(); strings.Count(logs, `"in":"3m0s"`) != 1 {
		t.Errorf("wait in the log:\n%s", logs)
	}
}

// The number of the try, in the log, is the one that comes next.
func TestTriesInTheLog(t *testing.T) {
	f, tm, _ := failing(t, errRefused, errRefused, errRefused, errRefused)
	f.do("POST", "/v1/collect", alertToken, oneAlert)
	for f.drain(); tm.fire() > 0; f.drain() {
	}
	for _, want := range []string{`"in":"30s","try":2`, `"in":"2m0s","try":3`, `"in":"5m0s","try":4`, `"msg":"collection given up: it kept failing","alert":"Down","target":"auto shop/api","tries":4`} {
		if !strings.Contains(f.logs.String(), want) {
			t.Errorf("without %s in:\n%s", want, f.logs)
		}
	}
}

func TestNodeCooldown(t *testing.T) {
	for cooldown, want := range map[time.Duration]time.Duration{30 * time.Minute: 30 * time.Minute, 0: minNodeCooldown} {
		f := newFixture(t, func(c *Config) { c.Cooldown = cooldown })
		p := nodePackage{name: "x", at: t0}
		f.clk.add(want - time.Second)
		before := f.recent(p)
		f.clk.add(time.Second)
		if after := f.recent(p); !before || after {
			t.Errorf("cooldown %s: %t just before %s, %t then", cooldown, before, want, after)
		}
	}
}

// A stop says how many collections are lost, and only if there is one.
func TestStopInTheLog(t *testing.T) {
	for _, waiting := range []int{0, 2} {
		f := newFixture(t, nil)
		f.queue.after = (&timers{}).after // they wait for a new try
		for i := range waiting {
			if v, _ := f.queue.offer(podAlert("Down", fmt.Sprintf("pod-%d", i), t0)); v != accepted {
				t.Fatal(v)
			}
			f.queue.again(<-f.queue.jobs, time.Minute)
		}
		srv := httptest.NewUnstartedServer(nil)
		ctx, stop := context.WithCancel(t.Context())
		stop()
		if err := f.Run(ctx, srv.Listener); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(f.logs.String(), `"msg":"collections lost: they were still waiting in the queue","count":2`); got != (waiting > 0) || waiting == 0 && strings.Contains(f.logs.String(), "lost") {
			t.Errorf("%d waiting:\n%s", waiting, f.logs)
		}
	}
}
