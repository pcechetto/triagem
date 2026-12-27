package collect

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/diagnose"
	"github.com/pcechetto/triagem/internal/evidence"
)

const maxErrorLines = 20

// lostNodeLogWait is how long the first log of a pod may take when its node lost
// contact. The API server waits much longer for a machine that is off.
const lostNodeLogWait = 5 * time.Second

// silentFor is how long a kubelet that did not answer is not tried again. All the
// pods of a node that goes down alert together, and each one would wait again.
const silentFor = time.Minute

func logsViaAPI(cs kubernetes.Interface) LogSource {
	return func(ctx context.Context, ns, pod string, opts *corev1.PodLogOptions) ([]byte, error) {
		return cs.CoreV1().Pods(ns).GetLogs(pod, opts).DoRaw(ctx)
	}
}

// collectLogs fetches, per container, the current log and the log of the
// previous run (previous). Logs come from the kubelet via the pods/log subresource.
//
// When the node lost contact, its kubelet may still answer (its client
// certificate expired, for example), so the first log is tried, for a short
// time. Without an answer the others are skipped.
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

	lost, silent := run.p.Node.LostContact(), false
	fetch := func(name string, previous bool) {
		if silent {
			return
		}
		if lost {
			lost = false // only the first one is on trial
			if !c.kubeletAnswers(ctx, pod, name, previous, run) {
				silent = true
			}
			return
		}
		c.fetchLog(ctx, pod, name, previous, run)
	}
	for _, name := range names {
		st := status[name]
		if neverStarted(st) {
			// A fact about the container, not a gap: there was no log to collect.
			cause := run.msg.T("no status")
			if st != nil && st.State.Waiting != nil {
				cause = st.State.Waiting.Reason
			}
			code, note := evidence.LogNoteNeverStarted, run.msg.Tf("never started (%s); no logs", cause)
			// The kubelet shows the container as waiting until its postStart hook ends.
			if slices.ContainsFunc(run.p.Events, func(e evidence.Event) bool {
				return e.Object == "Pod/"+pod.Name && e.Container == name && e.Reason == "Started"
			}) {
				code, note = evidence.LogNotePostStartRunning, run.msg.T("started, but the kubelet only gives its log after its postStart hook ends")
			}
			run.addLogNote(name, code, note)
			continue
		}
		fetch(name, false)
		if st.LastTerminationState.Terminated != nil {
			fetch(name, true)
		}
		omitRepeatedExcerpt(run.p.Logs, name)
	}
}

// omitRepeatedExcerpt drops the current excerpt and error lines from the package when
// both repeat the previous run's; the raw file stays intact. Two runs may end with the same
// lines after different errors.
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
	same := func(x, y string) bool {
		return repeatKey(reLineNumber.ReplaceAllString(x, "")) == repeatKey(reLineNumber.ReplaceAllString(y, ""))
	}
	if !slices.EqualFunc(a.Excerpt, b.Excerpt, same) || !slices.EqualFunc(a.ErrorLines, b.ErrorLines, same) {
		return
	}
	logs[current].Excerpt, logs[current].ErrorLines, logs[current].SameAsPrevious = []string{}, nil, true
}

func neverStarted(st *corev1.ContainerStatus) bool {
	if st == nil {
		return true
	}
	return st.State.Waiting != nil && st.RestartCount == 0 && st.LastTerminationState.Terminated == nil
}

// kubeletNoLog matches the whole answer of the kubelet when the container was
// already removed from the node. It comes with status 200, as if it were the log;
// the lines of a real log start with the timestamp requested in the options.
var kubeletNoLog = regexp.MustCompile(`^unable to retrieve container logs for \S+$`)

// kubeletAnswers fetches a log from a node that lost contact and tells whether its
// kubelet answered. If not, one gap covers all the logs of the pod.
func (c *Collector) kubeletAnswers(ctx context.Context, pod *corev1.Pod, container string, previous bool, run *collectRun) bool {
	silent := c.silentKubelet(pod.Spec.NodeName)
	var data []byte
	var err error
	if !silent {
		short, cancel := context.WithTimeout(ctx, lostNodeLogWait)
		defer cancel()
		data, err = c.readLog(short, pod, container, previous, c.TailLines)
		silent = err != nil && ctx.Err() == nil && !fromKubelet(err)
		if silent {
			c.rememberSilent(pod.Spec.NodeName)
		}
	}
	if silent {
		run.gapOnce(evidence.GapLogUnavailable, run.msg.Tf("logs of this pod unavailable: node %s lost contact with the control plane, and its kubelet did not answer", pod.Spec.NodeName))
		return false
	}
	c.keepLog(ctx, pod, container, previous, data, err, run)
	return true
}

