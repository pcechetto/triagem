package report

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// Markdown produces the readable summary.md, in the package language
// (p.Language). Times in the loc timezone (the machine's by default), with
// the offset explicit in the header. Observed facts first; the rules' hypotheses come
// below them, in their own section, each with the evidence it cites.
func Markdown(p *evidence.Package, loc *time.Location) []byte {
	m := newMD(p, loc)
	m.header(p)
	m.facts(p)
	m.findings(m.hypotheses(p))
	if p.Pod != nil {
		m.pod(p.Pod)
	}
	if p.Deployment != nil {
		m.deployment(p.Deployment, p.SubpackageDirs)
	}
	if p.Node != nil {
		m.node(p.Node, p.Kind == "pod")
	}
	m.timeline(p)
	m.logs(p.Logs)
	m.gaps(p)
	m.notes(p.Notes)
	return []byte(m.b.String())
}

type md struct {
	b   strings.Builder
	loc *time.Location
	msg i18n.Printer
	// stale are the notes about nodes that lost contact, repeated next to the
	// pod statuses they are about.
	stale []string
}

func (m *md) staleStatus() {
	for _, text := range m.stale {
		m.f("> %s\n\n", text)
	}
}

func (m *md) f(format string, args ...any) { fmt.Fprintf(&m.b, format, args...) }

// unset tells whether a time is missing. A container that never ran gets the
// Unix epoch as its start (1970-01-01T00:00:00Z), which would read as 1969 west
// of UTC; evidence.json keeps the value Kubernetes reported.
func unset(t *time.Time) bool {
	return t == nil || t.IsZero() || t.Unix() <= 0
}

func (m *md) fmtTime(t *time.Time) string {
	if unset(t) {
		return "-"
	}
	return t.In(m.loc).Format("2006-01-02 15:04:05")
}

func (m *md) header(p *evidence.Package) {
	m.f("# %s\n\n", m.msg.Tf("Evidence: %s %s", p.Kind, p.Target))
	m.f("> %s\n\n", m.msg.T("Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it."))
	offset := p.CollectedAt.In(m.loc).Format("-07:00")
	m.f("- %s\n", m.msg.Tf("Collected at: %s", m.fmtTime(&p.CollectedAt)))
	m.f("- %s\n", m.msg.Tf("Timezone: %s (UTC%s)", m.loc.String(), offset))
	if p.Context != "" {
		m.f("- %s\n", m.msg.Tf("Context: `%s`", p.Context))
	}
	if p.ClusterVersion != "" {
		m.f("- %s\n", m.msg.Tf("Cluster version: %s", p.ClusterVersion))
	}
	if p.CLIVersion != "" {
		m.f("- %s\n", m.msg.Tf("triagem version: %s", p.CLIVersion))
	}
	if r := p.Resolution; r != nil {
		m.f("- %s\n", m.msg.Tf("Target received: `%s`, resolved as %s", r.Input, r.Resolved))
		for _, step := range r.Steps {
			m.f("  - %s\n", step)
		}
	}
	if t := p.Trigger; t != nil {
		m.f("- %s\n", m.msg.Tf("Triggered by: %s, alert `%s`, received at %s", t.Source, strings.ReplaceAll(orDefault(t.Alert, "-"), "`", "'"), m.fmtTime(&t.ReceivedAt)))
		if t.StartsAt != nil {
			m.f("  - %s\n", m.msg.Tf("alert firing since %s", m.fmtTime(t.StartsAt)))
		}
	}
	m.f("\n")
}

