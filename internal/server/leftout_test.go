package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The alerts of the pod on the lost node and of the one that replaces it, which fails
// on another node, come in the same notification: the second one is not left out.
func TestReplacementInTheSameNotification(t *testing.T) {
	l, f := newLab(t, nil)
	old, first, second := "api-7c9f8d6b5-x2k4q", "api-7c9f8d6b5-ttttt", "api-7c9f8d6b5-zzzzz"
	l.pods[old], l.pods[first], l.pods[second] = "n1", "n1", "n2"
	l.problems[second] = []string{evidence.FindingVolumeNotMounting}
	f.notify(t, firing{name: "KubePodNotReady", pod: old}, firing{name: "KubePodNotReady", pod: first}, firing{name: "KubePodNotReady", pod: second})
	f.drain()
	es := f.packages(t)
	if len(es) != 2 || find(es, "shop/"+second) == nil || !slices.Equal(find(es, "n1").AlsoFor, []string{"shop/" + old, "shop/" + first}) {
		t.Errorf("packages: %+v", es)
	}
}

// The same with the alert of the Deployment, which is not about the lost node.
func TestDeploymentInTheSameNotification(t *testing.T) {
	l, f := newLab(t, nil)
	l.pods["api-7c9f8d6b5-x2k4q"] = "n1"
	body := `{"version":"4","alerts":[
		{"status":"firing","labels":{"alertname":"KubePodNotReady","namespace":"shop","pod":"api-7c9f8d6b5-x2k4q"}},
		{"status":"firing","labels":{"alertname":"KubeDeploymentReplicasMismatch","namespace":"shop","deployment":"api"}}]}`
	f.do("POST", "/v1/alertmanager", alertToken, body)
	f.drain()
	if es := f.packages(t); len(es) != 2 || find(es, "shop/api") == nil {
		t.Errorf("packages: %+v", es)
	}
}

// Another alert of a workload collected a while ago is a new problem: it is collected
// 5 minutes after the last package at the earliest. The ones that were already firing
// then, and the same alert again, are answered by that package.
func TestOtherAlertInTheCooldown(t *testing.T) {
	for name, c := range map[string]struct {
		alert   string
		after   time.Duration // the notification, since the package
		started time.Duration // the alert, since the package
		wait    time.Duration // until its collection; negative: none
	}{
		"another alert, later":        {"KubePodCrashLooping", 10 * time.Minute, 9 * time.Minute, 0},
		"another alert, too early":    {"KubePodCrashLooping", 2 * time.Minute, time.Minute, 3 * time.Minute},
		"already firing":              {"KubePodCrashLooping", 10 * time.Minute, -time.Second, -1},
		"the same alert, fired again": {"KubePodNotReady", 10 * time.Minute, 9 * time.Minute, -1},
	} {
		t.Run(name, func(t *testing.T) {
			l, f := newLab(t, nil)
			tm := &timers{}
			f.queue.after = tm.after
			l.pods["api-7c9f8d6b5-x2k4q"], l.pods["api-7c9f8d6b5-zzzzz"] = "n2", "n2"
			f.notify(t, firing{name: "KubePodNotReady", pod: "api-7c9f8d6b5-x2k4q", starts: t0.Add(-time.Minute)})
			f.drain()
			f.clk.add(c.after)
			r := f.notify(t, firing{name: c.alert, pod: "api-7c9f8d6b5-zzzzz", starts: t0.Add(c.started)})
			if c.wait > 0 {
				if f.drain(); l.full != 1 || !slices.Equal(tm.waits, []time.Duration{c.wait}) {
					t.Fatalf("%d collections, waits %v", l.full, tm.waits)
				}
				f.clk.add(c.wait)
				tm.fire()
			}
			f.drain()
			want := 2
			if c.wait < 0 {
				want = 1
			}
			if l.full != want || len(r.Accepted) != want-1 {
				t.Errorf("%d collections, want %d; response %+v", l.full, want, r)
			}
		})
	}
}

