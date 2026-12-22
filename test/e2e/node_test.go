//go:build e2e

package e2e

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

// TestLostNode needs a node that is down (make e2e-node): its package and the one of
// a Deployment with two pods on it name the node as the cause, within the default
// --timeout, although the kubelet answers no log. A pod of another node, waiting for
// a volume of this one, names the node too.
func TestLostNode(t *testing.T) {
	kc, node := os.Getenv("TRIAGEM_KUBECONFIG"), os.Getenv("TRIAGEM_LOST_NODE")
	if kc == "" || node == "" {
		t.Skip("set TRIAGEM_KUBECONFIG and TRIAGEM_LOST_NODE (make e2e-node)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	c := collect.New(cs)
	output := t.TempDir()

	waiting, err := c.CollectPod(ctx, ns, "volume-waiting")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := report.Write(output, waiting, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	checkCitations(t, dir, waiting)
	if got := findingCodes(waiting); !slices.Equal(got, []string{evidence.FindingVolumeNotMounting}) {
		t.Fatalf("volume-waiting: hypotheses = %v", got)
	}
	if f := waiting.Findings[0]; !strings.Contains(f.Text, "it is still attached to node "+node+" for pod volume-holder, and that node lost contact") {
		t.Errorf("volume-waiting: %s", f.Text)
	}

	check := func(p *evidence.Package) evidence.Finding {
		t.Helper()
		dir, err := report.Write(output, p, time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		checkNoLeak(t, dir)
		checkCitations(t, dir, p)
		if got := findingCodes(p); !slices.Equal(got, []string{evidence.FindingNodeNotReady}) {
			t.Fatalf("%s: hypotheses = %v, want only %s", p.Target, got, evidence.FindingNodeNotReady)
		}
		if !slices.ContainsFunc(p.Notes, func(n evidence.Item) bool { return n.Code == evidence.NotePodStatusStale }) {
			t.Errorf("%s: no warning about stale statuses", p.Target)
		}
		if f := p.Findings[0]; f.Object != "Node/"+node || !strings.Contains(f.Text, "lost contact with the control plane") {
			t.Errorf("%s: %+v", p.Target, f)
		}
		return p.Findings[0]
	}

	p, err := c.CollectNode(ctx, node)
	if err != nil {
		t.Fatal(err)
	}
	check(p)

	start := time.Now()
	p, err = c.CollectDeployment(ctx, ns, "nodelost", 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("deployment collected in %s", time.Since(start).Round(100*time.Millisecond))
	f := check(p)
	if len(p.Subpackages) != 2 {
		t.Fatalf("%d pods collected, want 2", len(p.Subpackages))
	}
	for _, sp := range p.Subpackages {
		if !strings.Contains(f.Text, sp.Package.Pod.Name) {
			t.Errorf("the hypothesis does not name pod %s: %s", sp.Package.Pod.Name, f.Text)
		}
		var logs []string
		for _, g := range sp.Package.Gaps {
			if g.Code == evidence.GapLogUnavailable {
				logs = append(logs, g.Text)
			}
		}
		if len(logs) != 1 || !strings.Contains(logs[0], "its kubelet did not answer") {
			t.Errorf("pod %s: log gaps = %q", sp.Package.Pod.Name, logs)
		}
	}
}
