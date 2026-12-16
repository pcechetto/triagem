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
				Name: "app", Image: "api:2", Env: []corev1.EnvVar{{Name: "SENHA", Value: "segredo-do-template"}},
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
		t.Errorf("status do deployment incorreto: %+v", d)
	}
	if len(d.ReplicaSets) != 2 || d.ReplicaSets[0].Revision != "2" || !d.ReplicaSets[0].Current || d.ReplicaSets[1].Current {
		t.Errorf("ReplicaSets fora de ordem ou sem marca de atual: %+v", d.ReplicaSets)
	}
	if d.PodsTotal != 3 {
		t.Errorf("pod sem owner não deveria contar: total %d", d.PodsTotal)
	}
	if len(p.Subpackages) != 2 || p.Subpackages[0].Dir != "pods/api-7c9f8d6b5-aaaaa" || p.Subpackages[1].Dir != "pods/api-7c9f8d6b5-ccccc" {
		t.Errorf("subpacotes esperados aaaaa (waiting) e ccccc (não pronto): %v", p.SubpackageDirs)
	}
	lifted := false
	for _, f := range p.KeyFacts {
		lifted = lifted || (f.Code == evidence.FactContainerWaiting && f.Object == "Pod/api-7c9f8d6b5-aaaaa" &&
			f.Container == "app" && f.Reason == "CrashLoopBackOff" &&
			strings.HasPrefix(f.Text, "pod api-7c9f8d6b5-aaaaa: container app in waiting: CrashLoopBackOff"))
	}
	if !lifted {
		t.Errorf("fato do pod deveria subir para o deployment: %+v", p.KeyFacts)
	}
	if !strings.Contains(d.PodSelection, "2 of 3") {
		t.Errorf("critério inesperado: %s", d.PodSelection)
	}
	for _, a := range p.Files {
		if strings.Contains(string(a.Content), "segredo-do-template") {
			t.Errorf("valor de env do template vazou em %s", a.Name)
		}
	}
	if !strings.Contains(strings.Join(p.RawFiles, ","), "raw/deployment.yaml") {
		t.Error("deployment.yaml ausente")
	}
}

func TestCollectDeploymentLimitAndReference(t *testing.T) {
	c, _ := testCollector(fixtureDeploy("prod")...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 1 || !strings.Contains(p.Deployment.PodSelection, "--max-pods") {
		t.Errorf("limite de pods não aplicado: %v / %s", p.SubpackageDirs, p.Deployment.PodSelection)
	}

	healthy := fixtureDeploy("prod")[:5] // deployment, RSs, aaaaa and bbbbb
	healthy = append(healthy[:3], healthy[4])
	c, _ = testCollector(healthy...)
	p, err = c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 1 || !strings.Contains(p.Deployment.PodSelection, "reference") {
		t.Errorf("esperava 1 pod de referência: %v / %s", p.SubpackageDirs, p.Deployment.PodSelection)
	}
}