func (c *Collector) silentKubelet(node string) bool {
	c.silentMu.Lock()
	defer c.silentMu.Unlock()
	at, ok := c.silent[node]
	return ok && c.Now().Sub(at) < silentFor
}

func (c *Collector) rememberSilent(node string) {
	c.silentMu.Lock()
	defer c.silentMu.Unlock()
	if c.silent == nil {
		c.silent = map[string]time.Time{}
	}
	c.silent[node] = c.Now()
}

// errNoLog is the answer of a kubelet that no longer has the log.
type errNoLog string

func (e errNoLog) Error() string { return string(e) }

// fromKubelet tells whether a failure to read a log is an answer of the kubelet,
// or a refusal that would be the same with the node up. Without an answer, the API
// server returns an internal error, or the wait ends.
func fromKubelet(err error) bool {
	var no errNoLog
	return errors.As(err, &no) || apierrors.IsBadRequest(err) || apierrors.IsNotFound(err) || apierrors.IsForbidden(err)
}

func (c *Collector) fetchLog(ctx context.Context, pod *corev1.Pod, container string, previous bool, run *collectRun) {
	data, err := c.readLog(ctx, pod, container, previous, c.TailLines)
	if err != nil && !fromKubelet(err) {
		run.reads.forgetNode(pod.Spec.NodeName)
	}
	c.keepLog(ctx, pod, container, previous, data, err, run)
}

// readLog asks for the last lines of a log. An answer over LogByteLimit was cut: the kubelet
// goes back that many lines, writes forward and stops at the limit, so what is missing is the
// end. The extra byte tells it from a log that has exactly the limit.
func (c *Collector) readLog(ctx context.Context, pod *corev1.Pod, container string, previous bool, lines int64) ([]byte, error) {
	data, err := c.Logs(ctx, pod.Namespace, pod.Name, &corev1.PodLogOptions{
		Container:  container,
		Previous:   previous,
		Timestamps: true,
		TailLines:  ptr(lines),
		LimitBytes: ptr(c.LogByteLimit + 1),
	})
	if answer := bytes.TrimSpace(data); err == nil && kubeletNoLog.Match(answer) {
		return nil, errNoLog(answer)
	}
	return data, err
}

// keepLog puts in the package the answer to the first request for a log. If it was cut, it
// first asks for the end, and records what is missing.
func (c *Collector) keepLog(ctx context.Context, pod *corev1.Pod, container string, previous bool, data []byte, err error, run *collectRun) {
	if err != nil || int64(len(data)) <= c.LogByteLimit {
		addLog(container, previous, data, err, run)
		return
	}
	data, missing := c.endOfLog(ctx, pod, container, previous, data)
	addLog(container, previous, data, nil, run)
	if missing != "" {
		text := run.msg.Tf("current log of container %s without its end, so the last lines in the package are not the last ones of the container: %s", container, missing)
		if previous {
			text = run.msg.Tf("previous log of container %s without its end, so the last lines in the package are not the last ones of the container: %s", container, missing)
		}
		run.p.Gap(evidence.GapLogEndMissing, text)
		return
	}
	text := run.msg.Tf("current log of container %s without its start: its last %d lines take more than the limit of %d bytes, so the package has only the last %d", container, c.TailLines, c.LogByteLimit, len(splitLines(data)))
	if previous {
		text = run.msg.Tf("previous log of container %s without its start: its last %d lines take more than the limit of %d bytes, so the package has only the last %d", container, c.TailLines, c.LogByteLimit, len(splitLines(data)))
	}
	run.p.Gap(evidence.GapLogStartOmitted, text)
}

// runtimeLine is the most that one line of the log file of the node takes in an answer.
// The runtimes write a longer line of the app in parts of up to 16 KiB, and tailLines counts
// the parts. The rest is the timestamp.
const runtimeLine = 16<<10 + 64

// endOfLog asks for fewer lines until the end of a log that was cut fits in LogByteLimit, in
// up to 4 requests. When it cannot, it returns the last part that it read, and why the end is
// missing. The log of a running container grows meanwhile: each answer has the end of its time.
func (c *Collector) endOfLog(ctx context.Context, pod *corev1.Pod, container string, previous bool, data []byte) ([]byte, string) {
	lines := c.TailLines
	for _, fewer := range []int64{
		runtimeLines(data) * 9 / 10,  // fits when the lines that are missing are like the ones that came
		c.LogByteLimit / runtimeLine, // fits whatever the lines are, if the runtime splits the long ones
		int64(c.ExcerptLines),
		1,
	} {
		if fewer < 1 || fewer >= lines {
			continue
		}
		lines = fewer
		end, err := c.readLog(ctx, pod, container, previous, lines)
		if err == nil && len(bytes.TrimSpace(end)) == 0 { // the node has just rotated the file
			err = errNoLog(c.Msg.T("empty answer"))
		}
		if err != nil {
			return wholeLines(data[:c.LogByteLimit]), c.Msg.Tf("it is larger than the limit of %d bytes, and reading only its end failed: %v", c.LogByteLimit, err)
		}
		if data = end; int64(len(data)) <= c.LogByteLimit {
			return data, ""
		}
	}
	return wholeLines(data[:c.LogByteLimit]), c.Msg.Tf("its last line alone is larger than the limit of %d bytes", c.LogByteLimit)
}

