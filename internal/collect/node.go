package collect

import (
	"context"
	"fmt"
	"math"
	"sort"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	resourcehelper "k8s.io/component-helpers/resource"

	"github.com/pcechetto/triagem/internal/evidencia"
)

// ColetarNo monta o pacote de um nó.
func (c *Coletor) ColetarNo(ctx context.Context, nome string) (*evidencia.Pacote, error) {
	ex := &execucao{p: evidencia.NovoPacote("node", nome, c.Agora())}
	if err := c.coletarNo(ctx, nome, ex); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("nó %s não encontrado (confira o nome e o contexto)", nome)
		}
		return nil, fmt.Errorf("lendo nó %s: %w", nome, err)
	}
	ex.finalizar()
	return ex.p, nil
}

// coletarNo preenche p.No. Só retorna erro se o objeto Node não puder ser lido.
func (c *Coletor) coletarNo(ctx context.Context, nome string, ex *execucao) error {
	node, err := c.CS.CoreV1().Nodes().Get(ctx, nome, metav1.GetOptions{})
	if err != nil {
		return err
	}
	p := ex.p
	r := &evidencia.No{
		Nome:          node.Name,
		Unschedulable: node.Spec.Unschedulable,
		Capacidade:    recursos(node.Status.Capacity),
		Alocavel:      recursos(node.Status.Allocatable),
	}
	for _, cnd := range node.Status.Conditions {
		r.Condicoes = append(r.Condicoes, evidencia.Condicao{
			Tipo: string(cnd.Type), Status: string(cnd.Status),
			Reason: cnd.Reason, Message: cnd.Message,
			UltimaTransicao: utc(cnd.LastTransitionTime.Time),
		})
	}
	for _, t := range node.Spec.Taints {
		s := t.Key
		if t.Value != "" {
			s += "=" + t.Value
		}
		r.Taints = append(r.Taints, s+":"+string(t.Effect))
	}
	p.No = r

	if dados, err := NoYAML(node); err == nil {
		p.AdicionarArquivo("no.yaml", dados)
	} else {
		p.Lacuna("no.yaml não gerado: %v", err)
	}

	lista, err := c.CS.CoreV1().Pods(metav1.NamespaceAll).List(ctx, metav1.ListOptions{
		FieldSelector: fields.OneTermEqualSelector("spec.nodeName", nome).String(),
	})
	if err != nil {
		p.Lacuna("pods do nó %s não listados: %v", nome, err)
	} else {
		var pods []corev1.Pod
		for _, pod := range lista.Items {
			if pod.Spec.NodeName == nome { // o fake ignora field selector
				pods = append(pods, pod)
			}
		}
		r.Alocacao = alocacao(node.Status.Allocatable, pods)
		r.Pods = podsDoNo(pods, c.MaxPodsNo)
	}

	if evs, err := c.eventosDoNo(ctx, nome); err == nil {
		ex.adicionarEventos(evs)
	} else {
		p.Lacuna("eventos do nó %s não listados: %v", nome, err)
	}

	if m, err := c.MetricasNo(ctx, nome); err == nil {
		r.Metricas = m
	} else {
		lacunaMetricas(p, "Node/"+nome, err)
	}
	return nil
}

func terminado(pod corev1.Pod) bool {
	return pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed
}

// alocacao soma requests e limits dos pods não terminados, como o
// "kubectl describe node". É essa soma de requests, e não o uso real, que o
// scheduler compara com o allocatable.
func alocacao(alocavel corev1.ResourceList, pods []corev1.Pod) []evidencia.Alocacao {
	req, lim := corev1.ResourceList{}, corev1.ResourceList{}
	ativos := 0
	for i := range pods {
		if terminado(pods[i]) {
			continue
		}
		ativos++
		somar(req, resourcehelper.PodRequests(&pods[i], resourcehelper.PodResourcesOptions{}))
		somar(lim, resourcehelper.PodLimits(&pods[i], resourcehelper.PodResourcesOptions{}))
	}

	var out []evidencia.Alocacao
	for _, nome := range []corev1.ResourceName{corev1.ResourceCPU, corev1.ResourceMemory, corev1.ResourceEphemeralStorage, corev1.ResourcePods} {
		total, ok := alocavel[nome]
		if !ok {
			continue
		}
		a := evidencia.Alocacao{Recurso: string(nome), Alocavel: total.String()}
		if nome == corev1.ResourcePods {
			q := resource.NewQuantity(int64(ativos), resource.DecimalSI)
			a.Requests, a.PctRequests = q.String(), pct(*q, total)
		} else {
			rq, lm := req[nome], lim[nome]
			a.Requests, a.PctRequests = rq.String(), pct(rq, total)
			a.Limits, a.PctLimits = lm.String(), pct(lm, total)
		}
		out = append(out, a)
	}
	return out
}

func somar(dst, src corev1.ResourceList) {
	for k, v := range src {
		atual := dst[k]
		atual.Add(v)
		dst[k] = atual
	}
}

func pct(v, total resource.Quantity) float64 {
	t := total.AsApproximateFloat64()
	if t == 0 {
		return 0
	}
	return math.Round(v.AsApproximateFloat64()/t*1000) / 10
}

func podsDoNo(pods []corev1.Pod, max int) []evidencia.PodDoNo {
	out := make([]evidencia.PodDoNo, 0, len(pods))
	for _, pod := range pods {
		var restarts int32
		prontos := 0
		var reason string
		var maisRecente metav1.Time
		todos := append(append([]corev1.ContainerStatus{}, pod.Status.InitContainerStatuses...), pod.Status.ContainerStatuses...)
		for _, st := range todos {
			restarts += st.RestartCount
			if t := st.LastTerminationState.Terminated; t != nil && !t.FinishedAt.Before(&maisRecente) {
				maisRecente, reason = t.FinishedAt, t.Reason
			}
		}
		for _, st := range pod.Status.ContainerStatuses {
			if st.Ready {
				prontos++
			}
			if reason == "" && st.State.Waiting != nil {
				reason = st.State.Waiting.Reason
			}
		}
		out = append(out, evidencia.PodDoNo{
			Namespace: pod.Namespace, Nome: pod.Name, Fase: string(pod.Status.Phase),
			Prontos:  fmt.Sprintf("%d/%d", prontos, len(pod.Spec.Containers)),
			Restarts: restarts, ReasonRecente: reason,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Restarts != out[j].Restarts {
			return out[i].Restarts > out[j].Restarts
		}
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].Nome < out[j].Nome
	})
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	return out
}
