package diagnose

import (
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// checkRules compares the codes of the package, and the text and the citations of the first one.
func checkRules(t *testing.T, name string, p *evidence.Package, code string, parts ...string) {
	t.Helper()
	fs := Run(p, en)
	found := false
	for _, f := range fs {
		if f.Code == code {
			found = true
			wants(t, name, f.Text, parts...)
		}
	}
	if want := len(parts) > 0; found != want {
		t.Errorf("%s: hypotheses %v, %s wanted: %t", name, codes(fs), code, want)
	}
	citations(t, name, p, fs)
}

// The app waits for a native sidecar that does not pass its startup probe, before any restart.
func TestSidecarNotStarted(t *testing.T) {
	event := func(message string) evidence.Event {
		e := about("proxy", warning("Unhealthy", message))
		e.LastSeen = ago(5 * time.Second)
		return e
	}
	base := func() *evidence.Package {
		p := pod(
			evidence.Container{Name: "proxy", Init: true, Sidecar: true, State: evidence.State{Type: "running", StartedAt: ago(75 * time.Second)},
				Probes: []evidence.Probe{{Type: "startup", Action: "tcpSocket :15021", InitialDelay: 5, Period: 10, FailureThreshold: 12, Timeout: 1}}},
			evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "PodInitializing"}})
		p.Pod.Phase = "Pending"
		p.Events = []evidence.Event{event("Startup probe failed: " + refused)}
		return p
	}
	const slow = "only slow also fails"
	for _, c := range []struct {
		name   string
		change func(p *evidence.Package)
		parts  []string
	}{
		{"within the budget", func(*evidence.Package) {}, []string{
			"container app only starts after the native sidecar proxy passes its startup probe", refused, "125 s to start", "about 50 s are left", slow}},
		{"budget over", func(p *evidence.Package) { p.Pod.Containers[0].State.StartedAt = ago(130 * time.Second) },
			[]string{"likely about to restart it", "!are left", "!" + slow}},
		{"being stopped", func(p *evidence.Package) {
			p.Pod.Containers[0].State.StartedAt = ago(130 * time.Second)
			p.Events = append(p.Events, about("proxy", killing("proxy", "startup", true)))
		}, []string{"the kubelet is stopping it, to restart it", "!likely about"}},
		{"program of the shell", func(p *evidence.Package) {
			p.Pod.Containers[0].Probes[0].Action = "exec sh -c curl localhost"
			p.Events = []evidence.Event{event("Startup probe failed: sh: curl: not found")}
		}, []string{"the program curl", "about 50 s are left", "!" + slow}},
		{"next one is an init container", func(p *evidence.Package) {
			p.Pod.Containers = []evidence.Container{p.Pod.Containers[0], {Name: "migrate", Init: true, State: p.Pod.Containers[1].State}, p.Pod.Containers[1]}
		}, []string{"container migrate only starts after"}},
		{"started", func(p *evidence.Package) { p.Pod.Containers[1].State = evidence.State{Type: "running"} }, nil},
		{"the app waits for its image", func(p *evidence.Package) { p.Pod.Containers[1].State.Reason = "ContainerCreating" }, nil},
		{"no failed check", func(p *evidence.Package) { p.Events = nil }, nil},
		{"restarted", func(p *evidence.Package) { p.Pod.Containers[0].RestartCount = 1 }, nil},
		{"init container", func(p *evidence.Package) { p.Pod.Containers[0].Sidecar = false }, nil},
		{"being deleted", func(p *evidence.Package) { p.Pod.DeletionTimestamp = &evidenceTime }, nil},
		{"lost node", func(p *evidence.Package) {
			p.Node = &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "Unknown"}}}
		}, nil},
	} {
		p := base()
		c.change(p)
		checkRules(t, c.name, p, evidence.FindingSidecarNotStarted, c.parts...)
	}
}

