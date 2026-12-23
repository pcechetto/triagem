package server

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
)

// timers keeps what the queue schedules, for the test to run by hand.
type timers struct {
	mu    sync.Mutex
	waits []time.Duration
	calls []func()
}

func (t *timers) after(d time.Duration, f func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.waits, t.calls = append(t.waits, d), append(t.calls, f)
}

// fire runs what is scheduled, and returns how many there were.
func (t *timers) fire() int {
	t.mu.Lock()
	calls := t.calls
	t.calls = nil
	t.mu.Unlock()
	for _, f := range calls {
		f()
	}
	return len(calls)
}

var errRefused = fmt.Errorf("reading pod shop/api: %w", &url.Error{Op: "Get", URL: "https://10.0.0.1", Err: syscall.ECONNREFUSED})

func failing(t *testing.T, errs ...error) (fixture, *timers, *int) {
	n := 0
	f := newFixture(t, func(c *Config) {
		ok := c.Collect
		c.Collect = func(ctx context.Context, tg Target) (*evidence.Package, error) {
			n++
			if n <= len(errs) && errs[n-1] != nil {
				return nil, errs[n-1]
			}
			return ok(ctx, tg)
		}
	})
	tm := &timers{}
	f.queue.after = tm.after
	return f, tm, &n
}

const oneAlert = `{"target":"shop/api","alert":"Down"}`

// The API server is away for two tries: the package comes with the third. Meanwhile
// the same alert is skipped and the other ones are collected.
func TestRetry(t *testing.T) {
	f, tm, n := failing(t, errRefused, apierrors.NewServiceUnavailable("starting"))
	f.do("POST", "/v1/collect", alertToken, oneAlert)
	f.drain()
	if r := decode[response](t, f.do("POST", "/v1/collect", alertToken, oneAlert)); len(r.Skipped) != 1 {
		t.Errorf("the same alert was accepted while it waits: %+v", r)
	}
	if tm.fire() != 1 {
		t.Fatal("nothing scheduled after the first failure")
	}
	f.do("POST", "/v1/collect", alertToken, `{"target":"shop/other"}`)
	f.drain() // the second failure of shop/api, and shop/other
	if es := f.packages(t); *n != 3 || len(es) != 1 || es[0].Target != "shop/other" {
		t.Fatalf("%d collections, packages %+v", *n, es)
	}
	tm.fire()
	f.drain()
	if e := find(f.packages(t), "shop/api"); e == nil || e.Alert != "Down" || !slices.Equal(tm.waits, []time.Duration{30 * time.Second, 2 * time.Minute}) {
		t.Errorf("package %+v, waits %v", e, tm.waits)
	}
	if tm.fire() != 0 || f.queue.close() != 0 {
		t.Error("something is still waiting")
	}
}

func TestRetryGivesUp(t *testing.T) {
	f, tm, n := failing(t, errRefused, errRefused, errRefused, errRefused)
	f.do("POST", "/v1/collect", alertToken, oneAlert)
	// Another target of the workload, held by the first one: the log says that nothing comes of it.
	if r := decode[response](t, f.do("POST", "/v1/collect", alertToken, `{"target":"api","namespace":"shop","kind":"deploy","alert":"Restarts"}`)); len(r.Skipped) != 1 || !strings.Contains(r.Skipped[0].Reason, "collected next") {
		t.Fatalf("not held: %+v", r)
	}
	for f.drain(); tm.fire() > 0; f.drain() {
	}
	if *n != 4 || !slices.Equal(tm.waits, retryAfter) || strings.Count(f.logs.String(), "collection given up") != 1 {
		t.Errorf("%d collections, waits %v\n%s", *n, tm.waits, f.logs)
	}
	if logs := f.logs.String(); strings.Count(logs, `"msg":"alert dropped`) != 1 || !strings.Contains(logs, `starts again","alert":"Restarts","target":"deploy shop/api"`) {
		t.Errorf("the alert held is not in the log:\n%s", logs)
	}
	// The next notification starts again.
	if r := decode[response](t, f.do("POST", "/v1/collect", alertToken, oneAlert)); len(r.Accepted) != 1 {
		t.Errorf("the workload is still taken: %+v", r)
	}
}

func TestTemporary(t *testing.T) {
	pods := schema.GroupResource{Resource: "pods"}
	for name, c := range map[string]struct {
		err  error
		want bool
	}{
		"connection refused": {errRefused, true},
		"timeout":            {fmt.Errorf("reading: %w", context.DeadlineExceeded), true},
		"unavailable":        {fmt.Errorf("reading: %w", apierrors.NewServiceUnavailable("x")), true},
		"internal error":     {apierrors.NewInternalError(errors.New("etcd")), true},
		"too many requests":  {apierrors.NewTooManyRequests("slow down", 1), true},
		"denied":             {fmt.Errorf("reading: %w", apierrors.NewForbidden(pods, "api", errors.New("rbac"))), false},
		"not found":          {apierrors.NewNotFound(pods, "api"), false},
		"no such target":     {&collect.TargetError{NotFound: true}, false},
		"no such node":       {errors.New("node n9 not found"), false},
	} {
		if got := collect.Temporary(c.err); got != c.want {
			t.Errorf("%s: temporary = %v", name, got)
		}
	}
	f, tm, n := failing(t, apierrors.NewNotFound(pods, "api"))
	f.do("POST", "/v1/collect", alertToken, oneAlert)
	f.drain()
	if tm.fire() != 0 || *n != 1 {
		t.Errorf("a target that does not exist was tried again (%d collections)", *n)
	}
}

// With no room in the queue the try waits more, and a stop counts it as lost.
func TestRetryQueue(t *testing.T) {
	f, tm, _ := failing(t, errRefused)
	f.do("POST", "/v1/collect", alertToken, oneAlert)
	f.drain()
	for i := range 10 {
		f.do("POST", "/v1/collect", alertToken, fmt.Sprintf(`{"target":"shop/other-%d"}`, i))
	}
	tm.fire()
	if len(tm.waits) != 2 || len(f.queue.jobs) != 10 {
		t.Fatalf("waits %v, %d in the queue", tm.waits, len(f.queue.jobs))
	}
	if n := f.queue.close(); n != 11 {
		t.Errorf("%d lost, want 11", n)
	}
	if tm.fire(); len(f.queue.jobs) != 0 {
		t.Error("back in a closed queue")
	}
}

// The node of a lost pod cannot be read now: the pod keeps its package at once, and
// only an alert about the node itself waits for another try.
func TestRetryNode(t *testing.T) {
	l, f := newLab(t, nil)
	tm := &timers{}
	f.queue.after = tm.after
	l.pods["a-1"], l.nodeErr = "n1", errRefused
	f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"})
	f.drain()
	if tm.fire() != 0 || find(f.packages(t), "shop/a-1") == nil {
		t.Errorf("the pod has no package: %+v", f.packages(t))
	}
	f.notify(t, firing{name: "KubeNodeNotReady", node: "n1"})
	f.drain()
	l.nodeErr = nil
	if tm.fire() != 1 {
		t.Fatal("the node is not tried again")
	}
	f.drain()
	if find(f.packages(t), "n1") == nil {
		t.Error("no package of the node")
	}
}
