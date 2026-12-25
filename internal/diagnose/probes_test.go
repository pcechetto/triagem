package diagnose

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

var (
	livenessProbe = evidence.Probe{Type: "liveness", Action: "httpGet http :8080/health", Period: 10, Timeout: 1, SuccessThreshold: 1, FailureThreshold: 3}                  // kills from 20 s
	startupProbe  = evidence.Probe{Type: "startup", Action: "httpGet http :8080/started", InitialDelay: 5, Period: 10, Timeout: 1, SuccessThreshold: 1, FailureThreshold: 3} // kills from 25 to 45 s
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

// seen gives the event the times of the first and of the last, counted from the start of the run.
func seen(run *evidence.Termination, first, last time.Duration, e evidence.Event) evidence.Event {
	a, b := run.StartedAt.Add(first), run.StartedAt.Add(last)
	e.FirstSeen, e.LastSeen = &a, &b
	return e
}

func otherPod(e evidence.Event) evidence.Event {
	e.Object = "Pod/y"
	return e
}

func failed(kind string) evidence.Event {
	return warning("Unhealthy", strings.ToUpper(kind[:1])+kind[1:]+" probe failed: "+refused)
}

// inBackOff is the package of a container in CrashLoopBackOff after the run.
func inBackOff(run *evidence.Termination, sidecar bool, probes []evidence.Probe, events ...evidence.Event) *evidence.Package {
	p := pod(evidence.Container{Name: "app", Init: sidecar, Sidecar: sidecar, RestartCount: 4, State: backOff, LastTermination: run, Probes: probes, Limits: map[string]string{"memory": "1Gi"}})
	p.Events = events
	return p
}

// A probe that was not failing when the run ended did not end it. The last failed check
// tells that, once the kubelet had time to kill for it and the container to stop.
func TestProbeQuietAtTheEndOfTheRun(t *testing.T) {
	const s = time.Second
	delayed, slow := livenessProbe, livenessProbe
	delayed.InitialDelay = 60
	slow.Timeout = 20
	const (
		live, crash, done   = "LivenessProbeFailing/app", "ContainerCrashing/app", "ContainerCompletesInLoop/app"
		maybeKilled, memory = "the kubelet may have killed it for a failing", "the most likely cause is using more memory"
		maybeStopped, own   = "the most likely cause is the kubelet stopping it", "no liveness or startup probe explains it"
	)
	const before = -30 * time.Minute
	for _, c := range []struct {
		name   string
		probe  evidence.Probe
		code   int32
		failed time.Duration // the last failed check, from the start of the run
		lasted time.Duration
		want   string
		text   string
	}{
		// Too early for a kill: 2 more checks, 10 s apart, and 35 s to stop.
		{"early check", livenessProbe, 137, 5 * s, 60 * s, live, ""},
		{"early check", livenessProbe, 137, 5 * s, 61 * s, crash, maybeKilled},
		{"early check", livenessProbe, 143, 5 * s, 60 * s, live, ""},
		{"early check", livenessProbe, 143, 5 * s, 61 * s, crash, maybeStopped},
		{"early check", livenessProbe, 0, 5 * s, 60 * s, live, ""},
		{"early check", livenessProbe, 0, 5 * s, 61 * s, done, ""},
		{"early check", livenessProbe, 0, 5 * s, 180 * s, done, ""},
		// A signal still may be of the kubelet, for a container with up to 10 min to stop.
		{"early check", livenessProbe, 137, 5 * s, 180 * s, crash, maybeKilled},
		{"early check", livenessProbe, 137, 5 * s, 625 * s, crash, maybeKilled},
		{"early check", livenessProbe, 137, 5 * s, 626 * s, crash, memory},
		{"early check", livenessProbe, 143, 5 * s, 625 * s, crash, maybeStopped},
		{"early check", livenessProbe, 143, 5 * s, 626 * s, crash, own},
		// At the time of a kill, the container may have had up to 10 min to stop.
		{"check that kills", livenessProbe, 137, 20 * s, 640 * s, live, ""},
		{"check that kills", livenessProbe, 137, 20 * s, 641 * s, crash, memory},
		{"check that kills", livenessProbe, 0, 20 * s, 640 * s, live, ""},
		{"check that kills", livenessProbe, 0, 20 * s, 641 * s, done, ""},
		// The checks of this run are not in the package: from its start, 4 of 10 s.
		{"check of a run before", livenessProbe, 137, before, 75 * s, live, ""},
		{"check of a run before", livenessProbe, 137, before, 76 * s, crash, maybeKilled},
		{"check of a run before", livenessProbe, 137, before, 640 * s, crash, maybeKilled},
		{"check of a run before", livenessProbe, 137, before, 641 * s, crash, memory},
		{"check of a run before", livenessProbe, 0, before, 75 * s, live, ""},
		{"check of a run before, and code 0 does not tell", livenessProbe, 0, before, 76 * s, "", ""},
		{"check of a run before, and code 0 does not tell", livenessProbe, 0, before, 20 * time.Minute, "", ""},
		{"check of a run before, with initialDelaySeconds", delayed, 137, before, 135 * s, live, ""},
		{"check of a run before, with initialDelaySeconds", delayed, 137, before, 136 * s, crash, maybeKilled},
		{"checks longer than the period", slow, 137, 5 * s, 80 * s, live, ""},
		{"checks longer than the period", slow, 137, 5 * s, 81 * s, crash, maybeKilled},
		// The event is of the current run, and hides the time of the ones of the last.
		{"check after the run", livenessProbe, 137, 21 * time.Minute, 20 * time.Minute, live, ""},
	} {
		for _, sidecar := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, %s then code %d, sidecar=%t", c.name, c.lasted-c.failed, c.code, sidecar), func(t *testing.T) {
				run := ran(c.lasted, c.code)
				fs := Run(inBackOff(run, sidecar, []evidence.Probe{c.probe}, seen(run, before, c.failed, failed("liveness"))), en)
				if got := strings.Join(codes(fs), " "); got != c.want {
					t.Fatalf("hypotheses = %q, want %q", got, c.want)
				}
				if len(fs) > 0 && !strings.Contains(fs[0].Text, c.text) {
					t.Errorf("text without %q: %s", c.text, fs[0].Text)
				}
			})
		}
	}
}

