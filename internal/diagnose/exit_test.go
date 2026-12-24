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
		{"no error line", 1, func(p *evidence.Package) { p.Pod.Containers[0].Env = []evidence.EnvRef{{Name: "A"}} },
			"; the collected log has no error line, so look at its configuration and dependencies", "", []string{readLog, "`/pod/containers/0/env`", describe, job}},
		{"not executable", 126, nil, ": its command is not executable", "", []string{readLog, describe, job}},
		{"not found", 127, nil, ": its command was not found", "", []string{readLog, describe, job}},
		{"SIGKILL with a limit", 137, func(p *evidence.Package) { p.Pod.Containers[0].Limits = map[string]string{"memory": "64Mi"} },
			": it was killed with SIGKILL, it did not exit on its own; the most likely cause is using more memory than its limit (64Mi), although Kubernetes did not report OOMKilled", " " + app + "limits/memory",
			[]string{readLog, "raise the limit", job}},
		{"SIGKILL without a limit", 137, nil, ": it was killed with SIGKILL, it did not exit on its own; it has no memory limit, so the node may have run out of memory", " /pod/nodeName",
			[]string{"`kubectl describe node n1`", readLog, job}},
		{"SIGKILL with a probe", 137, func(p *evidence.Package) { p.Pod.Containers[0].Probes = liveness },
			"; or the kubelet killed it for a failing liveness or startup probe", " /pod/nodeName", []string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"SIGTERM", 143, nil, ": it was stopped by SIGTERM, it did not exit on its own; no liveness or startup probe explains it, so the signal likely comes from the container itself", "",
			[]string{"look for what sends the signal", readLog, job}},
		{"SIGTERM with a probe", 143, func(p *evidence.Package) { p.Pod.Containers[0].Probes = liveness },
			"; the most likely cause is the kubelet stopping it for a failing liveness probe (exec ok), although the package has no event of that", " " + app + "probes/0/action",
			[]string{"look for a Killing event", readLog, "initialDelaySeconds", job}},
		{"stopped for a probe", 1, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(6*time.Minute, killing("app", "liveness", false))}
		}, ": the kubelet stopped it for its failing liveness probe, it did not exit on its own", " /events/0/message", []string{describe, readLog, "initialDelaySeconds", job}},
		{"killing for a probe at another time", 1, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(time.Minute, killing("app", "liveness", false))}
		}, "; the collected log has no error line", "", []string{readLog, describe, job}},
		{"SIGKILL when a check failed", 137, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(5*time.Minute, warning("Unhealthy", "Liveness probe failed: exit 1"))}
		}, "memory; or the kubelet stopped it for the failing liveness probe: a check failed when this run ended", " /pod/nodeName",
			[]string{"look for a Killing event", "`kubectl describe node n1`", readLog, job}},
		{"SIGTERM when a check failed", 143, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(5*time.Minute, warning("Unhealthy", "Liveness probe failed: exit 1"))}
		}, "; the most likely cause is the kubelet stopping it for a failing liveness probe (exec ok), although", " " + app + "probes/0/action",
			[]string{"look for a Killing event", readLog, "initialDelaySeconds", job}},
		{"check that failed at the end", 1, func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = liveness
			p.Events = []evidence.Event{at(5*time.Minute, warning("Unhealthy", "Liveness probe failed: exit 1"))}
		}, "; or the kubelet stopped it for the failing liveness probe: a check failed when this run ended", "", []string{readLog, describe, job}},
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
