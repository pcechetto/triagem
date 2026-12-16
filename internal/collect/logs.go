package collect

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/evidence"
)

const maxLinhasErro = 20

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
			// Fato do container, não lacuna: não havia log a coletar.
			motivo := "sem status"
			if st != nil && st.State.Waiting != nil {
				motivo = st.State.Waiting.Reason
			}
			ex.obsLogs(nome, "nunca iniciou ("+motivo+"); sem logs")
			continue
		}
		c.buscarLog(ctx, pod, nome, false, ex)
		if st.LastTerminationState.Terminated != nil {
			c.buscarLog(ctx, pod, nome, true, ex)
		}
		omitirTrechoRepetido(ex.p.Logs, nome)
	}
}

// omitirTrechoRepetido tira do pacote o trecho atual quando ele repete o da
// execução anterior; o arquivo bruto continua íntegro.
func omitirTrechoRepetido(logs []evidence.Log, container string) {
	atual, anterior := -1, -1
	for i, l := range logs {
		if l.Container == container {
			if l.Previous {
				anterior = i
			} else {
				atual = i
			}
		}
	}
	if atual < 0 || anterior < 0 {
		return
	}
	a, b := logs[atual], logs[anterior]
	if len(a.Excerpt) != len(b.Excerpt) || len(a.ErrorLines) != len(b.ErrorLines) {
		return
	}
	for i := range a.Excerpt {
		if chaveRepeticao(a.Excerpt[i]) != chaveRepeticao(b.Excerpt[i]) {
			return
		}
	}
	logs[atual].Excerpt, logs[atual].ErrorLines, logs[atual].SameAsPrevious = []string{}, nil, true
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
		tipo, arquivo = "anterior", "logs/"+container+".previous.log"
	}

	dados, err := c.Logs(ctx, pod.Namespace, pod.Name, opts)
	if err != nil {
		// Ex.: 400 "previous terminated container not found" ou container em waiting.
		ex.p.Gap(evidence.GapLogUnavailable, "log %s do container %s indisponível: %v", tipo, container, err)
		return
	}
	if len(bytes.TrimSpace(dados)) == 0 {
		ex.obsLogs(container, "log "+tipo+" vazio")
		return
	}
	dados = MascararCredenciais(dados)
	ex.p.AddFile(arquivo, dados)

	linhas := dividirLinhas(dados)
	trecho, inicio := condensarFinal(linhas, c.LinhasTrecho)
	ex.p.Logs = append(ex.p.Logs, evidence.Log{
		Container:  container,
		Previous:   previous,
		File:       evidence.RawDir + "/" + arquivo,
		Bytes:      len(dados),
		Lines:      len(linhas),
		Excerpt:    trecho,
		ErrorLines: linhasDeErro(linhas[:inicio]),
	})
}

func dividirLinhas(dados []byte) []string {
	texto := strings.TrimRight(string(bytes.ToValidUTF8(dados, []byte("?"))), "\n")
	if texto == "" {
		return nil
	}
	return strings.Split(texto, "\n")
}

var (
	// Timestamp que o kubelet prefixa (Timestamps: true) e formatos comuns de app.
	reTimestampKubelet = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T[\d:.]+Z `)
	reTimestampApp     = regexp.MustCompile(`\d{4}[-/]\d{2}[-/]\d{2}[T ]\d{2}:\d{2}:\d{2}([.,]\d+)?Z?|\[\d{2}/\w{3}/\d{4}:[\d:]+ [+-]\d{4}\]`)
	reErro             = regexp.MustCompile(`(?i)\b(error|erro|fatal|panic|exception|caused by|traceback)\b`)
)

// chaveRepeticao ignora horários para que a mesma mensagem repetida conte como uma.
func chaveRepeticao(linha string) string {
	return reTimestampApp.ReplaceAllString(reTimestampKubelet.ReplaceAllString(linha, ""), "")
}

type linhaCondensada struct {
	texto  string
	n      int
	ultima int // índice da última ocorrência
}

// condensar agrupa linhas iguais (ignorando horários), mantendo a última
// ocorrência de cada uma, na ordem em que essas últimas ocorrências aparecem.
func condensar(linhas []string, base int) []linhaCondensada {
	idx := map[string]*linhaCondensada{}
	var todas []*linhaCondensada
	for i, l := range linhas {
		k := chaveRepeticao(l)
		lc := idx[k]
		if lc == nil {
			lc = &linhaCondensada{}
			idx[k] = lc
			todas = append(todas, lc)
		}
		lc.texto, lc.n, lc.ultima = l, lc.n+1, base+i
	}
	sort.SliceStable(todas, func(i, j int) bool { return todas[i].ultima < todas[j].ultima })
	out := make([]linhaCondensada, len(todas))
	for i, lc := range todas {
		out[i] = *lc
	}
	return out
}

func (l linhaCondensada) String() string {
	if l.n > 1 {
		return fmt.Sprintf("%s  [repetida %d vezes]", l.texto, l.n)
	}
	return l.texto
}

// condensarFinal devolve as últimas n linhas distintas do log e o índice da
// linha original a partir do qual elas começam (o que vem antes fica para linhasDeErro).
func condensarFinal(linhas []string, n int) ([]string, int) {
	if len(linhas) == 0 {
		return []string{}, 0
	}
	// Janela: cresce para trás até juntar n linhas distintas.
	inicio, distintas := len(linhas), map[string]bool{}
	for inicio > 0 && (n <= 0 || len(distintas) < n || distintas[chaveRepeticao(linhas[inicio-1])]) {
		inicio--
		distintas[chaveRepeticao(linhas[inicio])] = true
	}
	cs := condensar(linhas[inicio:], inicio)
	out := make([]string, len(cs))
	for i, lc := range cs {
		out[i] = lc.String()
	}
	return out, inicio
}

// linhasDeErro seleciona, antes do trecho final, linhas com padrão de erro
// (seleção textual, sem interpretação), condensadas e limitadas.
func linhasDeErro(linhas []string) []string {
	var sel []string
	var pos []int
	for i, l := range linhas {
		if reErro.MatchString(l) {
			sel, pos = append(sel, l), append(pos, i)
		}
	}
	cs := condensar(sel, 0)
	if len(cs) > maxLinhasErro {
		cs = cs[len(cs)-maxLinhasErro:]
	}
	out := make([]string, len(cs))
	for i, lc := range cs {
		out[i] = fmt.Sprintf("L%d: %s", pos[lc.ultima]+1, lc)
	}
	return out
}