// The kubelet killed the container in a run before. The last run ended with an error of its
// own, and its line of the log must not be hidden.
func TestOldKillDoesNotHideTheCrash(t *testing.T) {
	const old = -40 * time.Minute
	for blamed, probe := range map[string]evidence.Probe{"LivenessProbeFailing/app": livenessProbe, "StartupProbeFailing/app": startupProbe} {
		for _, sidecar := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, sidecar=%t", probe.Type, sidecar), func(t *testing.T) {
				run := ran(50*time.Second, 1)
				kill, check := killing("app", probe.Type, sidecar), seen(run, old, old, failed(probe.Type))
				hypotheses := func(run *evidence.Termination, kill evidence.Event) []evidence.Finding {
					p := inBackOff(run, sidecar, []evidence.Probe{probe}, check, kill)
					p.AddFile("logs/app.previous.log", []byte("2026-12-16T11:59:00Z FATAL: lost the database\n"))
					return Run(p, en)
				}
				fs := hypotheses(run, seen(run, old, old, kill))
				if got := codes(fs); !slices.Equal(got, []string{blamed, "ContainerCrashing/app"}) {
					t.Fatalf("hypotheses = %v", got)
				}
				if strings.Contains(fs[0].Text, "is the kubelet stopping it") || !strings.Contains(fs[1].Text, "FATAL: lost the database") {
					t.Errorf("the crash is told as a kill: %s / %s", fs[0].Text, fs[1].Text)
				}
				// One second before the start is another run; at the start, or at the end, is this one.
				for after, want := range map[time.Duration]int{-time.Second: 2, 0: 1, 50 * time.Second: 1} {
					if got := codes(hypotheses(run, seen(run, old, after, kill))); len(got) != want {
						t.Errorf("killed at %s: hypotheses = %v, want %d", after, got, want)
					}
				}
				// Without the times, it is not known, and the kill stays the explanation.
				if got := codes(hypotheses(run, kill)); !slices.Equal(got, []string{blamed}) {
					t.Errorf("kill without a time: hypotheses = %v", got)
				}
				if got := codes(hypotheses(ran(81*time.Second, 1), kill)); probe.Type == "startup" && len(got) != 2 {
					t.Errorf("kill without a time, and a run too long for a startup kill: hypotheses = %v", got)
				}
				if got := codes(hypotheses(&evidence.Termination{Reason: "Error", ExitCode: 1}, seen(run, old, old, kill))); !slices.Equal(got, []string{blamed}) {
					t.Errorf("run without times: hypotheses = %v", got)
				}
			})
		}
	}
}

