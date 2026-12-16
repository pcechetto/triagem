// Package collect lê o estado do cluster (somente get e list) e monta o pacote de evidências.
package collect

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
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
	Access       string // como a coleta autenticou (AccessPersonal ou AccessImpersonated); vai traduzido para parameters.access
	Now          func() time.Time
	Msg          i18n.Printer // idioma do texto do pacote; o valor zero é inglês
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
// Os textos são traduzidos em newRun.
var packageNotes = []evidence.Item{
	{Code: evidence.NoteTimestampsUTC, Text: i18n.N("Timestamps in the JSON are in UTC.")},
	{Code: evidence.NoteEventsExpire, Text: i18n.N("Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.")},
	{Code: evidence.NoteLastTerminationOnly, Text: i18n.N("Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.")},
	{Code: evidence.NoteValuesRedacted, Text: i18n.N("Environment variable values were redacted and known credentials were masked in the logs.")},
	{Code: evidence.NoteReadOnlyNoDiagnosis, Text: i18n.N("Read-only collection with no diagnosis: the package records observed facts and collection gaps.")},
}

// Textos de parameters.access, em inglês; newRun traduz.
var (
	AccessPersonal     = i18n.N("kubeconfig credential, with a client-side read-only guard: GET only; no secrets, configmaps, exec, attach, portforward or proxy")
	AccessImpersonated = i18n.N("impersonating triagem (group triagem:leitura, --impersonate): RBAC get, list and watch on pods, pods/log, events, nodes, replicasets and deployments, plus the client-side guard")
)

// collectRun acumula o que é coletado em uma chamada de CollectPod, CollectDeployment ou CollectNode.
type collectRun struct {
	p   *evidence.Package
	msg i18n.Printer
}

func (c *Collector) newRun(kind, target string) *collectRun {
	p := evidence.NewPackage(kind, target, c.Now())
	p.Language = string(c.Msg.Lang())
	access := c.Access
	if access == "" {
		access = AccessPersonal
	}
	p.Parameters = &evidence.Parameters{
		TailLines:    c.TailLines,
		LogByteLimit: c.LogByteLimit,
		ExcerptLines: c.ExcerptLines,
		Access:       c.Msg.T(access),
	}
	for _, n := range packageNotes {
		p.Notes = append(p.Notes, evidence.Item{Code: n.Code, Text: c.Msg.T(n.Text)})
	}
	return &collectRun{p: p, msg: c.Msg}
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
	e.p.KeyFacts = keyFacts(e.p, e.msg)
}

func ptr[T any](v T) *T { return &v }
