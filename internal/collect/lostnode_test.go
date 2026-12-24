package collect

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/evidence"
)

func lostNode(name string) *corev1.Node {
	n := testNode(name)
	n.Status.Conditions = []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionUnknown,
		Reason: "NodeStatusUnknown", Message: "Kubelet stopped posting node status."}}
	return n
}

func twoContainers(name, node string) *corev1.Pod {
	p := podOnNode(name, node, corev1.PodRunning, "10m", "16Mi", 1)
	p.Spec.Containers = append(p.Spec.Containers, corev1.Container{Name: "agent"})
	p.Status.ContainerStatuses[0].LastTerminationState.Terminated = &corev1.ContainerStateTerminated{Reason: "Error", ExitCode: 1}
	p.Status.ContainerStatuses = append(p.Status.ContainerStatuses, corev1.ContainerStatus{Name: "agent", Ready: true})
	return p
}

func logGaps(p *evidence.Package) []string {
	var out []string
	for _, g := range p.Gaps {
		if g.Code == evidence.GapLogUnavailable {
			out = append(out, g.Text)
		}
	}
	return out
}

func staleNotes(p *evidence.Package) int {
	n := 0
	for _, i := range p.Notes {
		if i.Code == evidence.NotePodStatusStale {
			n++
		}
	}
	return n
}

// A machine that is off: the API server answers with an error after about 30
// seconds for each log, so only the first one is tried, for 5 seconds.
func TestLostNodeSkipsLogs(t *testing.T) {
	c, _ := testCollector(twoContainers("web", "worker-1"), lostNode("worker-1"))
	calls := 0
	c.Logs = func(ctx context.Context, _, _ string, _ *corev1.PodLogOptions) ([]byte, error) {
		calls++
		if d, ok := ctx.Deadline(); !ok || time.Until(d) > lostNodeLogWait {
			t.Errorf("log of a lost node read without the short deadline")
		}
		return nil, apierrors.NewInternalError(errors.New("unknown"))
	}
	p, err := c.CollectPod(context.Background(), "lab", "web")
	if err != nil {
		t.Fatal(err)
	}
	if g := logGaps(p); calls != 1 || len(g) != 1 || !strings.Contains(g[0], "node worker-1 lost contact with the control plane, and its kubelet did not answer") {
		t.Errorf("calls = %d, log gaps = %q", calls, g)
	}
	if staleNotes(p) != 1 {
		t.Errorf("notes = %+v", p.Notes)
	}
}

// A kubelet that lost the API server may still serve logs. An answer that is not
// a log (no previous run, container waiting) also means that it is there.
func TestLostNodeWithKubeletAnswering(t *testing.T) {
	for name, first := range map[string]error{"log": nil, "answer without a log": apierrors.NewBadRequest("container is waiting to start")} {
		t.Run(name, func(t *testing.T) {
			c, _ := testCollector(twoContainers("web", "worker-1"), lostNode("worker-1"))
			var read []string
			c.Logs = func(ctx context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
				read = append(read, o.Container)
				if _, ok := ctx.Deadline(); ok != (len(read) == 1) {
					t.Errorf("read %d: short deadline = %t", len(read), ok)
				}
				if len(read) == 1 && first != nil {
					return nil, first
				}
				return []byte("2026-12-14T15:02:01Z up\n"), nil
			}
			p, err := c.CollectPod(context.Background(), "lab", "web")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(read, []string{"c", "c", "agent"}) {
				t.Errorf("logs read = %v", read)
			}
			if g := logGaps(p); (first == nil) != (len(g) == 0) || len(g) > 1 {
				t.Errorf("log gaps = %q", g)
			}
		})
	}
}