// A node with more pods than the queue holds: Alertmanager sends the whole group again
// after each 503, and each time the queue takes alerts that are not answered yet.
func TestMoreAlertsThanTheQueue(t *testing.T) {
	l, f := newLab(t, func(c *Config) { c.QueueSize = 5 })
	var all []firing
	for i := range 12 {
		pod := fmt.Sprintf("app%d-0", i)
		l.pods[pod] = "n1"
		all = append(all, firing{name: "KubePodNotReady", pod: pod, starts: t0})
	}
	for range 3 {
		f.send(t, all...)
		f.drain()
	}
	asked := l.asked
	if r := f.notify(t, all...); len(r.Accepted) != 0 || l.asked != asked {
		t.Errorf("alerts that are already answered were accepted: %+v", r.Accepted)
	}
	if e := find(f.packages(t), "n1"); e == nil || len(e.AlsoFor) != 12 {
		t.Errorf("package of the node: %+v", e)
	}
}

// Alertmanager does not send again after a 413, so a storm must fit in one request.
func TestBigNotification(t *testing.T) {
	_, f := newLab(t, func(c *Config) { c.QueueSize = 5000 })
	var all []firing
	for i := range 4000 {
		all = append(all, firing{name: strings.Repeat("a", 400), pod: fmt.Sprintf("app%d-0", i), starts: t0})
	}
	if w := f.send(t, all...); w.Code != 202 {
		t.Errorf("status %d: %.200s", w.Code, w.Body)
	}
	if w := f.do("POST", "/v1/alertmanager", alertToken, strings.Repeat(" ", maxBody+1)); w.Code != 413 {
		t.Errorf("above the limit: status %d", w.Code)
	}
	if w := f.do("POST", "/v1/alertmanager", "wrong", strings.Repeat(" ", maxBody+1)); w.Code != 401 {
		t.Errorf("without the token: status %d", w.Code)
	}
}

// The generic format does not say that the target is a pod: with a lost node, it costs
// the short check like the others, and alerts.json has what it is.
func TestGenericOnALostNode(t *testing.T) {
	l, f := newLab(t, nil)
	l.pods["a-1"], l.pods["b-1"], l.pods["c-1"], l.pods["d-1"] = "n1", "n1", "n1", "n1"
	f.notify(t, firing{name: "KubePodNotReady", pod: "a-1"})
	f.drain()
	f.do("POST", "/v1/collect", alertToken, `{"target":"shop/b-1","alert":"Down"}`)
	f.drain()
	if l.full != 1 || l.asked != 1 {
		t.Errorf("%d collections of pods and %d short checks, want 1 and 1", l.full, l.asked)
	}
	f.do("POST", "/v1/collect", alertToken, `{"target":"c-1","namespace":"shop","kind":"auto"}`)
	f.do("POST", "/v1/collect", alertToken, `{"target":"d-1"}`) // searched in all namespaces
	f.drain()
	var got struct {
		Alerts []struct{ Kind, Target string }
	}
	b, err := os.ReadFile(filepath.Join(f.dir, find(f.packages(t), "n1").Name, evidence.AlertsFile))
	if err != nil || json.Unmarshal(b, &got) != nil || len(got.Alerts) != 4 {
		t.Fatalf("alerts.json: %v\n%s", err, b)
	}
	for _, a := range got.Alerts {
		if a.Kind != "pod" || !strings.HasPrefix(a.Target, "shop/") {
			t.Errorf("%s %s, want a pod of shop", a.Kind, a.Target)
		}
	}
}

// queueWith returns a queue whose clock and timers the test moves, and a function that
// takes the next collection.
func queueWith(t *testing.T, size int, cooldown time.Duration) (*queue, *clock, *timers, func() alert) {
	t.Helper()
	clk, tm := &clock{t: t0}, &timers{}
	q := newQueue(size, cooldown, clk.now)
	q.after = tm.after
	return q, clk, tm, func() alert {
		t.Helper()
		select {
		case a := <-q.jobs:
			return a
		default:
			t.Fatal("nothing in the queue")
			return alert{}
		}
	}
}

