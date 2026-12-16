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

	"github.com/pcechetto/triagem/internal/evidencia"
)

var t0 = time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)

func controlador(kind, nome, uid string) []metav1.OwnerReference {
	return []metav1.OwnerReference{{APIVersion: "apps/v1", Kind: kind, Name: nome, UID: typesUID(uid), Controller: ptr(true)}}
}

func podOOM() *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "oomkill-abc", Namespace: "lab", UID: "pod-uid",
			CreationTimestamp: metav1.NewTime(t0),
			OwnerReferences:   controlador("ReplicaSet", "oomkill-rs", "rs-uid"),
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

func objetosDono() (*appsv1.ReplicaSet, *appsv1.Deployment) {
	rs := &appsv1.ReplicaSet{
		ObjectMeta: metav1.ObjectMeta{Name: "oomkill-rs", Namespace: "lab", UID: "rs-uid",
			OwnerReferences: controlador("Deployment", "oomkill", "dep-uid")},
		Spec:   appsv1.ReplicaSetSpec{Replicas: ptr(int32(1))},
		Status: appsv1.ReplicaSetStatus{ReadyReplicas: 0},
	}
	d := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "oomkill", Namespace: "lab", UID: "dep-uid"},
		Spec:       appsv1.DeploymentSpec{Replicas: ptr(int32(1))},
	}
	return rs, d
}

func evento(nome, ns, kind, objNome, uid, reason, msg string, quando time.Time) *corev1.Event {
	return &corev1.Event{
		ObjectMeta:     metav1.ObjectMeta{Name: nome, Namespace: ns},
		InvolvedObject: corev1.ObjectReference{Kind: kind, Name: objNome, UID: typesUID(uid), Namespace: ns},
		Reason:         reason, Message: msg, Type: corev1.EventTypeWarning, Count: 2,
		FirstTimestamp: metav1.NewTime(quando), LastTimestamp: metav1.NewTime(quando.Add(time.Minute)),
	}
}

func no(nome string) *corev1.Node {
	return &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: nome},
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

var semMetricas = apierrors.NewNotFound(schema.GroupResource{Group: "metrics.k8s.io", Resource: "pods"}, "x")

func coletorTeste(objs ...runtimeObject) (*Coletor, *[]corev1.PodLogOptions) {
	cs := fake.NewSimpleClientset(objs...)
	var pedidos []corev1.PodLogOptions
	c := Novo(cs)
	c.Agora = func() time.Time { return t0.Add(10 * time.Minute) }
	c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		pedidos = append(pedidos, *o)
		if o.Previous {
			return []byte("2026-12-14T15:02:01Z alocando memória\n"), nil
		}
		return nil, errors.New(`container "app" in pod "oomkill-abc" is waiting to start: CrashLoopBackOff`)
	}
	c.MetricasPod = func(context.Context, string, string) (*evidencia.MetricasPod, error) { return nil, semMetricas }
	c.MetricasNo = func(context.Context, string) (*evidencia.MetricasNo, error) { return nil, semMetricas }
	return c, &pedidos
}

