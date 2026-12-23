package diagnose

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

var (
	livenessProbe = evidence.Probe{Type: "liveness", Action: "httpGet http :8080/health", Period: 10, Timeout: 1, SuccessThreshold: 1, FailureThreshold: 3} // kills from 20 s
	backOff       = evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}
)

const refused = "dial tcp 10.0.0.9:8080: connect: connection refused"

// about says which container the event is about.
func about(container string, e evidence.Event) evidence.Event {
	e.Container = container
	return e
}

// Two containers with the same type of probe: the event of one says nothing about the other.
func TestProbeOfTheContainerOfTheEvent(t *testing.T) {
	probe := func(kind, action string) []evidence.Probe {
		return []evidence.Probe{{Type: kind, Action: action, Period: 10, FailureThreshold: 3}}
	}
	inLoop := func(kind string) []evidence.Container {
		return []evidence.Container{
			{Name: "app", RestartCount: 4, State: backOff, LastTermination: ran(30*time.Second, 143), Probes: probe(kind, "httpGet http :8080/health")},
			{Name: "worker", RestartCount: 4, State: backOff, LastTermination: ran(30*time.Second, 1), Probes: probe(kind, "httpGet http :9090/live")}}
	}
	running := []evidence.Container{
		{Name: "app", State: evidence.State{Type: "running"}, Probes: probe("readiness", "httpGet http :8080/ready")},
		{Name: "worker", State: evidence.State{Type: "running"}, Probes: probe("readiness", "httpGet http :9090/ready")}}
	for _, c := range []struct {
		name       string
		containers []evidence.Container
		events     []evidence.Event
		want       []string
	}{
		{"liveness of one", inLoop("liveness"),
			[]evidence.Event{about("app", warning("Unhealthy", "Liveness probe failed: "+refused)), about("app", killing("app", "liveness", false))},
			[]string{"LivenessProbeFailing/app", "ContainerCrashing/worker"}},
		{"liveness of the other, and the check of the first is no proof", inLoop("liveness"),
			[]evidence.Event{about("worker", warning("Unhealthy", "Liveness probe failed: "+refused)), about("worker", killing("worker", "liveness", false))},
			[]string{"LivenessProbeFailing/worker", "ContainerCrashing/app"}},
		{"liveness of both", inLoop("liveness"),
			[]evidence.Event{about("app", warning("Unhealthy", "Liveness probe failed: "+refused)), about("worker", warning("Unhealthy", "Liveness probe failed: "+refused)), about("worker", killing("worker", "liveness", false))},
			[]string{"LivenessProbeFailing/app", "LivenessProbeFailing/worker"}},
		{"startup of one", inLoop("startup"),
			[]evidence.Event{about("app", warning("Unhealthy", "Startup probe failed: "+refused))},
			[]string{"StartupProbeFailing/app", "ContainerCrashing/worker"}},
		{"readiness of one", running,
			[]evidence.Event{about("worker", warning("Unhealthy", "Readiness probe failed: "+refused))},
			[]string{"ReadinessProbeFailing/worker"}},
		{"a package that does not tell the container of the event", running,
			[]evidence.Event{warning("Unhealthy", "Readiness probe failed: "+refused)},
			[]string{"ReadinessProbeFailing/app", "ReadinessProbeFailing/worker"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := pod(c.containers...)
			p.Events = c.events
			fs := Run(p, en)
			if got := codes(fs); !slices.Equal(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			for _, f := range fs {
				other := map[string]string{"app": ":9090", "worker": ":8080/"}[f.Container]
				if strings.Contains(f.Text, other) {
					t.Errorf("%s/%s tells the probe of the other container: %s", f.Code, f.Container, f.Text)
				}
			}
		})
	}
}

// Each container cites its own event, also when the other failed later.
func TestProbeCitesTheEventOfItsContainer(t *testing.T) {
	probe := []evidence.Probe{{Type: "readiness", Action: "httpGet http :80/"}}
	p := pod(
		evidence.Container{Name: "app", State: evidence.State{Type: "running"}, Probes: probe},
		evidence.Container{Name: "worker", State: evidence.State{Type: "running"}, Probes: probe})
	p.Events = []evidence.Event{
		about("app", warning("Unhealthy", "Readiness probe failed: HTTP probe failed with statuscode: 500")),
		about("worker", warning("Unhealthy", "Readiness probe failed: HTTP probe failed with statuscode: 404"))}
	p.Events[1].LastSeen = &evidenceTime
	fs := Run(p, en)
	if len(fs) != 2 {
		t.Fatalf("hypotheses = %v", codes(fs))
	}
	for i, path := range []string{"/events/0/message", "/events/1/message"} {
		if fs[i].Evidence[0].Path != path || !strings.Contains(fs[i].Text, []string{"500", "404"}[i]) {
			t.Errorf("%s cites %s: %s", fs[i].Container, fs[i].Evidence[0].Path, fs[i].Text)
		}
	}
}

// The end of a run with a failed check of another container is no sign of a kill.
func TestCheckOfAnotherContainerAtTheEnd(t *testing.T) {
	run := ran(10*time.Minute, 1)
	for container, want := range map[string][]string{
		"app":    {"LivenessProbeFailing/app", "ContainerCrashing/app"},
		"worker": {"ContainerCrashing/app"},
		"":       {"LivenessProbeFailing/app", "ContainerCrashing/app"},
	} {
		p := pod(evidence.Container{Name: "app", RestartCount: 4, State: backOff, LastTermination: run, Probes: []evidence.Probe{livenessProbe}})
		e := about(container, warning("Unhealthy", "Liveness probe failed: "+refused))
		e.LastSeen = run.FinishedAt
		p.Events = []evidence.Event{e}
		if got := codes(Run(p, en)); !slices.Equal(got, want) {
			t.Errorf("event of %q: hypotheses = %v, want %v", container, got, want)
		}
		// A check of its own, too early for a kill, does not make the other one count.
		start := *run.StartedAt
		own := about("app", warning("Unhealthy", "Liveness probe failed: "+refused))
		own.LastSeen = &start
		p.Events = append(p.Events, own)
		if got := codes(Run(p, en)); !slices.Equal(got, want) {
			t.Errorf("event of %q and one of its own: hypotheses = %v, want %v", container, got, want)
		}
	}
}