// A container that runs, was restarted long ago and has a failed check now: the check did
// not cause that restart.
func TestCheckThatFailsAfterTheRestart(t *testing.T) {
	const day = 24 * time.Hour
	run := ran(time.Minute, 137)
	lost := &evidence.Termination{Reason: "ContainerStatusUnknown", ExitCode: 137}
	noTimes := &evidence.Termination{Reason: "Error", ExitCode: 137}
	started := run.StartedAt.Add(2 * time.Minute)
	unknown := failed("liveness")
	unknown.LastSeen = &started
	check := func(first time.Duration) evidence.Event { return seen(run, first, 5*time.Minute, failed("liveness")) }
	kill := seen(run, 0, 0, killing("app", "liveness", false))
	for _, c := range []struct {
		name   string
		last   *evidence.Termination
		events []evidence.Event
		want   bool
	}{
		{"first check that fails is 1 s after the run", run, []evidence.Event{check(61 * time.Second)}, false},
		{"first check that fails is at the end of the run", run, []evidence.Event{check(60 * time.Second)}, true},
		{"one kind of failure before the end, and another after", run, []evidence.Event{check(3 * time.Minute), check(30 * time.Second)}, true},
		{"the same, in the other order", run, []evidence.Event{check(30 * time.Second), check(3 * time.Minute)}, true},
		{"the check before is of another pod", run, []evidence.Event{check(3 * time.Minute), otherPod(check(30 * time.Second))}, false},
		{"the check before is of another container", run, []evidence.Event{about("app", check(3*time.Minute)), about("side", check(30*time.Second))}, false},
		{"no time of the first check", run, []evidence.Event{check(3 * time.Minute), unknown}, true},
		{"the kubelet says that it killed for the probe", run, []evidence.Event{check(3 * time.Minute), kill}, true},
		{"no times of the run, and a check since the start of this one", noTimes, []evidence.Event{check(2 * time.Minute)}, false},
		{"no times of the run, and a check from before this one", noTimes, []evidence.Event{check(119 * time.Second)}, true},
		{"the kubelet lost the container", lost, []evidence.Event{check(-day)}, false},
		{"the kubelet lost the container, after a kill", lost, []evidence.Event{check(-day), kill}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := pod(evidence.Container{Name: "app", Ready: true, RestartCount: 1, State: evidence.State{Type: "running", StartedAt: &started}, LastTermination: c.last, Probes: []evidence.Probe{livenessProbe}})
			p.Events = c.events
			want := []string{}
			if c.want {
				want = append(want, "LivenessProbeFailing/app")
			}
			if got := codes(Run(p, en)); !slices.Equal(got, want) {
				t.Errorf("hypotheses = %v, want %v", got, want)
			}
		})
	}
	// The kubelet kills now for the startup probe; that is not what ended the last run.
	p := pod(evidence.Container{Name: "app", RestartCount: 1, State: evidence.State{Type: "running", StartedAt: &started}, LastTermination: run, Probes: []evidence.Probe{startupProbe}})
	p.Events = []evidence.Event{seen(run, 3*time.Minute, 3*time.Minute, failed("startup")), seen(run, 3*time.Minute, 3*time.Minute, killing("app", "startup", false))}
	if f := only(t, p, evidence.FindingStartupProbeFailing); strings.Contains(f.Text, "is the kubelet stopping it") {
		t.Errorf("the last termination is told as a kill: %s", f.Text)
	}
	// Without the start of the current run either, it is not known.
	p = inBackOff(noTimes, false, []evidence.Probe{livenessProbe}, check(3*time.Minute))
	if got := codes(Run(p, en)); !slices.Equal(got, []string{"LivenessProbeFailing/app"}) {
		t.Errorf("no times at all: hypotheses = %v", got)
	}
}

