package collect

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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

func TestCollectNode(t *testing.T) {
	n := testNode("worker-1")
	n.Status.Conditions = append(n.Status.Conditions, corev1.NodeCondition{
		Type: corev1.NodeMemoryPressure, Status: corev1.ConditionTrue, Reason: "KubeletHasInsufficientMemory",
		LastTransitionTime: metav1.NewTime(t0),
	})
	n.Spec.Taints = []corev1.Taint{{Key: "node.kubernetes.io/memory-pressure", Effect: corev1.TaintEffectNoSchedule}}

	ev := testEvent("ev-no", "default", "Node", "worker-1", "worker-1", "EvictionThresholdMet", "Attempting to reclaim memory", t0)
	c, _ := testCollector(n,
		podOnNode("a", "worker-1", corev1.PodRunning, "500m", "1Gi", 1),
		podOnNode("b", "worker-1", corev1.PodRunning, "500m", "1Gi", 7),
		podOnNode("terminado", "worker-1", corev1.PodFailed, "1", "2Gi", 0), // ignored in the sum
		podOnNode("outro-no", "worker-2", corev1.PodRunning, "1", "1Gi", 99),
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
		t.Errorf("cpu: esperado 1 (50%%), obtido %+v", alloc["cpu"])
	}
	if alloc["memory"].req != "2Gi" || alloc["memory"].pct != 50 {
		t.Errorf("memory: esperado 2Gi (50%%), obtido %+v", alloc["memory"])
	}
	if alloc["pods"].req != "2" {
		t.Errorf("pods: esperado 2 ativos, obtido %+v", alloc["pods"])
	}

	if len(r.Pods) != 3 || r.Pods[0].Name != "b" || r.Pods[0].Restarts != 7 {
		t.Errorf("pods do nó devem excluir outro nó e vir ordenados por restarts: %+v", r.Pods)
	}
	if len(r.Taints) != 1 || r.Taints[0] != "node.kubernetes.io/memory-pressure:NoSchedule" {
		t.Errorf("taints incorretos: %v", r.Taints)
	}
	if len(p.Events) != 1 || p.Events[0].Reason != "EvictionThresholdMet" {
		t.Errorf("evento do nó ausente: %+v", p.Events)
	}
	if p.Events[0].LastSeen == nil || !p.Events[0].LastSeen.Equal(t0.Add(time.Minute)) {
		t.Errorf("horário do último evento incorreto: %v", p.Events[0].LastSeen)
	}
}

func TestEventNewFormat(t *testing.T) {
	ev := corev1.Event{
		InvolvedObject:      corev1.ObjectReference{Kind: "Pod", Name: "x"},
		Reason:              "FailedScheduling",
		EventTime:           metav1.NewMicroTime(t0),
		Series:              &corev1.EventSeries{Count: 4, LastObservedTime: metav1.NewMicroTime(t0.Add(5 * time.Minute))},
		ReportingController: "default-scheduler",
	}
	e := eventFrom(ev)
	if e.Count != 4 || e.Source != "default-scheduler" || !e.FirstSeen.Equal(t0) || !e.LastSeen.Equal(t0.Add(5*time.Minute)) {
		t.Errorf("evento no formato novo convertido incorretamente: %+v", e)
	}
}
