package diagnose

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

const (
	hookFailed  = "its postStart hook failed, and the kubelet stops a container whose hook fails"
	maybeHook   = "; or the kubelet stopped it because its postStart hook failed"
	seeTheHook  = "`kubectl -n lab get pod x -o jsonpath='{.spec.containers[?(@.name==\"app\")].lifecycle.postStart}'`"
	hookMessage = "PostStartHook failed"
)

// The kubelet sends the two events before it stops the container.
func hookEvent() evidence.Event { return about("app", warning("FailedPostStartHook", hookMessage)) }

func hookKill() evidence.Event {
	return about("app", evidence.Event{Object: "Pod/x", Type: "Normal", Reason: "Killing", Message: "FailedPostStartHook", Count: 3})
}

// The kubelet stops a container whose postStart hook fails: the exit code only tells how
// the app answers a request to stop. A container that ends first makes the hook fail too.
func TestPostStartHookThatFails(t *testing.T) {
	const s = time.Second
	const crash, done = "ContainerCrashing", "ContainerCompletesInLoop"
	for _, c := range []struct {
		name   string
		code   int32
		event  evidence.Event
		at     time.Duration // the time of the event, from the start of a run of 3 s
		want   string        // the code of the hypothesis
		text   string
		denied string
	}{
		{"killed", 137, hookEvent(), 0, crash, hookFailed, "memory"},
		{"only the Killing event", 137, hookKill(), s, crash, hookFailed, "memory"},
		{"answers the SIGTERM with 1", 1, hookEvent(), s, crash, hookFailed, "on its own with"},
		{"answers the SIGTERM with 0", 0, hookEvent(), s, crash, hookFailed, "as if its work were done"},
		{"stopped", 143, hookEvent(), s, crash, hookFailed, "from the container itself"},
		{"stopped in the same second", 143, hookEvent(), 3 * s, crash, hookFailed, "from the container itself"},
		{"combined event", 137, about("", warning("FailedPostStartHook", evidence.CombinedEvents+hookMessage)), 0, crash, hookFailed, "memory"},

		{"crash in the same second", 1, hookEvent(), 3 * s, crash, maybeHook, hookFailed},
		{"end in the same second", 0, hookEvent(), 3 * s, done, maybeHook, hookFailed},
		{"killed in the same second", 137, hookEvent(), 3 * s, crash, maybeHook, hookFailed},
		{"crash after an old failure", 1, hookEvent(), -time.Minute, crash, maybeHook, hookFailed},
		{"killed after an old failure", 137, hookEvent(), -time.Minute, crash, maybeHook, "likely"},
		{"stopped after an old failure", 143, hookEvent(), -time.Minute, crash, maybeHook, "likely"},
		{"end after an old failure", 0, hookEvent(), -time.Minute, done, maybeHook, hookFailed},

		{"crash before the hook fails", 1, hookEvent(), 4 * s, crash, "exits on its own with code 1", "postStart"},
		{"end before the hook fails", 0, hookEvent(), 4 * s, done, "as if its work were done", "postStart"},
		{"killed before the hook fails", 137, hookKill(), 4 * s, crash, "memory", "postStart"},
		{"hook of another container", 137, about("web", hookEvent()), 0, crash, "memory", "postStart"},
		{"hook of another pod", 137, otherPod(hookEvent()), 0, crash, "memory", "postStart"},
		{"another kill", 137, about("app", evidence.Event{Object: "Pod/x", Type: "Normal", Reason: "Killing", Message: "Stopping container app", Count: 1}), 0, crash, "memory", "postStart"},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := ran(3*s, c.code)
			p := inBackOff(run, false, nil, seen(run, c.at, c.at, c.event))
			f := only(t, p, c.want)
			if !strings.Contains(f.Text, c.text) || strings.Contains(f.Text, c.denied) {
				t.Errorf("text %q\nwant  %q\nnot   %q", f.Text, c.text, c.denied)
			}
			hook := c.text == hookFailed || c.text == maybeHook
			cites := slices.Contains(f.Evidence, at(c.event.Message, "events", 0, "message"))
			if cites != hook || hasStep(f, seeTheHook) != hook {
				t.Errorf("want the hook: %v\n%+v\n%q", hook, f.Evidence, f.NextSteps)
			}
			if c.text == hookFailed && (len(f.NextSteps) != 3 || !hasStep(f, "logs x -c app --previous")) {
				t.Errorf("next steps %q", f.NextSteps)
			}
		})
	}
}