// Startup and liveness probes in the same container: the events of the run tell which one
// ended it.
func TestWhichProbeEndedTheRun(t *testing.T) {
	run := ran(46*time.Second, 143)
	at := func(when time.Duration, e evidence.Event) evidence.Event {
		return about("app", seen(run, -20*time.Minute, when, e))
	}
	kill := func(kind string, when time.Duration) evidence.Event { return at(when, killing("app", kind, false)) }
	startup, readiness := at(5*time.Second, failed("startup")), failed("readiness")
	erroredReadiness := warning("Unhealthy", "Readiness probe errored and resulted in unknown state: rpc error")
	const s = time.Second
	for _, c := range []struct {
		name   string
		code   int32
		events []evidence.Event
		want   []string
		text   string
	}{
		{"killed for liveness", 143, []evidence.Event{startup, at(46*s, failed("liveness")), kill("liveness", 46*s)}, []string{"LivenessProbeFailing/app"}, ""},
		{"killed for liveness, and the event of the check is gone", 143, []evidence.Event{startup, kill("liveness", 46*s)}, []string{"ContainerCrashing/app"}, ""},
		{"killed for liveness in a run before", 143, []evidence.Event{startup, kill("liveness", -s)}, []string{"StartupProbeFailing/app"}, ""},
		{"killed for startup", 143, []evidence.Event{startup, at(-s, failed("liveness")), kill("startup", 46*s)}, []string{"StartupProbeFailing/app"}, ""},
		{"readiness only runs after the startup probe succeeds", 143, []evidence.Event{startup, at(20*s, readiness)}, []string{"ContainerCrashing/app"}, "stopping it for a failing liveness probe"},
		{"also when the check errored", 143, []evidence.Event{startup, at(20*s, erroredReadiness)}, []string{"ContainerCrashing/app"}, "stopping it for a failing liveness probe"},
		{"liveness only runs after the startup probe succeeds", 143, []evidence.Event{startup, at(20*s, failed("liveness"))}, []string{"LivenessProbeFailing/app"}, ""},
		{"readiness of another pod", 143, []evidence.Event{startup, otherPod(at(20*s, readiness))}, []string{"StartupProbeFailing/app"}, ""},
		{"readiness of a run before", 143, []evidence.Event{startup, at(-s, readiness)}, []string{"StartupProbeFailing/app"}, ""},
		{"readiness of an unknown container", 143, []evidence.Event{startup, about("", at(20*s, readiness))}, []string{"StartupProbeFailing/app"}, ""},
		{"readiness of another container", 143, []evidence.Event{startup, about("side", at(20*s, readiness))}, []string{"StartupProbeFailing/app"}, ""},
		{"a crash just after a check of the startup probe, which then succeeded", 1, []evidence.Event{at(45*s, failed("startup")), at(46*s, readiness)}, []string{"ContainerCrashing/app"}, "exits on its own"},
	} {
		t.Run(c.name, func(t *testing.T) {
			run.ExitCode = c.code
			fs := Run(inBackOff(run, false, []evidence.Probe{startupProbe, livenessProbe}, c.events...), en)
			if got := codes(fs); !slices.Equal(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			if last := fs[len(fs)-1].Text; !strings.Contains(last, c.text) || strings.Contains(last, "or the kubelet stopped it for the failing startup probe") {
				t.Errorf("text without %q: %s", c.text, last)
			}
		})
	}
	// With code 0 and no liveness probe, no probe is left to explain the end.
	run.ExitCode = 0
	fs := Run(inBackOff(run, false, []evidence.Probe{startupProbe}, startup, at(20*s, readiness)), en)
	if got := codes(fs); !slices.Equal(got, []string{"ContainerCompletesInLoop/app"}) {
		t.Errorf("code 0 after the startup probe succeeded: hypotheses = %v", got)
	}
}

// The kubelet ignores the result of a check that errored, except that the container is not
// ready until a check succeeds.
func TestCheckThatErrored(t *testing.T) {
	const noCurl = " probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: exec: \"curl\": executable file not found in $PATH"
	for kind, probe := range map[string]evidence.Probe{"Liveness": livenessProbe, "Startup": startupProbe} {
		if got := codes(Run(inBackOff(ran(30*time.Second, 137), false, []evidence.Probe{probe}, warning("Unhealthy", kind+noCurl)), en)); !slices.Equal(got, []string{"ContainerCrashing/app"}) {
			t.Errorf("%s: hypotheses = %v", kind, got)
		}
	}
	for message, want := range map[string]int{noCurl: 1, " probe errored: rpc error: container is in CONTAINER_EXITED state": 0} {
		p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "running"}, Probes: []evidence.Probe{{Type: "readiness", Action: "exec curl localhost"}}})
		p.Events = []evidence.Event{warning("Unhealthy", "Readiness"+message)}
		if got := codes(Run(p, en)); len(got) != want {
			t.Errorf("Readiness%s: hypotheses = %v", message, got)
		}
	}
}

