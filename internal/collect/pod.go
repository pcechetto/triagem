package collect

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/pcechetto/triagem/internal/evidencia"
)

// ColetarPod monta o pacote de um pod. Só retorna erro quando o próprio pod não
// pode ser lido; qualquer outra falha vira lacuna no pacote.
func (c *Coletor) ColetarPod(ctx context.Context, ns, nome string) (*evidencia.Pacote, error) {
	pod, err := c.CS.CoreV1().Pods(ns).Get(ctx, nome, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("pod %s/%s não encontrado (confira namespace e contexto)", ns, nome)
		}
		return nil, fmt.Errorf("lendo pod %s/%s: %w", ns, nome, err)
	}

	ex := &execucao{p: evidencia.NovoPacote("pod", ns+"/"+nome, c.Agora())}
	p := ex.p
	p.Pod = resumirPod(pod)

	if dados, err := PodYAML(pod); err == nil {
		p.AdicionarArquivo("pod.yaml", dados)
	} else {
		p.Lacuna("pod.yaml não gerado: %v", err)
	}

	if evs, err := c.eventosPorUID(ctx, ns, pod.UID); err == nil {
		ex.adicionarEventos(evs)
	} else {
		p.Lacuna("eventos do pod não listados: %v", err)
	}

	c.coletarOwners(ctx, pod, ex)
	c.coletarLogs(ctx, pod, ex)

	if m, err := c.MetricasPod(ctx, ns, nome); err == nil {
		p.Pod.Metricas = m
	} else {
		lacunaMetricas(p, "Pod/"+nome, err)
	}

	if pod.Spec.NodeName == "" {
		p.Lacuna("pod não agendado em nenhum nó (spec.nodeName vazio); sem dados de nó")
	} else if err := c.coletarNo(ctx, pod.Spec.NodeName, ex); err != nil {
		p.Lacuna("nó %s não lido: %v", pod.Spec.NodeName, err)
	}

	ex.finalizar()
	return p, nil
}

// coletarOwners segue a cadeia de controladores Pod -> ReplicaSet -> Deployment.
// Para outros donos (StatefulSet, DaemonSet, Job) registra só a referência, pois o
// RBAC não concede leitura deles.
func (c *Coletor) coletarOwners(ctx context.Context, pod *corev1.Pod, ex *execucao) {
	ref := metav1.GetControllerOf(pod)
	if ref == nil {
		return
	}
	p := ex.p
	if ref.Kind != "ReplicaSet" {
		p.Pod.Owners = append(p.Pod.Owners, evidencia.Owner{Tipo: ref.Kind, Nome: ref.Name})
		return
	}

	rs, err := c.CS.AppsV1().ReplicaSets(pod.Namespace).Get(ctx, ref.Name, metav1.GetOptions{})
	if err != nil {
		p.Pod.Owners = append(p.Pod.Owners, evidencia.Owner{Tipo: ref.Kind, Nome: ref.Name})
		p.Lacuna("ReplicaSet %s não lido: %v", ref.Name, err)
		return
	}
	desejadas := int32(1)
	if rs.Spec.Replicas != nil {
		desejadas = *rs.Spec.Replicas
	}
	p.Pod.Owners = append(p.Pod.Owners, evidencia.Owner{
		Tipo: "ReplicaSet", Nome: rs.Name,
		Detalhe: fmt.Sprintf("réplicas prontas %d/%d", rs.Status.ReadyReplicas, desejadas),
	})
	// Eventos do ReplicaSet mostram, por exemplo, FailedCreate por quota.
	if evs, err := c.eventosPorUID(ctx, pod.Namespace, rs.UID); err == nil {
		ex.adicionarEventos(evs)
	} else {
		p.Lacuna("eventos do ReplicaSet %s não listados: %v", rs.Name, err)
	}

	dref := metav1.GetControllerOf(rs)
	if dref == nil {
		return
	}
	if dref.Kind != "Deployment" {
		p.Pod.Owners = append(p.Pod.Owners, evidencia.Owner{Tipo: dref.Kind, Nome: dref.Name})
		return
	}
	d, err := c.CS.AppsV1().Deployments(pod.Namespace).Get(ctx, dref.Name, metav1.GetOptions{})
	if err != nil {
		p.Pod.Owners = append(p.Pod.Owners, evidencia.Owner{Tipo: dref.Kind, Nome: dref.Name})
		p.Lacuna("Deployment %s não lido: %v", dref.Name, err)
		return
	}
	desejadas = 1
	if d.Spec.Replicas != nil {
		desejadas = *d.Spec.Replicas
	}
	p.Pod.Owners = append(p.Pod.Owners, evidencia.Owner{
		Tipo: "Deployment", Nome: d.Name,
		Detalhe: fmt.Sprintf("réplicas prontas %d/%d, atualizadas %d", d.Status.ReadyReplicas, desejadas, d.Status.UpdatedReplicas),
	})
}

