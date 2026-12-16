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

// Eventos de nó que entram no pacote de um pod: ciclo de vida e pressão. Os de
// rotina (NodeHasSufficientMemory, RegisteredNode, NodeAllocatableEnforced...)
// só confirmam estado normal e ficam só no pacote do nó.
var eventosNoRelevantesParaPod = map[string]bool{
	"Starting": true, "Rebooted": true, "NodeNotReady": true, "NodeReady": true,
	"NodeNotSchedulable": true, "EvictionThresholdMet": true, "SystemOOM": true,
	"NodeHasInsufficientMemory": true, "NodeHasDiskPressure": true, "NodeHasInsufficientPID": true,
	"ContainerGCFailed": true, "ImageGCFailed": true, "FreeDiskSpaceFailed": true,
}

// ColetarNo monta o pacote de um nó.
func (c *Coletor) ColetarNo(ctx context.Context, nome string) (*evidencia.Pacote, error) {
	ex := c.novaExecucao("node", nome)
	if err := c.coletarNo(ctx, nome, "", ex); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("nó %s não encontrado (confira o nome e o contexto)", nome)
		}
		return nil, fmt.Errorf("lendo nó %s: %w", nome, err)
	}
	ex.finalizar()
	return ex.p, nil
}

// coletarNo preenche p.No. nsDoPod vazio = pacote do próprio nó (completo); com
// namespace = nó visto a partir de um pod desse namespace (reduzido ao que
// ajuda a entender o pod). Só retorna erro se o Node não puder ser lido.
func (c *Coletor) coletarNo(ctx context.Context, nome, nsDoPod string, ex *execucao) error {
	node, err := c.CS.CoreV1().Nodes().Get(ctx, nome, metav1.GetOptions{})
	if err != nil {
		return err
	}
	p := ex.p
	ni := node.Status.NodeInfo
	r := &evidencia.No{
		Nome:          node.Name,
		Unschedulable: node.Spec.Unschedulable,
		Capacidade:    recursos(node.Status.Capacity),
		Alocavel:      recursos(node.Status.Allocatable),
		Info: &evidencia.NodeInfo{
			Kernel: ni.KernelVersion, OS: ni.OSImage, Kubelet: ni.KubeletVersion,
			Runtime: ni.ContainerRuntimeVersion, Arquitetura: ni.Architecture,
		},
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

	if nsDoPod == "" {
		if dados, err := NoYAML(node); err == nil {
			p.AdicionarArquivo("node.yaml", dados)
		} else {
			p.Lacuna(evidencia.LacunaRawManifestFailed, "node.yaml não gerado: %v", err)
		}
	}

	lista, err := c.CS.CoreV1().Pods(metav1.NamespaceAll).List(ctx, metav1.ListOptions{
		FieldSelector: fields.OneTermEqualSelector("spec.nodeName", nome).String(),
	})
	if err != nil {
		p.Lacuna(evidencia.LacunaPodsNotListed, "pods do nó %s não listados: %v", nome, err)
	} else {
		var pods []corev1.Pod
		for _, pod := range lista.Items {
			if pod.Spec.NodeName == nome { // o fake ignora field selector
				pods = append(pods, pod)
			}
		}
		r.Alocacao = alocacao(node.Status.Allocatable, pods)
		todos := podsDoNo(pods, 0)
		if nsDoPod == "" {
			r.Pods = todos
		} else {
			r.Pods, r.CriterioPods = selecionarPodsDoNo(todos, nsDoPod, c.MaxPodsNo)
			r.PodsOmitidos = len(todos) - len(r.Pods)
		}
	}

	if evs, err := c.eventosDoNo(ctx, nome); err == nil {
		if nsDoPod != "" {
			var rel []corev1.Event
			for _, ev := range evs {
				if ev.Type == corev1.EventTypeWarning || eventosNoRelevantesParaPod[ev.Reason] {
					rel = append(rel, ev)
				}
			}
			evs = rel
		}
		ex.adicionarEventos(evs)
	} else {
		p.Lacuna(evidencia.LacunaEventsNotListed, "eventos do nó %s não listados: %v", nome, err)
	}

	if m, err := c.MetricasNo(ctx, nome); err == nil {
		r.Metricas = m
	} else {
		lacunaMetricas(p, "Node/"+nome, err)
	}
	return nil
}

// selecionarPodsDoNo mantém, no pacote de um pod: os do mesmo namespace, os de
// qualquer namespace com restarts ou não prontos, e os max maiores em request
// de memória (vizinhos que mais reservam). O resto vira contagem.
func selecionarPodsDoNo(todos []evidencia.PodDoNo, ns string, max int) ([]evidencia.PodDoNo, string) {
	manter := map[int]bool{}
	for i, pd := range todos {
		if pd.Namespace == ns || pd.Restarts > 0 || (pd.Fase == "Running" && prontosIncompletos(pd.Prontos)) {
			manter[i] = true
		}
	}
	idx := make([]int, len(todos))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		qa, _ := resource.ParseQuantity(vazio(todos[idx[a]].ReqMemoria, "0"))
		qb, _ := resource.ParseQuantity(vazio(todos[idx[b]].ReqMemoria, "0"))
		return qa.Cmp(qb) > 0
	})
	for n, i := range idx {
		if n >= max {
			break
		}
		manter[i] = true
	}
	var out []evidencia.PodDoNo
	for i, pd := range todos {
		if manter[i] {
			out = append(out, pd)
		}
	}
	return out, fmt.Sprintf("pods do namespace %s, pods com restarts ou não prontos e os %d maiores em request de memória", ns, max)
}

func prontosIncompletos(prontos string) bool {
	var a, b int
	if _, err := fmt.Sscanf(prontos, "%d/%d", &a, &b); err != nil {
		return false
	}
	return a < b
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
		pd := evidencia.PodDoNo{
			Namespace: pod.Namespace, Nome: pod.Name, Fase: string(pod.Status.Phase),
			Prontos:  fmt.Sprintf("%d/%d", prontos, len(pod.Spec.Containers)),
			Restarts: restarts, ReasonRecente: reason,
		}
		if q, ok := resourcehelper.PodRequests(&pod, resourcehelper.PodResourcesOptions{})[corev1.ResourceMemory]; ok {
			pd.ReqMemoria = q.String()
		}
		out = append(out, pd)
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