// client-go combines events whose messages differ, as with the source port of a connection.
func TestCombinedEventOfAProbe(t *testing.T) {
	const reset = "read tcp 10.0.0.1:51234->10.0.0.9:8080: read: connection reset by peer"
	for kind, probe := range map[string]evidence.Probe{"Liveness": livenessProbe, "Startup": startupProbe, "Readiness": {Type: "readiness", Action: "httpGet http :80/"}} {
		message := evidence.CombinedEvents + kind + " probe failed: " + reset
		p := inBackOff(ran(30*time.Second, 143), false, []evidence.Probe{probe}, warning("Unhealthy", message))
		if kind == "Readiness" {
			p.Pod.Containers[0].State = evidence.State{Type: "running"}
			p.Pod.Containers[0].RestartCount = 1
		}
		fs := Run(p, en)
		if got := codes(fs); !slices.Equal(got, []string{kind + "ProbeFailing/app"}) {
			t.Fatalf("%s: hypotheses = %v", kind, got)
		}
		if !strings.Contains(fs[0].Text, "probe fails ("+reset+")") || fs[0].Evidence[0].Value != message {
			t.Errorf("the text has the prefix, or the citation does not: %s / %s", fs[0].Text, fs[0].Evidence[0].Value)
		}
	}
}

// A pod that ended does not restart its containers: they ended with it. One that failed has
// the end of its container as the hypothesis, and the probe is only one of the causes: the
// package has the failed check, and no event that the kubelet stopped the container.
func TestProbeOfAPodThatEnded(t *testing.T) {
	for phase, want := range map[string][]string{"Running": {"LivenessProbeFailing/app"}, "Failed": {"ContainerExitedWithError/app"}, "Succeeded": {}} {
		run := ran(time.Minute, 137)
		p := inBackOff(nil, false, []evidence.Probe{livenessProbe}, seen(run, time.Minute, time.Minute, failed("liveness")))
		p.Pod.Phase = phase
		p.Pod.Containers[0].State = evidence.State{Type: "terminated", Reason: "Error", Termination: run}
		if got := codes(Run(p, en)); !slices.Equal(got, want) {
			t.Errorf("%s: hypotheses = %v, want %v", phase, got, want)
		}
		if phase == "Failed" {
			f := only(t, p, evidence.FindingContainerExitedWithError)
			if !strings.Contains(f.Text, "on its own; the kubelet may have stopped it for the failing liveness probe: a check failed") || !strings.Contains(f.Text, "; or it") || strings.Contains(f.Text, "most likely") {
				t.Error(f.Text)
			}
		}
	}
}

// failureThreshold at its maximum turns a probe off in practice.
func TestProbeThatNeverKills(t *testing.T) {
	for _, probe := range []evidence.Probe{livenessProbe, startupProbe} {
		probe.InitialDelay, probe.FailureThreshold, probe.Period = math.MaxInt32, math.MaxInt32, math.MaxInt32
		run := ran(5*time.Minute, 137)
		check := seen(run, 0, 5*time.Minute, failed(probe.Type))
		if got := codes(Run(inBackOff(run, false, []evidence.Probe{probe}, check), en)); !slices.Equal(got, []string{"ContainerCrashing/app"}) {
			t.Errorf("%s: hypotheses = %v", probe.Type, got)
		}
		if after, by := probeKillAfter(probe), startKillBy(probe); after < 200*365*24*time.Hour || by < after || by+longStop < by {
			t.Errorf("%s: kills from %s to %s", probe.Type, after, by)
		}
	}
	if after := probeKillAfter(evidence.Probe{Type: "liveness", InitialDelay: 5, Period: 10}); after != 5*time.Second {
		t.Errorf("without failureThreshold, it kills after %s", after)
	}
	probe := startupProbe
	probe.FailureThreshold = math.MaxInt32
	run := ran(5*time.Minute, 137)
	fs := Run(inBackOff(run, false, []evidence.Probe{probe}, failed("startup"), killing("app", "startup", false)), en)
	if len(fs) == 0 || !strings.Contains(fs[0].Text, "gives it 21474836475 s to start") {
		t.Errorf("the time to start is not in the text: %+v", fs)
	}
}

