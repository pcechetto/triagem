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

const maxErrorLines = 20

func logsViaAPI(cs kubernetes.Interface) LogSource {
	return func(ctx context.Context, ns, pod string, opts *corev1.PodLogOptions) ([]byte, error) {
		return cs.CoreV1().Pods(ns).GetLogs(pod, opts).DoRaw(ctx)
	}
}

// collectLogs busca, por container, o log atual e o da execução anterior
// (previous). Logs vêm do kubelet via subrecurso pods/log.
func (c *Collector) collectLogs(ctx context.Context, pod *corev1.Pod, run *collectRun) {
	status := map[string]*corev1.ContainerStatus{}
	for i := range pod.Status.InitContainerStatuses {
		status[pod.Status.InitContainerStatuses[i].Name] = &pod.Status.InitContainerStatuses[i]
	}
	for i := range pod.Status.ContainerStatuses {
		status[pod.Status.ContainerStatuses[i].Name] = &pod.Status.ContainerStatuses[i]
	}
	var names []string
	for _, ct := range pod.Spec.InitContainers {
		names = append(names, ct.Name)
	}
	for _, ct := range pod.Spec.Containers {
		names = append(names, ct.Name)
	}

	for _, name := range names {
		st := status[name]
		if neverStarted(st) {
			// Fato do container, não lacuna: não havia log a coletar.
			cause := run.msg.T("no status")
			if st != nil && st.State.Waiting != nil {
				cause = st.State.Waiting.Reason
			}
			run.addLogNote(name, run.msg.Tf("never started (%s); no logs", cause))
			continue
		}
		c.fetchLog(ctx, pod, name, false, run)
		if st.LastTerminationState.Terminated != nil {
			c.fetchLog(ctx, pod, name, true, run)
		}
		omitRepeatedExcerpt(run.p.Logs, name)
	}
}

// omitRepeatedExcerpt tira do pacote o trecho atual quando ele repete o da
// execução anterior; o arquivo bruto continua íntegro.
func omitRepeatedExcerpt(logs []evidence.Log, container string) {
	current, previous := -1, -1
	for i, l := range logs {
		if l.Container == container {
			if l.Previous {
				previous = i
			} else {
				current = i
			}
		}
	}
	if current < 0 || previous < 0 {
		return
	}
	a, b := logs[current], logs[previous]
	if len(a.Excerpt) != len(b.Excerpt) || len(a.ErrorLines) != len(b.ErrorLines) {
		return
	}
	for i := range a.Excerpt {
		if repeatKey(a.Excerpt[i]) != repeatKey(b.Excerpt[i]) {
			return
		}
	}
	logs[current].Excerpt, logs[current].ErrorLines, logs[current].SameAsPrevious = []string{}, nil, true
}

func neverStarted(st *corev1.ContainerStatus) bool {
	if st == nil {
		return true
	}
	return st.State.Waiting != nil && st.RestartCount == 0 && st.LastTerminationState.Terminated == nil
}

func (c *Collector) fetchLog(ctx context.Context, pod *corev1.Pod, container string, previous bool, run *collectRun) {
	opts := &corev1.PodLogOptions{
		Container:  container,
		Previous:   previous,
		Timestamps: true,
		TailLines:  ptr(c.TailLines),
		LimitBytes: ptr(c.LogByteLimit),
	}
	file := "logs/" + container + ".log"
	if previous {
		file = "logs/" + container + ".previous.log"
	}

	data, err := c.Logs(ctx, pod.Namespace, pod.Name, opts)
	if err != nil {
		// Ex.: 400 "previous terminated container not found" ou container em waiting.
		text := run.msg.Tf("current log of container %s unavailable: %v", container, err)
		if previous {
			text = run.msg.Tf("previous log of container %s unavailable: %v", container, err)
		}
		run.p.Gap(evidence.GapLogUnavailable, text)
		return
	}
	if len(bytes.TrimSpace(data)) == 0 {
		note := run.msg.T("current log empty")
		if previous {
			note = run.msg.T("previous log empty")
		}
		run.addLogNote(container, note)
		return
	}
	data = MaskCredentials(data)
	run.p.AddFile(file, data)

	lines := splitLines(data)
	excerpt, start := condenseTail(lines, c.ExcerptLines)
	run.p.Logs = append(run.p.Logs, evidence.Log{
		Container:  container,
		Previous:   previous,
		File:       evidence.RawDir + "/" + file,
		Bytes:      len(data),
		Lines:      len(lines),
		Excerpt:    excerpt,
		ErrorLines: errorLines(lines[:start]),
	})
}

