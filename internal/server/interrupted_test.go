package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
)

// apiServer answers like the kube-apiserver for one pod, and breaks the connection of
// the requests after the first ones while down is set.
type apiServer struct {
	*httptest.Server
	down   atomic.Bool
	answer atomic.Int32 // requests to answer while down
}

func newAPIServer(t *testing.T) *apiServer {
	s := &apiServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.down.Load() && s.answer.Add(-1) < 0 {
			panic(http.ErrAbortHandler)
		}
		w.Header().Set("Content-Type", "application/json")
		send := func(v any) { _ = json.NewEncoder(w).Encode(v) }
		switch {
		case strings.HasSuffix(r.URL.Path, "/pods/api"):
			send(corev1.Pod{TypeMeta: metav1.TypeMeta{Kind: "Pod", APIVersion: "v1"},
				ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "shop", UID: "u1"}, Status: corev1.PodStatus{Phase: corev1.PodPending}})
		case strings.HasSuffix(r.URL.Path, "/events"):
			send(corev1.EventList{TypeMeta: metav1.TypeMeta{Kind: "EventList", APIVersion: "v1"}, Items: []corev1.Event{{
				ObjectMeta: metav1.ObjectMeta{Name: "e1", Namespace: "shop"}, Type: "Warning", Reason: "FailedScheduling",
				InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "api", Namespace: "shop", UID: "u1"}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *apiServer) client(t *testing.T, qps float32, burst int) *kubernetes.Clientset {
	t.Helper()
	cs, err := kubernetes.NewForConfig(&rest.Config{Host: s.URL, QPS: qps, Burst: burst})
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

// The API server goes away after the pod was read: the package has the pod and nothing
// else. It is kept, and the collection is tried again like one that fails at once.
func TestInterruptedCollection(t *testing.T) {
	api := newAPIServer(t)
	c := collect.New(api.client(t, 100, 100))
	f := newFixture(t, func(cfg *Config) {
		cfg.Timeout = 300 * time.Millisecond
		cfg.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
			return c.CollectPod(ctx, tg.Namespace, tg.Name)
		}
	})
	c.Now = f.clk.now
	tm := &timers{}
	f.queue.after = tm.after
	api.answer.Store(1)
	api.down.Store(true)
	f.do("POST", "/v1/collect", alertToken, oneAlert)
	began := time.Now()
	f.drain()
	if d := time.Since(began); d > time.Second {
		t.Errorf("the collection took %s, past its deadline", d)
	}
	if es := f.packages(t); len(es) != 1 || !slices.Equal(tm.waits, retryAfter[:1]) {
		t.Fatalf("packages %+v, waits %v", es, tm.waits)
	}
	api.down.Store(false)
	f.clk.add(30 * time.Second)
	tm.fire()
	f.drain()
	if es := f.packages(t); len(es) != 2 || len(tm.waits) != 1 {
		t.Errorf("packages %+v, waits %v", es, tm.waits)
	}
}

// client-go refuses a request that its rate limit would delay past the deadline, with
// an error of its own: the API server may answer the next try.
func TestTemporaryRateLimit(t *testing.T) {
	cs := newAPIServer(t).client(t, 0.01, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var err error
	for range 2 {
		_, err = cs.CoreV1().Pods("shop").Get(ctx, "api", metav1.GetOptions{})
	}
	if err == nil || ctx.Err() != nil || !collect.Temporary(err) {
		t.Errorf("temporary = %v for %v", collect.Temporary(err), err)
	}
}

// A node whose collection takes long does not stop the alerts about others.
func TestSlowNodeDoesNotStopTheOthers(t *testing.T) {
	reading, answer := make(chan struct{}), make(chan struct{})
	var left atomic.Int64 // of the deadline of the pod, when its collection starts
	f := newFixture(t, func(c *Config) {
		c.Timeout = time.Second
		ok := c.Collect
		c.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
			if tg.Kind == KindNode {
				close(reading)
				<-answer
				p := evidence.NewPackage("node", tg.Name, t0)
				p.Node = &evidence.Node{Name: tg.Name}
				return p, nil
			}
			d, _ := ctx.Deadline()
			left.Store(int64(time.Until(d)))
			return ok(ctx, tg)
		}
	})
	f.queue.recent["node/n1"], f.queue.recent["ns/shop/api"] = &slot{alerts: map[string]bool{}}, &slot{alerts: map[string]bool{}}
	node := make(chan struct{})
	go func() {
		f.handle(t.Context(), alert{target: Target{Kind: KindNode, Name: "n1"}})
		close(node)
	}()
	<-reading
	pod := make(chan struct{})
	go func() {
		f.handle(t.Context(), alert{target: Target{"pod", "shop", "api"}})
		close(pod)
	}()
	select {
	case <-pod:
	case <-time.After(700 * time.Millisecond):
		t.Error("the alert about a pod waits for the collection of a node")
	}
	close(answer)
	<-node
	<-pod
	if l := time.Duration(left.Load()); l < 900*time.Millisecond {
		t.Errorf("the collection of the pod started with %s of its second", l)
	}
}

// interrupted simulates collections that lack some reads: one number of gaps for each
// collection, and 0 for a whole one.
func interrupted(t *testing.T, missing ...int) (fixture, *timers) {
	n := 0
	f := newFixture(t, func(c *Config) {
		ok := c.Collect
		c.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
			p, err := ok(ctx, tg)
			for range missing[min(n, len(missing)-1)] {
				p.Interrupted = true
				p.Gap(evidence.GapEventsNotListed, "events not listed: connection refused")
			}
			n++
			return p, err
		}
	})
	tm := &timers{}
	f.queue.after = tm.after
	return f, tm
}

// Only a package with less missing is written, and in the end the workload enters the
// cooldown: it has a package.
func TestInterruptedKeepsTheBestPackage(t *testing.T) {
	for name, c := range map[string]struct {
		missing  []int
		packages int
		waits    int
	}{
		"never better":       {[]int{3}, 1, 1},
		"worse":              {[]int{3, 4, 0}, 1, 1},
		"a little better":    {[]int{3, 2, 1}, 3, 3},
		"whole in the third": {[]int{3, 2, 0}, 3, 2},
		"whole at once":      {[]int{0}, 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			f, tm := interrupted(t, c.missing...)
			f.do("POST", "/v1/collect", alertToken, oneAlert)
			for f.drain(); tm.fire() > 0; f.drain() {
				f.clk.add(time.Minute)
			}
			if es := f.packages(t); len(es) != c.packages || len(tm.waits) != c.waits {
				t.Errorf("%d packages and %d new tries, want %d and %d", len(es), len(tm.waits), c.packages, c.waits)
			}
			if r := decode[response](t, f.do("POST", "/v1/collect", alertToken, oneAlert)); len(r.Accepted) != 0 {
				t.Error("the workload has a package and is not in the cooldown")
			}
		})
	}
}

// After an incomplete package, the API server does not answer at all, or the target is
// gone: when the tries end, the workload still has that package.
func TestInterruptedThenGivenUp(t *testing.T) {
	for name, c := range map[string]struct {
		err         error
		collections int
	}{"no answer": {errRefused, 4}, "gone": {errors.New("not found"), 2}} {
		f, tm := interrupted(t, 2)
		partial, n := f.cfg.Collect, 0
		f.cfg.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
			if n++; n > 1 {
				return nil, c.err
			}
			return partial(ctx, tg)
		}
		f.do("POST", "/v1/collect", alertToken, oneAlert)
		for f.drain(); tm.fire() > 0; f.drain() {
		}
		if r := decode[response](t, f.do("POST", "/v1/collect", alertToken, oneAlert)); n != c.collections || len(r.Accepted) != 0 || len(f.packages(t)) != 1 {
			t.Errorf("%s: %d collections, response %+v", name, n, r)
		}
	}
}