func (m *md) deployment(d *evidence.Deployment, subdirs []string) {
	m.f("## Deployment\n\n")
	m.f("- %s\n", m.msg.Tf("Replicas: desired %d, ready %d, updated %d, available %d, unavailable %d",
		d.Desired, d.Ready, d.Updated, d.Available, d.Unavailable))
	m.f("- %s\n", m.msg.Tf("Current revision: %s", orDefault(d.Revision, "-")))
	if d.Strategy != "" {
		m.f("- %s\n", m.msg.Tf("Strategy: %s", d.Strategy))
	}
	m.f("- %s\n\n", m.msg.Tf("Created at: %s", m.fmtTime(&d.CreatedAt)))
	m.conditions(m.msg.T("Deployment conditions"), d.Conditions)

	if len(d.ReplicaSets) > 0 {
		m.f("### %s\n\n%s\n|---|---|---|---|---|---|\n", m.msg.T("ReplicaSets (newest revision first)"),
			m.msg.T("| ReplicaSet | Revision | Current | Ready | Images | Created at |"))
		for _, rs := range d.ReplicaSets {
			m.f("| %s | %s | %t | %d/%d | %s | %s |\n", rs.Name, orDefault(rs.Revision, "-"), rs.Current,
				rs.Ready, rs.Desired, cell(strings.Join(rs.Images, ", ")), m.fmtTime(&rs.CreatedAt))
		}
		m.f("\n")
	}

	if d.PodSelection == "" { // the pods were not listed: it is in the gaps
		return
	}
	m.podGroups(d.PodGroups)
	m.f("### %s\n\n%s.\n\n", m.msg.T("Collected pods"), d.PodSelection)
	if len(d.SelectedPods) == 0 {
		return
	}
	packages := map[string]bool{}
	for _, dir := range subdirs {
		packages[dir] = true
	}
	m.staleStatus()
	m.f("%s\n|---|---|---|---|---|---|\n", m.msg.T("| Pod | Phase | Ready | Restarts | Last reason | Package |"))
	for _, pd := range d.SelectedPods {
		link := m.msg.T("not collected")
		if dir := "pods/" + pd.Name; packages[dir] {
			link = "[" + dir + "/" + evidence.SummaryFile + "](" + dir + "/" + evidence.SummaryFile + ")"
		}
		m.f("| %s | %s | %s | %d | %s | %s |\n", pd.Name, phase(pd), pd.Ready, pd.Restarts, orDefault(pd.LastReason, "-"), link)
	}
	m.f("\n")
}

// phase is the phase of a pod, with what the phase alone hides.
func phase(pd evidence.PodSummary) string {
	if pd.Deleting {
		return pd.Phase + " (Terminating)"
	}
	return pd.Phase
}

func (m *md) pod(pod *evidence.Pod) {
	m.f("## Pod\n\n")
	m.staleStatus()
	m.f("- %s", m.msg.Tf("Phase: %s", pod.Phase))
	if pod.Reason != "" {
		m.f(" (%s)", pod.Reason)
	}
	m.f("\n- %s\n", m.msg.Tf("Ready containers: %s", pod.Ready))
	m.f("- %s\n", m.msg.Tf("Node: %s", orDefault(pod.NodeName, m.msg.T("not scheduled"))))
	if pod.QoS != "" {
		m.f("- QoS: %s\n", pod.QoS)
	}
	if len(pod.Limits) > 0 {
		m.f("- %s\n", m.msg.Tf("Limits of the pod as a whole: %s", formatMap(pod.Limits)))
	}
	m.f("- %s\n", m.msg.Tf("Created at: %s", m.fmtTime(&pod.CreatedAt)))
	if pod.DeletionTimestamp != nil {
		m.f("- %s\n", m.msg.Tf("Being deleted (Terminating): grace period until %s", m.fmtTime(pod.DeletionTimestamp)))
	}
	if len(pod.Finalizers) > 0 {
		m.f("- Finalizers: `%s`\n", strings.Join(pod.Finalizers, "`, `"))
	}
	if len(pod.Owners) > 0 {
		var chain []string
		for i := len(pod.Owners) - 1; i >= 0; i-- {
			o := pod.Owners[i]
			s := o.Kind + "/" + o.Name
			var detail []string
			if o.Revision != "" {
				detail = append(detail, m.msg.Tf("revision %s", o.Revision))
			}
			if o.CreatedAt != nil {
				detail = append(detail, m.msg.Tf("created at %s", m.fmtTime(o.CreatedAt)))
			}
			if o.Detail != "" {
				detail = append(detail, o.Detail)
			}
			if len(detail) > 0 {
				s += " (" + strings.Join(detail, ", ") + ")"
			}
			chain = append(chain, s)
		}
		m.f("- Owner: %s → Pod\n", strings.Join(chain, " → "))
	}
	if pod.Message != "" {
		m.f("- %s\n", m.msg.Tf("Message: %s", cell(pod.Message)))
	}
	m.f("\n### Containers\n\n")
	m.f("%s\n", m.msg.T("| Container | State | Ready | Restarts | Last termination | Requests | Limits |"))
	m.f("|---|---|---|---|---|---|---|\n")
	for _, c := range pod.Containers {
		name := c.Name
		switch {
		case c.Sidecar:
			name += " (sidecar)"
		case c.Init:
			name += " (init)"
		}
		m.f("| %s | %s | %t | %d | %s | %s | %s |\n",
			cell(name), cell(m.state(c.State)), c.Ready, c.RestartCount,
			cell(m.termination(c.LastTermination)), formatMap(c.Requests), formatMap(c.Limits))
	}
	m.f("\n")
	m.terminationMessages(pod.Containers)
	m.containerConfig(pod.Containers)
	m.claims(pod.Claims)
	m.conditions(m.msg.T("Pod conditions"), pod.Conditions)
	if pod.Metrics != nil {
		m.f("### %s\n\n", m.msg.Tf("Current usage (metrics-server, %s)", m.fmtTime(&pod.Metrics.Timestamp)))
		for _, name := range sortedKeys(pod.Metrics.Containers) {
			m.f("- %s: %s\n", name, formatUsage(pod.Metrics.Containers[name]))
		}
		m.f("\n")
	}
}

