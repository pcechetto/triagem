package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// lab simulates the collections of a cluster in which some nodes lost contact.
type lab struct {
	mu        sync.Mutex
	clk       *clock
	lost      map[string]bool     // nodes
	pods      map[string]string   // pod -> node
	problems  map[string][]string // pod -> hypotheses of its own
	nodeErr   error               // of the collection of a node
	nodeBack  bool                // the node answers again when it is collected
	nodeReads int
	full      int // collections of pods
	asked     int // times only the lost node was looked for
}

func (l *lab) onlyLostNode(_ context.Context, _, pod string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.asked++
	if n := l.pods[pod]; l.lost[n] && len(l.problems[pod]) == 0 {
		return n
	}
	return ""
}

func (l *lab) collect(_ context.Context, t Target) (*evidence.Package, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if t.Namespace == "" {
		t.Namespace = "shop" // found by the search in all namespaces
	}
	kind, target, name := "pod", t.Namespace+"/"+t.Name, l.pods[t.Name]
	switch t.Kind {
	case KindNode:
		if l.nodeReads++; l.nodeErr != nil {
			return nil, l.nodeErr
		}
		kind, target, name = "node", t.Name, t.Name
	case "deploy":
		kind = "deploy"
	default:
		l.full++
	}
	p := evidence.NewPackage(kind, target, l.clk.now())
	ready := "True"
	if l.lost[name] && !(l.nodeBack && t.Kind == KindNode) {
		ready = "Unknown"
		p.Findings = append(p.Findings, evidence.Finding{Code: evidence.FindingNodeNotReady, Object: "Node/" + name})
	}
	p.Node = &evidence.Node{Name: name, Conditions: []evidence.Condition{{Type: "Ready", Status: ready}}}
	for _, c := range l.problems[t.Name] {
		p.Findings = append(p.Findings, evidence.Finding{Code: c})
	}
	return p, nil
}

func newLab(t *testing.T, change func(*Config)) (*lab, fixture) {
	l := &lab{lost: map[string]bool{"n1": true}, pods: map[string]string{}, problems: map[string][]string{}}
	f := newFixture(t, func(c *Config) {
		c.Keep, c.QueueSize, c.Collect, c.OnlyLostNode = 200, 200, l.collect, l.onlyLostNode
		if change != nil {
			change(c)
		}
	})
	l.clk = f.clk
	return l, f
}

type firing struct {
	name, pod, node string
	starts          time.Time
}

// send posts one notification with these alerts.
func (f fixture) send(t *testing.T, alerts ...firing) *httptest.ResponseRecorder {
	t.Helper()
	p := amPayload{Version: "4"}
	for _, a := range alerts {
		l := map[string]string{"alertname": a.name}
		if a.pod != "" {
			l["namespace"], l["pod"] = "shop", a.pod
		}
		if a.node != "" {
			l["node"] = a.node
		}
		p.Alerts = append(p.Alerts, amAlert{Status: "firing", Labels: l, StartsAt: a.starts, Fingerprint: "f-" + a.pod})
	}
	b, _ := json.Marshal(p)
	return f.do("POST", "/v1/alertmanager", alertToken, string(b))
}

func (f fixture) notify(t *testing.T, alerts ...firing) response {
	t.Helper()
	w := f.send(t, alerts...)
	if w.Code != 202 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	return decode[response](t, w)
}

func (f fixture) packages(t *testing.T) []entry {
	t.Helper()
	return decode[struct{ Packages []entry }](t, f.do("GET", "/v1/packages", downloadToken, "")).Packages
}

func find(es []entry, target string) *entry {
	for i := range es {
		if es[i].Target == target {
			return &es[i]
		}
	}
	return nil
}

// A node with 60 apps goes down: the alerts of its pods go into one package. The pods
// with a problem of their own, and the ones of other nodes, keep theirs.
func TestLostNodeOnePackage(t *testing.T) {
	for _, first := range []string{"node", "pod"} {
		t.Run(first+" first", func(t *testing.T) {
			l, f := newLab(t, nil)
			node := firing{name: "KubeNodeNotReady", node: "n1"}
			var alerts []firing
			for i := range 60 {
				pod := fmt.Sprintf("app%02d-7c9f8d6b5-x2k4q", i)
				l.pods[pod] = "n1"
				alerts = append(alerts, firing{name: "KubePodNotReady", pod: pod})
			}
			l.problems["app07-7c9f8d6b5-x2k4q"] = []string{evidence.FindingContainerCrashing}
			l.pods["other-7c9f8d6b5-x2k4q"] = "n2"
			alerts = append(alerts, firing{name: "KubePodCrashLooping", pod: "other-7c9f8d6b5-x2k4q"})
			if first == "node" {
				alerts = slices.Insert(alerts, 0, node)
			} else {
				alerts = append(alerts, node)
			}
			if r := f.notify(t, alerts...); len(r.Accepted) != 62 {
				t.Fatalf("accepted %d alerts", len(r.Accepted))
			}
			f.drain()
			es := f.packages(t)
			// In full: the pod that revealed the node, the one with its own problem and the other.
			if want := map[string]int{"node": 2, "pod": 3}[first]; l.full != want {
				t.Errorf("%d pods collected in full, want %d", l.full, want)
			}
			if len(es) != 3 || l.nodeReads != 1 {
				t.Fatalf("%d packages, node collected %d times: %+v", len(es), l.nodeReads, es)
			}
			n := find(es, "n1")
			if n == nil || len(n.AlsoFor) != 59 || !slices.Contains(n.AlsoFor, "shop/app00-7c9f8d6b5-x2k4q") {
				t.Errorf("package of the node: %+v", n)
			}
			if e := find(es, "shop/app07-7c9f8d6b5-x2k4q"); e == nil || len(e.Findings) != 2 || e.AlsoFor != nil {
				t.Errorf("a pod with a problem of its own needs its package: %+v", e)
			}
			if find(es, "shop/other-7c9f8d6b5-x2k4q") == nil {
				t.Error("no package of the pod of another node")
			}
			if s := f.logs.String(); strings.Count(s, "alert added to the package of its node") < 59 {
				t.Error("the added alerts are not in the log")
			}
		})
	}
}

