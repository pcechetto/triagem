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
}