// terminationMessages shows what the runtime or the container wrote when it
// ended (e.g. exec: "/app/server": no such file or directory), which the
// table leaves out.
func (m *md) terminationMessages(cs []evidence.Container) {
	var lines []string
	for _, c := range cs {
		var last, current string
		if t := c.LastTermination; t != nil {
			last = strings.TrimSpace(t.Message)
		}
		if t := c.State.Termination; t != nil {
			current = strings.TrimSpace(t.Message)
		}
		if current != "" {
			lines = append(lines, m.msg.Tf("%s, termination message: %s", c.Name, cell(clipMiddle(current, maxTerminationMessage))))
		}
		if last != "" && last != current {
			lines = append(lines, m.msg.Tf("%s, message of the last termination: %s", c.Name, cell(clipMiddle(last, maxTerminationMessage))))
		}
	}
	for _, l := range lines {
		m.f("- %s\n", l)
	}
	if len(lines) > 0 {
		m.f("\n")
	}
}

// maxTerminationMessage bounds a termination message in summary.md; the
// kubelet keeps up to 4096 bytes of it, all in evidence.json.
const maxTerminationMessage = 600

// clipMiddle shortens s to about n runes by cutting the middle: the start
// says what failed and the end usually says why.
func clipMiddle(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	head := n * 2 / 5
	return string(r[:head]) + " … " + string(r[len(r)-(n-head):])
}

func (m *md) claims(cs []evidence.Claim) {
	if len(cs) == 0 {
		return
	}
	m.f("### %s\n\n%s\n|---|---|---|---|---|---|---|\n", m.msg.T("PersistentVolumeClaims"),
		m.msg.T("| Volume | Claim | Phase | StorageClass | Access modes | Requested | PersistentVolume |"))
	for _, c := range cs {
		phase := orDefault(c.Phase, "-")
		if c.Missing {
			phase = m.msg.T("does not exist")
		}
		m.f("| %s | %s | %s | %s | %s | %s | %s |\n", cell(c.Volume), cell(c.Name), phase, cell(orDefault(c.StorageClass, "-")),
			orDefault(strings.Join(c.AccessModes, ", "), "-"), orDefault(c.Requested, "-"), cell(orDefault(c.VolumeName, "-")))
	}
	m.f("\n")
	held := false
	for _, c := range cs {
		for _, h := range c.HeldBy {
			state := h.Phase
			if h.DeletionTimestamp != nil {
				state = "Terminating"
			}
			m.f("- %s\n", m.msg.Tf("Volume %s is still attached to node %s (Ready=%s), for pod %s (%s)", c.VolumeName, orDefault(h.Node, "-"), orDefault(h.NodeReady, "-"), h.Pod, state))
			held = true
		}
	}
	if held {
		m.f("\n")
	}
}