func TestLostNodeAlertsFile(t *testing.T) {
	l, f := newLab(t, nil)
	l.pods["db-0"] = "n1"
	f.notify(t, firing{name: "KubePodNotReady", pod: "db-0"})
	f.drain()
	f.clk.add(5 * time.Minute)
	// The same alert again, another alert of the same pod, and the one of the node.
	f.notify(t, firing{name: "KubePodNotReady", pod: "db-0"})
	f.drain()
	f.notify(t, firing{name: "PodDown", pod: "db-0"}, firing{name: "KubeNodeNotReady", node: "n1"})
	f.drain()
	es := f.packages(t)
	if len(es) != 1 || !slices.Equal(es[0].AlsoFor, []string{"shop/db-0"}) || es[0].Alert != "KubePodNotReady" {
		t.Fatalf("packages: %+v", es)
	}
	file := filepath.Join(f.dir, es[0].Name, evidence.AlertsFile)
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var a evidence.Alerts
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range a.Alerts {
		got = append(got, c.Kind+" "+c.Target+" "+c.Alert)
	}
	if want := []string{"pod shop/db-0 KubePodNotReady", "pod shop/db-0 PodDown", "node n1 KubeNodeNotReady"}; !slices.Equal(got, want) {
		t.Errorf("alerts.json = %q, want %q", got, want)
	}
	if a.Alerts[0].ID != "f-db-0" || a.Alerts[0].Source != "alertmanager" || !a.Alerts[0].ReceivedAt.Equal(t0) {
		t.Errorf("first alert: %+v", a.Alerts[0])
	}
	if st, _ := os.Stat(file); st.Mode().Perm() != 0o600 {
		t.Errorf("permissions %v", st.Mode())
	}
	if w := f.do("GET", "/v1/packages/"+es[0].Name, downloadToken, ""); w.Code != 200 || !strings.Contains(archiveNames(t, w.Body), evidence.AlertsFile+"\n") {
		t.Error("alerts.json is not in the download")
	}
	// Damaged: the listing goes on, and the next alert of a pod is not lost.
	writeFile(t, file, "{")
	l.pods["db-1"] = "n1"
	f.notify(t, firing{name: "KubePodNotReady", pod: "db-1"})
	f.drain()
	if es := f.packages(t); len(es) != 2 || find(es, "shop/db-1") == nil {
		t.Errorf("packages after the damage: %+v", es)
	}
}

// Nothing is lost when the package of the node cannot answer the alert.
func TestLostNodeFallback(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*lab, fixture)
		want   []string // targets, newest first
	}{
		"node not collected": {func(l *lab, _ fixture) { l.nodeErr = errors.New("denied") }, []string{"shop/b-1"}},
		"package removed": {func(_ *lab, f fixture) {
			if err := os.RemoveAll(filepath.Join(f.dir, f.names(f)[0])); err != nil {
				panic(err)
			}
		}, []string{"n1"}},
		"after the cooldown": {func(_ *lab, f fixture) { f.clk.add(31 * time.Minute) }, []string{"n1", "n1"}},
		"replaced on another node": {func(l *lab, _ fixture) {
			l.pods["b-1"], l.problems["b-1"] = "n2", []string{evidence.FindingVolumeNotMounting}
		}, []string{"n1", "shop/b-1"}},
		"the node came back":         {func(l *lab, _ fixture) { l.lost["n1"] = false }, []string{"n1", "shop/b-1"}},
		"other node lost afterwards": {func(l *lab, _ fixture) { l.lost["n2"], l.pods["b-1"] = true, "n2" }, []string{"n1", "n2"}},
	} {
		t.Run(name, func(t *testing.T) {
			l, f := newLab(t, nil)
			l.pods["a-1"], l.pods["b-1"] = "n1", "n1"
			if name != "node not collected" {
				f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"})
				f.drain()
			}
			c.change(l, f)
			f.notify(t, firing{name: "KubePodNotReady", pod: "b-1"})
			f.drain()
			var got []string
			for _, e := range f.packages(t) {
				got = append(got, e.Target)
			}
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("packages = %q, want %q", got, c.want)
			}
		})
	}
}

