// Package collect lê o estado do cluster (somente get e list) e monta o pacote de evidências.
package collect

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"sigs.k8s.io/yaml"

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

	TailLinhas   int64 // linhas pedidas ao kubelet por log
	LimiteBytes  int64 // teto de bytes por log
	LinhasTrecho int   // linhas de log copiadas para o resumo
	MaxPodsNo    int   // pods listados na seção do nó (0 = todos)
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
		MaxPodsNo:    0,
		Agora:        time.Now,
	}
}

// execucao acumula o que é coletado em uma chamada de ColetarPod ou ColetarNo.
type execucao struct {
	p             *evidencia.Pacote
	eventosBrutos []corev1.Event
}

func (e *execucao) adicionarEventos(evs []corev1.Event) {
	for _, ev := range evs {
		e.eventosBrutos = append(e.eventosBrutos, ev)
		e.p.Eventos = append(e.p.Eventos, eventoDe(ev))
	}
}

// finalizar ordena os eventos e grava eventos.yaml.
func (e *execucao) finalizar() {
	ordenarEventos(e.p.Eventos)
	lista := corev1.EventList{Items: e.eventosBrutos}
	lista.APIVersion, lista.Kind = "v1", "EventList"
	for i := range lista.Items {
		lista.Items[i].ManagedFields = nil
	}
	if dados, err := yaml.Marshal(lista); err == nil {
		e.p.AdicionarArquivo("eventos.yaml", dados)
	} else {
		e.p.Lacuna("eventos.yaml não gerado: %v", err)
	}
}

func ptr[T any](v T) *T { return &v }
