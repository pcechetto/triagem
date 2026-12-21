package collect

import (
	"context"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Fixture: Deployment prod/api at revision 2, with an old ReplicaSet (rev 1) and
// the current one (rev 2). Pods: aaaaa in CrashLoopBackOff, bbbbb healthy, ccccc not
// ready, and an "intruder" with the same label but no owner.
func fixtureDeploy(ns string) []runtime.Object {
	sel := map[string]string{"app": "api"}
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: ns, UID: typesUID(ns + "-dep"),
			Annotations: map[string]string{revisionAnnotation: "2"}, CreationTimestamp: metav1.NewTime(t0)},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr(int32(3)),
			Selector: &metav1.LabelSelector{MatchLabels: sel},
			Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{
				Name: "app", Image: "api:2", Env: []corev1.EnvVar{{Name: "PASSWORD", Value: "template-secret"}},
			}}}},
		},
		Status: appsv1.DeploymentStatus{ReadyReplicas: 1, UpdatedReplicas: 3, UnavailableReplicas: 2,
			Conditions: []appsv1.DeploymentCondition{{Type: appsv1.DeploymentProgressing, Status: corev1.ConditionFalse,
				Reason: "ProgressDeadlineExceeded", LastTransitionTime: metav1.NewTime(t0.Add(8 * time.Minute))}}},
	}
	rs := func(name, rev string, created time.Time) *appsv1.ReplicaSet {
		return &appsv1.ReplicaSet{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, UID: typesUID(ns + "-" + name), Labels: sel,
				Annotations:       map[string]string{revisionAnnotation: rev},
				OwnerReferences:   controller("Deployment", "api", ns+"-dep"),
				CreationTimestamp: metav1.NewTime(created)},
			Spec: appsv1.ReplicaSetSpec{Replicas: ptr(int32(3)), Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
				Containers: []corev1.Container{{Name: "app", Image: "api:" + rev}}}}},
		}
	}
	pod := func(name string, owner string, ready bool, restarts int32, waiting string) *corev1.Pod {
		p := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, UID: typesUID(ns + "-" + name), Labels: sel},
			Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "api:2"}}},
			Status: corev1.PodStatus{Phase: corev1.PodRunning,
				Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionFalse}},
				ContainerStatuses: []corev1.ContainerStatus{{Name: "app", Ready: ready, RestartCount: restarts,
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(t0)}}}}},
		}
		if ready {
			p.Status.Conditions[0].Status = corev1.ConditionTrue
		}
		if waiting != "" {
			p.Status.ContainerStatuses[0].State = corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: waiting}}
		}
		if waiting == "CrashLoopBackOff" {
			p.Status.ContainerStatuses[0].LastTerminationState = corev1.ContainerState{
				Terminated: &corev1.ContainerStateTerminated{Reason: "Error", ExitCode: 1}}
		}
		if owner != "" {
			p.OwnerReferences = controller("ReplicaSet", owner, ns+"-"+owner)
		}
		return p
	}
	return []runtime.Object{
		dep,
		rs("api-5d4f8b7c9", "1", t0),
		rs("api-7c9f8d6b5", "2", t0.Add(5*time.Minute)),
		pod("api-7c9f8d6b5-aaaaa", "api-7c9f8d6b5", false, 4, "CrashLoopBackOff"),
		pod("api-7c9f8d6b5-bbbbb", "api-7c9f8d6b5", true, 0, ""),
		pod("api-7c9f8d6b5-ccccc", "api-7c9f8d6b5", false, 0, ""),
		pod("intruso", "", false, 9, "CrashLoopBackOff"),
	}
}