func splitLines(data []byte) []string {
	text := strings.TrimRight(string(bytes.ToValidUTF8(data, []byte("?"))), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

var (
	// Timestamp que o kubelet prefixa (Timestamps: true) e formatos comuns de app.
	reTimestampKubelet = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T[\d:.]+Z `)
	reTimestampApp     = regexp.MustCompile(`\d{4}[-/]\d{2}[-/]\d{2}[T ]\d{2}:\d{2}:\d{2}([.,]\d+)?Z?|\[\d{2}/\w{3}/\d{4}:[\d:]+ [+-]\d{4}\]`)
	reError            = regexp.MustCompile(`(?i)\b(error|erro|fatal|panic|exception|caused by|traceback)\b`)
)

// repeatKey ignora horários para que a mesma mensagem repetida conte como uma.
func repeatKey(line string) string {
	return reTimestampApp.ReplaceAllString(reTimestampKubelet.ReplaceAllString(line, ""), "")
}

type condensedLine struct {
	text string
	n    int
	last int // índice da última ocorrência
}

// condense agrupa linhas iguais (ignorando horários), mantendo a última
// ocorrência de cada uma, na ordem em que essas últimas ocorrências aparecem.
func condense(lines []string, base int) []condensedLine {
	idx := map[string]*condensedLine{}
	var all []*condensedLine
	for i, l := range lines {
		k := repeatKey(l)
		lc := idx[k]
		if lc == nil {
			lc = &condensedLine{}
			idx[k] = lc
			all = append(all, lc)
		}
		lc.text, lc.n, lc.last = l, lc.n+1, base+i
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].last < all[j].last })
	out := make([]condensedLine, len(all))
	for i, lc := range all {
		out[i] = *lc
	}
	return out
}

func (l condensedLine) String() string {
	if l.n > 1 {
		return fmt.Sprintf("%s  [repeated %d times]", l.text, l.n)
	}
	return l.text
}

// condenseTail devolve as últimas n linhas distintas do log e o índice da
// linha original a partir do qual elas começam (o que vem antes fica para errorLines).
func condenseTail(lines []string, n int) ([]string, int) {
	if len(lines) == 0 {
		return []string{}, 0
	}
	// Janela: cresce para trás até juntar n linhas distinct.
	start, distinct := len(lines), map[string]bool{}
	for start > 0 && (n <= 0 || len(distinct) < n || distinct[repeatKey(lines[start-1])]) {
		start--
		distinct[repeatKey(lines[start])] = true
	}
	cs := condense(lines[start:], start)
	out := make([]string, len(cs))
	for i, lc := range cs {
		out[i] = lc.String()
	}
	return out, start
}

// errorLines seleciona, antes do trecho final, linhas com padrão de erro
// (seleção textual, sem interpretação), condensadas e limitadas.
func errorLines(lines []string) []string {
	var sel []string
	var pos []int
	for i, l := range lines {
		if reError.MatchString(l) {
			sel, pos = append(sel, l), append(pos, i)
		}
	}
	cs := condense(sel, 0)
	if len(cs) > maxErrorLines {
		cs = cs[len(cs)-maxErrorLines:]
	}
	out := make([]string, len(cs))
	for i, lc := range cs {
		out[i] = fmt.Sprintf("L%d: %s", pos[lc.last]+1, lc)
	}
	return out
}