func (m *md) findings(fs []hypothesis) {
	if len(fs) == 0 {
		m.f("%s\n\n", m.msg.T("No rule matched the collected data."))
		return
	}
	m.f("## %s\n\n", m.msg.T("Hypotheses"))
	m.f("%s\n\n", m.msg.T("From fixed rules, not a confirmed root cause: check the cited evidence before acting."))
	for _, h := range fs {
		title := h.Code + ": " + h.Object
		if len(h.pods) > 0 {
			title = h.Code + ": " + m.msg.Tf("%d pods", len(h.pods))
		}
		if h.Container != "" {
			title += ", " + m.msg.Tf("container %s", h.Container)
		}
		m.f("### %s\n\n%s\n\n", title, visible(sentence(h.Text)))
		if len(h.pods) > 0 {
			m.f("%s\n\n", m.msg.Tf("The evidence and the next steps below are the ones of pod %s; the other pods have theirs in `pods/<pod>/%s`.", h.pods[0], evidence.SummaryFile))
		}
		m.f("%s\n\n", m.msg.T("Evidence:"))
		for _, c := range h.Evidence {
			where := "`" + c.File + "`"
			if c.Path != "" {
				where += " `" + c.Path + "`"
			}
			m.f("- %s: %s\n", where, inlineCode(c.Value))
		}
		m.f("\n%s\n\n", m.msg.T("Next steps (the commands shown only read; any change is up to you):"))
		for _, s := range h.NextSteps {
			m.f("- %s\n", s)
		}
		m.f("\n")
	}
}

// sentence starts the text with a capital letter and ends it with a period.
func sentence(s string) string {
	if s == "" {
		return s
	}
	s = upperFirst(s)
	if !strings.HasSuffix(s, ".") {
		s += "."
	}
	return s
}

func upperFirst(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToUpper(string(r[0])) + string(r[1:])
}

// tag is what Markdown takes for the start of an HTML tag, and does not show.
var tag = regexp.MustCompile(`<([A-Za-z/!?])`)

// visible escapes, outside the code spans, what a rendered page would hide: a message of the
// cluster may have <nil> or <none>.
func visible(s string) string {
	parts := strings.Split(s, "`")
	for i := range parts {
		if i%2 == 0 || i == len(parts)-1 {
			parts[i] = tag.ReplaceAllString(parts[i], `\<$1`)
		}
	}
	return strings.Join(parts, "`")
}

// inlineCode wraps a value from the cluster in a code span that survives backticks in it.
func inlineCode(s string) string {
	fence := "`"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return fence + s + fence
}

func (m *md) facts(p *evidence.Package) {
	m.f("## %s\n\n", m.msg.T("What was observed"))
	for _, line := range m.observed(p) {
		m.f("- %s\n", line)
	}
	m.f("\n")
	if len(p.KeyFacts) == 0 {
		return
	}
	m.f("### %s\n\n", m.msg.T("Key facts"))
	for _, line := range m.keyFacts(p) {
		m.f("- %s\n", visible(line))
	}
	m.f("\n")
}

func (m *md) containerConfig(cs []evidence.Container) {
	m.f("### %s\n\n", m.msg.T("Container configuration"))
	for _, c := range cs {
		m.f("- %s", m.msg.Tf("**%s**: image `%s`", c.Name, c.Image))
		if c.ImageID != "" {
			m.f(" (digest `%s`)", shortDigest(c.ImageID))
		}
		m.f("\n")
		for _, pr := range c.Probes {
			m.f("  - %s\n", m.msg.Tf("%s: %s (initial delay %ds, period %ds, timeout %ds, failures %d)",
				pr.Type, pr.Action, pr.InitialDelay, pr.Period, pr.Timeout, pr.FailureThreshold))
		}
		if len(c.Probes) == 0 && !c.Init {
			m.f("  - %s\n", m.msg.T("no probes"))
		}
		if len(c.Env) > 0 {
			var es []string
			for _, e := range c.Env {
				es = append(es, "`"+e.Name+"` ("+e.Source+")")
			}
			m.f("  - env: %s\n", strings.Join(es, ", "))
		}
		if c.LogNote != "" {
			m.f("  - logs: %s\n", c.LogNote)
		}
	}
	m.f("\n")
}