// The node explains why the logs do not come, so it is read before them: the
// logs of a machine that is off used to take the whole --timeout.
func TestNodeReadBeforeLogs(t *testing.T) {
	c, _ := testCollector(twoContainers("web", "worker-1"), testNode("worker-1"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	nodeRead := false
	c.NodeMetrics = func(context.Context, string) (*evidence.NodeMetrics, error) { nodeRead = true; return nil, noMetrics }
	c.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
		if !nodeRead {
			t.Error("log read before the node")
		}
		cancel()
		return nil, context.Canceled
	}
	p, err := c.CollectPod(ctx, "lab", "web")
	if err != nil {
		t.Fatal(err)
	}
	if p.Node == nil || staleNotes(p) != 0 {
		t.Errorf("node = %v, notes = %+v", p.Node, p.Notes)
	}
}

func TestDeletionTimestamp(t *testing.T) {
	pod := twoContainers("web", "worker-1")
	if summarizePod(pod).DeletionTimestamp != nil {
		t.Error("deletionTimestamp in a pod that is not being deleted")
	}
	pod.DeletionTimestamp = &metav1.Time{Time: t0}
	if got := summarizePod(pod).DeletionTimestamp; got == nil || !got.Equal(t0) {
		t.Errorf("deletionTimestamp = %v", got)
	}
}

// The pod list of a deployment is as stale as its pods: one note for each node.
func TestDeploymentLiftsStaleNote(t *testing.T) {
	rs, d := ownerObjects()
	d.Spec.Selector = &metav1.LabelSelector{MatchLabels: map[string]string{"app": "oomkill"}}
	rs.Labels = d.Spec.Selector.MatchLabels
	objs := []runtimeObject{rs, d, lostNode("worker-1"), lostNode("worker-2"), testNode("worker-3")}
	for name, node := range map[string]string{"a": "worker-1", "b": "worker-1", "c": "worker-2", "d": "worker-3"} {
		p := twoContainers(name, node)
		if name == "d" { // crashing, so it is the first one collected
			p.Status.ContainerStatuses[0].State.Waiting = &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}
			p.Status.ContainerStatuses[0].RestartCount = 9
		}
		p.Labels, p.OwnerReferences = rs.Labels, controller("ReplicaSet", "oomkill-rs", "rs-uid")
		objs = append(objs, p)
	}
	c, _ := testCollector(objs...)
	c.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
		return nil, apierrors.NewInternalError(errors.New("unknown"))
	}
	p, err := c.CollectDeployment(context.Background(), "lab", "oomkill", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 4 || staleNotes(p) != 2 {
		t.Errorf("%d pods, notes = %+v", len(p.Subpackages), p.Notes)
	}
	if p.Subpackages[0].Package.Pod.Name != "d" || len(p.Findings) != 3 || p.Findings[2].Code != evidence.FindingContainerCrashing {
		t.Errorf("the nodes do not come first: %+v", p.Findings)
	}
	// The hypothesis too, with the names of the pods.
	var node []string
	for _, f := range p.Findings {
		if f.Code == evidence.FindingNodeNotReady {
			node = append(node, f.Object+" "+f.Text[:strings.Index(f.Text, ":")]+" "+f.Evidence[0].File)
		}
	}
	if want := []string{"Node/worker-1 pods a, b pods/a/evidence.json", "Node/worker-2 pod c pods/c/evidence.json"}; !slices.Equal(node, want) {
		t.Errorf("hypotheses about nodes = %q, want %q", node, want)
	}
}

