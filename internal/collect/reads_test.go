package collect

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/evidence"
)

// sameNode is the Deployment of fixtureDeploy with its pods on worker-1 and a volume that
// they share. Two of the pods are collected.
func sameNode() []runtime.Object {
	objs := fixtureDeploy("prod")
	for _, o := range objs {
		if pod, ok := o.(*corev1.Pod); ok {
			pod.Spec.NodeName = "worker-1"
			pod.Spec.Volumes = []corev1.Volume{{Name: "data", VolumeSource: corev1.VolumeSource{
				PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "shared"}}}}
		}
	}
	claim := &corev1.PersistentVolumeClaim{Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}
	claim.Name, claim.Namespace, claim.UID = "shared", "prod", "claim-uid"
	return append(objs, testNode("worker-1"), claim,
		testEvent("e1", "prod", "ReplicaSet", "api-7c9f8d6b5", "prod-api-7c9f8d6b5", "FailedCreate", "exceeded quota", t0.Add(time.Minute)),
		testEvent("e2", "prod", "PersistentVolumeClaim", "shared", "claim-uid", "ProvisioningFailed", "no space", t0.Add(2*time.Minute)),
		testEvent("e3", "default", "Node", "worker-1", "worker-1", "SystemOOM", "out of memory", t0.Add(3*time.Minute)))
}

// countRequests returns the requests of the collector, with the ones for metrics. The
// kubelet answers every log, so nothing makes the collection read the node again.
func countRequests(c *Collector) map[string]int {
	c.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
		return []byte("2026-12-14T15:02:01Z started\n"), nil
	}
	asked := map[string]int{}
	c.CS.(*fake.Clientset).PrependReactor("*", "*", func(a k8stesting.Action) (bool, runtime.Object, error) {
		key := a.GetVerb() + " " + a.GetNamespace() + "/" + a.GetResource().Resource
		switch a := a.(type) {
		case k8stesting.GetAction:
			key += " " + a.GetName()
		case k8stesting.ListAction:
			key += " " + a.GetListRestrictions().Labels.String() + " " + a.GetListRestrictions().Fields.String()
		}
		asked[key]++
		return false, nil, nil
	})
	podMetrics, nodeMetrics := c.PodMetrics, c.NodeMetrics
	c.PodMetrics = func(ctx context.Context, ns, pod string) (*evidence.PodMetrics, error) {
		asked["metrics of pod "+pod]++
		return podMetrics(ctx, ns, pod)
	}
	c.NodeMetrics = func(ctx context.Context, node string) (*evidence.NodeMetrics, error) {
		asked["metrics of node "+node]++
		return nodeMetrics(ctx, node)
	}
	return asked
}

func TestCollectDeploymentAsksOnce(t *testing.T) {
	refuse := func(resource string) func(c *Collector) {
		return func(c *Collector) {
			c.CS.(*fake.Clientset).PrependReactor("*", resource, func(k8stesting.Action) (bool, runtime.Object, error) {
				return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: resource}, "x", nil)
			})
		}
	}
	for name, change := range map[string]func(c *Collector){
		"all is read":    func(*Collector) {},
		"nodes refused":  refuse("nodes"),
		"events refused": refuse("events"),
		"claims refused": refuse("persistentvolumeclaims"),
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := testCollector(sameNode()...)
			change(c)
			asked := countRequests(c)
			p, err := c.Collect(context.Background(), Request{Input: "api", Namespace: "prod", MaxPods: 5})
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Subpackages) != 2 {
				t.Fatalf("%d pods collected, want 2", len(p.Subpackages))
			}
			if len(asked) < 10 {
				t.Errorf("only %d requests seen: %v", len(asked), asked)
			}
			for request, n := range asked {
				if n > 1 {
					t.Errorf("asked %d times: %s", n, request)
				}
			}
		})
	}
}

// The package of a pod says the same in the one of its Deployment as when it is collected alone.
func TestCollectDeploymentSharedReadsKeepThePackages(t *testing.T) {
	c, _ := testCollector(sameNode()...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 2 {
		t.Fatalf("%d pods collected, want 2", len(p.Subpackages))
	}
	for _, sp := range p.Subpackages {
		alone, err := c.CollectPod(context.Background(), "prod", sp.Package.Pod.Name)
		if err != nil {
			t.Fatal(err)
		}
		if alone.Node == nil || len(alone.Events) != 3 || len(alone.Pod.Owners) != 2 || len(alone.Pod.Claims) != 1 {
			t.Fatalf("incomplete fixture: %+v", alone)
		}
		if !reflect.DeepEqual(alone, sp.Package) {
			t.Errorf("pod %s differs:\nalone %+v\nin the deployment %+v", sp.Package.Pod.Name, alone, sp.Package)
		}
	}
}

// triagem serve uses one Collector for all the alerts: each collection reads the cluster again.
func TestCollectionsDoNotShareReads(t *testing.T) {
	c, _ := testCollector(sameNode()...)
	asked := countRequests(c)
	for range 2 {
		if _, err := c.CollectDeployment(context.Background(), "prod", "api", 5); err != nil {
			t.Fatal(err)
		}
	}
	for request, n := range asked {
		if n != 2 {
			t.Errorf("asked %d times in 2 collections: %s", n, request)
		}
	}
}

// An error that may not happen again is not kept: only the pod that got it has the gap.
func TestCollectDeploymentAsksAgainAfterAnError(t *testing.T) {
	c, _ := testCollector(sameNode()...)
	countRequests(c) // with logs that are read
	failed := false
	c.CS.(*fake.Clientset).PrependReactor("get", "nodes", func(k8stesting.Action) (bool, runtime.Object, error) {
		if failed {
			return false, nil, nil
		}
		failed = true
		return true, nil, apierrors.NewServerTimeout(schema.GroupResource{Resource: "nodes"}, "get", 1)
	})
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if first, second := p.Subpackages[0].Package, p.Subpackages[1].Package; first.Node != nil || !first.Interrupted || second.Node == nil || second.Interrupted {
		t.Errorf("node of the first pod %v, of the second %v", first.Node, second.Node)
	}
}

// The node may lose contact after the first pod read it. The next pods must see it, or
// each one would wait for a kubelet that does not answer.
func TestCollectDeploymentReadsTheNodeAgainWhenTheKubeletIsSilent(t *testing.T) {
	for name, c := range map[string]struct {
		err  error
		lost bool
	}{
		"no answer":             {fmt.Errorf("dial tcp 10.0.0.1:10250: %w", context.DeadlineExceeded), true},
		"answer of the kubelet": {apierrors.NewBadRequest("waiting to start"), false},
	} {
		t.Run(name, func(t *testing.T) {
			col, _ := testCollector(sameNode()...)
			cs := col.CS.(*fake.Clientset)
			down := false
			col.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
				if !down {
					down = true
					if err := cs.Tracker().Update(corev1.SchemeGroupVersion.WithResource("nodes"), lostNode("worker-1"), ""); err != nil {
						t.Fatal(err)
					}
				}
				return nil, c.err
			}
			p, err := col.CollectDeployment(context.Background(), "prod", "api", 5)
			if err != nil {
				t.Fatal(err)
			}
			if got := p.Subpackages[1].Package.Node.LostContact(); got != c.lost {
				t.Errorf("second pod: node lost contact %t, want %t", got, c.lost)
			}
			if gaps := strings.Join(logGaps(p.Subpackages[1].Package), "\n"); strings.Contains(gaps, "lost contact") != c.lost {
				t.Errorf("gaps of the second pod: %s", gaps)
			}
		})
	}
}
