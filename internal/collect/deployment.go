package collect

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/pcechetto/triagem/internal/evidence"
)

const anotacaoRevisao = "deployment.kubernetes.io/revision"

// ColetarDeployment monta o pacote de um Deployment: status do rollout,
// ReplicaSets, eventos e um subpacote por pod problemático (até maxPods).
func (c *Coletor) ColetarDeployment(ctx context.Context, ns, nome string, maxPods int) (*evidence.Package, error) {
	return c.coletarDeployment(ctx, ns, nome, maxPods, "")
}

// podAntigo: nome de um pod que já não existe; seus eventos ainda são buscados por nome.
func (c *Coletor) coletarDeployment(ctx context.Context, ns, nome string, maxPods int, podAntigo string) (*evidence.Package, error) {
	d, err := c.CS.AppsV1().Deployments(ns).Get(ctx, nome, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("deployment %s/%s não encontrado (confira namespace e contexto)", ns, nome)
		}
		return nil, fmt.Errorf("lendo deployment %s/%s: %w", ns, nome, err)
	}

	ex := c.novaExecucao("deploy", ns+"/"+nome)
	ex.p.Parameters.MaxPods = maxPods
	p := ex.p
	r := &evidence.Deployment{
		Namespace:   d.Namespace,
		Name:        d.Name,
		UID:         string(d.UID),
		Revision:    d.Annotations[anotacaoRevisao],
		Strategy:    string(d.Spec.Strategy.Type),
		CreatedAt:   d.CreationTimestamp.Time.UTC(),
		Desired:     1,
		Ready:       d.Status.ReadyReplicas,
		Updated:     d.Status.UpdatedReplicas,
		Available:   d.Status.AvailableReplicas,
		Unavailable: d.Status.UnavailableReplicas,
	}
	if d.Spec.Replicas != nil {
		r.Desired = *d.Spec.Replicas
	}
	for _, cnd := range d.Status.Conditions {
		r.Conditions = append(r.Conditions, evidence.Condition{
			Type: string(cnd.Type), Status: string(cnd.Status),
			Reason: cnd.Reason, Message: cnd.Message,
			LastTransition: utc(cnd.LastTransitionTime.Time),
		})
	}
	p.Deployment = r

	if dados, err := DeploymentYAML(d); err == nil {
		p.AddFile("deployment.yaml", dados)
	} else {
		p.Gap(evidence.GapRawManifestFailed, "deployment.yaml não gerado: %v", err)
	}
	if evs, err := c.eventosPorUID(ctx, ns, d.UID); err == nil {
		ex.adicionarEventos(evs)
	} else {
		p.Gap(evidence.GapEventsNotListed, "eventos do deployment não listados: %v", err)
	}

	seletor, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	if err != nil {
		p.Gap(evidence.GapInvalidSelector, "selector do deployment inválido: %v", err)
		ex.finalizar()
		return p, nil
	}
	opcoes := metav1.ListOptions{LabelSelector: seletor.String()}

	// ReplicaSets: filtra pelo controller owner, não só pelo label (outro
	// controlador poderia usar labels iguais).
	donos := map[types.UID]bool{}
	if lista, err := c.CS.AppsV1().ReplicaSets(ns).List(ctx, opcoes); err != nil {
		p.Gap(evidence.GapReplicaSetsNotListed, "ReplicaSets não listados: %v", err)
	} else {
		for i := range lista.Items {
			rs := &lista.Items[i]
			if !metav1.IsControlledBy(rs, d) {
				continue
			}
			donos[rs.UID] = true
			r.ReplicaSets = append(r.ReplicaSets, resumirRS(rs, r.Revision))
			if evs, err := c.eventosPorUID(ctx, ns, rs.UID); err == nil {
				ex.adicionarEventos(evs)
			} else {
				p.Gap(evidence.GapEventsNotListed, "eventos do ReplicaSet %s não listados: %v", rs.Name, err)
			}
		}
		sort.SliceStable(r.ReplicaSets, func(i, j int) bool {
			a, _ := strconv.Atoi(r.ReplicaSets[i].Revision)
			b, _ := strconv.Atoi(r.ReplicaSets[j].Revision)
			return a > b
		})
	}

	if lista, err := c.CS.CoreV1().Pods(ns).List(ctx, opcoes); err != nil {
		p.Gap(evidence.GapPodsNotListed, "pods do deployment não listados: %v", err)
	} else {
		var pods []corev1.Pod
		for _, pod := range lista.Items {
			if ref := metav1.GetControllerOf(&pod); ref != nil && donos[ref.UID] {
				pods = append(pods, pod)
			}
		}
		r.PodsTotal = len(pods)
		escolhidos, criterio := escolherPods(pods, maxPods)
		r.PodSelection = criterio
		r.SelectedPods = podsDoNo(escolhidos, 0)
		for _, pod := range escolhidos {
			sp, err := c.ColetarPod(ctx, ns, pod.Name)
			if err != nil {
				p.Gap(evidence.GapPodNotCollected, "pod %s não coletado: %v", pod.Name, err)
				continue
			}
			p.AddSubpackage("pods/"+pod.Name, sp)
		}
	}

	if podAntigo != "" {
		if evs, err := c.eventosPorNome(ctx, ns, "Pod", podAntigo); err == nil {
			ex.adicionarEventos(evs)
			if len(evs) == 0 {
				p.Gap(evidence.GapEventsExpired, "nenhum evento restante do pod %s (eventos expiram, padrão 1h)", podAntigo)
			}
		} else {
			p.Gap(evidence.GapEventsNotListed, "eventos do pod %s não listados: %v", podAntigo, err)
		}
	}

	ex.finalizar()
	// Sobe para o topo os fatos de container e de log dos pods coletados: quem lê
	// só o resumo do deployment (pessoa ou IA) não pode perder o OOMKilled do pod.
	for _, sp := range p.Subpackages {
		for _, f := range sp.Package.KeyFacts {
			if f.Category == "container" || f.Category == "log" {
				f.Text = "pod " + sp.Package.Pod.Name + ": " + f.Text
				p.KeyFacts = append(p.KeyFacts, f)
			}
		}
	}
	return p, nil
}

