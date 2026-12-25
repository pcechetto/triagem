package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/diagnose"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// Observed lists the values of the target that every package has, good or bad: state,
// restarts, terminations, conditions, Warning events and error lines of the logs. It is what
// summary.md and the page of the Rancher extension show first. What could not be read is
// said so, never as zero or none. `code` marks are Markdown.
func Observed(p *evidence.Package, loc *time.Location) []string {
	return newMD(p, loc).observed(p)
}

func (m *md) observed(p *evidence.Package) []string {
	var out []string
	add := func(line string) { out = append(out, strings.Join(strings.Fields(line), " ")) }
	for _, text := range m.stale {
		add(text)
	}
	if p.Pod != nil {
		m.observedPod(p.Pod, add)
	}
	if p.Deployment != nil {
		m.observedDeployment(p, add)
	}
	if p.Kind == "node" && p.Node != nil {
		m.observedNode(p, add)
	}
	m.livenessNotRun(p, "", add)
	for _, sp := range p.Subpackages {
		if sp.Package.Pod != nil {
			m.livenessNotRun(sp.Package, sp.Package.Pod.Name, add)
		}
	}
	add(m.warnings(p))
	if p.Pod != nil {
		m.observedLogs(p, "", add)
	}
	for _, sp := range p.Subpackages {
		if sp.Package.Pod != nil {
			m.observedLogs(sp.Package, sp.Package.Pod.Name, add)
		}
	}
	return out
}

func (m *md) observedPod(pod *evidence.Pod, add func(string)) {
	add(m.phase(pod))
	add(m.msg.Tf("Ready containers: %s", pod.Ready) + m.notReady(pod.Containers))
	add(m.msg.Tf("Restarts: %s", restarts(pod.Containers)))
	add(m.msg.Tf("Last termination: %s", m.lastTerminations(pod.Containers)))

	if len(pod.Conditions) == 0 {
		add(m.msg.Tf("Pod conditions: %s", m.msg.T("Kubernetes reported none")))
		return
	}
	var bad []string
	for _, c := range pod.Conditions {
		if c.Status == "False" {
			bad = append(bad, withReason(c.Type, c.Reason))
		}
	}
	if len(bad) == 0 {
		add(m.msg.T("Pod conditions in False: none"))
		return
	}
	add(m.msg.Tf("Pod conditions in False: %s", strings.Join(bad, ", ")))
}

func (m *md) phase(pod *evidence.Pod) string {
	phase := withReason(pod.Phase, pod.Reason)
	s := m.msg.Tf("Phase: %s, on node %s", phase, pod.NodeName)
	if pod.NodeName == "" {
		s = m.msg.Tf("Phase: %s, without a node", phase)
	}
	if pod.DeletionTimestamp != nil {
		s += "; " + m.msg.Tf("being deleted, with a grace period until %s", m.fmtTime(pod.DeletionTimestamp))
	}
	return s
}

// notReady gives the state of the containers that are not ready, apart from the init
// containers that finished, which READY does not count.
func (m *md) notReady(cs []evidence.Container) string {
	var states []string
	for _, c := range cs {
		done := c.Init && !c.Sidecar && c.State.Termination != nil && c.State.Termination.ExitCode == 0
		if !c.Ready && !done {
			states = append(states, fmt.Sprintf("`%s` %s", c.Name, orDefault(m.state(c.State), "-")))
		}
	}
	if len(states) == 0 {
		return ""
	}
	return " (" + strings.Join(states, "; ") + ")"
}

func restarts(cs []evidence.Container) string {
	var each []string
	total := int32(0)
	for _, c := range cs {
		total += c.RestartCount
		each = append(each, fmt.Sprintf("`%s` %d", c.Name, c.RestartCount))
	}
	if total == 0 || len(cs) == 1 {
		return fmt.Sprint(total)
	}
	return strings.Join(each, ", ")
}

func (m *md) lastTerminations(cs []evidence.Container) string {
	var last []string
	for _, c := range cs {
		if c.LastTermination != nil {
			last = append(last, fmt.Sprintf("`%s` %s", c.Name, m.termination(c.LastTermination)))
		}
	}
	if len(last) == 0 {
		return m.msg.T("none recorded")
	}
	return strings.Join(last, "; ")
}