// The containers are ready, and another controller did not set the condition of a gate.
func TestReadinessGateNotMet(t *testing.T) {
	const gate, other = "target-health.elbv2.k8s.aws/k8s-shop", "example.com/warm"
	missing := func(name string) string {
		return `corresponding condition of pod readiness gate "` + name + `" does not exist.`
	}
	base := func(message string, cs ...evidence.Condition) *evidence.Package {
		p := pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running", StartedAt: ago(10 * time.Minute)}})
		p.Pod.Phase = "Running"
		p.Pod.Conditions = append([]evidence.Condition{
			{Type: "Ready", Status: "False", Reason: "ReadinessGatesNotReady", Message: message},
			{Type: "ContainersReady", Status: "True", LastTransition: ago(9 * time.Minute)}}, cs...)
		return p
	}
	deleted := base(missing(gate))
	deleted.Pod.DeletionTimestamp = &evidenceTime
	notReady := base("containers with unready status: [app]")
	notReady.Pod.Conditions[0].Reason = "ContainersNotReady"
	for name, c := range map[string]struct {
		p     *evidence.Package
		parts []string
	}{
		"missing": {base(missing(gate)), []string{"it lacks the condition " + gate + " of its readinessGates", "ready for 9 min", "send it no traffic"}},
		"false": {base(`the status of pod readiness gate "`+gate+`" is not "True", but False`,
			evidence.Condition{Type: gate, Status: "False", Reason: "Target.FailedHealthChecks", Message: "Health checks failed"}),
			[]string{"it lacks the condition " + gate, gate + " is False (Target.FailedHealthChecks: Health checks failed)"}},
		"false without a reason": {base(`the status of pod readiness gate "`+gate+`" is not "True", but False`, evidence.Condition{Type: gate, Status: "False"}),
			[]string{"it lacks the condition " + gate, "!()", "!is False"}},
		"two":                      {base(missing(gate) + ", " + missing(other)), []string{"it lacks the condition " + gate + ", " + other + " of"}},
		"message without the name": {base(""), []string{"a condition of its readinessGates, which another controller sets, is not True"}},
		"being deleted":            {deleted, nil},
		"another reason":           {notReady, nil},
	} {
		checkRules(t, name, c.p, evidence.FindingReadinessGateNotMet, c.parts...)
	}
}

// The kubelet asked the container to stop for its liveness probe, and it still runs.
func TestLivenessStopping(t *testing.T) {
	base := func() *evidence.Package {
		p := pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running", StartedAt: ago(5 * time.Minute)},
			Probes: []evidence.Probe{{Type: "liveness", Action: "GET :8080/healthz", Period: 10, FailureThreshold: 3, Timeout: 1}}})
		p.Pod.Phase = "Running"
		check, kill := about("app", failed("liveness")), about("app", killing("app", "liveness", false))
		check.LastSeen, kill.LastSeen = ago(40*time.Second), ago(40*time.Second)
		p.Events = []evidence.Event{check, kill}
		return p
	}
	for _, c := range []struct {
		name   string
		change func(p *evidence.Package)
		parts  []string
	}{
		{"stopping", func(*evidence.Package) {}, []string{"the kubelet is stopping container app because its liveness probe failed", refused, "terminationGracePeriodSeconds", "GET :8080/healthz", "!restarts container"}},
		{"program of the shell", func(p *evidence.Package) {
			p.Pod.Containers[0].Probes[0].Action = "exec sh -c curl localhost"
			p.Events[0].Message = "Liveness probe failed: sh: curl: not found"
		}, []string{"is stopping container app", "the program curl", "!likely does not match"}},
		{"only failed checks", func(p *evidence.Package) { p.Events = p.Events[:1] }, nil},
		{"killed for the startup probe", func(p *evidence.Package) { p.Events[1].Message = killing("app", "startup", false).Message }, nil},
		{"another container", func(p *evidence.Package) { p.Events[1].Message = killing("web", "liveness", false).Message }, nil},
		{"being deleted", func(p *evidence.Package) { p.Pod.DeletionTimestamp = &evidenceTime }, nil},
		{"event without a time", func(p *evidence.Package) { p.Events[1].LastSeen = nil }, nil},
	} {
		p := base()
		c.change(p)
		checkRules(t, c.name, p, evidence.FindingLivenessProbeFailing, c.parts...)
	}
}

// The codes of a signal that the program itself causes name it; the others stay as they were.
func TestExitCodeOfASignal(t *testing.T) {
	const line = "ERROR cannot go on"
	for code, parts := range map[int32][]string{
		139: {"with code 139", "invalid memory access (SIGSEGV)", "!SIGABRT"},
		134: {"with code 134", "aborted (SIGABRT)", "!SIGSEGV"},
		1:   {"with code 1", "!SIGSEGV", "!SIGABRT"},
		136: {"with code 136", "!SIGSEGV", "!SIGABRT"},
	} {
		for _, log := range []string{"", line + "\n"} {
			in := parts
			if log != "" {
				in = append([]string{line}, parts...)
			}
			checkRules(t, "in a loop", loop(code, "Error", log), evidence.FindingContainerCrashing, in...)
			job := jobPod(code)
			if log != "" {
				job.AddFile("logs/app.log", []byte(log))
			}
			checkRules(t, "once", job, evidence.FindingContainerExitedWithError, in...)
		}
	}
}

