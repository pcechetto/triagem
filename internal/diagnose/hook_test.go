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
	likelyHook  = "the most likely cause is its postStart hook, which failed in a run before the last one"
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
		{"killed after an old failure", 137, hookEvent(), -time.Minute, crash, likelyHook, maybeHook},
		{"stopped after an old failure", 143, hookEvent(), -time.Minute, crash, likelyHook, maybeHook},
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
			hook := c.text == hookFailed || c.text == maybeHook || c.text == likelyHook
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

// In a long loop the event of the hook is of a run before. After a signal the hook is still
// the likely cause, unless a probe could have ended the run or it lasted past the start.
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
		first  string // in the first step
	}{
		{"killed, with a limit", 3 * s, 137, "1Gi", nil, "; or it used more memory than its limit (1Gi)", "postStart"},
		{"killed, no limit", 3 * s, 137, "", nil, "; or the node ran out of memory", "postStart"},
		{"stopped", 3 * s, 143, "1Gi", nil, "; or a process of the container asked it to stop", "postStart"},
		{"at the longest", longStop, 137, "", nil, "; or the node ran out of memory", "postStart"},
		{"long run", longStop + s, 137, "1Gi", nil, maybeHook, "top pod"},
		{"stopped after a long run", longStop + s, 143, "", nil, maybeHook, "what sends the signal"},
		{"a probe could have done it", 5 * time.Minute, 137, "1Gi", probe, maybeHook, "top pod"},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := ran(c.run, c.code)
			p := inBackOff(run, false, c.probes, seen(run, -time.Minute, -time.Minute, hookEvent()))
			p.Pod.Containers[0].Limits = nil
			p.Pod.NodeName = "n1"
			if c.limit != "" {
				p.Pod.Containers[0].Limits = map[string]string{"memory": c.limit}
			}
			f := only(t, p, evidence.FindingContainerCrashing)
			if !strings.Contains(f.Text, c.want) || strings.Contains(f.Text, likelyHook) == (c.want == maybeHook) || !strings.Contains(f.NextSteps[0], c.first) || !hasStep(f, seeTheHook) {
				t.Errorf("%s\n%q", f.Text, f.NextSteps)
			}
			if cites := slices.Contains(f.Evidence, at("1Gi", "pod", "containers", 0, "limits", "memory")); cites != strings.Contains(f.Text, "1Gi") {
				t.Errorf("limit cited: %v: %s", cites, f.Text)
			}
			if cites := slices.Contains(f.Evidence, at("n1", "pod", "nodeName")); cites != (c.code == 137 && c.limit == "") {
				t.Errorf("node cited: %v: %s", cites, f.Text)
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
	}{"of this run": {now, hookFailed}, "of the run before": {before, likelyHook}} {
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
