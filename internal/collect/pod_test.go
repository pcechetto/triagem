package collect

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/pcechetto/triagem/internal/evidence"
)

var t0 = time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)

func controller(kind, name, uid string) []metav1.OwnerReference {
	return []metav1.OwnerReference{{APIVersion: "apps/v1", Kind: kind, Name: name, UID: typesUID(uid), Controller: ptr(true)}}
}

func podOOM() *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "oomkill-abc", Namespace: "lab", UID: "pod-uid",
			CreationTimestamp: metav1.NewTime(t0),
			OwnerReferences:   controller("ReplicaSet", "oomkill-rs", "rs-uid"),
		},
		Spec: corev1.PodSpec{
			NodeName: "worker-1",
			Containers: []corev1.Container{{
				Name: "app", Image: "python:3.12-alpine",
				Env: []corev1.EnvVar{{Name: "SENHA_FAKE", Value: "segredo"}},
				Resources: corev1.ResourceRequirements{
					Limits: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("64Mi")},
				},
			}},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			Conditions: []corev1.PodCondition{
				{Type: corev1.ContainersReady, Status: corev1.ConditionFalse, LastTransitionTime: metav1.NewTime(t0.Add(time.Minute))},
			},
			ContainerStatuses: []corev1.ContainerStatus{{
				Name: "app", RestartCount: 3,
				State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}},
				LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					Reason: "OOMKilled", ExitCode: 137,
					StartedAt: metav1.NewTime(t0.Add(2 * time.Minute)), FinishedAt: metav1.NewTime(t0.Add(2*time.Minute + 3*time.Second)),
				}},
			}},
		},
	}
}

func ownerObjects() (*appsv1.ReplicaSet, *appsv1.Deployment) {
	rs := &appsv1.ReplicaSet{
		ObjectMeta: metav1.ObjectMeta{Name: "oomkill-rs", Namespace: "lab", UID: "rs-uid",
			OwnerReferences: controller("Deployment", "oomkill", "dep-uid")},
		Spec:   appsv1.ReplicaSetSpec{Replicas: ptr(int32(1))},
		Status: appsv1.ReplicaSetStatus{ReadyReplicas: 0},
	}
	d := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "oomkill", Namespace: "lab", UID: "dep-uid"},
		Spec:       appsv1.DeploymentSpec{Replicas: ptr(int32(1))},
	}
	return rs, d
}

func testEvent(name, ns, kind, objName, uid, reason, msg string, when time.Time) *corev1.Event {
	return &corev1.Event{
		ObjectMeta:     metav1.ObjectMeta{Name: name, Namespace: ns},
		InvolvedObject: corev1.ObjectReference{Kind: kind, Name: objName, UID: typesUID(uid), Namespace: ns},
		Reason:         reason, Message: msg, Type: corev1.EventTypeWarning, Count: 2,
		FirstTimestamp: metav1.NewTime(when), LastTimestamp: metav1.NewTime(when.Add(time.Minute)),
	}
}

func testNode(name string) *corev1.Node {
	return &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Status: corev1.NodeStatus{
			Allocatable: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("2"),
				corev1.ResourceMemory: resource.MustParse("4Gi"),
				corev1.ResourcePods:   resource.MustParse("110"),
			},
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
		},
	}
}

var noMetrics = apierrors.NewNotFound(schema.GroupResource{Group: "metrics.k8s.io", Resource: "pods"}, "x")

func testCollector(objs ...runtimeObject) (*Collector, *[]corev1.PodLogOptions) {
	cs := fake.NewSimpleClientset(objs...)
	var requests []corev1.PodLogOptions
	c := New(cs)
	c.Now = func() time.Time { return t0.Add(10 * time.Minute) }
	c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		requests = append(requests, *o)
		if o.Previous {
			return []byte("2026-12-14T15:02:01Z alocando memória\n"), nil
		}
		return nil, errors.New(`container "app" in pod "oomkill-abc" is waiting to start: CrashLoopBackOff`)
	}
	c.PodMetrics = func(context.Context, string, string) (*evidence.PodMetrics, error) { return nil, noMetrics }
	c.NodeMetrics = func(context.Context, string) (*evidence.NodeMetrics, error) { return nil, noMetrics }
	return c, &requests
}