// shortDigest shows only the start of the sha256; the full one stays in the JSON.
func shortDigest(id string) string {
	if i := strings.Index(id, "sha256:"); i >= 0 && len(id) >= i+7+12 {
		return id[i : i+7+12]
	}
	return id
}

func (m *md) state(e evidence.State) string {
	switch e.Type {
	case "running":
		return m.msg.Tf("running since %s", m.fmtTime(e.StartedAt))
	case "waiting":
		return "waiting (" + orDefault(e.Reason, m.msg.T("no reason")) + ")"
	case "terminated":
		return "terminated: " + m.termination(e.Termination)
	}
	return e.Type
}

func (m *md) termination(t *evidence.Termination) string {
	if t == nil {
		return "-"
	}
	s := fmt.Sprintf("%s, exit %d", orDefault(t.Reason, m.msg.T("no reason")), t.ExitCode)
	if t.Signal != 0 {
		s += m.msg.Tf(", signal %d", t.Signal)
	}
	return s + m.msg.Tf(", end %s", m.fmtTime(t.FinishedAt))
}

func (m *md) conditions(title string, cs []evidence.Condition) {
	if len(cs) == 0 {
		return
	}
	m.f("### %s\n\n%s\n|---|---|---|---|---|\n", title, m.msg.T("| Condition | Status | Reason | Since | Message |"))
	for _, c := range cs {
		m.f("| %s | %s | %s | %s | %s |\n", c.Type, c.Status, cell(c.Reason), m.fmtTime(c.LastTransition), cell(c.Message))
	}
	m.f("\n")
}

func (m *md) node(n *evidence.Node, fromPod bool) {
	if fromPod {
		m.f("## %s\n\n", m.msg.Tf("Pod's node: %s", n.Name))
	} else {
		m.f("## %s\n\n", m.msg.Tf("Node %s", n.Name))
	}
	if n.Unschedulable {
		m.f("- Unschedulable: true (cordon)\n")
	}
	if len(n.Taints) > 0 {
		m.f("- Taints: %s\n", strings.Join(n.Taints, ", "))
	}
	if n.Unschedulable || len(n.Taints) > 0 {
		m.f("\n")
	}
	if i := n.Info; i != nil {
		m.f("- Kubelet %s, runtime %s, kernel %s, %s (%s)\n\n", i.Kubelet, i.Runtime, i.Kernel, i.OS, i.Architecture)
	}
	m.conditions(m.msg.T("Node conditions"), n.Conditions)
	if len(n.Allocation) > 0 {
		m.f("### %s\n\n", m.msg.T("Allocation (sum of non-terminated pods against allocatable)"))
		m.f("%s\n|---|---|---|---|---|---|\n", m.msg.T("| Resource | Allocatable | Requests | % | Limits | % |"))
		for _, a := range n.Allocation {
			lim, pctLim := "-", "-"
			if a.Limits != "" {
				lim, pctLim = readable(a.Resource, a.Limits), fmt.Sprintf("%.1f%%", a.PctLimits)
			}
			m.f("| %s | %s | %s | %.1f%% | %s | %s |\n", a.Resource, readable(a.Resource, a.Allocatable), readable(a.Resource, a.Requests), a.PctRequests, lim, pctLim)
		}
		m.f("\n")
	}
	if n.Metrics != nil {
		m.f("- %s\n\n", m.msg.Tf("Current usage (metrics-server, %s): %s", m.fmtTime(&n.Metrics.Timestamp), formatUsage(n.Metrics.Usage)))
	}
	if len(n.Pods) > 0 {
		m.f("### %s\n\n", m.msg.T("Node pods (by restarts)"))
		if n.PodSelection != "" {
			m.f("%s\n\n", m.msg.Tf("Listed: %s. Omitted: %d.", n.PodSelection, n.PodsOmitted))
		}
		m.staleStatus()
		m.f("%s\n|---|---|---|---|---|---|\n", m.msg.T("| Pod | Phase | Ready | Restarts | Last reason | Memory request |"))
		for _, pd := range n.Pods {
			m.f("| %s/%s | %s | %s | %d | %s | %s |\n", pd.Namespace, pd.Name, phase(pd), pd.Ready, pd.Restarts,
				orDefault(pd.LastReason, "-"), readable("memory", orDefault(pd.MemoryRequest, "0")))
		}
		m.f("\n")
	}
}