func TestCollectDeployment(t *testing.T) {
	c, _ := testCollector(fixtureDeploy("prod")...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	d := p.Deployment
	if d.Desired != 3 || d.Ready != 1 || d.Revision != "2" {
		t.Errorf("wrong deployment status: %+v", d)
	}
	if len(d.ReplicaSets) != 2 || d.ReplicaSets[0].Revision != "2" || !d.ReplicaSets[0].Current || d.ReplicaSets[1].Current {
		t.Errorf("ReplicaSets out of order or without the current mark: %+v", d.ReplicaSets)
	}
	if d.PodsTotal != 3 {
		t.Errorf("pod without owner should not count: total %d", d.PodsTotal)
	}
	if len(p.Subpackages) != 2 || p.Subpackages[0].Dir != "pods/api-7c9f8d6b5-aaaaa" || p.Subpackages[1].Dir != "pods/api-7c9f8d6b5-ccccc" {
		t.Errorf("expected subpackages aaaaa (waiting) and ccccc (not ready): %v", p.SubpackageDirs)
	}
	lifted := false
	for _, f := range p.KeyFacts {
		lifted = lifted || (f.Code == evidence.FactContainerWaiting && f.Object == "Pod/api-7c9f8d6b5-aaaaa" &&
			f.Container == "app" && f.Reason == "CrashLoopBackOff" &&
			strings.HasPrefix(f.Text, "pod api-7c9f8d6b5-aaaaa: container app in waiting: CrashLoopBackOff"))
	}
	if !lifted {
		t.Errorf("the pod fact should be lifted to the deployment: %+v", p.KeyFacts)
	}
	// The pod's hypothesis is lifted too, with its citations pointing into the
	// subpackage; the subpackage keeps its own paths.
	if len(p.Findings) != 1 {
		t.Fatalf("expected the crash hypothesis of aaaaa lifted: %+v", p.Findings)
	}
	h := p.Findings[0]
	if h.Code != evidence.FindingContainerCrashing || h.Object != "Pod/api-7c9f8d6b5-aaaaa" ||
		!strings.HasPrefix(h.Text, "pod api-7c9f8d6b5-aaaaa: container app exits on its own with code 1") {
		t.Errorf("lifted hypothesis: %+v", h)
	}
	for _, ci := range h.Evidence {
		if !strings.HasPrefix(ci.File, "pods/api-7c9f8d6b5-aaaaa/") {
			t.Errorf("citation not relative to the deployment package: %+v", ci)
		}
	}
	if f := p.Subpackages[0].Package.Findings[0].Evidence[0].File; f != evidence.EvidenceFile {
		t.Errorf("the subpackage citation changed: %s", f)
	}
	if !strings.Contains(d.PodSelection, "2 of 3") {
		t.Errorf("unexpected criterion: %s", d.PodSelection)
	}
	for _, a := range p.Files {
		if strings.Contains(string(a.Content), "template-secret") {
			t.Errorf("template env value leaked in %s", a.Name)
		}
	}
	if !strings.Contains(strings.Join(p.RawFiles, ","), "raw/deployment.yaml") {
		t.Error("deployment.yaml missing")
	}
}

func TestCollectDeploymentLimitAndReference(t *testing.T) {
	c, _ := testCollector(fixtureDeploy("prod")...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 1 || !strings.Contains(p.Deployment.PodSelection, "--max-pods") {
		t.Errorf("pod limit not applied: %v / %s", p.SubpackageDirs, p.Deployment.PodSelection)
	}

	healthy := fixtureDeploy("prod")[:5] // deployment, RSs, aaaaa and bbbbb
	healthy = append(healthy[:3], healthy[4])
	c, _ = testCollector(healthy...)
	p, err = c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 1 || !strings.Contains(p.Deployment.PodSelection, "reference") {
		t.Errorf("expected 1 reference pod: %v / %s", p.SubpackageDirs, p.Deployment.PodSelection)
	}
}

// The cause of a pod that no rule reads is often in its events (exploratory
// lab of 2026-12-20, situations A1, A2 and A6): the deployment summary showed
// only CreateContainerConfigError, or nothing at all.
func TestDeploymentLiftsPodEvent(t *testing.T) {
	objs := fixtureDeploy("prod")
	ev := func(name, pod, uid, reason, msg string, n int32) runtime.Object {
		e := testEvent(name, "prod", "Pod", pod, uid, reason, msg, t0.Add(9*time.Minute))
		e.Type, e.Count = "Warning", n
		return e
	}
	objs = append(objs,
		ev("aaaaa-backoff", "api-7c9f8d6b5-aaaaa", "prod-api-7c9f8d6b5-aaaaa", "BackOff", "Back-off restarting failed container app", 20),
		ev("aaaaa-failed", "api-7c9f8d6b5-aaaaa", "prod-api-7c9f8d6b5-aaaaa", "Failed", `Error: configmap "app-config" not found`, 9),
		ev("ccccc-backoff", "api-7c9f8d6b5-ccccc", "prod-api-7c9f8d6b5-ccccc", "BackOff", "Back-off restarting failed container app", 3),
	)
	c, _ := testCollector(objs...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	var lifted []string
	for _, f := range p.KeyFacts {
		if f.Code == evidence.FactWarningEvent && strings.HasPrefix(f.Object, "Pod/") {
			lifted = append(lifted, f.Object+" "+f.Reason)
		}
	}
	// aaaaa: Failed, ahead of a BackOff with more occurrences; ccccc: only a
	// BackOff, which the container facts already tell.
	want := []string{"Pod/api-7c9f8d6b5-aaaaa Failed"}
	if strings.Join(lifted, ", ") != strings.Join(want, ", ") {
		t.Errorf("lifted events %v, want %v", lifted, want)
	}
	for _, f := range p.KeyFacts {
		if f.Reason == "Failed" && !strings.Contains(f.Text, `configmap "app-config" not found`) {
			t.Errorf("lifted text: %q", f.Text)
		}
	}
}