// A stop between the tries is in the log: the count of the lost ones came before.
func TestInterruptedByAStop(t *testing.T) {
	f, tm := interrupted(t, 1)
	f.do("POST", "/v1/collect", alertToken, oneAlert)
	a := <-f.queue.jobs
	f.queue.close()
	f.handle(t.Context(), a)
	if len(tm.waits) != 0 || !strings.Contains(f.logs.String(), "will not be tried again: the server is stopping") {
		t.Errorf("waits %v\n%s", tm.waits, f.logs)
	}
}

// The package of a node that lost contact answers the pods even if it is incomplete;
// an alert about the node itself waits for a whole one.
func TestInterruptedNode(t *testing.T) {
	l, f := newLab(t, nil)
	tm, collectIt := &timers{}, f.cfg.Collect
	f.queue.after = tm.after
	down := true
	f.cfg.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
		p, err := collectIt(ctx, tg)
		if tg.Kind == KindNode && down {
			p.Interrupted = true
			p.Gap(evidence.GapPodsNotListed, "pods not listed: connection refused")
		}
		return p, err
	}
	l.pods["a-1"], l.pods["b-1"] = "n1", "n1"
	f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"}, firing{name: "KubePodNotReady", pod: "b-1"})
	f.drain()
	if es := f.packages(t); len(es) != 1 || len(es[0].AlsoFor) != 2 || len(tm.waits) != 0 {
		t.Fatalf("packages %+v, waits %v", es, tm.waits)
	}
	l, f = newLab(t, nil)
	tm, collectIt = &timers{}, f.cfg.Collect
	f.queue.after = tm.after
	f.cfg.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
		p, err := collectIt(ctx, tg)
		if p.Interrupted = down; down {
			p.Gap(evidence.GapPodsNotListed, "pods not listed: connection refused")
		}
		return p, err
	}
	f.notify(t, firing{name: "KubeNodeNotReady", node: "n1"})
	f.drain()
	down = false
	f.clk.add(30 * time.Second)
	if tm.fire() != 1 {
		t.Fatal("the node is not tried again")
	}
	f.drain()
	if es := f.packages(t); len(es) != 2 || l.nodeReads != 2 {
		t.Errorf("%d collections of the node, packages %+v", l.nodeReads, es)
	}
}