// The numbers of examples/en/14-startup-probe. In a loop the kubelet does not send all the
// events: the last ones are from 82 s before the start of the last run, which it also killed.
func TestStartupKillWithoutTheLastEvents(t *testing.T) {
	probe := evidence.Probe{Type: "startup", Action: "httpGet http :8080/healthz", Period: 3, Timeout: 1, SuccessThreshold: 1, FailureThreshold: 3}
	run := ran(8*time.Second, 0)
	run.Reason = "Completed"
	fs := Run(inBackOff(run, false, []evidence.Probe{probe},
		seen(run, -190*time.Second, -82*time.Second, failed("startup")),
		seen(run, -184*time.Second, -82*time.Second, killing("app", "startup", false))), en)
	if got := codes(fs); !slices.Equal(got, []string{"StartupProbeFailing/app"}) || !strings.Contains(fs[0].Text, "its last termination (Completed, code 0) is the kubelet stopping it") {
		t.Fatalf("hypotheses = %v: %+v", got, fs)
	}
}

// The check that failed as the app started also fails after the restart, and the event has
// only the time of the last one. The events that the kubelet sent still tell whether it
// killed the container.
func TestEventsWithoutAKill(t *testing.T) {
	const run = 3 * time.Minute
	start := evidenceTime.Add(-run - 10*time.Second)
	at := func(d time.Duration) *time.Time { u := start.Add(d); return &u }
	event := func(source, reason, message string, count int32, last time.Duration) evidence.Event {
		return evidence.Event{Object: "Pod/x", Container: "app", Type: "Normal", Reason: reason, Message: message, Source: source, Count: count, FirstSeen: at(0), LastSeen: at(last)}
	}
	check := event("kubelet", "Unhealthy", "Liveness probe failed: "+refused, 2, run+4*time.Second)
	check.Type = "Warning"
	started := event("kubelet", "Started", "Container started", 2, run)
	for _, c := range []struct {
		name   string
		code   int32
		change func(p *evidence.Package)
		blamed bool
	}{
		{"ended on its own", 0, nil, false},
		{"stopped by something else", 143, nil, false},
		{"24 events", 0, func(p *evidence.Package) { p.Events[1].Count = 22 }, false},
		{"25 events: the kubelet may have dropped one", 0, func(p *evidence.Package) { p.Events[1].Count = 23 }, true},
		{"30 minutes ago", 0, func(p *evidence.Package) { p.CollectedAt = start.Add(run + 30*time.Minute) }, false},
		{"longer ago: the event may have expired", 0, func(p *evidence.Package) { p.CollectedAt = start.Add(run + 30*time.Minute + time.Second) }, true},
		{"no time of the collection", 0, func(p *evidence.Package) { p.CollectedAt = time.Time{} }, true},
		{"no time of the run", 0, func(p *evidence.Package) { p.Pod.Containers[0].LastTermination.StartedAt = nil }, true},
		{"a package that does not tell the source of the events", 0, func(p *evidence.Package) { p.Events[0].Source, p.Events[1].Source = "", "" }, true},
		{"a pod of an hour, without the event of the restart", 0, func(p *evidence.Package) {
			p.Events, p.Pod.CreatedAt = p.Events[:1], p.CollectedAt.Add(-time.Hour)
		}, false},
		{"an older one: the events that expired may have used the limit", 0, func(p *evidence.Package) {
			p.Events, p.Pod.CreatedAt = p.Events[:1], p.CollectedAt.Add(-time.Hour-time.Second)
		}, true},
		{"an older one, with the event of the restart", 0, func(p *evidence.Package) { p.Pod.CreatedAt = p.CollectedAt.Add(-48 * time.Hour) }, false},
		{"an older one, with the event of the start of that run", 0, func(p *evidence.Package) { p.Events[1].LastSeen = at(run - time.Second) }, true},
		{"an older one, where another container was restarted", 0, func(p *evidence.Package) { p.Events[1].Container = "other" }, true},
		{"many events of others", 0, func(p *evidence.Package) {
			node := event("kubelet", "NodeNotReady", "", 30, 0)
			node.Object = "Node/node-1"
			p.Events = append(p.Events, event("default-scheduler", "Scheduled", "", 30, 0), node)
		}, false},
		{"killed in that run, in words that triagem does not know", 0, func(p *evidence.Package) {
			p.Events = append(p.Events, event("kubelet", "Killing", "Killing container app: unhealthy", 1, 0))
		}, true},
		{"killed, without the time", 0, func(p *evidence.Package) {
			e := event("kubelet", "Killing", "Killing container app: unhealthy", 1, 0)
			e.FirstSeen, e.LastSeen = nil, nil
			p.Events = append(p.Events, e)
		}, true},
		{"killed in a run before", 0, func(p *evidence.Package) {
			p.Events = append(p.Events, event("kubelet", "Killing", "Killing container app: unhealthy", 1, -time.Second))
		}, false},
		{"the kubelet killed another container", 0, func(p *evidence.Package) {
			p.Events = append(p.Events, about("other", event("kubelet", "Killing", "Container other failed liveness probe, will be restarted", 1, run)))
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := pod(evidence.Container{Name: "app", RestartCount: 1, State: evidence.State{Type: "running", StartedAt: at(run)}, Probes: []evidence.Probe{livenessProbe},
				LastTermination: &evidence.Termination{ExitCode: c.code, StartedAt: at(0), FinishedAt: at(run)}})
			p.Events = []evidence.Event{check, started}
			if c.change != nil {
				c.change(p)
			}
			want := []string{}
			if c.blamed {
				want = []string{"LivenessProbeFailing/app"}
			}
			if got := codes(Run(p, en)); !slices.Equal(got, want) {
				t.Errorf("hypotheses = %v, want %v", got, want)
			}
		})
	}
}