// All the pods of a lost node are collected in a row: only the first one waits for
// the kubelet. After a minute, or on another node, it is tried again.
func TestSilentKubeletRemembered(t *testing.T) {
	c, _ := testCollector(twoContainers("a", "worker-1"), twoContainers("b", "worker-1"), twoContainers("other", "worker-2"), lostNode("worker-1"), lostNode("worker-2"))
	now := t0
	c.Now = func() time.Time { return now }
	calls := 0
	c.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
		calls++
		return nil, apierrors.NewInternalError(errors.New("unknown"))
	}
	for i, s := range []struct {
		pod   string
		after time.Duration
		calls int
	}{{"a", 0, 1}, {"b", 59 * time.Second, 1}, {"other", 0, 2}, {"b", 2 * time.Second, 3}} {
		now = now.Add(s.after)
		p, err := c.CollectPod(context.Background(), "lab", s.pod)
		if err != nil {
			t.Fatal(err)
		}
		if g := logGaps(p); calls != s.calls || len(g) != 1 || !strings.Contains(g[0], "its kubelet did not answer") {
			t.Errorf("step %d, pod %s: calls = %d, want %d; log gaps = %q", i, s.pod, calls, s.calls, g)
		}
	}
	// Ready again: the logs are read, whatever was remembered.
	c2, _ := testCollector(twoContainers("a", "worker-1"), testNode("worker-1"))
	c2.rememberSilent("worker-1")
	c2.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
		return []byte("2026-12-14T15:02:01Z up\n"), nil
	}
	p, err := c2.CollectPod(context.Background(), "lab", "a")
	if err != nil || len(p.Logs) == 0 || len(logGaps(p)) != 0 {
		t.Errorf("node ready: %v, logs %+v, gaps %q", err, p.Logs, logGaps(p))
	}
}

// OnlyLostNode answers with a few reads what the package of the pod would say.
func TestOnlyLostNode(t *testing.T) {
	fine := podOnNode("fine", "worker-1", corev1.PodRunning, "10m", "16Mi", 0)
	crashed := podOnNode("crashed", "worker-1", corev1.PodRunning, "10m", "16Mi", 3)
	crashed.Status.ContainerStatuses[0].State = corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}}
	crashed.Status.ContainerStatuses[0].LastTerminationState.Terminated = &corev1.ContainerStateTerminated{Reason: "Error", ExitCode: 1}
	mounting := podOnNode("mounting", "worker-1", corev1.PodPending, "10m", "16Mi", 0)
	mounting.UID = "u-mounting"
	mounting.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: "c", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"}}}}
	ev := &corev1.Event{ObjectMeta: metav1.ObjectMeta{Name: "e", Namespace: "lab"}, Type: "Warning", Reason: "FailedMount", Message: `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`,
		LastTimestamp: metav1.NewTime(t0), InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "mounting", Namespace: "lab", UID: "u-mounting"}}
	healthy := podOnNode("healthy", "worker-2", corev1.PodRunning, "10m", "16Mi", 0)
	waiting := podOnNode("waiting", "", corev1.PodPending, "10m", "16Mi", 0)
	c, _ := testCollector(fine, crashed, mounting, ev, healthy, waiting, lostNode("worker-1"), testNode("worker-2"))
	c.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
		return nil, apierrors.NewInternalError(errors.New("unknown"))
	}
	for pod, want := range map[string]string{"fine": "worker-1", "crashed": "", "mounting": "", "healthy": "", "waiting": "", "gone": ""} {
		cs := c.CS.(*fake.Clientset)
		cs.ClearActions()
		if got := c.OnlyLostNode(context.Background(), "lab", pod); got != want {
			t.Errorf("%s: %q, want %q", pod, got, want)
		}
		if n := len(cs.Actions()); n > 3 {
			t.Errorf("%s: %d reads", pod, n)
		}
		if pod == "gone" {
			continue
		}
		p, err := c.CollectPod(context.Background(), "lab", pod)
		if err != nil {
			t.Fatal(err)
		}
		if got := LostNodeOf(p); got != want {
			t.Errorf("%s: the package says %q, want %q (%v)", pod, got, want, p.Findings)
		}
	}
}

