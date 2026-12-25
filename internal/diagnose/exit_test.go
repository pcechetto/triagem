package diagnose

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// jobPod is the pod of Job load whose container ended with the code and was not restarted.
func jobPod(code int32) *evidence.Package {
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "terminated", Reason: "Error", Termination: ran(5*time.Minute, code)}})
	p.Pod.Phase = "Failed"
	p.Pod.Owners = []evidence.Owner{{Kind: "Job", Name: "load"}}
	return p
}

func TestContainerExitedWithErrorCauses(t *testing.T) {
	const (
		app      = "/pod/containers/0/"
		cited    = "/pod/phase " + app + "state/termination/exitCode " + app + "state/termination/reason /pod/owners/0/name"
		readLog  = "`kubectl -n lab logs x -c app`"
		describe = "`kubectl -n lab describe pod x`"
		job      = "`kubectl -n lab describe job load`"
	)
	liveness := []evidence.Probe{{Type: "liveness", Action: "exec ok", Period: 10, FailureThreshold: 3}}
	at := func(ago time.Duration, e evidence.Event) evidence.Event {
		last := evidenceTime.Add(-ago)
		e.LastSeen = &last
		return e
	}
	failedCheck := func(p *evidence.Package) {
		p.Pod.Containers[0].Probes = liveness
		p.Events = []evidence.Event{at(5*time.Minute, warning("Unhealthy", "Liveness probe failed: exit 1"))}
	}
	// stopped has the kubelet stop the container this long after a failed check, and the
	// container take 30 s to end.
	stopped := func(after time.Duration) func(p *evidence.Package) {
		return func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(5*time.Minute+30*time.Second+after, warning("Unhealthy", "Liveness probe failed: exit 1")),
				at(5*time.Minute+30*time.Second, evidence.Event{Object: "Pod/x", Type: "Normal", Reason: "Killing", Message: "Stopping container app", Count: 1})}
		}
	}
	const (
		checkFailed  = "the kubelet may have stopped it for the failing liveness probe: a check failed when this run ended"
		maybeTheHook = "the kubelet may have stopped it because its postStart hook failed: the package has an event of that, but it does not tell whether that is how the last run ended"
	)
	for _, c := range []struct {
		name   string
		code   int32
		change func(p *evidence.Package)
		text   string
		cites  string
		next   []string // a part of each step
	}{
		{"error line", 3, func(p *evidence.Package) {
			p.AddFile("logs/app.log", []byte("2026-12-16T11:59:00Z ERROR: column price not found in line 12\n2026-12-16T11:59:00Z bye\n"))
		}, "; the last error line of its log is: ERROR: column price not found in line 12", " L1", []string{readLog, describe, job}},
		{"error line of a node in another timezone", 3, func(p *evidence.Package) {
			p.AddFile("logs/app.log", []byte("2026-12-16T08:59:00.5-03:00 ERROR: column price not found in line 12\n2026-12-16T08:59:00.5-03:00 bye\n"))
		}, "; the last error line of its log is: ERROR: column price not found in line 12", " L1", []string{readLog, describe, job}},
		{"no error line", 1, func(p *evidence.Package) { p.Pod.Containers[0].Env = []evidence.EnvRef{{Name: "A"}} },
			"; the package has no log line from it, so look at its configuration and dependencies", "", []string{readLog, "`/pod/containers/0/env`", describe, job}},
		{"not executable", 126, nil, "; code 126 usually means that a command that it ran is not executable", "", []string{readLog, describe, job}},
		{"not found", 127, nil, "; code 127 usually means that a command that it ran was not found", "", []string{readLog, describe, job}},
		{"SIGKILL with a limit", 137, func(p *evidence.Package) { p.Pod.Containers[0].Limits = map[string]string{"memory": "64Mi"} },
			": it was killed with SIGKILL, it did not exit on its own; it may have used more memory than its limit (64Mi), although Kubernetes did not report OOMKilled", " " + app + "limits/memory",
			[]string{readLog, "raise the limit", job}},
		{"SIGKILL without a limit", 137, nil, ": it was killed with SIGKILL, it did not exit on its own; it has no memory limit, so the node may have run out of memory", " /pod/nodeName",
			[]string{"`kubectl describe node n1`", readLog, job}},
		{"SIGKILL with a probe", 137, func(p *evidence.Package) { p.Pod.Containers[0].Probes = liveness },
			" on its own; the kubelet may have killed it for a failing liveness or startup probe, or the node may have run out of memory", " /pod/nodeName", []string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"SIGKILL with a probe and a limit", 137, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes, p.Pod.Containers[0].Limits = liveness, map[string]string{"memory": "64Mi"}
		}, " on its own; the kubelet may have killed it for a failing liveness or startup probe, or it may have used more memory than its limit (64Mi), although", " " + app + "limits/memory",
			[]string{"look for a Killing event", readLog, "raise the limit", job}},
		{"SIGTERM", 143, nil, ": it was stopped by SIGTERM, it did not exit on its own; no liveness or startup probe explains it, so the signal likely comes from the container itself", "",
			[]string{"look for what sends the signal", readLog, job}},
		{"SIGTERM with a probe", 143, func(p *evidence.Package) { p.Pod.Containers[0].Probes = liveness },
			" on its own; the kubelet may have stopped it for a failing liveness probe (exec ok), although the package has no event of that", " " + app + "probes/0/action",
			[]string{"look for a Killing event", readLog, "initialDelaySeconds", job}},
		{"stopped for a probe", 1, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(6*time.Minute, killing("app", "liveness", false))}
		}, ": the kubelet stopped it for its failing liveness probe, it did not exit on its own", " /events/0/message", []string{describe, readLog, "initialDelaySeconds", job}},
		// The last container of a pod that does not restart: the event does not name the probe.
		{"stopped right after a failed check", 137, stopped(0), ": the kubelet stopped it for its failing liveness probe, it did not exit on its own", " /events/1/message /events/0/message",
			[]string{describe, readLog, "initialDelaySeconds", job}},
		{"stopped long after a failed check", 137, stopped(3 * time.Second), " on its own; the kubelet may have killed it for a failing liveness or startup probe, or the node", " /pod/nodeName",
			[]string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		// The kubelet kills with the failureThreshold-th failure: before it, something else stopped the pod.
		{"stopped after too few failed checks", 137, func(p *evidence.Package) {
			stopped(0)(p)
			p.Events[0].Count = 2
		}, " on its own; the kubelet may have killed it for a failing liveness or startup probe, or the node", " /pod/nodeName",
			[]string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"stopped after enough failed checks of two events", 137, func(p *evidence.Package) {
			stopped(0)(p)
			p.Events[0].Count = 2
			p.Events = append(p.Events, at(5*time.Minute+50*time.Second, warning("Unhealthy", "Liveness probe failed: timeout")))
			p.Events[2].Count = 1
		}, ": the kubelet stopped it for its failing liveness probe, it did not exit on its own", " /events/1/message /events/0/message",
			[]string{describe, readLog, "initialDelaySeconds", job}},
		{"stopped before the probe could kill", 137, func(p *evidence.Package) {
			stopped(0)(p)
			p.Pod.Containers[0].Probes = []evidence.Probe{{Type: "liveness", Action: "exec ok", Period: 3600, FailureThreshold: 3}}
		}, " on its own; it has no memory limit, so the node may have run out of memory", " /pod/nodeName",
			[]string{"`kubectl describe node n1`", readLog, job}},
		{"stopped before the failed check", 137, stopped(-time.Second), " on its own; the kubelet may have killed it for a failing liveness or startup probe, or the node", " /pod/nodeName",
			[]string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"another container stopped", 137, func(p *evidence.Package) {
			stopped(0)(p)
			p.Events[1].Message = "Stopping container app-2"
		}, " on its own; the kubelet may have killed it for a failing liveness or startup probe, or the node", " /pod/nodeName",
			[]string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"stopped at another time", 137, func(p *evidence.Package) {
			stopped(0)(p)
			for k := range p.Events {
				p.Events[k] = at(time.Minute, p.Events[k])
			}
		}, " on its own; the kubelet may have killed it for a failing liveness or startup probe, or the node", " /pod/nodeName",
			[]string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"killing for a probe at another time", 1, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(time.Minute, killing("app", "liveness", false))}
		}, "; the package has no log line from it", "", []string{readLog, describe, job}},
		// A cause with an event comes first, and none is the most likely one.
		{"SIGKILL when a check failed", 137, failedCheck, " on its own; " + checkFailed + "; or it has no memory limit, so the node may have run out of memory", " /events/0/message /pod/nodeName",
			[]string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"SIGKILL when a check failed, with a limit", 137, func(p *evidence.Package) {
			failedCheck(p)
			p.Pod.Containers[0].Limits = map[string]string{"memory": "64Mi"}
		}, " on its own; " + checkFailed + "; or it may have used more memory than its limit (64Mi), although", " /events/0/message " + app + "limits/memory",
			[]string{"look for a Killing event", readLog, "raise the limit", job}},
		{"SIGTERM when a check failed", 143, failedCheck, " on its own; " + checkFailed + "; or the signal may come from the container itself", " /events/0/message",
			[]string{"look for a Killing event", readLog, "initialDelaySeconds", job}},
		{"SIGKILL with a hook that may have ended it", 137, func(p *evidence.Package) {
			p.Events = []evidence.Event{hookEvent()}
			p.Pod.Containers[0].Limits = map[string]string{"memory": "64Mi"}
		}, " on its own; " + maybeTheHook + "; or it may have used more memory than its limit (64Mi), although", " /events/0/message " + app + "limits/memory",
			[]string{"lifecycle.postStart", readLog, "raise the limit", job}},
		{"SIGTERM with a hook that may have ended it", 143, func(p *evidence.Package) { p.Events = []evidence.Event{hookEvent()} },
			" on its own; " + maybeTheHook + "; or the signal may come from the container itself", " /events/0/message", []string{"lifecycle.postStart", "look for what sends the signal", readLog, job}},
		{"SIGTERM with a hook and a probe", 143, func(p *evidence.Package) {
			p.Events, p.Pod.Containers[0].Probes = []evidence.Event{hookEvent()}, liveness
		}, " on its own; " + maybeTheHook + "; or the kubelet may have stopped it for a failing liveness probe (exec ok), although", " /events/0/message " + app + "probes/0/action",
			[]string{"lifecycle.postStart", "look for a Killing event", readLog, "initialDelaySeconds", job}},
		{"check that failed at the end", 1, failedCheck, "; or the kubelet stopped it for the failing liveness probe: a check failed when this run ended", " /events/0/message", []string{readLog, describe, job}},
		{"stopped for its hook", 143, func(p *evidence.Package) {
			p.Events = []evidence.Event{at(5*time.Minute, hookEvent())}
		}, ": its postStart hook failed, and the kubelet stops a container whose hook fails", " /events/0/message", []string{"lifecycle.postStart", "the output of the hook", readLog, job}},
		{"hook that may have ended it", 2, func(p *evidence.Package) { p.Events = []evidence.Event{hookEvent()} },
			"; or the kubelet stopped it because its postStart hook failed", " /events/0/message", []string{readLog, describe, "lifecycle.postStart", job}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := jobPod(c.code)
			if c.change != nil {
				c.change(p)
			}
			f := only(t, p, evidence.FindingContainerExitedWithError)
			if f.Container != "app" || !strings.HasPrefix(f.Text, "container app of a pod of Job load ended with code ") || !strings.Contains(f.Text, "and was not restarted") || !strings.Contains(f.Text, c.text) {
				t.Errorf("%s\nwant %s", f.Text, c.text)
			}
			if strings.Contains(f.Text, "most likely") {
				t.Errorf("a cause without a proof as the most likely one: %s", f.Text)
			}
			if strings.Count(f.Text, " failing ") > 1 {
				t.Errorf("the probe twice: %s", f.Text)
			}
			if got := paths(f); got != cited+c.cites {
				t.Errorf("evidence %s\nwant     %s", got, cited+c.cites)
			}
			if !slices.EqualFunc(f.NextSteps, c.next, strings.Contains) {
				t.Errorf("next steps %q\nwant       %q", f.NextSteps, c.next)
			}
			if pt := Run(p, i18n.New(i18n.Portuguese)); pt[0].Text == f.Text {
				t.Errorf("not translated: %s", f.Text)
			}
		})
	}
}