func podAlert(name, pod string, starts time.Time) alert {
	return alert{target: Target{"pod", "shop", pod}, trigger: evidence.Trigger{Alert: name, StartsAt: &starts, ReceivedAt: starts}}
}

const podA, podB, podC = "api-7c9f8d6b5-x2k4q", "api-7c9f8d6b5-ttttt", "api-7c9f8d6b5-zzzzz"

func offers(t *testing.T, q *queue, a alert, want verdict) {
	t.Helper()
	if v, _ := q.offer(a); v != want {
		t.Errorf("%s of %s: verdict %d, want %d", a.trigger.Alert, a.target.Name, v, want)
	}
}

// A Deployment with several failing pods still has one package.
func TestHeldAlertsAnsweredByThePackage(t *testing.T) {
	q, clk, _, take := queueWith(t, 10, 30*time.Minute)
	offers(t, q, podAlert("Down", podA, t0), accepted)
	offers(t, q, podAlert("Restarts", podB, t0), held)
	offers(t, q, podAlert("Down", podB, t0), cooling) // its target is already held
	if next, _ := q.done(take(), cool); next != nil || len(q.jobs) != 0 || q.held != 0 {
		t.Fatalf("next %+v, %d in the queue, %d held", next, len(q.jobs), q.held)
	}
	clk.add(10 * time.Minute)
	offers(t, q, podAlert("Restarts", podC, clk.now()), cooling) // answered while it was held
}

func TestHeldAlertsLimit(t *testing.T) {
	q, _, tm, take := queueWith(t, 2, 30*time.Minute)
	offers(t, q, podAlert("Down", podA, t0), accepted)
	first := take()
	offers(t, q, podAlert("Down", podB, t0), held)
	offers(t, q, podAlert("Down", podC, t0), held)
	offers(t, q, podAlert("Down", "api", t0), full)
	offers(t, q, podAlert("Down", "web-0", t0), accepted)
	offers(t, q, podAlert("Down", "db-0", t0), accepted)
	// The queue is full when the workload is released: the next one waits for room.
	if next, _ := q.done(first, release); next == nil || next.target.Name != podB || len(tm.waits) != 1 {
		t.Fatalf("next %+v, waits %v", next, tm.waits)
	}
	if n := q.close(); n != 4 {
		t.Errorf("%d lost, want 4: two in the queue, one waiting for room and one held", n)
	}
	if tm.fire(); len(q.jobs) != 0 {
		t.Error("back in a closed queue")
	}
}

// The API server did not answer for minutes: the alerts held would fail too.
func TestHeldAlertsAfterGivingUp(t *testing.T) {
	q, _, _, take := queueWith(t, 10, 30*time.Minute)
	offers(t, q, podAlert("Down", podA, t0), accepted)
	offers(t, q, podAlert("Down", podB, t0), held)
	offers(t, q, podAlert("Restarts", podC, t0), held)
	if next, dropped := q.done(take(), retry); next != nil || q.held != 0 || len(dropped) != 2 || dropped[0].target.Name != podB || dropped[1].target.Name != podC {
		t.Errorf("next %+v, %d held, dropped %+v", next, q.held, dropped)
	}
	offers(t, q, podAlert("Down", podB, t0), accepted)
	offers(t, q, podAlert("Down", podA, t0), held)
	a := take()
	if n := q.close(); n != 1 {
		t.Errorf("%d lost, want the one held", n)
	}
	if next, dropped := q.done(a, retry); next != nil || len(q.jobs) != 0 || len(dropped) != 0 {
		t.Errorf("a stopped server: next %+v, dropped again %+v", next, dropped)
	}
}

// Of the alerts held, the ones that an earlier package answers are not dropped: their next
// notification is skipped, and does not start a collection.
func TestGivingUpAfterAPackage(t *testing.T) {
	q, clk, _, take := queueWith(t, 10, 30*time.Minute)
	offers(t, q, podAlert("Down", podA, t0), accepted)
	q.done(take(), cool)
	clk.add(10 * time.Minute)
	other := podAlert("Pending", podC, clk.now())
	offers(t, q, podAlert("Restarts", podA, clk.now()), accepted)
	offers(t, q, podAlert("Down", podB, t0), held)
	offers(t, q, other, held)
	if next, dropped := q.done(take(), retry); next != nil || q.held != 0 || len(dropped) != 1 || dropped[0].target.Name != podC {
		t.Errorf("next %+v, %d held, dropped %+v", next, q.held, dropped)
	}
	offers(t, q, podAlert("Down", podB, t0), cooling)
	offers(t, q, other, accepted)
}