// Without the events of a pod, the rules may say less than they should: its package does
// not go into the one of its node, and it is tried again. A denied access is final.
func TestInterruptedPodOfALostNode(t *testing.T) {
	for name, c := range map[string]struct {
		err         error
		interrupted bool
		node        string
	}{
		"no answer": {apierrors.NewServiceUnavailable("starting"), true, ""},
		"denied":    {apierrors.NewForbidden(schema.GroupResource{Resource: "events"}, "", errors.New("rbac")), false, "n1"},
	} {
		c1, _ := testCollector(podOnNode("p", "n1", corev1.PodRunning, "10m", "16Mi", 0), lostNode("n1"))
		c1.CS.(*fake.Clientset).PrependReactor("list", "events", func(k8stesting.Action) (bool, runtime.Object, error) { return true, nil, c.err })
		p, err := c1.CollectPod(t.Context(), "lab", "p")
		if err != nil {
			t.Fatal(err)
		}
		if p.Interrupted != c.interrupted || LostNodeOf(p) != c.node {
			t.Errorf("%s: interrupted %v, node %q", name, p.Interrupted, LostNodeOf(p))
		}
	}
}

// What the packages of its pods lack, here their ReplicaSet, the one of a Deployment lacks.
func TestInterruptedDeployment(t *testing.T) {
	c, _ := testCollector(fixtureDeploy("prod")...)
	c.CS.(*fake.Clientset).PrependReactor("get", "replicasets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewServiceUnavailable("starting")
	})
	p, err := c.CollectDeployment(t.Context(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Gaps) != 0 || !p.Interrupted {
		t.Errorf("interrupted %v; gaps of its own %+v", p.Interrupted, p.Gaps)
	}
}

// A kill for memory long before the node went down says nothing about the pod now: its
// alert goes with the others of the node.
func TestLostNodeOldMemoryKill(t *testing.T) {
	down := t0.Add(-15 * time.Minute)
	for name, c := range map[string]struct {
		before  time.Duration
		running bool
		want    string
	}{
		"days before":            {72 * time.Hour, true, "n1"},
		"an hour before":         {time.Hour, true, "n1"},
		"just before":            {59 * time.Minute, true, ""},
		"not running since then": {72 * time.Hour, false, ""},
	} {
		n := lostNode("n1")
		n.Status.Conditions[0].LastTransitionTime = metav1.NewTime(down)
		pod := podOnNode("p", "n1", corev1.PodRunning, "10m", "16Mi", 1)
		st := &pod.Status.ContainerStatuses[0]
		st.LastTerminationState.Terminated = &corev1.ContainerStateTerminated{Reason: "OOMKilled", ExitCode: 137, FinishedAt: metav1.NewTime(down.Add(-c.before))}
		if st.State.Running = (*corev1.ContainerStateRunning)(nil); c.running {
			st.State.Running = &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(down.Add(-c.before))}
		} else {
			st.State.Waiting = &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}
		}
		col, _ := testCollector(pod, n)
		p, err := col.CollectPod(t.Context(), "lab", "p")
		if err != nil {
			t.Fatal(err)
		}
		if got, short := LostNodeOf(p), col.OnlyLostNode(t.Context(), "lab", "p"); got != c.want || short != c.want {
			t.Errorf("%s: node %q, and %q in the short check, want %q", name, got, short, c.want)
		}
	}
}

// The old kill is forgiven, not the container: its other problems are of its own.
func TestLostNodeOldMemoryKillAndMore(t *testing.T) {
	down := t0.Add(-15 * time.Minute)
	end := down.Add(-72 * time.Hour)
	p := &evidence.Package{Kind: "pod",
		Node: &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "Unknown", LastTransition: &down}}},
		Pod: &evidence.Pod{Containers: []evidence.Container{{Name: "c", State: evidence.State{Type: "running"},
			LastTermination: &evidence.Termination{Reason: "OOMKilled", FinishedAt: &end}}}},
		Findings: []evidence.Finding{{Code: evidence.FindingNodeNotReady}, {Code: evidence.FindingMemoryLimitExceeded, Container: "c"}}}
	if n := LostNodeOf(p); n != "n1" {
		t.Errorf("node %q, want n1", n)
	}
	p.Findings = append(p.Findings, evidence.Finding{Code: evidence.FindingReadinessProbeFailing, Container: "c"})
	if n := LostNodeOf(p); n != "" {
		t.Errorf("node %q for a pod with a failing probe", n)
	}
}

