package collect

import (
	"bytes"
	"context"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/evidencia"
)

func logsViaAPI(cs kubernetes.Interface) FonteLogs {
	return func(ctx context.Context, ns, pod string, opts *corev1.PodLogOptions) ([]byte, error) {
		return cs.CoreV1().Pods(ns).GetLogs(pod, opts).DoRaw(ctx)
	}
}

// coletarLogs busca, por container, o log atual e o da execução anterior
// (previous). Logs vêm do kubelet via subrecurso pods/log.
func (c *Coletor) coletarLogs(ctx context.Context, pod *corev1.Pod, ex *execucao) {
	status := map[string]*corev1.ContainerStatus{}
	for i := range pod.Status.InitContainerStatuses {
		status[pod.Status.InitContainerStatuses[i].Name] = &pod.Status.InitContainerStatuses[i]
	}
	for i := range pod.Status.ContainerStatuses {
		status[pod.Status.ContainerStatuses[i].Name] = &pod.Status.ContainerStatuses[i]
	}

	var nomes []string
	for _, ct := range pod.Spec.InitContainers {
		nomes = append(nomes, ct.Name)
	}
	for _, ct := range pod.Spec.Containers {
		nomes = append(nomes, ct.Name)
	}

	for _, nome := range nomes {
		st := status[nome]
		if nuncaIniciou(st) {
			motivo := "sem status"
			if st != nil && st.State.Waiting != nil {
				motivo = st.State.Waiting.Reason
			}
			ex.p.Lacuna("container %s nunca iniciou (%s); sem logs", nome, motivo)
			continue
		}
		c.buscarLog(ctx, pod, nome, false, ex)
		if st.LastTerminationState.Terminated != nil {
			c.buscarLog(ctx, pod, nome, true, ex)
		}
	}
}

func nuncaIniciou(st *corev1.ContainerStatus) bool {
	if st == nil {
		return true
	}
	return st.State.Waiting != nil && st.RestartCount == 0 && st.LastTerminationState.Terminated == nil
}

func (c *Coletor) buscarLog(ctx context.Context, pod *corev1.Pod, container string, previous bool, ex *execucao) {
	opts := &corev1.PodLogOptions{
		Container:  container,
		Previous:   previous,
		Timestamps: true,
		TailLines:  ptr(c.TailLinhas),
		LimitBytes: ptr(c.LimiteBytes),
	}
	tipo, arquivo := "atual", "logs/"+container+".log"
	if previous {
		tipo, arquivo = "anterior (previous)", "logs/"+container+".previous.log"
	}

	dados, err := c.Logs(ctx, pod.Namespace, pod.Name, opts)
	if err != nil {
		// Ex.: 400 "previous terminated container not found" ou container em waiting.
		ex.p.Lacuna("log %s do container %s indisponível: %v", tipo, container, err)
		return
	}
	ex.p.AdicionarArquivo(arquivo, dados)
	ex.p.Logs = append(ex.p.Logs, evidencia.Log{
		Container: container,
		Previous:  previous,
		Arquivo:   "bruto/" + arquivo,
		Bytes:     len(dados),
		Trecho:    ultimasLinhas(dados, c.LinhasTrecho),
	})
}

func ultimasLinhas(dados []byte, n int) []string {
	texto := strings.TrimRight(string(bytes.ToValidUTF8(dados, []byte("?"))), "\n")
	if texto == "" {
		return []string{}
	}
	linhas := strings.Split(texto, "\n")
	if n > 0 && len(linhas) > n {
		linhas = linhas[len(linhas)-n:]
	}
	return linhas
}
