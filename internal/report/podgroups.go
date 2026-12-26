package report

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// podStateText completes "Pods ...".
var podStateText = map[string]string{
	evidence.PodStateWaiting:           i18n.N("with a container in waiting"),
	evidence.PodStatePending:           "Pending",
	evidence.PodStateNotReady:          i18n.N("not ready"),
	evidence.PodStateNotReadyRestarted: i18n.N("not ready, with restarts"),
	evidence.PodStateDeletionStuck:     i18n.N("stuck in their removal"),
	evidence.PodStateRestarted:         i18n.N("ready, with restarts"),
	evidence.PodStateEnded:             i18n.N("that ended"),
	evidence.PodStateDeleting:          i18n.N("being deleted"),
	evidence.PodStateReady:             i18n.N("ready"),
}

func (m *md) podState(g evidence.PodGroup) string {
	text, ok := podStateText[g.State]
	if !ok {
		return withReason(g.State, g.Reason)
	}
	return withReason(m.msg.T(text), g.Reason)
}

// tally counts pods by a name, the most frequent first.
type tally []struct {
	name string
	n    int
}

func (t *tally) add(name string, n int) {
	for i := range *t {
		if (*t)[i].name == name {
			(*t)[i].n += n
			return
		}
	}
	*t = append(*t, struct {
		name string
		n    int
	}{name, n})
}

// list gives the first max names, each with its count, and what it left out.
func (t tally) list(max int, unnamed string) (names string, others, pods int) {
	t = slices.Clone(t)
	slices.SortStableFunc(t, func(a, b struct {
		name string
		n    int
	}) int {
		return cmp.Or(cmp.Compare(b.n, a.n), cmp.Compare(a.name, b.name))
	})
	var each []string
	for i, e := range t {
		if i >= max {
			others++
			pods += e.n
			continue
		}
		each = append(each, fmt.Sprintf("%s (%d)", cmp.Or(e.name, unnamed), e.n))
	}
	return strings.Join(each, ", "), others, pods
}

const (
	maxNodesInLine  = 3
	maxPodGroupRows = 15
)

// observedPodGroups gives one line per state and reason: how many pods, on which nodes and of
// which revisions. All on one node, or all of the new revision, already points somewhere.
func (m *md) observedPodGroups(groups []evidence.PodGroup, add func(string)) {
	type line struct {
		evidence.PodGroup
		nodes, revisions tally
	}
	var lines []*line
	for _, g := range groups {
		i := slices.IndexFunc(lines, func(l *line) bool { return l.State == g.State && l.Reason == g.Reason })
		if i < 0 {
			i = len(lines)
			lines = append(lines, &line{PodGroup: evidence.PodGroup{State: g.State, Reason: g.Reason}})
		}
		lines[i].Count += g.Count
		lines[i].nodes.add(g.Node, g.Count)
		lines[i].revisions.add(g.Revision, g.Count)
	}
	for _, l := range lines {
		parts, sep := []string{fmt.Sprint(l.Count)}, ", "
		switch {
		case l.State == evidence.PodStateReady: // where the healthy ones are says little
		case len(l.nodes) > 1:
			sep = "; "
			names, others, pods := l.nodes.list(maxNodesInLine, m.msg.T("without a node"))
			if others > 0 {
				names += m.msg.Tf(" and %d other node(s) (%d)", others, pods)
			}
			parts = append(parts, m.msg.Tf("by node: %s", names))
		case l.nodes[0].name == "":
			parts = append(parts, m.msg.T("without a node"))
		case l.Count == 1:
			parts = append(parts, m.msg.Tf("on node %s", l.nodes[0].name))
		default:
			parts = append(parts, m.msg.Tf("all on node %s", l.nodes[0].name))
		}
		if len(l.revisions) > 1 {
			sep = "; "
			names, _, _ := l.revisions.list(len(l.revisions), "-")
			parts = append(parts, m.msg.Tf("by revision: %s", names))
		} else if name := l.revisions[0].name; name != "" {
			parts = append(parts, m.msg.Tf("revision %s", name))
		}
		add(m.msg.Tf("Pods %s: %s", m.podState(l.PodGroup), strings.Join(parts, sep)))
	}
}

// podGroups is the table of all the pods. The ready ones take one line per revision, always
// shown: without them, the others have nothing to be compared with.
func (m *md) podGroups(groups []evidence.PodGroup) {
	if len(groups) == 0 {
		return
	}
	var others, ready []evidence.PodGroup
	nodes := map[string]int{} // of the ready pods of each revision
	for _, g := range groups {
		if g.State != evidence.PodStateReady {
			others = append(others, g)
			continue
		}
		nodes[g.Revision]++
		if i := slices.IndexFunc(ready, func(r evidence.PodGroup) bool { return r.Revision == g.Revision }); i >= 0 {
			ready[i].Count += g.Count
		} else {
			ready = append(ready, g)
		}
	}
	left, pods := max(len(others)-maxPodGroupRows, 0), 0
	for _, g := range others[len(others)-left:] {
		pods += g.Count
	}

	m.f("### %s\n\n", m.msg.T("All the pods, by state"))
	m.staleStatus()
	m.f("%s\n|---|---|---|---|\n", m.msg.T("| State | Revision | Node | Pods |"))
	for _, g := range slices.Concat(others[:len(others)-left], ready) {
		node := cmp.Or(g.Node, m.msg.T("not scheduled"))
		if n := nodes[g.Revision]; g.State == evidence.PodStateReady && n > 1 {
			node = m.msg.Tf("%d nodes", n)
		}
		m.f("| %s | %s | %s | %d |\n", cell(upperFirst(m.podState(g))), orDefault(g.Revision, "-"), node, g.Count)
	}
	if left > 0 {
		m.f("\n%s\n", m.msg.Tf("Left out of the table: %d pod(s), in %d other combination(s) of state, revision and node. All of them are in `deployment.podGroups`, in `evidence.json`.", pods, left))
	}
	m.f("\n")
}