// The collection of another alert gives no package: the workload goes back to the
// cooldown of the package it has, and that alert may be tried again.
func TestOtherAlertWithoutAPackage(t *testing.T) {
	q, clk, _, take := queueWith(t, 10, 30*time.Minute)
	offers(t, q, podAlert("Down", podA, t0), accepted)
	q.done(take(), cool)
	clk.add(10 * time.Minute)
	other := podAlert("Restarts", podB, clk.now())
	offers(t, q, other, accepted)
	offers(t, q, podAlert("Down", podC, t0), held)
	if next, _ := q.done(take(), release); next != nil {
		t.Errorf("an alert that the first package answers was collected: %+v", next)
	}
	offers(t, q, podAlert("Down", podC, clk.now()), cooling)
	offers(t, q, other, accepted)
	q.done(take(), release)
	clk.add(20 * time.Minute)
	q.expire()
	offers(t, q, podAlert("Down", podC, t0), accepted)
}

// Without the time it started, an alert is newer than the package if it arrives more
// than a minute later. A cooldown shorter than 5 minutes is not made longer.
func TestOtherAlertDue(t *testing.T) {
	arrived := func(at time.Time) alert {
		a := podAlert("Restarts", podB, at)
		a.trigger.StartsAt = nil
		return a
	}
	for name, c := range map[string]struct {
		cooldown, after time.Duration
		alert           func(at time.Time) alert
		want            verdict
		wait            time.Duration
	}{
		"arrives together":       {30 * time.Minute, 59 * time.Second, arrived, cooling, 0},
		"arrives a minute later": {30 * time.Minute, time.Minute, arrived, accepted, 4 * time.Minute},
		"arrives later":          {30 * time.Minute, 61 * time.Second, arrived, accepted, 239 * time.Second},
		"without a name":         {30 * time.Minute, 10 * time.Minute, func(at time.Time) alert { return podAlert("", podB, at) }, cooling, 0},
		"a short cooldown":       {2 * time.Minute, 90 * time.Second, arrived, accepted, 30 * time.Second},
		"after 5 minutes":        {30 * time.Minute, 5 * time.Minute, arrived, accepted, 0},
		"after the package":      {30 * time.Minute, time.Second, func(at time.Time) alert { return podAlert("Restarts", podB, at) }, accepted, 299 * time.Second},
	} {
		q, clk, _, take := queueWith(t, 10, c.cooldown)
		offers(t, q, podAlert("Down", podA, t0), accepted)
		q.done(take(), cool)
		clk.add(c.after)
		if v, wait := q.offer(c.alert(clk.now())); v != c.want || wait != c.wait {
			t.Errorf("%s: verdict %d after %s, want %d after %s", name, v, wait, c.want, c.wait)
		}
	}
}

// What is in the package of the node is not looked for again while it keeps firing. An
// alert that fired again, or that does not say when it started, is.
func TestAlertAlreadyInTheNode(t *testing.T) {
	q, clk, _, take := queueWith(t, 10, 30*time.Minute)
	a, noStart := podAlert("Down", podA, t0), podAlert("Down", podA, t0)
	noStart.trigger.StartsAt = nil
	offers(t, q, a, accepted)
	q.done(take(), inNode)
	offers(t, q, a, grouped)
	for _, again := range []alert{podAlert("Down", podA, t0.Add(time.Minute)), podAlert("Restarts", podA, t0), noStart} {
		offers(t, q, again, accepted)
		q.done(take(), release)
	}
	clk.add(30 * time.Minute)
	q.expire()
	offers(t, q, a, accepted)
}
