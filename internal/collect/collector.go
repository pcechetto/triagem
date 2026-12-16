// Package collect lê o estado do cluster (somente get e list) e monta o pacote de evidências.
package collect

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Fontes injetáveis: logs e metrics.k8s.io não passam pelos reactors do
// clientset fake, então os testes substituem estas funções.
type (
	LogSource         func(ctx context.Context, ns, pod string, opts *corev1.PodLogOptions) ([]byte, error)
	PodMetricsSource  func(ctx context.Context, ns, pod string) (*evidence.PodMetrics, error)
	NodeMetricsSource func(ctx context.Context, node string) (*evidence.NodeMetrics, error)
)

type Collector struct {
	CS          kubernetes.Interface
	Logs        LogSource
	PodMetrics  PodMetricsSource
	NodeMetrics NodeMetricsSource

	TailLines    int64  // linhas pedidas ao kubelet por log
	LogByteLimit int64  // teto de bytes por log
	ExcerptLines int    // linhas distintas de log copiadas para o resumo e o JSON
	MaxNodePods  int    // pods de outros namespaces listados no nó do pod, por request de memória
	Access       string // como a coleta autenticou; registrado em parametros.acesso
	Now          func() time.Time
}

// New cria um coletor com as fontes reais da API.
func New(cs kubernetes.Interface) *Collector {
	return &Collector{
		CS:           cs,
		Logs:         logsViaAPI(cs),
		PodMetrics:   podMetricsViaAPI(cs),
		NodeMetrics:  nodeMetricsViaAPI(cs),
		TailLines:    500,
		LogByteLimit: 5 << 20,
		ExcerptLines: 30,
		MaxNodePods:  5,
		Now:          time.Now,
	}
}

// Notas fixas para quem lê o pacote, em especial uma IA: o que a ausência de dado significa.
var packageNotes = []evidence.Item{
	{Code: evidence.NoteTimestampsUTC, Text: "Horários do JSON em UTC."},
	{Code: evidence.NoteEventsExpire, Text: "Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu."},
	{Code: evidence.NoteLastTerminationOnly, Text: "O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount."},
	{Code: evidence.NoteValuesRedacted, Text: "Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs."},
	{Code: evidence.NoteReadOnlyNoDiagnosis, Text: "Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta."},
}

// Textos de parameters.access.
const (
	AccessPersonal     = "credencial do kubeconfig, com trava de somente leitura no cliente: só GET; sem secrets, configmaps, exec, attach, portforward e proxy"
	AccessImpersonated = "impersonando triagem (grupo triagem:leitura, --impersonate): RBAC de get, list e watch em pods, pods/log, events, nodes, replicasets e deployments, mais a trava do cliente"
)

// collectRun acumula o que é coletado em uma chamada de CollectPod, CollectDeployment ou CollectNode.
type collectRun struct {
	p *evidence.Package
}

func (c *Collector) newRun(kind, target string) *collectRun {
	p := evidence.NewPackage(kind, target, c.Now())
	p.Parameters = &evidence.Parameters{
		TailLines:    c.TailLines,
		LogByteLimit: c.LogByteLimit,
		ExcerptLines: c.ExcerptLines,
		Access:       c.Access,
	}
	if p.Parameters.Access == "" {
		p.Parameters.Access = AccessPersonal
	}
	p.Notes = packageNotes
	return &collectRun{p: p}
}

func (e *collectRun) addEvents(evs []corev1.Event) {
	for _, ev := range evs {
		e.p.Events = append(e.p.Events, eventFrom(ev))
	}
}

// addLogNote anota no container um fato sobre os logs (vazio, nunca iniciou).
func (e *collectRun) addLogNote(container, note string) {
	if e.p.Pod == nil {
		return
	}
	for i := range e.p.Pod.Containers {
		if e.p.Pod.Containers[i].Name == container {
			if e.p.Pod.Containers[i].LogNote != "" {
				note = e.p.Pod.Containers[i].LogNote + "; " + note
			}
			e.p.Pod.Containers[i].LogNote = note
		}
	}
}

// finish ordena os eventos e seleciona os fatos principais.
func (e *collectRun) finish() {
	sortEvents(e.p.Events)
	e.p.KeyFacts = keyFacts(e.p)
}

func ptr[T any](v T) *T { return &v }