// In a long loop the event of the hook is of a run before. After a signal the text gives
// the hook and the other cause, and neither as the most likely one.
func TestPostStartHookOfARunBefore(t *testing.T) {
	const s = time.Second
	probe := []evidence.Probe{livenessProbe}
	for _, c := range []struct {
		name   string
		run    time.Duration
		code   int32
		limit  string
		probes []evidence.Probe
		want   string
	}{
		{"killed, with a limit", 3 * s, 137, "1Gi", nil, "it may have used more memory than its limit (1Gi)"},
		{"killed, no limit", 3 * s, 137, "", nil, "the node may have run out of memory"},
		{"stopped", 3 * s, 143, "1Gi", nil, "the signal may come from the container itself"},
		{"stopped, and a probe could have done it", 5 * time.Minute, 143, "1Gi", probe, "the kubelet may have stopped it for a failing liveness probe"},
		{"a probe could have done it", 5 * time.Minute, 137, "1Gi", probe, "for a failing liveness or startup probe"},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := ran(c.run, c.code)
			p := inBackOff(run, false, c.probes, seen(run, -time.Minute, -time.Minute, hookEvent()))
			p.Pod.Containers[0].Limits = nil
			if c.limit != "" {
				p.Pod.Containers[0].Limits = map[string]string{"memory": c.limit}
			}
			f := only(t, p, evidence.FindingContainerCrashing)
			if !strings.Contains(f.Text, c.want) || !strings.Contains(f.Text, maybeHook) || strings.Contains(f.Text, "likely") {
				t.Error(f.Text)
			}
			if !strings.Contains(f.NextSteps[0], "postStart") || !hasStep(f, "logs x -c app --previous") {
				t.Errorf("next steps %q", f.NextSteps)
			}
		})
	}
}

// An event without the time, or without the container, tells less.
func TestPostStartHookEventThatTellsLess(t *testing.T) {
	run := ran(3*time.Second, 137)
	if f := only(t, inBackOff(run, false, nil, hookEvent()), evidence.FindingContainerCrashing); !strings.Contains(f.Text, maybeHook) {
		t.Errorf("without the time: %s", f.Text)
	}

	for name, c := range map[string]struct {
		other evidence.Container
		want  bool
	}{
		"another container":          {evidence.Container{Name: "web"}, false},
		"a sidecar":                  {evidence.Container{Name: "web", Init: true, Sidecar: true}, false},
		"an init container, no hook": {evidence.Container{Name: "web", Init: true}, true},
	} {
		p := inBackOff(run, false, nil, seen(run, 0, 0, about("", hookEvent())))
		p.Pod.Containers = append(p.Pod.Containers, c.other)
		if f := only(t, p, evidence.FindingContainerCrashing); strings.Contains(f.Text, hookFailed) != c.want || strings.Contains(f.Text, "postStart") != c.want {
			t.Errorf("%s: %s", name, f.Text)
		}
	}
}

// The state is still terminated for about a minute, and the run is the one that just ended.
func TestPostStartHookOfTheRunThatEnded(t *testing.T) {
	before, now := ran(3*time.Second, 137), ran(3*time.Second, 137)
	start, end := before.FinishedAt.Add(time.Minute), before.FinishedAt.Add(time.Minute+3*time.Second)
	now.StartedAt, now.FinishedAt = &start, &end
	for name, c := range map[string]struct {
		run  *evidence.Termination
		want string
	}{"of this run": {now, hookFailed}, "of the run before": {before, maybeHook}} {
		p := inBackOff(before, false, nil, seen(c.run, 0, 0, hookEvent()))
		p.Pod.Containers[0].State = evidence.State{Type: "terminated", Termination: now}
		f := only(t, p, evidence.FindingContainerCrashing)
		if !strings.Contains(f.Text, c.want) || !hasStep(f, "logs x -c app`") {
			t.Errorf("%s: %s\n%q", name, f.Text, f.NextSteps)
		}
	}
}

// A native sidecar can have the hook too, and is in another list of the spec.
func TestPostStartHookOfASidecar(t *testing.T) {
	run := ran(3*time.Second, 137)
	f := only(t, inBackOff(run, true, nil, seen(run, 0, 0, hookEvent())), evidence.FindingContainerCrashing)
	if !strings.Contains(f.Text, hookFailed) || !hasStep(f, "{.spec.initContainers[?(@.name==\"app\")].lifecycle.postStart}") {
		t.Errorf("%s\n%q", f.Text, f.NextSteps)
	}
}