// The same events in a container that waits for the next restart: what is raised in place of
// the probe, and that its text does not give the kubelet as the cause.
func TestCrashWithoutAKill(t *testing.T) {
	last := ran(time.Minute, 1)
	check := seen(last, time.Minute, time.Minute, failed("liveness"))
	before := seen(last, 45*time.Second, 45*time.Second, failed("liveness"))
	old := seen(last, -time.Minute, -time.Minute, killing("app", "liveness", false))
	const probe, crash, completes = "LivenessProbeFailing/app", "ContainerCrashing/app", "ContainerCompletesInLoop/app"
	for _, c := range []struct {
		name          string
		code          int32
		events        []evidence.Event
		want, unknown []string // unknown: the source of the events is not known, so the kubelet may have killed it
		text          string
	}{
		{"an error as a check failed", 1, []evidence.Event{check}, []string{crash}, []string{probe, crash}, "exits on its own with code 1"},
		{"137 after a kill of a run before", 137, []evidence.Event{check, old}, []string{probe, crash}, []string{probe}, "the most likely cause is using more memory than its limit"},
		{"137", 137, []evidence.Event{before}, []string{crash}, []string{probe}, "the most likely cause is using more memory than its limit"},
		{"143", 143, []evidence.Event{before}, []string{crash}, []string{probe}, "no liveness or startup probe explains it"},
		{"a task that ends", 0, []evidence.Event{before}, []string{completes}, []string{probe}, "ends with code 0"},
	} {
		for source, want := range map[string][]string{"kubelet": c.want, "": c.unknown} {
			run := *last
			run.ExitCode = c.code
			p := inBackOff(&run, false, []evidence.Probe{livenessProbe}, c.events...)
			p.Pod.CreatedAt = run.StartedAt.Add(-2 * time.Minute)
			for i := range p.Events {
				p.Events[i].Source = source
			}
			fs := Run(p, en)
			if got := codes(fs); !slices.Equal(got, want) {
				t.Errorf("%s, source %q: hypotheses = %v, want %v", c.name, source, got, want)
			} else if text := fs[len(fs)-1].Text; source != "" && !strings.Contains(text, c.text) {
				t.Errorf("%s: %q does not have %q", c.name, text, c.text)
			}
		}
	}
}
