package collect

import (
	"context"
	"slices"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/pcechetto/triagem/internal/evidence"
)

func podOnNode(name, nodeName string, phase corev1.PodPhase, cpu, mem string, restarts int32) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "lab", UID: typesUID(name)},
		Spec: corev1.PodSpec{
			NodeName: nodeName,
			Containers: []corev1.Container{{Name: "c", Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{corev1.ResourceCPU: resource.MustParse(cpu), corev1.ResourceMemory: resource.MustParse(mem)},
				Limits:   corev1.ResourceList{corev1.ResourceMemory: resource.MustParse(mem)},
			}}},
		},
		Status: corev1.PodStatus{Phase: phase, ContainerStatuses: []corev1.ContainerStatus{{
			Name: "c", RestartCount: restarts, Ready: phase == corev1.PodRunning,
		}}},
	}
}

func TestNodeNotFound(t *testing.T) {
	a, b := testNode("ip-10-0-1-5.ec2.internal"), testNode("worker-1")
	b.Status.Addresses = []corev1.NodeAddress{{Type: corev1.NodeInternalIP, Address: "10.0.1.9"}}
	c, _ := testCollector(a, b)
	const end = " not found (check the name and the context)"
	for name, want := range map[string]string{
		"ip-10-0-1-5":               "; the cluster has: ip-10-0-1-5.ec2.internal",
		"worker-1.example.internal": "; the cluster has: worker-1",
		"10.0.1.9":                  "; the cluster has: worker-1",
		"other":                     "",
		"1":                         "",
	} {
		if _, err := c.CollectNode(context.Background(), name); err == nil || err.Error() != "node "+name+end+want {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCollectNode(t *testing.T) {
	n := testNode("worker-1")
	n.Status.Conditions = append(n.Status.Conditions, corev1.NodeCondition{
		Type: corev1.NodeMemoryPressure, Status: corev1.ConditionTrue, Reason: "KubeletHasInsufficientMemory",
		LastTransitionTime: metav1.NewTime(t0),
	})
	n.Spec.Taints = []corev1.Taint{{Key: "node.kubernetes.io/memory-pressure", Effect: corev1.TaintEffectNoSchedule}}

	ev := testEvent("ev-node", "default", "Node", "worker-1", "worker-1", "EvictionThresholdMet", "Attempting to reclaim memory", t0)
	c, _ := testCollector(n,
		podOnNode("a", "worker-1", corev1.PodRunning, "500m", "1Gi", 1),
		podOnNode("b", "worker-1", corev1.PodRunning, "500m", "1Gi", 7),
		podOnNode("terminado", "worker-1", corev1.PodFailed, "1", "2Gi", 0), // ignored in the sum
		podOnNode("other-node", "worker-2", corev1.PodRunning, "1", "1Gi", 99),
		ev,
	)

	p, err := c.CollectNode(context.Background(), "worker-1")
	if err != nil {
		t.Fatal(err)
	}
	r := p.Node

	alloc := map[string]struct {
		req string
		pct float64
	}{}
	for _, a := range r.Allocation {
		alloc[a.Resource] = struct {
			req string
			pct float64
		}{a.Requests, a.PctRequests}
	}
	if alloc["cpu"].req != "1" || alloc["cpu"].pct != 50 {
		t.Errorf("cpu: expected 1 (50%%), got %+v", alloc["cpu"])
	}
	if alloc["memory"].req != "2Gi" || alloc["memory"].pct != 50 {
		t.Errorf("memory: expected 2Gi (50%%), got %+v", alloc["memory"])
	}
	if alloc["pods"].req != "2" {
		t.Errorf("pods: expected 2 active, got %+v", alloc["pods"])
	}

	if len(r.Pods) != 3 || r.Pods[0].Name != "b" || r.Pods[0].Restarts != 7 {
		t.Errorf("node pods must exclude the other node and be sorted by restarts: %+v", r.Pods)
	}
	if len(r.Taints) != 1 || r.Taints[0] != "node.kubernetes.io/memory-pressure:NoSchedule" {
		t.Errorf("wrong taints: %v", r.Taints)
	}
	if len(p.Events) != 1 || p.Events[0].Reason != "EvictionThresholdMet" {
		t.Errorf("node event missing: %+v", p.Events)
	}
	if p.Events[0].LastSeen == nil || !p.Events[0].LastSeen.Equal(t0.Add(time.Minute)) {
		t.Errorf("wrong time of the last event: %v", p.Events[0].LastSeen)
	}
}

func TestEventNewFormat(t *testing.T) {
	ev := corev1.Event{
		InvolvedObject:      corev1.ObjectReference{Kind: "Pod", Name: "x"},
		Reason:              "FailedScheduling",
		ObjectMeta:          metav1.ObjectMeta{CreationTimestamp: metav1.NewTime(t0.Add(time.Second))},
		EventTime:           metav1.NewMicroTime(t0),
		Series:              &corev1.EventSeries{Count: 4, LastObservedTime: metav1.NewMicroTime(t0.Add(5 * time.Minute))},
		ReportingController: "default-scheduler",
	}
	e := eventFrom(ev)
	if e.Count != 4 || e.Source != "default-scheduler" || !e.FirstSeen.Equal(t0) || !e.LastSeen.Equal(t0.Add(5*time.Minute)) {
		t.Errorf("new-format event converted incorrectly: %+v", e)
	}
}

// Some controllers write events with no time but the one of the object.
func TestEventWithoutTimes(t *testing.T) {
	ev := testEvent("e1", "lab", "Pod", "oomkill-abc", "pod-uid", "PolicyViolation", "policy require-limits failed", t0)
	ev.Type, ev.FirstTimestamp, ev.LastTimestamp = corev1.EventTypeWarning, metav1.Time{}, metav1.Time{}
	created := t0.Add(3 * time.Minute)
	for _, c := range []struct {
		created metav1.Time
		want    *time.Time
	}{{metav1.NewTime(created), &created}, {}} {
		ev.CreationTimestamp = c.created
		same := func(got *time.Time) bool {
			return got == nil && c.want == nil || got != nil && c.want != nil && got.Equal(*c.want)
		}
		col, _ := testCollector(podOOM(), testNode("worker-1"), ev)
		p, err := col.CollectPod(context.Background(), "lab", "oomkill-abc")
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Events) != 1 || !same(p.Events[0].FirstSeen) || !same(p.Events[0].LastSeen) {
			t.Errorf("created at %v: %+v", c.created, p.Events)
		}
		i := slices.IndexFunc(p.KeyFacts, func(f evidence.Fact) bool { return f.Reason == "PolicyViolation" })
		if i < 0 || !same(p.KeyFacts[i].At) {
			t.Errorf("created at %v, facts: %+v", c.created, p.KeyFacts)
		}
	}
}
