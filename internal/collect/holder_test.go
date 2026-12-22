package collect

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/evidence"
)

// waitingForVolume is a pod whose volume pv-1 cannot be attached to its node.
func waitingForVolume(message string) []runtimeObject {
	pod := podOnNode("new", "worker-2", corev1.PodPending, "10m", "16Mi", 0)
	pod.UID = "u-new"
	pod.Spec.Volumes = []corev1.Volume{{Name: "data", VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "data"}}}}
	pvc := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Name: "data", Namespace: "lab", UID: "u-pvc"}, Spec: corev1.PersistentVolumeClaimSpec{VolumeName: "pv-1"}}
	pvc.Status.Phase = corev1.ClaimBound
	ev := &corev1.Event{ObjectMeta: metav1.ObjectMeta{Name: "e", Namespace: "lab"}, Type: "Warning", Reason: "FailedAttachVolume", Message: message, LastTimestamp: metav1.NewTime(t0),
		InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "new", Namespace: "lab", UID: "u-new"}}
	return []runtimeObject{pod, pvc, ev, testNode("worker-2")}
}

func TestVolumeHolder(t *testing.T) {
	old := podOnNode("old", "worker-1", corev1.PodRunning, "10m", "16Mi", 0)
	old.Labels = map[string]string{"pod-template-hash": "5f6d"}
	old.OwnerReferences = controller("ReplicaSet", "web-5f6d", "u-rs")
	leaving := metav1.NewTime(t0.Add(-time.Minute))
	old.DeletionTimestamp, old.Finalizers = &leaving, []string{"test/keep"}
	want := []evidence.Holder{{Pod: "old", Phase: "Running", Owner: "Deployment/web", Node: "worker-1", NodeReady: "Unknown", DeletionTimestamp: utc(leaving.Time)}}

	for name, message := range map[string]string{
		"recent":           `Waiting for detach for volume "pv-1" Volume is already used by pod(s) old`,
		"before":           `Multi-Attach error for volume "pv-1" Volume is already used by pod(s) old`,
		"gone too":         `Waiting for detach for volume "pv-1" Volume is already used by pod(s) gone, old`,
		"other namespaces": `Waiting for detach for volume "pv-1" Volume is already used by pod(s) old and 2 pod(s) in different namespaces`,
	} {
		c, _ := testCollector(append(waitingForVolume(message), old, lostNode("worker-1"))...)
		p, err := c.CollectPod(context.Background(), "lab", "new")
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Pod.Claims[0].HeldBy; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: held by %+v, want %+v", name, got, want)
		}
		if p.HasGap(evidence.GapVolumeHolderNotRead) {
			t.Errorf("%s: gaps %+v", name, p.Gaps)
		}
	}
}

// Without a pod of the namespace in the event, about another volume, or once the pod
// runs, nothing else is read.
func TestNoVolumeHolder(t *testing.T) {
	running := waitingForVolume(`Waiting for detach for volume "pv-1" Volume is already used by pod(s) old`)
	running[0].(*corev1.Pod).Status.Phase = corev1.PodRunning
	for name, objs := range map[string][]runtimeObject{
		"no names":     waitingForVolume(`Waiting for detach for volume "pv-1" Volume is already exclusively attached to one node, waiting on detach before it can be attached to another node`),
		"other spaces": waitingForVolume(`Multi-Attach error for volume "pv-1" Volume is already used by 1 pod(s) in different namespaces`),
		"other volume": waitingForVolume(`Waiting for detach for volume "pv-2" Volume is already used by pod(s) old`),
		"running":      running,
	} {
		cs := fake.NewSimpleClientset(append(objs, podOnNode("old", "worker-1", corev1.PodRunning, "10m", "16Mi", 0), testNode("worker-1"))...)
		reads := 0
		cs.PrependReactor("get", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
			if a.(k8stesting.GetAction).GetName() == "old" {
				reads++
			}
			return false, nil, nil
		})
		c, _ := testCollector()
		c.CS = cs
		p, err := c.CollectPod(context.Background(), "lab", "new")
		if err != nil {
			t.Fatal(err)
		}
		if reads != 0 || len(p.Pod.Claims) != 1 || p.Pod.Claims[0].HeldBy != nil {
			t.Errorf("%s: %d reads, claims %+v", name, reads, p.Pod.Claims)
		}
	}
}

func TestVolumeHolderNotRead(t *testing.T) {
	const message = `Waiting for detach for volume "pv-1" Volume is already used by pod(s) a, b, c, d`
	objs := waitingForVolume(message)
	for _, n := range []string{"b", "c", "d"} {
		objs = append(objs, podOnNode(n, "worker-1", corev1.PodRunning, "10m", "16Mi", 0))
	}
	cs := fake.NewSimpleClientset(objs...) // without worker-1
	cs.PrependReactor("get", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
		if a.(k8stesting.GetAction).GetName() == "a" {
			return true, nil, errors.New("denied")
		}
		return false, nil, nil
	})
	c, _ := testCollector()
	c.CS = cs
	p, err := c.CollectPod(context.Background(), "lab", "new")
	if err != nil {
		t.Fatal(err)
	}
	var gaps []string
	for _, g := range p.Gaps {
		if g.Code == evidence.GapVolumeHolderNotRead {
			gaps = append(gaps, g.Text)
		}
	}
	if len(gaps) != 2 || !strings.Contains(gaps[0], "pod a, which holds volume pv-1, not read: denied") || !strings.Contains(gaps[1], "node worker-1") {
		t.Errorf("one gap for the pod and one for the node, got %q", gaps)
	}
	if h := p.Pod.Claims[0].HeldBy; len(h) != 2 || h[0].Pod != "b" || h[1].Pod != "c" || h[0].NodeReady != "" {
		t.Errorf("at most %d pods are read: %+v", maxHolders, h)
	}
}
