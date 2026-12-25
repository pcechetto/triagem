package report

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

func healthyPackage() *evidence.Package {
	t0 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidence.NewPackage("pod", "lab/web", t0)
	p.Pod = &evidence.Pod{
		Namespace: "lab", Name: "web", Phase: "Running", Ready: "1/1", NodeName: "worker-1", CreatedAt: t0,
		Conditions: []evidence.Condition{{Type: "Ready", Status: "True"}},
		Containers: []evidence.Container{{Name: "app", Ready: true, State: evidence.State{Type: "running"}}},
	}
	p.Logs = []evidence.Log{{Container: "app", Lines: 2}}
	return p
}

const errorWords = " recognized as error lines"

func TestObservedPod(t *testing.T) {
	healthy := []string{
		"Phase: Running, on node worker-1",
		"Ready containers: 1/1",
		"Restarts: 0",
		"Last termination: none recorded",
		"Pod conditions in False: none",
		"Warning events: none in the API at the time of the collection",
		"Log of `app`: 2 line(s) collected, 0" + errorWords,
	}
	end := time.Date(2026, 12, 14, 15, 2, 3, 0, time.UTC)
	tests := []struct {
		name   string
		change func(p *evidence.Package)
		want   map[int]string // lines that differ from the ones of the healthy pod
		extra  []string
	}{
		{"healthy", func(*evidence.Package) {}, nil, nil},
		{"killed in the past", func(p *evidence.Package) {
			c := &p.Pod.Containers[0]
			c.RestartCount, c.LastTermination = 1, &evidence.Termination{Reason: "OOMKilled", ExitCode: 137, FinishedAt: &end}
		}, map[int]string{2: "Restarts: 1", 3: "Last termination: `app` OOMKilled, exit 137, end 2026-12-14 12:02:03"},
			[]string{"Log of the previous run of `app`: could not be read"}},
		{"nothing could be read besides the pod", func(p *evidence.Package) {
			p.Logs = nil
			p.Gap(evidence.GapEventsNotListed, "x")
			p.Gap(evidence.GapLogUnavailable, "x")
		}, map[int]string{5: "Warning events: could not be read", 6: "Log of `app`: could not be read"}, nil},
		{"part of the events", func(p *evidence.Package) {
			p.Gap(evidence.GapEventsNotListed, "x")
			p.Events = []evidence.Event{
				{Object: "Pod/web", Type: "Normal", Reason: "Pulled", Count: 1, LastSeen: &end},
				{Object: "Pod/web", Type: "Warning", Reason: "Unhealthy", Message: "a", Count: 3, LastSeen: &end},
				{Object: "Pod/web", Type: "Warning", Reason: "Unhealthy", Message: "b", Count: 2, LastSeen: &p.Pod.CreatedAt},
			}
		}, map[int]string{5: "Warning events: Unhealthy 5x on Pod/web, last at 2026-12-14 12:02:03; some events could not be read"}, nil},
		{"the node was not read, so its events were not either", func(p *evidence.Package) {
			p.Gap(evidence.GapNodeNotRead, "x")
		}, map[int]string{5: "Warning events: none among those read; some events could not be read"}, nil},
		{"the claim was not read", func(p *evidence.Package) {
			p.Gap(evidence.GapClaimNotRead, "x")
		}, map[int]string{5: "Warning events: none among those read; some events could not be read"}, nil},
		{"the ReplicaSet was not read", func(p *evidence.Package) {
			p.Pod.Owners = []evidence.Owner{{Kind: "ReplicaSet", Name: "web-1"}}
			p.Gap(evidence.GapOwnerNotRead, "x")
		}, map[int]string{5: "Warning events: none among those read; some events could not be read"}, nil},
		{"the Deployment was not read, whose events are not collected with a pod", func(p *evidence.Package) {
			p.Pod.Owners = []evidence.Owner{{Kind: "ReplicaSet", Name: "web-1"}, {Kind: "Deployment", Name: "web"}}
			p.Gap(evidence.GapOwnerNotRead, "x")
		}, nil, nil},
		{"the events of an owner that is not a ReplicaSet are never read", func(p *evidence.Package) {
			p.Pod.Owners = []evidence.Owner{{Kind: "StatefulSet", Name: "web"}}
		}, map[int]string{5: "Warning events: none in the API at the time of the collection; the events of its owner, StatefulSet/web, are not read"}, nil},
		{"the events of the node of a static pod are read", func(p *evidence.Package) {
			p.Pod.Owners = []evidence.Owner{{Kind: "Node", Name: "worker-1"}}
		}, nil, nil},
		{"a liveness probe that does not run", func(p *evidence.Package) {
			p.Pod.Containers[0].Probes = []evidence.Probe{{Type: "liveness", Action: "exec curl localhost"}}
			p.Events = []evidence.Event{{Object: "Pod/web", Container: "app", Type: "Warning", Reason: "Unhealthy", Count: 2, LastSeen: &end,
				Message: `Liveness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: failed to start exec "a": OCI runtime exec failed: exec failed: unable to start container process: exec: "curl": executable file not found in $PATH`}}
		}, map[int]string{5: "The liveness probe of `app` does not run: the program \"curl\" is not in the PATH of the container; the kubelet ignores that, and does not restart the container if the app hangs",
			6: "Warning events: Unhealthy 2x on Pod/web, last at 2026-12-14 12:02:03"},
			[]string{"Log of `app`: 2 line(s) collected, 0" + errorWords}},
		{"empty log", func(p *evidence.Package) {
			p.Logs, p.Pod.Containers[0].LogNote = nil, "current log empty"
		}, map[int]string{6: "Log of `app`: empty"}, nil},
		{"never started", func(p *evidence.Package) {
			p.Logs, p.Pod.Ready, p.Pod.Phase, p.Pod.NodeName, p.Pod.Conditions = nil, "0/1", "Pending", "", nil
			p.Pod.Containers[0] = evidence.Container{Name: "app", LogNote: "never started (ImagePullBackOff); no logs",
				State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff"}}
		}, map[int]string{0: "Phase: Pending, without a node", 1: "Ready containers: 0/1 (`app` waiting (ImagePullBackOff))",
			4: "Pod conditions: Kubernetes reported none", 6: "Log of `app`: never started (ImagePullBackOff); no logs"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := healthyPackage()
			tt.change(p)
			want := append(slices.Clone(healthy), tt.extra...)
			for i, line := range tt.want {
				want[i] = line
			}
			if got := Observed(p, saoPaulo(t)); !slices.Equal(got, want) {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// Two pods of the same node both bring its events, which count once.
func TestObservedDeployment(t *testing.T) {
	p := deployPackage(i18n.Printer{})
	at := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	event := evidence.Event{Object: "Node/worker-1", Type: "Warning", Reason: "SystemOOM", Message: "m", Count: 2, FirstSeen: &at, LastSeen: &at}
	name := p.Deployment.SelectedPods[0].Name
	p.Subpackages[0].Package.Pod = &evidence.Pod{Name: name, Containers: []evidence.Container{{Name: "app",
		LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1, FinishedAt: &at}}}}
	p.Subpackages[0].Package.Logs = []evidence.Log{{Container: "app", Previous: true, Lines: 9, ErrorLineCount: 3}}
	p.Subpackages[0].Package.Events = []evidence.Event{event}
	other := evidence.NewPackage("pod", "lab/other", at)
	other.Events = []evidence.Event{event}
	p.AddSubpackage("pods/other", other)
	p.Deployment.SelectedPods = append(p.Deployment.SelectedPods, evidence.PodSummary{Name: "gone", Phase: "Pending", Ready: "0/1"})

	got := strings.Join(Observed(p, time.UTC), "\n")
	want := strings.Join([]string{
		"Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1",
		"Deployment conditions: Available=False",
		"Pods of the Deployment: 1; collected: 2",
		"Pod `" + name + "`: Running, 0/1 ready, 6 restart(s); last termination: `app` Error, exit 1, end 2026-12-14 15:00:00",
		"Pod `gone`: Pending, 0/1 ready, 0 restart(s); the rest of the pod could not be read",
		"Warning events: SystemOOM 2x on Node/worker-1, last at 2026-12-14 15:00:00",
		"Log of `app` (Pod/" + name + "): could not be read",
		"Log of the previous run of `app` (Pod/" + name + "): 9 line(s) collected, 3" + errorWords,
	}, "\n")
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}

	p.Gap(evidence.GapPodsNotListed, "x")
	if got := Observed(p, time.UTC); !slices.Contains(got, "Pods of the Deployment: could not be read") {
		t.Errorf("pods that were not listed: %q", got)
	}
}

func TestObservedNode(t *testing.T) {
	p := evidence.NewPackage("node", "n1", time.Now())
	p.Node = &evidence.Node{Name: "n1", Unschedulable: true, Taints: []string{"a=b:NoSchedule"},
		Conditions: []evidence.Condition{{Type: "MemoryPressure", Status: "True"}, {Type: "Ready", Status: "True"}},
		Pods:       []evidence.PodSummary{{Phase: "Running", Restarts: 2}, {Phase: "Pending"}, {Phase: "Running"}}}
	want := []string{
		"Node conditions: MemoryPressure=True, Ready=True",
		"Unschedulable (cordon): true",
		"Taints: a=b:NoSchedule",
		"Pods on the node: 3 (Pending 1, Running 2); with restarts: 1",
		"Warning events: none in the API at the time of the collection",
	}
	if got := Observed(p, time.UTC); !slices.Equal(got, want) {
		t.Errorf("got\n%s", strings.Join(got, "\n"))
	}
	p.Gap(evidence.GapPodsNotListed, "x")
	if got := Observed(p, time.UTC); got[3] != "Pods on the node: could not be read" {
		t.Errorf("pods that were not listed: %q", got[3])
	}
}

func TestSummaryStartsWithTheFacts(t *testing.T) {
	healthy := string(Markdown(healthyPackage(), time.UTC))
	if strings.Contains(healthy, "## Hypotheses") || strings.Contains(healthy, "Key facts") || !strings.Contains(healthy, "No rule matched the collected data.") {
		t.Errorf("summary of a healthy pod:\n%s", healthy)
	}
	oom := string(Markdown(oomPackage(i18n.Printer{}), time.UTC))
	if facts, hypotheses := strings.Index(oom, "## What was observed"), strings.Index(oom, "## Hypotheses"); facts < 0 || hypotheses < facts {
		t.Errorf("facts at %d, hypotheses at %d", facts, hypotheses)
	}
}

// The pods and the ReplicaSets that were not read have events that were not read.
func TestObservedDeploymentWithEventsNotRead(t *testing.T) {
	for _, gap := range []string{evidence.GapReplicaSetsNotListed, evidence.GapPodsNotListed, evidence.GapPodNotCollected} {
		p := &evidence.Package{Deployment: &evidence.Deployment{}}
		p.Gap(gap, "x")
		if want := "Warning events: none among those read; some events could not be read"; !slices.Contains(Observed(p, time.UTC), want) {
			t.Errorf("%s: got\n%s", gap, strings.Join(Observed(p, time.UTC), "\n"))
		}
	}
}
