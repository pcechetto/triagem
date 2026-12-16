// Package collect lê o estado do cluster (somente get e list) e monta o pacote de evidências.
package collect

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/evidencia"
)

// Fontes injetáveis: logs e metrics.k8s.io não passam pelos reactors do
// clientset fake, então os testes substituem estas funções.
type (
	FonteLogs        func(ctx context.Context, ns, pod string, opts *corev1.PodLogOptions) ([]byte, error)
	FonteMetricasPod func(ctx context.Context, ns, pod string) (*evidencia.MetricasPod, error)
	FonteMetricasNo  func(ctx context.Context, no string) (*evidencia.MetricasNo, error)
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
var notasPacote = []evidencia.Item{
	{Code: evidencia.NotaTimestampsUTC, Texto: "Horários do JSON em UTC."},
	{Code: evidencia.NotaEventsExpire, Texto: "Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu."},
	{Code: evidencia.NotaLastTerminationOnly, Texto: "O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount."},
	{Code: evidencia.NotaValuesRedacted, Texto: "Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs."},
	{Code: evidencia.NotaReadOnlyNoDiagnosis, Texto: "Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta."},
}

// execucao acumula o que é coletado em uma chamada de ColetarPod, ColetarDeployment ou ColetarNo.
// Textos de parametros.acesso.
const (
	AcessoPessoal     = "credencial do kubeconfig, com trava de somente leitura no cliente: só GET; sem secrets, configmaps, exec, attach, portforward e proxy"
	AcessoImpersonado = "impersonando triagem (grupo triagem:leitura, --impersonate): RBAC de get, list e watch em pods, pods/log, events, nodes, replicasets e deployments, mais a trava do cliente"
)

type execucao struct {
	p *evidencia.Pacote
}

func (c *Coletor) novaExecucao(tipo, alvo string) *execucao {
	p := evidencia.NovoPacote(tipo, alvo, c.Agora())
	p.Parametros = &evidencia.Parametros{
		TailLinhas:   c.TailLinhas,
		LimiteBytes:  c.LimiteBytes,
		LinhasTrecho: c.LinhasTrecho,
		Acesso:       c.Acesso,
	}
	if p.Parametros.Acesso == "" {
		p.Parametros.Acesso = AcessoPessoal
	}
	p.Notas = notasPacote
	return &execucao{p: p}
}

func (e *execucao) adicionarEventos(evs []corev1.Event) {
	for _, ev := range evs {
		e.p.Eventos = append(e.p.Eventos, eventoDe(ev))
	}
}

// obsLogs anota no container um fato sobre os logs (vazio, nunca iniciou).
func (e *execucao) obsLogs(container, obs string) {
	if e.p.Pod == nil {
		return
	}
	for i := range e.p.Pod.Containers {
		if e.p.Pod.Containers[i].Nome == container {
			if e.p.Pod.Containers[i].ObsLogs != "" {
				obs = e.p.Pod.Containers[i].ObsLogs + "; " + obs
			}
			e.p.Pod.Containers[i].ObsLogs = obs
		}
	}
}

// finalizar ordena os eventos e seleciona os fatos principais.
func (e *execucao) finalizar() {
	ordenarEventos(e.p.Eventos)
	e.p.FatosPrincipais = fatosPrincipais(e.p)
}

func ptr[T any](v T) *T { return &v }