func resumirPod(pod *corev1.Pod) *evidencia.Pod {
	r := &evidencia.Pod{
		Namespace: pod.Namespace,
		Nome:      pod.Name,
		UID:       string(pod.UID),
		Fase:      string(pod.Status.Phase),
		Reason:    pod.Status.Reason,
		Message:   pod.Status.Message,
		NomeNo:    pod.Spec.NodeName,
		QoS:       string(pod.Status.QOSClass),
		CriadoEm:  pod.CreationTimestamp.Time.UTC(),
	}
	for _, cnd := range pod.Status.Conditions {
		r.Condicoes = append(r.Condicoes, evidencia.Condicao{
			Tipo: string(cnd.Type), Status: string(cnd.Status),
			Reason: cnd.Reason, Message: cnd.Message,
			UltimaTransicao: utc(cnd.LastTransitionTime.Time),
		})
	}

	status := map[string]*corev1.ContainerStatus{}
	for i := range pod.Status.InitContainerStatuses {
		status[pod.Status.InitContainerStatuses[i].Name] = &pod.Status.InitContainerStatuses[i]
	}
	for i := range pod.Status.ContainerStatuses {
		status[pod.Status.ContainerStatuses[i].Name] = &pod.Status.ContainerStatuses[i]
	}
	for _, ct := range pod.Spec.InitContainers {
		r.Containers = append(r.Containers, resumirContainer(ct, status[ct.Name], true))
	}
	prontos := 0
	for _, ct := range pod.Spec.Containers {
		rc := resumirContainer(ct, status[ct.Name], false)
		if rc.Ready {
			prontos++
		}
		r.Containers = append(r.Containers, rc)
	}
	r.Prontos = fmt.Sprintf("%d/%d", prontos, len(pod.Spec.Containers))
	return r
}

func resumirContainer(ct corev1.Container, st *corev1.ContainerStatus, init bool) evidencia.Container {
	c := evidencia.Container{
		Nome:     ct.Name,
		Init:     init,
		Imagem:   ct.Image,
		Requests: recursos(ct.Resources.Requests),
		Limits:   recursos(ct.Resources.Limits),
	}
	if st == nil {
		c.Estado = evidencia.Estado{Tipo: "sem-status"}
		return c
	}
	c.Ready = st.Ready
	c.RestartCount = st.RestartCount
	c.Estado = estadoDe(st.State)
	if t := st.LastTerminationState.Terminated; t != nil {
		c.UltimoTermino = terminoDe(t)
	}
	return c
}

func estadoDe(s corev1.ContainerState) evidencia.Estado {
	switch {
	case s.Running != nil:
		return evidencia.Estado{Tipo: "running", IniciadoEm: utc(s.Running.StartedAt.Time)}
	case s.Waiting != nil:
		return evidencia.Estado{Tipo: "waiting", Reason: s.Waiting.Reason, Message: s.Waiting.Message}
	case s.Terminated != nil:
		t := terminoDe(s.Terminated)
		return evidencia.Estado{Tipo: "terminated", Reason: t.Reason, Message: t.Message, Termino: t}
	}
	return evidencia.Estado{Tipo: "sem-status"}
}

func terminoDe(t *corev1.ContainerStateTerminated) *evidencia.Termino {
	return &evidencia.Termino{
		Reason:       t.Reason,
		Message:      t.Message,
		ExitCode:     t.ExitCode,
		Signal:       t.Signal,
		IniciadoEm:   utc(t.StartedAt.Time),
		FinalizadoEm: utc(t.FinishedAt.Time),
	}
}

func recursos(l corev1.ResourceList) map[string]string {
	if len(l) == 0 {
		return nil
	}
	m := make(map[string]string, len(l))
	for k, v := range l {
		m[string(k)] = v.String()
	}
	return m
}
