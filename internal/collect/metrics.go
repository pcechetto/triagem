package collect

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/evidencia"
)

// metrics.k8s.io é uma API agregada servida pelo metrics-server. Não existe em
// cluster kind recém-criado; nesse caso a coleta segue e registra a lacuna.

func metricasPodViaAPI(cs kubernetes.Interface) FonteMetricasPod {
	return func(ctx context.Context, ns, pod string) (*evidencia.MetricasPod, error) {
		raw, err := cs.CoreV1().RESTClient().Get().
			AbsPath("/apis/metrics.k8s.io/v1beta1/namespaces", ns, "pods", pod).DoRaw(ctx)
		if err != nil {
			return nil, err
		}
		var m struct {
			Timestamp  time.Time `json:"timestamp"`
			Window     string    `json:"window"`
			Containers []struct {
				Name  string            `json:"name"`
				Usage map[string]string `json:"usage"`
			} `json:"containers"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("resposta de metrics.k8s.io inválida: %w", err)
		}
		out := &evidencia.MetricasPod{Timestamp: m.Timestamp.UTC(), Janela: m.Window, Containers: map[string]map[string]string{}}
		for _, ct := range m.Containers {
			out.Containers[ct.Name] = ct.Usage
		}
		return out, nil
	}
}

func metricasNoViaAPI(cs kubernetes.Interface) FonteMetricasNo {
	return func(ctx context.Context, no string) (*evidencia.MetricasNo, error) {
		raw, err := cs.CoreV1().RESTClient().Get().
			AbsPath("/apis/metrics.k8s.io/v1beta1/nodes", no).DoRaw(ctx)
		if err != nil {
			return nil, err
		}
		var m struct {
			Timestamp time.Time         `json:"timestamp"`
			Window    string            `json:"window"`
			Usage     map[string]string `json:"usage"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("resposta de metrics.k8s.io inválida: %w", err)
		}
		return &evidencia.MetricasNo{Timestamp: m.Timestamp.UTC(), Janela: m.Window, Uso: m.Usage}, nil
	}
}

// lacunaMetricas registra uma única lacuna por pacote, mesmo que pod e nó falhem.
func lacunaMetricas(p *evidencia.Pacote, _ string, err error) {
	const prefixo = "uso real de CPU e memória indisponível"
	for _, l := range p.Lacunas {
		if strings.HasPrefix(l, prefixo) {
			return
		}
	}
	motivo := "falha ao consultar metrics.k8s.io"
	switch {
	case apierrors.IsForbidden(err):
		motivo = "sem permissão em metrics.k8s.io"
	case apierrors.IsNotFound(err), apierrors.IsServiceUnavailable(err):
		motivo = "metrics-server ausente ou sem dados"
	}
	p.Lacuna("%s (%s); só há requests e limits configurados", prefixo, motivo)
}