// The kubelet says why it stopped the container: a probe that was failing did not do it.
func TestPostStartHookRulesOutTheProbe(t *testing.T) {
	const s = time.Second
	run := ran(30*s, 137)
	probes := []evidence.Probe{livenessProbe}
	check := seen(run, 5*s, 25*s, about("app", failed("liveness")))
	only(t, inBackOff(run, false, probes, check), evidence.FindingLivenessProbeFailing)
	f := only(t, inBackOff(run, false, probes, check, seen(run, 26*s, 26*s, hookEvent())), evidence.FindingContainerCrashing)
	if !strings.Contains(f.Text, hookFailed) {
		t.Error(f.Text)
	}
}

// With the event of a hook that failed in a run before, and all the events of the last
// run, there is no kill to explain.
func TestPostStartHookWithoutAKill(t *testing.T) {
	run := ran(3*time.Second, 1)
	started := about("app", evidence.Event{Object: "Pod/x", Type: "Normal", Reason: "Started", Message: "Started container app", Count: 4, Source: "kubelet"})
	old := hookEvent()
	old.Source = "kubelet"
	p := inBackOff(run, false, nil, seen(run, -time.Minute, -time.Minute, old), seen(run, -time.Minute, 4*time.Second, started))
	if f := only(t, p, evidence.FindingContainerCrashing); strings.Contains(f.Text, "postStart") {
		t.Error(f.Text)
	}
}

// hookError is the state between the end of a run whose hook failed and the back-off.
func hookError() evidence.State {
	return evidence.State{Type: "waiting", Reason: "PostStartHookError", Message: `Exec lifecycle hook ([sh -c exit 1]) for Container "app" in Pod "x_lab(1)" failed - error: command 'sh -c exit 1' exited with 1: , message: ""`}
}

// The first failure is not a loop yet: the text does not say that it is.
func TestPostStartHookOfTheFirstRun(t *testing.T) {
	const s = time.Second
	const failed, ownEnd = "the postStart hook of container app failed in its first run", "on its own, with code"
	killed, quick := ran(3*s, 137), ran(0, 0)
	creating := evidence.State{Type: "waiting", Reason: "ContainerCreating"}
	for _, c := range []struct {
		name   string
		state  evidence.State
		last   *evidence.Termination
		events []evidence.Event
		cites  string
		ownEnd bool
	}{
		{"the kubelet still stops it", creating, nil, []evidence.Event{hookEvent()}, "/events/0/message /pod/containers/0/restartCount", false},
		{"stopped", hookError(), killed, []evidence.Event{seen(killed, 0, 0, hookEvent())},
			"/pod/containers/0/state/reason /pod/containers/0/state/message /events/0/message /pod/containers/0/lastTermination/exitCode /pod/containers/0/restartCount", false},
		{"without the events", hookError(), killed, nil,
			"/pod/containers/0/state/reason /pod/containers/0/state/message /pod/containers/0/lastTermination/exitCode /pod/containers/0/restartCount", false},
		{"terminated", evidence.State{Type: "terminated", Termination: killed}, nil, []evidence.Event{seen(killed, 0, 0, hookEvent())},
			"/events/0/message /pod/containers/0/state/termination/exitCode /pod/containers/0/restartCount", false},
		{"ended in the same second", hookError(), quick, []evidence.Event{seen(quick, 0, 0, hookEvent())},
			"/pod/containers/0/state/reason /pod/containers/0/state/message /events/0/message /pod/containers/0/lastTermination/exitCode /pod/containers/0/restartCount", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := inBackOff(killed, false, nil, c.events...)
			p.Pod.Containers[0].State, p.Pod.Containers[0].LastTermination, p.Pod.Containers[0].RestartCount = c.state, c.last, 0
			f := only(t, p, evidence.FindingContainerCrashing)
			if !strings.HasPrefix(f.Text, failed) || strings.Contains(f.Text, ownEnd) != c.ownEnd || strings.Contains(f.Text, "loop") {
				t.Error(f.Text)
			}
			if paths(f) != c.cites {
				t.Errorf("evidence %s\nwant     %s", paths(f), c.cites)
			}
			if !hasStep(f, seeTheHook) || !hasStep(f, "logs x -c app`") {
				t.Errorf("next steps %q", f.NextSteps)
			}
		})
	}

	for name, change := range map[string]func(p *evidence.Package){
		"hook of another container": func(p *evidence.Package) { p.Events[0].Container = "web" },
		"container that waits":      func(p *evidence.Package) { p.Events = nil },
	} {
		p := inBackOff(killed, false, nil, hookEvent())
		p.Pod.Containers[0].State, p.Pod.Containers[0].LastTermination, p.Pod.Containers[0].RestartCount = creating, nil, 0
		change(p)
		if fs := Run(p, en); len(fs) != 0 {
			t.Errorf("%s: %+v", name, fs)
		}
	}
}