// Who waits for a node gives up when the server stops.
func TestLostNodesLock(t *testing.T) {
	l := lostNodes{packages: map[string]nodePackage{}, busy: map[string]chan struct{}{}}
	unlock := l.lock(t.Context(), "n1")
	if other := l.lock(t.Context(), "n2"); other == nil {
		t.Fatal("another node waits")
	} else {
		other()
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if l.lock(ctx, "n1") != nil {
		t.Error("two hold the same node")
	}
	unlock()
	l.lock(t.Context(), "n1")()
	if len(l.busy) != 0 {
		t.Errorf("left behind: %v", l.busy)
	}
}

// The pod was read halfway, and in the next try its node turns out to be lost: what the
// package of the pod lacks says nothing about the one of the node.
func TestInterruptedPodThenItsNode(t *testing.T) {
	l, f := newLab(t, nil)
	tm, collectIt := &timers{}, f.cfg.Collect
	f.queue.after = tm.after
	l.pods["a-1"], l.lost["n1"] = "n1", false
	f.cfg.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
		p, err := collectIt(ctx, tg)
		if tg.Kind == KindNode || !l.lost["n1"] {
			p.Interrupted = true
			p.Gap(evidence.GapEventsNotListed, "events not listed: connection refused")
		}
		return p, err
	}
	f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"})
	f.drain()
	l.lost["n1"] = true
	f.clk.add(30 * time.Second)
	tm.fire()
	f.drain()
	if es := f.packages(t); len(es) != 2 || !slices.Equal(find(es, "n1").AlsoFor, []string{"shop/a-1"}) {
		t.Errorf("packages: %+v", es)
	}
}

func TestGapsOfTheSubpackages(t *testing.T) {
	p, pod := &evidence.Package{}, &evidence.Package{}
	p.Gap(evidence.GapEventsNotListed, "x")
	pod.Gap(evidence.GapEventsNotListed, "x")
	pod.Gap(evidence.GapNodeNotRead, "x")
	p.AddSubpackage("pods/a", pod)
	if n := gaps(p); n != 3 {
		t.Errorf("%d gaps, want 3", n)
	}
}