func (m *md) observedDeployment(p *evidence.Package, add func(string)) {
	d := p.Deployment
	add(m.msg.Tf("Replicas: desired %d, ready %d, updated %d, available %d, unavailable %d",
		d.Desired, d.Ready, d.Updated, d.Available, d.Unavailable))
	add(m.msg.Tf("Deployment conditions: %s", m.allConditions(d.Conditions)))

	noReplicaSets := p.HasGap(evidence.GapReplicaSetsNotListed)
	pods := fmt.Sprint(d.PodsTotal)
	switch {
	case p.HasGap(evidence.GapPodsNotListed), p.HasGap(evidence.GapInvalidSelector), noReplicaSets && d.PodsTotal == 0:
		pods = m.msg.T("could not be read")
	case noReplicaSets:
		pods += "; " + m.msg.T("the ReplicaSets could not be read, so there may be others")
	case len(p.Subpackages) > 0:
		pods += "; " + m.msg.Tf("collected: %d", len(p.Subpackages))
	}
	add(m.msg.Tf("Pods of the Deployment: %s", pods))

	collected := map[string]*evidence.Pod{}
	for _, sp := range p.Subpackages {
		if pod := sp.Package.Pod; pod != nil {
			collected[pod.Name] = pod
		}
	}
	for _, s := range d.SelectedPods {
		line := m.msg.Tf("Pod `%s`: %s, %s ready, %d restart(s)", s.Name, phase(s), s.Ready, s.Restarts)
		if pod := collected[s.Name]; pod != nil {
			line += "; " + m.msg.Tf("last termination: %s", m.lastTerminations(pod.Containers))
		} else {
			line += "; " + m.msg.T("the rest of the pod could not be read")
		}
		add(line)
	}
}

func (m *md) observedNode(p *evidence.Package, add func(string)) {
	n := p.Node
	add(m.msg.Tf("Node conditions: %s", m.allConditions(n.Conditions)))
	add(m.msg.Tf("Unschedulable (cordon): %t", n.Unschedulable))
	add(m.msg.Tf("Taints: %s", orDefault(strings.Join(n.Taints, ", "), m.msg.T("none"))))
	if p.HasGap(evidence.GapPodsNotListed) {
		add(m.msg.Tf("Pods on the node: %s", m.msg.T("could not be read")))
		return
	}
	restarted := 0
	phases := map[string]string{}
	count := map[string]int{}
	for _, pod := range n.Pods {
		count[pod.Phase]++
		phases[pod.Phase] = fmt.Sprintf("%s %d", pod.Phase, count[pod.Phase])
		if pod.Restarts > 0 {
			restarted++
		}
	}
	text := fmt.Sprint(len(n.Pods))
	if len(n.Pods) > 0 {
		var each []string
		for _, phase := range sortedKeys(phases) {
			each = append(each, phases[phase])
		}
		text += " (" + strings.Join(each, ", ") + "); " + m.msg.Tf("with restarts: %d", restarted)
	}
	add(m.msg.Tf("Pods on the node: %s", text))
}

func (m *md) allConditions(cs []evidence.Condition) string {
	if len(cs) == 0 {
		return m.msg.T("Kubernetes reported none")
	}
	all := make([]string, len(cs))
	for i, c := range cs {
		all[i] = c.Type + "=" + c.Status
	}
	return strings.Join(all, ", ")
}

// livenessNotRun warns about a liveness probe that never runs: the container shows as healthy,
// and nothing restarts it if it hangs.
func (m *md) livenessNotRun(p *evidence.Package, pod string, add func(string)) {
	containers, causes := diagnose.LivenessNotRun(p, m.msg)
	for i, name := range containers {
		of := inlineCode(name)
		if pod != "" {
			of = m.msg.Tf("%s, of pod %s,", of, inlineCode(pod))
		}
		add(visible(m.msg.Tf("The liveness probe of %s does not run: %s; the kubelet ignores that, and does not restart the container if the app hangs", of, causes[i])))
	}
}