func (f fixture) names(fixture) []string {
	n, _ := f.store.names()
	return n
}

// An alert that went into the package of the node does not hold its workload: the pod
// that replaces it alerts for a reason of its own, still in the cooldown.
func TestLostNodeReleasesTheWorkload(t *testing.T) {
	l, f := newLab(t, nil)
	l.pods["api-7c9f8d6b5-x2k4q"], l.pods["api-7c9f8d6b5-zzzzz"] = "n1", "n2"
	l.problems["api-7c9f8d6b5-zzzzz"] = []string{evidence.FindingVolumeNotMounting}
	f.notify(t, firing{name: "KubePodNotReady", pod: "api-7c9f8d6b5-x2k4q"})
	f.drain()
	if r := f.notify(t, firing{name: "KubePodNotReady", pod: "api-7c9f8d6b5-zzzzz"}); len(r.Accepted) != 1 {
		t.Fatalf("the replacement was not accepted: %+v", r)
	}
	f.drain()
	if find(f.packages(t), "shop/api-7c9f8d6b5-zzzzz") == nil {
		t.Error("no package of the replacement")
	}
}

// Without a lost node, and once its package is old, an alert costs no extra read.
func TestLostNodeAskedOnlyMeanwhile(t *testing.T) {
	l, f := newLab(t, nil)
	l.pods["a-1"], l.pods["b-1"], l.pods["c-1"] = "n2", "n1", "n2"
	for i, s := range []struct {
		pod   string
		after time.Duration
		asked int
	}{{"a-1", 0, 0}, {"b-1", 0, 0}, {"c-1", 29 * time.Minute, 1}, {"d-1", 2 * time.Minute, 1}} {
		f.clk.add(s.after)
		f.notify(t, firing{name: "KubePodNotReady", pod: s.pod})
		if f.drain(); l.asked != s.asked {
			t.Errorf("step %d, pod %s: asked %d times, want %d", i, s.pod, l.asked, s.asked)
		}
	}
}

// An alert about a Deployment keeps its package, and so does everything about a node
// that answers. Without a cooldown, a node still has one package for the whole burst.
func TestLostNodeOnlyForPods(t *testing.T) {
	l, f := newLab(t, func(c *Config) { c.Cooldown = 0 })
	l.pods["api"], l.pods["a-1"], l.pods["b-1"] = "n1", "n1", "n1"
	f.do("POST", "/v1/collect", alertToken, `{"target":"shop/api","kind":"deploy"}`)
	f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"}, firing{name: "KubePodNotReady", pod: "b-1"})
	f.drain()
	l.lost["n1"] = false
	f.notify(t, firing{name: "NodeDiskPressure", node: "n3"})
	f.drain()
	es := f.packages(t)
	if len(es) != 3 || find(es, "shop/api") == nil || find(es, "n1") == nil || find(es, "n3") == nil {
		t.Errorf("packages: %+v", es)
	}
}

// The node returns between the collection of the pod and its own: the package of a
// healthy node does not explain the alert, so the pod keeps its package.
func TestLostNodeReturnsMeanwhile(t *testing.T) {
	l, f := newLab(t, nil)
	l.nodeBack, l.pods["a-1"] = true, "n1"
	f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"})
	f.drain()
	if es := f.packages(t); find(es, "shop/a-1") == nil || find(es, "n1").AlsoFor != nil {
		t.Errorf("packages: %+v", es)
	}
}

// alerts.json grows while the package is downloaded: the archive stays whole.
func TestDownloadWhileAlertsAreAdded(t *testing.T) {
	l, f := newLab(t, nil)
	l.pods["a-1"] = "n1"
	f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"})
	f.drain()
	name := f.names(f)[0]
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 400 {
			if err := f.store.addAlert(name, alert{target: Target{"pod", "shop", fmt.Sprintf("b-%d", i)}}); err != nil {
				t.Error(err)
				return
			}
		}
	}()
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
		}
		var b bytes.Buffer
		if err := f.store.archive(&b, name); err != nil {
			t.Fatal(err)
		}
		archiveNames(t, &b)
	}
}

// Two collections at a time, while the packages are listed and downloaded.
func TestLostNodeConcurrent(t *testing.T) {
	l, f := newLab(t, func(c *Config) { c.Workers = 2 })
	var alerts []firing
	for i := range 80 {
		pod := fmt.Sprintf("app%02d-0", i)
		l.pods[pod] = "n1"
		alerts = append(alerts, firing{name: "KubePodNotReady", pod: pod})
	}
	f.notify(t, alerts...)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(f.drain)
	}
	wg.Go(func() {
		for range 40 {
			for _, e := range f.packages(t) {
				if w := f.do("GET", "/v1/packages/"+e.Name, downloadToken, ""); w.Code == 200 {
					archiveNames(t, w.Body)
				}
			}
		}
	})
	wg.Wait()
	if es := f.packages(t); len(es) != 1 || len(es[0].AlsoFor) != 80 || l.nodeReads != 1 {
		t.Errorf("%d packages, node read %d times", len(es), l.nodeReads)
	}
}