// Unless the owner in the package is a Job, the text does not speak of a Job.
func TestContainerExitedWithErrorWithoutAJob(t *testing.T) {
	p := jobPod(1)
	p.Pod.Owners = []evidence.Owner{{Kind: "Workflow", Name: "load"}}
	f := only(t, p, evidence.FindingContainerExitedWithError)
	if !strings.HasPrefix(f.Text, "container app ended with code 1 and was not restarted") || strings.Contains(strings.ToLower(f.Text+strings.Join(f.NextSteps, "")), "job") || strings.Contains(paths(f), "owners") {
		t.Errorf("%+v", f)
	}
}

func TestContainerExitedWithErrorOfAnInitContainer(t *testing.T) {
	p := jobPod(1)
	p.Pod.Containers[0].Init = true
	p.Pod.Containers = append(p.Pod.Containers, evidence.Container{Name: "main", State: evidence.State{Type: "waiting", Reason: "PodInitializing"}})
	if f := only(t, p, evidence.FindingContainerExitedWithError); f.Container != "app" {
		t.Errorf("%+v", f)
	}
}

// What another rule explains, or what is not an error of the container.
func TestContainerThatDidNotFailOnItsOwn(t *testing.T) {
	deleted := evidenceTime.Add(-time.Minute)
	termination := func(reason string, code int32) func(p *evidence.Package) {
		return func(p *evidence.Package) {
			run := ran(5*time.Minute, code)
			run.Reason = reason
			p.Pod.Containers[0].State = evidence.State{Type: "terminated", Reason: reason, Termination: run}
		}
	}
	for name, c := range map[string]struct {
		change func(p *evidence.Package)
		want   []string
	}{
		"killed for its memory limit": {termination("OOMKilled", 137), []string{"MemoryLimitExceeded/app"}},
		"ended before for its memory limit": {func(p *evidence.Package) {
			p.Pod.Containers[0].LastTermination = &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}
		}, []string{"MemoryLimitExceeded/app"}},
		"never started":          {termination("StartError", 128), []string{"ContainerNotStarting/app"}},
		"container that is lost": {termination("ContainerStatusUnknown", 137), []string{}},
		"evicted": {func(p *evidence.Package) {
			p.Pod.Reason, p.Pod.Message = "Evicted", "The node was low on resource: memory."
		}, []string{"PodEvicted/"}},
		"past activeDeadlineSeconds": {func(p *evidence.Package) {
			p.Pod.Reason = "DeadlineExceeded"
			termination("Error", 137)(p)
		}, []string{}},
		// A finalizer holds it, or the Job reached its own activeDeadlineSeconds.
		"being deleted": {func(p *evidence.Package) {
			p.Pod.DeletionTimestamp = &deleted
			termination("Error", 137)(p)
		}, []string{}},
		"pod that still runs": {func(p *evidence.Package) { p.Pod.Phase = "Running" }, []string{}},
		"pod that succeeded":  {func(p *evidence.Package) { p.Pod.Phase = "Succeeded" }, []string{}},
		"code 0":              {termination("Error", 0), []string{}},
		"restarted before":    {func(p *evidence.Package) { p.Pod.Containers[0].LastTermination = ran(time.Second, 1) }, []string{}},
		"sidecar stopped at the end": {func(p *evidence.Package) {
			p.Pod.Containers[0].Init, p.Pod.Containers[0].Sidecar = true, true
		}, []string{}},
	} {
		p := jobPod(1)
		c.change(p)
		if got := codes(Run(p, en)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
