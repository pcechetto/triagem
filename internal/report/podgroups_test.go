package report

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

func group(state, reason, revision, node string, count int) evidence.PodGroup {
	return evidence.PodGroup{State: state, Reason: reason, Revision: revision, Node: node, Count: count}
}

// One line for each state and reason, which points to the node and the revision.
func TestObservedPodGroups(t *testing.T) {
	const notReady, ready, waiting, pending = evidence.PodStateNotReady, evidence.PodStateReady, evidence.PodStateWaiting, evidence.PodStatePending
	for _, c := range []struct {
		name   string
		lang   i18n.Lang
		groups []evidence.PodGroup
		want   []string
	}{
		{"one node", i18n.Portuguese, []evidence.PodGroup{group(notReady, "", "1", "worker2", 9), group(ready, "", "1", "worker", 10), group(ready, "", "1", "worker3", 9)},
			[]string{"Pods não prontos: 9, todos no nó worker2, revisão 1", "Pods prontos: 19, revisão 1"}},
		{"new revision, on many nodes", i18n.English, []evidence.PodGroup{
			group(waiting, "CrashLoopBackOff", "2", "n1", 5), group(waiting, "CrashLoopBackOff", "2", "n2", 5), group(waiting, "CrashLoopBackOff", "2", "n4", 2),
			group(waiting, "CrashLoopBackOff", "2", "n3", 2), group(waiting, "CrashLoopBackOff", "2", "n5", 1), group(waiting, "ImagePullBackOff", "2", "n1", 1), group(ready, "", "1", "n1", 21)},
			[]string{"Pods with a container in waiting (CrashLoopBackOff): 15; by node: n1 (5), n2 (5), n3 (2) and 2 other node(s) (3); revision 2",
				"Pods with a container in waiting (ImagePullBackOff): 1, on node n1, revision 2", "Pods ready: 21, revision 1"}},
		{"without a node", i18n.English, []evidence.PodGroup{group(pending, "Unschedulable", "1", "", 8)},
			[]string{"Pods Pending (Unschedulable): 8, without a node, revision 1"}},
		{"both revisions, and one without a node", i18n.English, []evidence.PodGroup{group(pending, "", "2", "", 3), group(pending, "", "1", "n1", 1)},
			[]string{"Pods Pending: 4; by node: without a node (3), n1 (1); by revision: 2 (3), 1 (1)"}},
		{"the ReplicaSets were not listed", i18n.English, []evidence.PodGroup{group(notReady, "", "", "n1", 2)}, []string{"Pods not ready: 2, all on node n1"}},
		{"a state of a later version", i18n.English, []evidence.PodGroup{group("New", "Why", "1", "n1", 2)}, []string{"Pods New (Why): 2, all on node n1, revision 1"}},
		{"an older package", i18n.English, nil, nil},
	} {
		p := evidence.NewPackage("deploy", "lab/web", time.Now())
		p.Language, p.Deployment = string(c.lang), &evidence.Deployment{PodGroups: c.groups}
		got := slices.DeleteFunc(Observed(p, time.UTC), func(s string) bool {
			return !strings.HasPrefix(s, "Pods ") || strings.HasPrefix(s, "Pods of the") || strings.HasPrefix(s, "Pods do ")
		})
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got\n%s\nwant\n%s", c.name, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
		}
	}
}

func TestPodGroupsTable(t *testing.T) {
	p := deployPackage(i18n.Printer{})
	var groups []evidence.PodGroup
	for i := range 17 {
		groups = append(groups, evidence.PodGroup{State: evidence.PodStateNotReady, Revision: "2", Node: fmt.Sprintf("n%02d", i), Count: 20 - i})
	}
	p.Deployment.PodGroups = append(groups,
		evidence.PodGroup{State: evidence.PodStateReady, Revision: "1", Node: "a", Count: 3},
		evidence.PodGroup{State: evidence.PodStateReady, Revision: "2", Node: "a", Count: 2},
		evidence.PodGroup{State: evidence.PodStateReady, Revision: "1", Node: "b", Count: 1})
	got := rendered(p)
	_, got, _ = strings.Cut(got, "### All the pods, by state\n")
	got, _, _ = strings.Cut(got, "### Collected pods")
	if rows := strings.Count(got, "| Not ready | 2 | n"); rows != 15 {
		t.Errorf("%d rows, want 15", rows)
	}
	if want := "| Not ready | 2 | n14 | 6 |\n| Ready | 1 | 2 nodes | 4 |\n| Ready | 2 | a | 2 |\n\nLeft out of the table: 9 pod(s), in 2 other combination(s)"; !strings.Contains(got, want) {
		t.Errorf("want %q:\n%s", want, got)
	}

	p.Deployment.PodGroups = nil
	if strings.Contains(rendered(p), "by state") {
		t.Error("a table without the counts")
	}
}