type timelineEntry struct {
	t      time.Time
	source string
	text   string
}

func (m *md) timeline(p *evidence.Package) {
	var facts []timelineEntry
	add := func(t *time.Time, source, text string) {
		if !unset(t) {
			facts = append(facts, timelineEntry{*t, source, text})
		}
	}
	if p.Pod != nil {
		add(&p.Pod.CreatedAt, "Pod/"+p.Pod.Name, m.msg.T("pod created"))
		for _, c := range p.Pod.Containers {
			o := "container/" + c.Name
			if t := c.LastTermination; t != nil {
				add(t.StartedAt, o, m.msg.T("previous run started"))
				add(t.FinishedAt, o, m.msg.Tf("previous run ended: %s", m.termination(t)))
			}
			add(c.State.StartedAt, o, m.msg.T("current run started"))
			if t := c.State.Termination; t != nil {
				add(t.FinishedAt, o, m.msg.Tf("ended: %s", m.termination(t)))
			}
		}
	}
	if d := p.Deployment; d != nil {
		for _, rs := range d.ReplicaSets {
			add(&rs.CreatedAt, "ReplicaSet/"+rs.Name, m.msg.Tf("ReplicaSet created (revision %s: %s)", orDefault(rs.Revision, "-"), strings.Join(rs.Images, ", ")))
		}
		for _, cnd := range d.Conditions {
			add(cnd.LastTransition, "Deployment/"+d.Name, m.msg.Tf("condition %s=%s (%s)", cnd.Type, cnd.Status, orDefault(cnd.Reason, m.msg.T("no reason"))))
		}
	}
	for _, e := range p.Events {
		text := fmt.Sprintf("[%s] %s: %s", e.Type, e.Reason, e.Message)
		if e.Count > 1 {
			text += m.msg.Tf(" (%dx, first at %s)", e.Count, m.fmtTime(e.FirstSeen))
		}
		q := e.At()
		add(&q, e.Object, text)
	}
	sort.SliceStable(facts, func(i, j int) bool { return facts[i].t.Before(facts[j].t) })

	m.f("## %s\n\n", m.msg.T("Timeline"))
	if len(facts) == 0 {
		m.f("%s\n\n", m.msg.T("No timestamped facts collected."))
		return
	}
	m.f("%s\n|---|---|---|\n", m.msg.T("| Time | Source | Fact |"))
	for _, ft := range facts {
		m.f("| %s | %s | %s |\n", m.fmtTime(&ft.t), cell(ft.source), cell(ft.text))
	}
	m.f("\n")
}

func (m *md) logs(logs []evidence.Log) {
	if len(logs) == 0 {
		return
	}
	about := m.msg.T("Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.")
	if slices.ContainsFunc(logs, localTime) {
		about = m.msg.T("Lines carry the timestamp in the timezone of the node, with its UTC offset. It may not be the timezone used in the rest of this summary.")
	}
	m.f("## Logs\n\n%s\n\n", about)
	for _, l := range logs {
		kind := m.msg.T("current run")
		if l.Previous {
			kind = m.msg.T("previous run (previous)")
		}
		if l.SameAsPrevious {
			m.f("### %s, %s\n\n%s\n\n", l.Container, kind, m.msg.Tf("Same content as the previous run, ignoring timestamps. Full log in `%s` (%d bytes).", l.File, l.Bytes))
			continue
		}
		m.f("### %s, %s\n\n%s\n\n", l.Container, kind, m.msg.Tf("%d lines in total; below, the last %d distinct ones (repeats condensed). Full log in `%s` (%d bytes).",
			l.Lines, len(l.Excerpt), l.File, l.Bytes))
		block := func(lines []string) {
			m.f("````\n")
			for _, line := range lines {
				if r := []rune(line); len(r) > maxLogLine {
					line = string(r[:maxLogLine/2]) + " … " + string(r[len(r)-maxLogLine/2:])
				}
				m.f("%s\n", strings.ReplaceAll(line, "````", "` ` ` `"))
			}
			m.f("````\n\n")
		}
		if len(l.ErrorLines) > 0 {
			m.f("%s\n\n", m.msg.T("Error lines before this excerpt:"))
			block(l.ErrorLines)
		}
		block(l.Excerpt)
	}
}