// runtimeLines estimates how many lines of the log file of the node are in an answer.
func runtimeLines(data []byte) int64 {
	var n int64
	for line := range bytes.Lines(data) {
		n += int64(len(line)/runtimeLine) + 1
	}
	return n
}

// wholeLines leaves out the line that the limit cut, unless it is the only one.
func wholeLines(data []byte) []byte {
	if i := bytes.LastIndexByte(data, '\n'); i >= 0 {
		return data[:i+1]
	}
	return data
}

// addLog puts a log in the package, or the gap of one that could not be read.
func addLog(container string, previous bool, data []byte, err error, run *collectRun) {
	file := "logs/" + container + ".log"
	if previous {
		file = "logs/" + container + ".previous.log"
	}
	if apierrors.IsForbidden(err) {
		// The API answers 403 with no message ("unknown"); every container and
		// the previous logs get the same answer, so the pod gets one gap.
		run.gapOnce(evidence.GapLogUnavailable, run.msg.T("logs of this pod unavailable: no permission to get pods/log"))
		return
	}
	if err != nil {
		// E.g. 400 "previous terminated container not found" or a container in waiting.
		text := run.msg.Tf("current log of container %s unavailable: %v", container, err)
		if previous {
			text = run.msg.Tf("previous log of container %s unavailable: %v", container, err)
		}
		run.p.Gap(evidence.GapLogUnavailable, text)
		return
	}
	if len(bytes.TrimSpace(data)) == 0 {
		code, note := evidence.LogNoteCurrentEmpty, run.msg.T("current log empty")
		if previous {
			code, note = evidence.LogNotePreviousEmpty, run.msg.T("previous log empty")
		}
		run.addLogNote(container, code, note)
		return
	}
	data = MaskCredentials(data)
	run.p.AddFile(file, data)

	lines := splitLines(data)
	excerpt, start := condenseTail(lines, run.p.Parameters.ExcerptLines)
	run.p.Logs = append(run.p.Logs, evidence.Log{
		Container:  container,
		Previous:   previous,
		File:       evidence.RawDir + "/" + file,
		Bytes:      len(data),
		Lines:      len(lines),
		Excerpt:    excerpt,
		ErrorLines: errorLines(lines[:start]),

		ErrorLineCount: countErrorLines(lines),
	})
}

func countErrorLines(lines []string) int {
	n := 0
	for _, l := range lines {
		if diagnose.IsErrorLine(l) {
			n++
		}
	}
	return n
}

func splitLines(data []byte) []string {
	text := strings.TrimRight(string(bytes.ToValidUTF8(data, []byte("?"))), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

var (
	// Timestamp prefixed by the kubelet (Timestamps: true) and common app formats.
	reTimestampKubelet = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T[\d:.]+Z `)
	reTimestampApp     = regexp.MustCompile(`\d{4}[-/]\d{2}[-/]\d{2}[T ]\d{2}:\d{2}:\d{2}([.,]\d+)?Z?|\[\d{2}/\w{3}/\d{4}:[\d:]+ [+-]\d{4}\]`)
)

// reLineNumber is what errorLines writes before each line. The same error may be on
// another line of the other run.
var reLineNumber = regexp.MustCompile(`^L\d+: `)

// repeatKey ignores timestamps so the same repeated message counts as one.
func repeatKey(line string) string {
	return reTimestampApp.ReplaceAllString(reTimestampKubelet.ReplaceAllString(line, ""), "")
}

type condensedLine struct {
	text string
	n    int
	last int // index of the last occurrence
}

// condense groups equal lines (ignoring timestamps), keeping the last
// occurrence of each, in the order in which those last occurrences appear.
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

// condenseTail returns the last n distinct lines of the log and the index of
// the original line where they start (what comes before is left to errorLines).
func condenseTail(lines []string, n int) ([]string, int) {
	if len(lines) == 0 {
		return []string{}, 0
	}
	// Window: grows backwards until it gathers n distinct lines.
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

// errorLines selects, before the final excerpt, lines with an error pattern
// (textual selection, no interpretation), condensed and capped.
func errorLines(lines []string) []string {
	var sel []string
	var pos []int
	for i, l := range lines {
		if diagnose.IsErrorLine(l) {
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