// warnings counts the Warning events by object and reason, those of the collected pods too.
// The packages of two pods both have the events of their node and of their ReplicaSet.
func (m *md) warnings(p *evidence.Package) string {
	packages := []*evidence.Package{p}
	for _, sp := range p.Subpackages {
		packages = append(packages, sp.Package)
	}
	type group struct {
		object, reason string
		n              int32
		last           time.Time
	}
	var groups []*group
	seen := map[string]bool{}
	unread, partial := false, false
	for _, pkg := range packages {
		unread = unread || pkg.HasGap(evidence.GapEventsNotListed)
		partial = partial || eventsLeftOut(pkg)
		for _, e := range pkg.Events {
			id := strings.Join([]string{e.Object, e.Container, e.Reason, e.Message, m.fmtTime(e.FirstSeen)}, "\x00")
			if e.Type != "Warning" || seen[id] {
				continue
			}
			seen[id] = true
			var g *group
			for _, other := range groups {
				if other.object == e.Object && other.reason == e.Reason {
					g = other
				}
			}
			if g == nil {
				g = &group{object: e.Object, reason: e.Reason}
				groups = append(groups, g)
			}
			g.n += e.Count
			if at := e.At(); at.After(g.last) {
				g.last = at
			}
		}
	}
	each := make([]string, len(groups))
	for i, g := range groups {
		each[i] = m.msg.Tf("%s %dx on %s, last at %s", g.reason, g.n, g.object, m.fmtTime(&g.last))
	}
	text := strings.Join(each, "; ")
	switch {
	case unread && text == "":
		text = m.msg.T("could not be read")
	case unread || partial:
		if text == "" {
			text = m.msg.T("none among those read")
		}
		text += "; " + m.msg.T("some events could not be read")
	case text == "":
		text = m.msg.T("none in the API at the time of the collection")
	}
	if p.Pod != nil && len(p.Pod.Owners) > 0 {
		// collectOwners only follows a ReplicaSet. The node, the owner of a static pod, is read as
		// the node of the pod.
		if o := p.Pod.Owners[0]; o.Kind != "ReplicaSet" && o.Kind != "Node" {
			text += "; " + m.msg.Tf("the events of its owner, %s, are not read", o.Kind+"/"+o.Name)
		}
	}
	return m.msg.Tf("Warning events: %s", text)
}

// eventsLeftOut tells whether an object was not read and its events, for this reason, were not
// either: only the gap of the object is recorded. The events of the Deployment of a pod are never
// collected with the pod, so not reading it, the second owner, leaves nothing out.
func eventsLeftOut(p *evidence.Package) bool {
	if p.HasGap(evidence.GapNodeNotRead) || p.HasGap(evidence.GapClaimNotRead) {
		return true
	}
	if p.Pod != nil && len(p.Pod.Owners) == 1 && p.HasGap(evidence.GapOwnerNotRead) {
		return true
	}
	return p.Deployment != nil && (p.HasGap(evidence.GapReplicaSetsNotListed) ||
		p.HasGap(evidence.GapPodsNotListed) || p.HasGap(evidence.GapPodNotCollected))
}

// observedLogs has one line for each log the container should have: the current one and,
// after a restart, the previous one. pod is empty in the package of the pod itself.
func (m *md) observedLogs(p *evidence.Package, pod string, add func(string)) {
	for _, c := range p.Pod.Containers {
		name := "`" + c.Name + "`"
		if pod != "" {
			name += " (Pod/" + pod + ")"
		}
		emptyCurrent := strings.Contains(c.LogNote, m.msg.T("current log empty"))
		emptyPrevious := strings.Contains(c.LogNote, m.msg.T("previous log empty"))
		if c.LogNote != "" && !emptyCurrent && !emptyPrevious { // never started: there is no log
			add(m.msg.Tf("Log of %s: %s", name, c.LogNote))
			continue
		}
		logs := map[bool]*evidence.Log{}
		for i, l := range p.Logs {
			if l.Container == c.Name {
				logs[l.Previous] = &p.Logs[i]
			}
		}
		describe := func(l *evidence.Log, empty bool) string {
			switch {
			case l != nil:
				return m.msg.Tf("%d line(s) collected, %d recognized as error lines", l.Lines, l.ErrorLineCount)
			case empty:
				return m.msg.T("empty")
			}
			return m.msg.T("could not be read")
		}
		add(m.msg.Tf("Log of %s: %s", name, describe(logs[false], emptyCurrent)))
		if c.LastTermination != nil {
			add(m.msg.Tf("Log of the previous run of %s: %s", name, describe(logs[true], emptyPrevious)))
		}
	}
}

func withReason(s, reason string) string {
	if reason == "" {
		return s
	}
	return s + " (" + reason + ")"
}

func newMD(p *evidence.Package, loc *time.Location) *md {
	m := &md{loc: loc, msg: i18n.New(i18n.Lang(p.Language))}
	for _, n := range p.Notes {
		if n.Code == evidence.NotePodStatusStale {
			m.stale = append(m.stale, n.Text)
		}
	}
	return m
}