// Between two runs the kubelet reports the error of the hook, and not the back-off.
func TestPostStartHookErrorInALoop(t *testing.T) {
	const s = time.Second
	const crash, done = "ContainerCrashing", "ContainerCompletesInLoop"
	for _, c := range []struct {
		name         string
		code         int32
		events       func(run *evidence.Termination) []evidence.Event
		want         string
		text, denied string
	}{
		{"stopped", 137, func(run *evidence.Termination) []evidence.Event {
			return []evidence.Event{seen(run, 0, 0, hookEvent())}
		}, crash, hookFailed, "memory"},
		{"only the event of a run before", 137, func(run *evidence.Termination) []evidence.Event {
			return []evidence.Event{seen(run, -time.Minute, -time.Minute, hookEvent())}
		}, crash, hookFailed, "memory"},
		{"killed, without the events", 137, nil, crash, hookFailed, "memory"},
		{"stopped, without the events", 143, nil, crash, hookFailed, "from the container itself"},
		{"error, without the events", 1, nil, crash, maybeHook, hookFailed},
		{"end, without the events", 0, nil, done, maybeHook, hookFailed},
		{"crash before the hook fails", 1, func(run *evidence.Termination) []evidence.Event {
			return []evidence.Event{seen(run, 4*s, 4*s, hookEvent())}
		}, crash, "exits on its own with code 1", "postStart"},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := ran(3*s, c.code)
			var events []evidence.Event
			if c.events != nil {
				events = c.events(run)
			}
			p := inBackOff(run, false, nil, events...)
			p.Pod.Containers[0].State = hookError()
			f := only(t, p, c.want)
			if !strings.Contains(f.Text, c.text) || strings.Contains(f.Text, c.denied) {
				t.Errorf("text %q\nwant  %q\nnot   %q", f.Text, c.text, c.denied)
			}
			if f.Evidence[0].Value != "PostStartHookError" || hasStep(f, seeTheHook) == (c.denied == "postStart") {
				t.Errorf("%+v\n%q", f.Evidence, f.NextSteps)
			}
		})
	}
}

// While the hook of a later run has failed and the kubelet still stops that run, the state
// is the one of the run before. Seen in a cluster with a grace period of 30 s.
func TestPostStartHookOfTheRunThatGoesOn(t *testing.T) {
	const crash, done = "ContainerCrashing", "ContainerCompletesInLoop"
	for _, c := range []struct {
		name         string
		code, count  int32
		first        time.Duration // the first event, from the start of the last run, of 30 s
		want         string
		text, denied string
	}{
		{"killed, one for each run", 137, 4, -time.Minute, crash, hookFailed, "memory"},
		{"stopped, one for each run", 143, 4, -time.Minute, crash, hookFailed, "from the container itself"},
		{"killed, a run without the event", 137, 3, -time.Minute, crash, maybeHook, hookFailed},
		{"error, one for each run", 1, 4, -time.Minute, crash, maybeHook, hookFailed},
		{"end, one for each run", 0, 4, -time.Minute, done, maybeHook, hookFailed},
		{"only in the run that goes on", 137, 1, 41 * time.Second, crash, "memory", "postStart"},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := ran(30*time.Second, c.code)
			e := seen(run, c.first, 41*time.Second, hookEvent())
			e.Count = c.count
			p := inBackOff(run, false, nil, e)
			p.Pod.Containers[0].RestartCount = 2
			f := only(t, p, c.want)
			if !strings.Contains(f.Text, c.text) || strings.Contains(f.Text, c.denied) {
				t.Errorf("text %q\nwant  %q\nnot   %q", f.Text, c.text, c.denied)
			}
		})
	}
}