// A liveness probe that does not run leaves the container looking healthy.
func TestLivenessNotRun(t *testing.T) {
	const noCurl = `errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: failed to start exec "a": OCI runtime exec failed: exec failed: unable to start container process: exec: "curl": executable file not found in $PATH`
	base := func() *evidence.Package {
		p := pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running", StartedAt: ago(5 * time.Minute)},
			Probes: []evidence.Probe{{Type: "liveness", Action: "exec curl localhost"}}})
		p.Pod.Phase, p.Pod.Conditions = "Running", nil
		e := about("app", warning("Unhealthy", "Liveness probe "+noCurl))
		e.LastSeen = ago(10 * time.Second)
		p.Events = []evidence.Event{e}
		return p
	}
	for _, c := range []struct {
		name   string
		change func(p *evidence.Package)
		want   bool
	}{
		{"not in the image", func(*evidence.Package) {}, true},
		{"combined event", func(p *evidence.Package) { p.Events[0].Container = "" }, true},
		{"combined event of another probe", func(p *evidence.Package) {
			p.Events[0].Container, p.Pod.Containers[0].Probes[0].Action = "", "exec cat /tmp/ok"
		}, false},
		{"readiness", func(p *evidence.Package) { p.Events[0].Message = "Readiness probe " + noCurl }, false},
		{"a check that ran came later", func(p *evidence.Package) {
			e := about("app", failed("liveness"))
			e.LastSeen = &evidenceTime
			p.Events = append(p.Events, e)
		}, false},
		{"of the run before", func(p *evidence.Package) {
			p.Pod.Containers[0].RestartCount, p.Pod.Containers[0].State.StartedAt = 1, ago(time.Second)
		}, false},
		{"not running", func(p *evidence.Package) { p.Pod.Containers[0].State = evidence.State{Type: "terminated"} }, false},
		{"being deleted", func(p *evidence.Package) { p.Pod.DeletionTimestamp = &evidenceTime }, false},
	} {
		p := base()
		c.change(p)
		names, causes := LivenessNotRun(p, en)
		if got := len(names) == 1 && len(causes) == 1 && names[0] == "app" && strings.Contains(causes[0], "curl"); got != c.want {
			t.Errorf("%s: %q %q, want a cause: %t", c.name, names, causes, c.want)
		}
		if fs := Run(p, en); len(fs) != 0 && c.name == "not in the image" {
			t.Errorf("%s: hypotheses %v, want none", c.name, codes(fs))
		}
	}
	if names, _ := LivenessNotRun(evidence.NewPackage("deployment", "lab/x", evidenceTime), i18n.Printer{}); names != nil {
		t.Errorf("without a pod: %q", names)
	}
}

// A pod being deleted whose containers have ended stays because of its finalizers.
func TestRemovalHeldByFinalizer(t *testing.T) {
	const own = "example.com/cleanup"
	base := func(change func(p *evidence.Package)) *evidence.Package {
		p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "terminated", Reason: "Completed", Termination: &evidence.Termination{Reason: "Completed"}}})
		p.Pod.Phase, p.Pod.NodeName = "Succeeded", "n1"
		p.Pod.DeletionTimestamp, p.Pod.Finalizers = ago(10*time.Minute), []string{own}
		change(p)
		return p
	}
	const byHand = "take the finalizer out by hand only if"
	for name, c := range map[string]struct {
		change func(p *evidence.Package)
		parts  []string
		step   string // what a next step says, or must not say
	}{
		"held": {func(*evidence.Package) {}, []string{"finalizers (" + own + ")", "for 10 min", "!still be doing", "!kube-controller-manager"}, "find the controller of the finalizer"},
		"just now": {func(p *evidence.Package) { p.Pod.DeletionTimestamp = ago(5 * time.Second) },
			[]string{"for <1 min", "the controller may still be doing it"}, byHand},
		"failed": {func(p *evidence.Package) { p.Pod.Phase = "Failed" }, []string{own}, byHand},
		"never scheduled": {func(p *evidence.Package) { p.Pod.Phase, p.Pod.NodeName = "Pending", "" },
			[]string{own}, byHand},
		"of the control plane": {func(p *evidence.Package) { p.Pod.Finalizers = []string{"foregroundDeletion"} },
			[]string{"foregroundDeletion belongs to the kube-controller-manager"}, "!find the controller of the finalizer"},
		"both": {func(p *evidence.Package) {
			p.Pod.Finalizers = append(p.Pod.Finalizers, "batch.kubernetes.io/job-tracking")
		}, []string{"(" + own + ", batch.kubernetes.io/job-tracking)", "; batch.kubernetes.io/job-tracking belongs to"}, "find the controller of the finalizer"},
		"still running":       {func(p *evidence.Package) { p.Pod.Phase = "Running" }, nil, ""},
		"in its grace period": {func(p *evidence.Package) { p.Pod.DeletionTimestamp = ago(-time.Minute) }, nil, ""},
		"no finalizer":        {func(p *evidence.Package) { p.Pod.Finalizers = nil }, nil, ""},
		"not being deleted":   {func(p *evidence.Package) { p.Pod.DeletionTimestamp = nil }, nil, ""},
	} {
		p := base(c.change)
		checkRules(t, name, p, evidence.FindingRemovalHeldByFinalizer, c.parts...)
		if step, not := strings.CutPrefix(c.step, "!"); c.step != "" && hasStep(Run(p, en)[0], step) == not {
			t.Errorf("%s: steps %q", name, Run(p, en)[0].NextSteps)
		}
	}
}
