package collect

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Every state of a pod, with the rank that it has in the choice of the pods to collect.
func TestPodState(t *testing.T) {
	now, old := metav1.Now(), metav1.NewTime(time.Now().Add(-time.Hour))
	waiting := func(reason string) corev1.ContainerState {
		return corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: reason}}
	}
	seen := map[string]bool{}
	for _, c := range []struct {
		name          string
		phase         corev1.PodPhase
		ready         bool
		container     corev1.ContainerStatus
		change        func(*corev1.Pod)
		state, reason string
		severity      int
	}{
		{"healthy", corev1.PodRunning, true, corev1.ContainerStatus{}, nil, evidence.PodStateReady, "", 0},
		{"restarted", corev1.PodRunning, true, corev1.ContainerStatus{RestartCount: 1}, nil, evidence.PodStateRestarted, "", 2},
		{"not ready", corev1.PodRunning, false, corev1.ContainerStatus{}, nil, evidence.PodStateNotReady, "", 3},
		{"in a loop, running now", corev1.PodRunning, false, corev1.ContainerStatus{RestartCount: 3}, nil, evidence.PodStateNotReadyRestarted, "", 3},
		{"in a loop, between two runs", corev1.PodRunning, false, corev1.ContainerStatus{RestartCount: 3, State: waiting("CrashLoopBackOff")}, nil,
			evidence.PodStateWaiting, "CrashLoopBackOff", 4},
		{"image", corev1.PodPending, false, corev1.ContainerStatus{State: waiting("ImagePullBackOff")}, nil, evidence.PodStateWaiting, "ImagePullBackOff", 4},
		{"waiting without a reason", corev1.PodRunning, false, corev1.ContainerStatus{State: waiting("")}, nil, evidence.PodStateWaiting, "", 4},
		{"init container still running", corev1.PodPending, false, corev1.ContainerStatus{State: waiting("PodInitializing")}, nil, evidence.PodStatePending, "", 4},
		{"no node", corev1.PodPending, false, corev1.ContainerStatus{}, func(p *corev1.Pod) {
			p.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: "Unschedulable"}}
		}, evidence.PodStatePending, "Unschedulable", 4},
		{"evicted", corev1.PodFailed, false, corev1.ContainerStatus{}, func(p *corev1.Pod) { p.Status.Reason = "Evicted" }, evidence.PodStateEnded, "Evicted", 1},
		{"failed", corev1.PodFailed, false, corev1.ContainerStatus{}, nil, evidence.PodStateEnded, "Failed", 1},
		{"scale-down", corev1.PodRunning, true, corev1.ContainerStatus{RestartCount: 1}, func(p *corev1.Pod) { p.DeletionTimestamp = &now }, evidence.PodStateDeleting, "", 1},
		{"stuck", corev1.PodRunning, true, corev1.ContainerStatus{}, func(p *corev1.Pod) { p.DeletionTimestamp = &old }, evidence.PodStateDeletionStuck, "", 3},
	} {
		status := corev1.ConditionFalse
		if c.ready {
			status = corev1.ConditionTrue
		}
		pod := corev1.Pod{Status: corev1.PodStatus{Phase: c.phase, ContainerStatuses: []corev1.ContainerStatus{c.container},
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: status}}}}
		if c.change != nil {
			c.change(&pod)
		}
		state, reason, restarts := podState(pod)
		if state != c.state || reason != c.reason || restarts != c.container.RestartCount {
			t.Errorf("%s: %s (%s), %d restarts; want %s (%s)", c.name, state, reason, restarts, c.state, c.reason)
		}
		if s, _ := severity(pod); s != c.severity {
			t.Errorf("%s: severity %d, want %d", c.name, s, c.severity)
		}
		seen[state] = true
	}
	for _, s := range evidence.PodStates {
		if !seen[s] {
			t.Errorf("no case for %s", s)
		}
	}
}

// All the pods are counted, in an order that does not depend on the one of the API.
func TestPodGroups(t *testing.T) {
	var pods []corev1.Pod
	add := func(n int, rs types.UID, node string, ready bool) {
		status := corev1.ConditionFalse
		if ready {
			status = corev1.ConditionTrue
		}
		for range n {
			pods = append(pods, corev1.Pod{
				ObjectMeta: metav1.ObjectMeta{OwnerReferences: []metav1.OwnerReference{{UID: rs, Controller: ptr(true)}}},
				Spec:       corev1.PodSpec{NodeName: node},
				Status:     corev1.PodStatus{Phase: corev1.PodRunning, Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: status}}}})
		}
	}
	add(9, "new", "worker2", false)
	add(1, "old", "worker2", false)
	add(1, "new", "worker3", false)
	add(10, "new", "worker3", true)
	revisions := map[types.UID]string{"old": "1", "new": "2"}
	want := []evidence.PodGroup{
		{State: evidence.PodStateNotReady, Revision: "2", Node: "worker2", Count: 9},
		{State: evidence.PodStateNotReady, Revision: "1", Node: "worker2", Count: 1},
		{State: evidence.PodStateNotReady, Revision: "2", Node: "worker3", Count: 1},
		{State: evidence.PodStateReady, Revision: "2", Node: "worker3", Count: 10},
	}
	for range 5 {
		rand.Shuffle(len(pods), func(i, j int) { pods[i], pods[j] = pods[j], pods[i] })
		if got := podGroups(pods, revisions); !slices.Equal(got, want) {
			t.Fatalf("got %+v", got)
		}
	}
	// Without the ReplicaSets, the revision is not known.
	for _, g := range podGroups(pods, nil) {
		if g.Revision != "" {
			t.Errorf("without the ReplicaSets: %+v", g)
		}
	}
	if got := podGroups(nil, nil); len(got) != 0 {
		t.Errorf("no pod: %+v", got)
	}
}