func TestCollectPodOOM(t *testing.T) {
	rs, d := ownerObjects()
	c, requests := testCollector(podOOM(), rs, d, testNode("worker-1"),
		testEvent("ev-pod", "lab", "Pod", "oomkill-abc", "pod-uid", "BackOff", "Back-off restarting failed container", t0.Add(3*time.Minute)),
		testEvent("ev-rs", "lab", "ReplicaSet", "oomkill-rs", "rs-uid", "FailedCreate", "exceeded quota", t0),
		testEvent("ev-outro", "lab", "Pod", "outro", "outro-uid", "Killing", "não deve aparecer", t0),
	)

	p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}

	ct := p.Pod.Containers[0]
	if ct.LastTermination == nil || ct.LastTermination.Reason != "OOMKilled" || ct.LastTermination.ExitCode != 137 {
		t.Fatalf("último término esperado OOMKilled/137, obtido %+v", ct.LastTermination)
	}
	if ct.RestartCount != 3 || ct.State.Reason != "CrashLoopBackOff" || ct.Limits["memory"] != "64Mi" {
		t.Errorf("container resumido incorreto: %+v", ct)
	}
	if p.Pod.Ready != "0/1" {
		t.Errorf("prontos = %s, esperado 0/1", p.Pod.Ready)
	}

	if len(p.Pod.Owners) != 2 || p.Pod.Owners[0].Kind != "ReplicaSet" || p.Pod.Owners[1].Kind != "Deployment" {
		t.Errorf("cadeia de owners incorreta: %+v", p.Pod.Owners)
	}

	reasons := map[string]bool{}
	for _, e := range p.Events {
		reasons[e.Reason] = true
	}
	if !reasons["BackOff"] || !reasons["FailedCreate"] || reasons["Killing"] {
		t.Errorf("eventos filtrados incorretamente: %v", reasons)
	}
	for i := 1; i < len(p.Events); i++ {
		if p.Events[i].At().Before(p.Events[i-1].At()) {
			t.Error("eventos fora de ordem cronológica")
		}
	}

	// The current log failed (waiting) and became a gap; previous was collected.
	if len(*requests) != 2 {
		t.Errorf("esperava 2 pedidos de log (atual e previous), obtido %d", len(*requests))
	}
	if len(p.Logs) != 1 || !p.Logs[0].Previous || !strings.Contains(strings.Join(p.Logs[0].Excerpt, "\n"), "alocando memória") {
		t.Errorf("log previous ausente: %+v", p.Logs)
	}
	for _, o := range *requests {
		if !o.Timestamps || o.TailLines == nil || *o.TailLines != 500 {
			t.Errorf("opções de log inesperadas: %+v", o)
		}
	}

	if !p.HasGap(evidence.GapLogUnavailable) || !p.HasGap(evidence.GapMetricsUnavailable) {
		t.Errorf("lacunas esperadas ausentes: %v", p.Gaps)
	}
	if p.Node == nil || p.Node.Name != "worker-1" {
		t.Error("dados do nó do pod ausentes")
	}

	names := strings.Join(p.RawFiles, ",")
	for _, want := range []string{"raw/pod.yaml", "raw/logs/app.previous.log"} {
		if !strings.Contains(names, want) {
			t.Errorf("arquivo bruto %s ausente em %s", want, names)
		}
	}
	// node.yaml and eventos.yaml duplicated the JSON and were removed from the pod package.
	for _, missing := range []string{"node.yaml", "eventos.yaml"} {
		if strings.Contains(names, missing) {
			t.Errorf("%s não deveria estar no pacote de pod: %s", missing, names)
		}
	}
	if len(p.Gaps) != 2 {
		t.Errorf("métricas de pod e nó devem virar uma lacuna só: %v", p.Gaps)
	}
	found := false
	for _, f := range p.KeyFacts {
		found = found || (f.Code == evidence.FactContainerAbnormalTermination && f.Reason == "OOMKilled" &&
			f.Container == "app" && f.Object == "Pod/oomkill-abc" && f.Category == "container" &&
			strings.Contains(f.Text, "last termination OOMKilled, exit 137; 3 restart(s)"))
	}
	if !found {
		t.Errorf("fato principal do OOMKilled ausente: %+v", p.KeyFacts)
	}
	if p.SchemaVersion != 3 || p.Parameters == nil || p.Parameters.TailLines != 500 || len(p.Notes) == 0 || p.Notes[0].Code == "" {
		t.Errorf("parâmetros e notas ausentes: %+v %v", p.Parameters, p.Notes)
	}
	for _, a := range p.Files {
		if strings.Contains(string(a.Content), "segredo") {
			t.Errorf("valor de env vazou em %s", a.Name)
		}
	}
}

func TestCollectPodPending(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "pending-x", Namespace: "lab", UID: "p-uid"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "busybox"}}},
		Status:     corev1.PodStatus{Phase: corev1.PodPending},
	}
	c, requests := testCollector(pod,
		testEvent("ev", "lab", "Pod", "pending-x", "p-uid", "FailedScheduling", "0/3 nodes are available: 3 Insufficient memory.", t0))

	p, err := c.CollectPod(context.Background(), "lab", "pending-x")
	if err != nil {
		t.Fatal(err)
	}
	if len(*requests) != 0 {
		t.Error("não deveria pedir logs de container que nunca iniciou")
	}
	// A pod without a node and a container that never started are facts, not gaps.
	if p.Node != nil || hasGapText(p, "not scheduled") || hasGapText(p, "never started") {
		t.Errorf("fatos registrados como lacuna: %v", p.Gaps)
	}
	if !strings.Contains(p.Pod.Containers[0].LogNote, "never started") {
		t.Errorf("observação de logs ausente: %+v", p.Pod.Containers[0])
	}
	if len(p.KeyFacts) == 0 || p.KeyFacts[0].Code != evidence.FactPodUnscheduled ||
		!strings.Contains(p.KeyFacts[0].Text, "pod without an assigned node") {
		t.Errorf("fato de pod sem nó ausente: %+v", p.KeyFacts)
	}
	if len(p.Events) != 1 || p.Events[0].Reason != "FailedScheduling" {
		t.Errorf("evento FailedScheduling ausente: %+v", p.Events)
	}
}

func TestCollectPodNotFound(t *testing.T) {
	c, _ := testCollector()
	_, err := c.CollectPod(context.Background(), "lab", "nao-existe")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("esperava erro de não encontrado, obtido %v", err)
	}
}

func hasGapText(p *evidence.Package, excerpt string) bool {
	for _, l := range p.Gaps {
		if strings.Contains(l.Text, excerpt) {
			return true
		}
	}
	return false
}
