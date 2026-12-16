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

	"github.com/pcechetto/triagem/internal/evidencia"
)

// Fixture: Deployment prod/api na revisão 2, com ReplicaSet antigo (rev 1) e
// atual (rev 2). Pods: aaaaa em CrashLoopBackOff, bbbbb saudável, ccccc não
// pronto, e um "intruso" com o mesmo label mas sem owner.
func fixtureDeploy(ns string) []runtime.Object {
	sel := map[string]string{"app": "api"}
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: ns, UID: typesUID(ns + "-dep"),
			Annotations: map[string]string{anotacaoRevisao: "2"}, CreationTimestamp: metav1.NewTime(t0)},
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
	rs := func(nome, rev string, criado time.Time) *appsv1.ReplicaSet {
		return &appsv1.ReplicaSet{
			ObjectMeta: metav1.ObjectMeta{Name: nome, Namespace: ns, UID: typesUID(ns + "-" + nome), Labels: sel,
				Annotations:       map[string]string{anotacaoRevisao: rev},
				OwnerReferences:   controlador("Deployment", "api", ns+"-dep"),
				CreationTimestamp: metav1.NewTime(criado)},
			Spec: appsv1.ReplicaSetSpec{Replicas: ptr(int32(3)), Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
				Containers: []corev1.Container{{Name: "app", Image: "api:" + rev}}}}},
		}
	}
	pod := func(nome string, owner string, ready bool, restarts int32, waiting string) *corev1.Pod {
		p := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: nome, Namespace: ns, UID: typesUID(ns + "-" + nome), Labels: sel},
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
			p.OwnerReferences = controlador("ReplicaSet", owner, ns+"-"+owner)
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

func TestColetarDeployment(t *testing.T) {
	c, _ := coletorTeste(fixtureDeploy("prod")...)
	p, err := c.ColetarDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	d := p.Deployment
	if d.Desejadas != 3 || d.Prontas != 1 || d.Revisao != "2" {
		t.Errorf("status do deployment incorreto: %+v", d)
	}
	if len(d.ReplicaSets) != 2 || d.ReplicaSets[0].Revisao != "2" || !d.ReplicaSets[0].Atual || d.ReplicaSets[1].Atual {
		t.Errorf("ReplicaSets fora de ordem ou sem marca de atual: %+v", d.ReplicaSets)
	}
	if d.PodsTotal != 3 {
		t.Errorf("pod sem owner não deveria contar: total %d", d.PodsTotal)
	}
	if len(p.Subpacotes) != 2 || p.Subpacotes[0].Dir != "pods/api-7c9f8d6b5-aaaaa" || p.Subpacotes[1].Dir != "pods/api-7c9f8d6b5-ccccc" {
		t.Errorf("subpacotes esperados aaaaa (waiting) e ccccc (não pronto): %v", p.SubpacotesDirs)
	}
	subiu := false
	for _, f := range p.FatosPrincipais {
		subiu = subiu || (f.Code == evidencia.FatoContainerWaiting && f.Object == "Pod/api-7c9f8d6b5-aaaaa" &&
			f.Container == "app" && f.Reason == "CrashLoopBackOff" &&
			strings.HasPrefix(f.Texto, "pod api-7c9f8d6b5-aaaaa: container app em waiting: CrashLoopBackOff"))
	}
	if !subiu {
		t.Errorf("fato do pod deveria subir para o deployment: %+v", p.FatosPrincipais)
	}
	if !strings.Contains(d.CriterioPods, "2 de 3") {
		t.Errorf("critério inesperado: %s", d.CriterioPods)
	}
	for _, a := range p.Arquivos {
		if strings.Contains(string(a.Conteudo), "segredo-do-template") {
			t.Errorf("valor de env do template vazou em %s", a.Nome)
		}
	}
	if !strings.Contains(strings.Join(p.ArquivosBrutos, ","), "raw/deployment.yaml") {
		t.Error("deployment.yaml ausente")
	}
}

func TestColetarDeploymentLimiteEReferencia(t *testing.T) {
	c, _ := coletorTeste(fixtureDeploy("prod")...)
	p, err := c.ColetarDeployment(context.Background(), "prod", "api", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpacotes) != 1 || !strings.Contains(p.Deployment.CriterioPods, "--max-pods") {
		t.Errorf("limite de pods não aplicado: %v / %s", p.SubpacotesDirs, p.Deployment.CriterioPods)
	}

	saudavel := fixtureDeploy("prod")[:5] // deployment, RSs, aaaaa e bbbbb
	saudavel = append(saudavel[:3], saudavel[4])
	c, _ = coletorTeste(saudavel...)
	p, err = c.ColetarDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpacotes) != 1 || !strings.Contains(p.Deployment.CriterioPods, "referência") {
		t.Errorf("esperava 1 pod de referência: %v / %s", p.SubpacotesDirs, p.Deployment.CriterioPods)
	}
}
