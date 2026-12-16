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
	FonteLogs        func(ctx context.Context, ns, pod string, opts *corev1.PodLogOptions) ([]byte, error)
	FonteMetricasPod func(ctx context.Context, ns, pod string) (*evidence.PodMetrics, error)
	FonteMetricasNo  func(ctx context.Context, no string) (*evidence.NodeMetrics, error)
)

type Coletor struct {
	CS          kubernetes.Interface
	Logs        FonteLogs
	MetricasPod FonteMetricasPod
	MetricasNo  FonteMetricasNo

	TailLinhas   int64  // linhas pedidas ao kubelet por log
	LimiteBytes  int64  // teto de bytes por log
	LinhasTrecho int    // linhas distintas de log copiadas para o resumo e o JSON
	MaxPodsNo    int    // pods de outros namespaces listados no nó do pod, por request de memória
	Acesso       string // como a coleta autenticou; registrado em parametros.acesso
	Agora        func() time.Time
}

// Novo cria um coletor com as fontes reais da API.
func Novo(cs kubernetes.Interface) *Coletor {
	return &Coletor{
		CS:           cs,
		Logs:         logsViaAPI(cs),
		MetricasPod:  metricasPodViaAPI(cs),
		MetricasNo:   metricasNoViaAPI(cs),
		TailLinhas:   500,
		LimiteBytes:  5 << 20,
		LinhasTrecho: 30,
		MaxPodsNo:    5,
		Agora:        time.Now,
	}
}

// Notas fixas para quem lê o pacote, em especial uma IA: o que a ausência de dado significa.
var notasPacote = []evidence.Item{
	{Code: evidence.NoteTimestampsUTC, Text: "Horários do JSON em UTC."},
	{Code: evidence.NoteEventsExpire, Text: "Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu."},
	{Code: evidence.NoteLastTerminationOnly, Text: "O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount."},
	{Code: evidence.NoteValuesRedacted, Text: "Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs."},
	{Code: evidence.NoteReadOnlyNoDiagnosis, Text: "Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta."},
}

// execucao acumula o que é coletado em uma chamada de ColetarPod, ColetarDeployment ou ColetarNo.
// Textos de parametros.acesso.
const (
	AcessoPessoal     = "credencial do kubeconfig, com trava de somente leitura no cliente: só GET; sem secrets, configmaps, exec, attach, portforward e proxy"
	AcessoImpersonado = "impersonando triagem (grupo triagem:leitura, --impersonate): RBAC de get, list e watch em pods, pods/log, events, nodes, replicasets e deployments, mais a trava do cliente"
)

type execucao struct {
	p *evidence.Package
}

func (c *Coletor) novaExecucao(tipo, alvo string) *execucao {
	p := evidence.NewPackage(tipo, alvo, c.Agora())
	p.Parameters = &evidence.Parameters{
		TailLines:    c.TailLinhas,
		LogByteLimit: c.LimiteBytes,
		ExcerptLines: c.LinhasTrecho,
		Access:       c.Acesso,
	}
	if p.Parameters.Access == "" {
		p.Parameters.Access = AcessoPessoal
	}
	p.Notes = notasPacote
	return &execucao{p: p}
}

func (e *execucao) adicionarEventos(evs []corev1.Event) {
	for _, ev := range evs {
		e.p.Events = append(e.p.Events, eventoDe(ev))
	}
}

// obsLogs anota no container um fato sobre os logs (vazio, nunca iniciou).
func (e *execucao) obsLogs(container, obs string) {
	if e.p.Pod == nil {
		return
	}
	for i := range e.p.Pod.Containers {
		if e.p.Pod.Containers[i].Name == container {
			if e.p.Pod.Containers[i].LogNote != "" {
				obs = e.p.Pod.Containers[i].LogNote + "; " + obs
			}
			e.p.Pod.Containers[i].LogNote = obs
		}
	}
}

// finalizar ordena os eventos e seleciona os fatos principais.
func (e *execucao) finalizar() {
	ordenarEventos(e.p.Events)
	e.p.KeyFacts = fatosPrincipais(e.p)
}

func ptr[T any](v T) *T { return &v }