// A volume that was lost is a problem of the pod, not of its node: the short check
// has to read the claim to know.
func TestOnlyLostNodeReadsTheClaims(t *testing.T) {
	pod := podOnNode("p", "worker-1", corev1.PodPending, "10m", "16Mi", 0)
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: "c", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"}}}}
	pod.Spec.Volumes = []corev1.Volume{{Name: "data", VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "data"}}}}
	for phase, want := range map[corev1.PersistentVolumeClaimPhase]string{corev1.ClaimBound: "worker-1", corev1.ClaimLost: ""} {
		pvc := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: "data", Namespace: "lab", UID: "u-pvc"}, Status: corev1.PersistentVolumeClaimStatus{Phase: phase}}
		c, _ := testCollector(pod, pvc, lostNode("worker-1"))
		p, err := c.CollectPod(t.Context(), "lab", "p")
		if err != nil {
			t.Fatal(err)
		}
		if short, full := c.OnlyLostNode(t.Context(), "lab", "p"), LostNodeOf(p); short != want || full != want {
			t.Errorf("claim %s: %q in the short check and %q in the package, want %q", phase, short, full, want)
		}
	}
}

// The kubelet writes the events of a static pod with another UID, and one of them may tell
// more than the node that lost contact.
func TestOnlyLostNodeReadsTheEventsOfAStaticPod(t *testing.T) {
	pod := podOnNode("web", "worker-1", corev1.PodPending, "10m", "16Mi", 0)
	pod.Annotations = map[string]string{corev1.MirrorPodAnnotationKey: "uid-on-the-node"}
	pod.Status.ContainerStatuses[0].State = corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ContainerCreating"}}
	mount := testEvent("ev-1", "lab", "Pod", "web", "uid-on-the-node", "FailedMount", `MountVolume.SetUp failed for volume "conf" : configmap "conf" not found`, t0)
	c, _ := testCollector(pod, lostNode("worker-1"))
	if got := c.OnlyLostNode(t.Context(), "lab", "web"); got != "worker-1" {
		t.Fatalf("without the event: %q", got)
	}
	c, _ = testCollector(pod, lostNode("worker-1"), mount)
	if got := c.OnlyLostNode(t.Context(), "lab", "web"); got != "" {
		t.Errorf("with the event of the kubelet: %q", got)
	}
}

// The restarts of an init container that did its work are over: they do not make a healthy
// pod a pod with a problem.
func TestRestartsOfInitContainers(t *testing.T) {
	always := corev1.ContainerRestartPolicyAlways
	for _, c := range []struct {
		name, container string
		state           corev1.ContainerState
		want            int32
		reason          string
	}{
		{"finished", "init", corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 0}}, 1, ""},
		{"failed", "init", corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 1}}, 5, "Error"},
		{"in back-off", "init", corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}}, 5, "Error"},
		{"sidecar", "proxy", corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 0}}, 5, "Error"},
	} {
		pod := corev1.Pod{Spec: corev1.PodSpec{InitContainers: []corev1.Container{{Name: "init"}, {Name: "proxy", RestartPolicy: &always}}}}
		pod.Status.InitContainerStatuses = []corev1.ContainerStatus{{Name: c.container, RestartCount: 4, State: c.state,
			LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Error", ExitCode: 1}}}}
		pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: "app", RestartCount: 1}}
		if got := nodePods([]corev1.Pod{pod}, 0)[0]; got.Restarts != c.want || got.LastReason != c.reason {
			t.Errorf("%s: %d restarts, reason %q", c.name, got.Restarts, got.LastReason)
		}
	}
}