func TestColetarPodOOM(t *testing.T) {
	rs, d := objetosDono()
	c, pedidos := coletorTeste(podOOM(), rs, d, no("worker-1"),
		evento("ev-pod", "lab", "Pod", "oomkill-abc", "pod-uid", "BackOff", "Back-off restarting failed container", t0.Add(3*time.Minute)),
		evento("ev-rs", "lab", "ReplicaSet", "oomkill-rs", "rs-uid", "FailedCreate", "exceeded quota", t0),
		evento("ev-outro", "lab", "Pod", "outro", "outro-uid", "Killing", "não deve aparecer", t0),
	)

	p, err := c.ColetarPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}

	ct := p.Pod.Containers[0]
	if ct.UltimoTermino == nil || ct.UltimoTermino.Reason != "OOMKilled" || ct.UltimoTermino.ExitCode != 137 {
		t.Fatalf("último término esperado OOMKilled/137, obtido %+v", ct.UltimoTermino)
	}
	if ct.RestartCount != 3 || ct.Estado.Reason != "CrashLoopBackOff" || ct.Limits["memory"] != "64Mi" {
		t.Errorf("container resumido incorreto: %+v", ct)
	}
	if p.Pod.Prontos != "0/1" {
		t.Errorf("prontos = %s, esperado 0/1", p.Pod.Prontos)
	}

	if len(p.Pod.Owners) != 2 || p.Pod.Owners[0].Tipo != "ReplicaSet" || p.Pod.Owners[1].Tipo != "Deployment" {
		t.Errorf("cadeia de owners incorreta: %+v", p.Pod.Owners)
	}

	reasons := map[string]bool{}
	for _, e := range p.Eventos {
		reasons[e.Reason] = true
	}
	if !reasons["BackOff"] || !reasons["FailedCreate"] || reasons["Killing"] {
		t.Errorf("eventos filtrados incorretamente: %v", reasons)
	}
	for i := 1; i < len(p.Eventos); i++ {
		if p.Eventos[i].Quando().Before(p.Eventos[i-1].Quando()) {
			t.Error("eventos fora de ordem cronológica")
		}
	}

	// Log atual falhou (waiting) e virou lacuna; previous foi coletado.
	if len(*pedidos) != 2 {
		t.Errorf("esperava 2 pedidos de log (atual e previous), obtido %d", len(*pedidos))
	}
	if len(p.Logs) != 1 || !p.Logs[0].Previous || !strings.Contains(strings.Join(p.Logs[0].Trecho, "\n"), "alocando memória") {
		t.Errorf("log previous ausente: %+v", p.Logs)
	}
	for _, o := range *pedidos {
		if !o.Timestamps || o.TailLines == nil || *o.TailLines != 500 {
			t.Errorf("opções de log inesperadas: %+v", o)
		}
	}

	if !p.TemLacuna(evidencia.LacunaLogUnavailable) || !p.TemLacuna(evidencia.LacunaMetricsUnavailable) {
		t.Errorf("lacunas esperadas ausentes: %v", p.Lacunas)
	}
	if p.No == nil || p.No.Nome != "worker-1" {
		t.Error("dados do nó do pod ausentes")
	}

	nomes := strings.Join(p.ArquivosBrutos, ",")
	for _, esperado := range []string{"raw/pod.yaml", "raw/logs/app.previous.log"} {
		if !strings.Contains(nomes, esperado) {
			t.Errorf("arquivo bruto %s ausente em %s", esperado, nomes)
		}
	}
	// node.yaml e eventos.yaml duplicavam o JSON e saíram do pacote de pod.
	for _, ausente := range []string{"node.yaml", "eventos.yaml"} {
		if strings.Contains(nomes, ausente) {
			t.Errorf("%s não deveria estar no pacote de pod: %s", ausente, nomes)
		}
	}
	if len(p.Lacunas) != 2 {
		t.Errorf("métricas de pod e nó devem virar uma lacuna só: %v", p.Lacunas)
	}
	achou := false
	for _, f := range p.FatosPrincipais {
		achou = achou || (f.Code == evidencia.FatoContainerAbnormalTermination && f.Reason == "OOMKilled" &&
			f.Container == "app" && f.Object == "Pod/oomkill-abc" && f.Categoria == "container" &&
			strings.Contains(f.Texto, "último término OOMKilled, exit 137; 3 restart(s)"))
	}
	if !achou {
		t.Errorf("fato principal do OOMKilled ausente: %+v", p.FatosPrincipais)
	}
	if p.SchemaVersion != 3 || p.Parametros == nil || p.Parametros.TailLinhas != 500 || len(p.Notas) == 0 || p.Notas[0].Code == "" {
		t.Errorf("parâmetros e notas ausentes: %+v %v", p.Parametros, p.Notas)
	}
	for _, a := range p.Arquivos {
		if strings.Contains(string(a.Conteudo), "segredo") {
			t.Errorf("valor de env vazou em %s", a.Nome)
		}
	}
}

func TestColetarPodPending(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "pending-x", Namespace: "lab", UID: "p-uid"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "busybox"}}},
		Status:     corev1.PodStatus{Phase: corev1.PodPending},
	}
	c, pedidos := coletorTeste(pod,
		evento("ev", "lab", "Pod", "pending-x", "p-uid", "FailedScheduling", "0/3 nodes are available: 3 Insufficient memory.", t0))

	p, err := c.ColetarPod(context.Background(), "lab", "pending-x")
	if err != nil {
		t.Fatal(err)
	}
	if len(*pedidos) != 0 {
		t.Error("não deveria pedir logs de container que nunca iniciou")
	}
	// Pod sem nó e container que nunca iniciou são fatos, não lacunas.
	if p.No != nil || temLacunaTexto(p, "não agendado") || temLacunaTexto(p, "nunca iniciou") {
		t.Errorf("fatos registrados como lacuna: %v", p.Lacunas)
	}
	if !strings.Contains(p.Pod.Containers[0].ObsLogs, "nunca iniciou") {
		t.Errorf("observação de logs ausente: %+v", p.Pod.Containers[0])
	}
	if len(p.FatosPrincipais) == 0 || p.FatosPrincipais[0].Code != evidencia.FatoPodUnscheduled ||
		!strings.Contains(p.FatosPrincipais[0].Texto, "pod sem nó") {
		t.Errorf("fato de pod sem nó ausente: %+v", p.FatosPrincipais)
	}
	if len(p.Eventos) != 1 || p.Eventos[0].Reason != "FailedScheduling" {
		t.Errorf("evento FailedScheduling ausente: %+v", p.Eventos)
	}
}

func TestColetarPodInexistente(t *testing.T) {
	c, _ := coletorTeste()
	_, err := c.ColetarPod(context.Background(), "lab", "nao-existe")
	if err == nil || !strings.Contains(err.Error(), "não encontrado") {
		t.Fatalf("esperava erro de não encontrado, obtido %v", err)
	}
}

func temLacunaTexto(p *evidencia.Pacote, trecho string) bool {
	for _, l := range p.Lacunas {
		if strings.Contains(l.Texto, trecho) {
			return true
		}
	}
	return false
}