// maxLogLine is how much of a line of a log the summary shows, in characters. The whole line is
// in the raw file and in evidence.json.
const maxLogLine = 2000

// localTime tells whether the lines of the log have a timezone other than UTC: the kubelet
// repeats the one in which the container runtime wrote them.
func localTime(l evidence.Log) bool {
	return slices.ContainsFunc(slices.Concat(l.ErrorLines, l.Excerpt), func(line string) bool {
		stamp, _, _ := strings.Cut(lineNumber.ReplaceAllString(line, ""), " ")
		t, err := time.Parse(time.RFC3339, stamp)
		if err != nil {
			return false
		}
		_, offset := t.Zone()
		return offset != 0
	})
}

// lineNumber is what the collection writes before each error line.
var lineNumber = regexp.MustCompile(`^L\d+: `)

// gaps also has those of the pods of a Deployment: whoever reads only its summary must know
// that a log is missing.
// Gaps lists what could not be collected: of the target and, in a Deployment, of its pods,
// with their names. It is what summary.md and the page of the Rancher extension show, so that
// none of them leaves a gap out.
func Gaps(p *evidence.Package) []string {
	msg := i18n.New(i18n.Lang(p.Language))
	var out []string
	for _, g := range p.Gaps {
		out = append(out, g.Text)
	}
	for _, g := range p.PodGaps() {
		format := "pod %s: %s"
		if len(g.Pods) > 1 {
			format = "pods %s: %s"
		}
		out = append(out, msg.Tf(format, strings.Join(g.Pods, ", "), g.Text))
	}
	return out
}

func (m *md) gaps(p *evidence.Package) {
	m.f("## %s\n\n", m.msg.T("Collection gaps"))
	gaps := Gaps(p)
	if len(gaps) == 0 {
		m.f("%s\n", m.msg.T("None."))
		return
	}
	for _, g := range gaps {
		m.f("- %s\n", visible(g))
	}
}

func (m *md) notes(ns []evidence.Item) {
	if len(ns) == 0 {
		return
	}
	m.f("\n## %s\n\n", m.msg.T("Notes"))
	for _, n := range ns {
		m.f("- %s\n", visible(n.Text))
	}
}

// readable converts memory and disk to Gi/Mi; CPU and pods stay as they are.
func readable(resName, value string) string {
	if resName != "memory" && resName != "ephemeral-storage" {
		return value
	}
	q, err := resource.ParseQuantity(value)
	if err != nil {
		return value
	}
	b := q.AsApproximateFloat64()
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f Gi", b/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0f Mi", b/(1<<20))
	case b == 0:
		return "0"
	}
	return value
}

func cell(s string) string {
	s = strings.ReplaceAll(visible(s), "|", `\|`)
	s = strings.ReplaceAll(s, "\r", "")
	return strings.ReplaceAll(s, "\n", " ")
}

func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

// formatUsage shows metrics-server values as kubectl top does: it reports CPU in
// nanocores (24905430n, shown as 25m) and memory in Ki. The JSON keeps the raw values.
func formatUsage(usage map[string]string) string {
	out := make(map[string]string, len(usage))
	for k, v := range usage {
		out[k] = readable(k, v)
		if q, err := resource.ParseQuantity(v); k == "cpu" && err == nil {
			out[k] = fmt.Sprintf("%dm", q.MilliValue())
		}
	}
	return formatMap(out)
}

func formatMap(m map[string]string) string {
	if len(m) == 0 {
		return "-"
	}
	var parts []string
	for _, k := range sortedKeys(m) {
		parts = append(parts, k+"="+m[k])
	}
	return strings.Join(parts, ", ")
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