func resumirRS(rs *appsv1.ReplicaSet, revisaoAtual string) evidence.ReplicaSetSummary {
	r := evidence.ReplicaSetSummary{
		Name:      rs.Name,
		Revision:  rs.Annotations[anotacaoRevisao],
		Ready:     rs.Status.ReadyReplicas,
		CreatedAt: rs.CreationTimestamp.Time.UTC(),
		Images:    []string{},
	}
	r.Current = r.Revision != "" && r.Revision == revisaoAtual
	if rs.Spec.Replicas != nil {
		r.Desired = *rs.Spec.Replicas
	}
	for _, ct := range rs.Spec.Template.Spec.Containers {
		r.Images = append(r.Images, ct.Name+"="+ct.Image)
	}
	return r
}

// gravidade ordena pods para coleta: 3 Pending ou container em waiting,
// 2 não pronto, 1 com restarts, 0 saudável.
func gravidade(pod corev1.Pod) (int, int32) {
	var restarts int32
	waiting := false
	for _, st := range pod.Status.ContainerStatuses {
		restarts += st.RestartCount
		if st.State.Waiting != nil {
			waiting = true
		}
	}
	switch {
	case pod.Status.Phase == corev1.PodPending || waiting:
		return 3, restarts
	case !podPronto(pod):
		return 2, restarts
	case restarts > 0:
		return 1, restarts
	}
	return 0, restarts
}

func podPronto(pod corev1.Pod) bool {
	for _, cnd := range pod.Status.Conditions {
		if cnd.Type == corev1.PodReady {
			return cnd.Status == corev1.ConditionTrue
		}
	}
	return false
}

// escolherPods devolve os pods problemáticos (até max) ou, se não houver, um de referência.
func escolherPods(pods []corev1.Pod, max int) ([]corev1.Pod, string) {
	if len(pods) == 0 {
		return nil, "nenhum pod encontrado para o deployment"
	}
	type item struct {
		pod      corev1.Pod
		g        int
		restarts int32
	}
	var probl []item
	for _, pod := range pods {
		if g, r := gravidade(pod); g > 0 {
			probl = append(probl, item{pod, g, r})
		}
	}
	if len(probl) == 0 {
		ref := pods[0]
		for _, pod := range pods[1:] {
			if pod.Name < ref.Name {
				ref = pod
			}
		}
		return []corev1.Pod{ref}, fmt.Sprintf("nenhum pod problemático entre %d; 1 coletado como referência", len(pods))
	}
	sort.SliceStable(probl, func(i, j int) bool {
		if probl[i].g != probl[j].g {
			return probl[i].g > probl[j].g
		}
		if probl[i].restarts != probl[j].restarts {
			return probl[i].restarts > probl[j].restarts
		}
		return probl[i].pod.Name < probl[j].pod.Name
	})
	criterio := fmt.Sprintf("pods problemáticos (não prontos, com restarts ou Pending): %d de %d", len(probl), len(pods))
	if max > 0 && len(probl) > max {
		criterio += fmt.Sprintf("; coletados os %d mais graves (--max-pods)", max)
		probl = probl[:max]
	}
	out := make([]corev1.Pod, len(probl))
	for i, it := range probl {
		out[i] = it.pod
	}
	return out, criterio
}
