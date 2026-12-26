//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

// TestManyReplicas collects a rollout of 28 replicas that stopped halfway
// (scenarios/18-rollout.yaml): the package counts the 35 pods, not only the 5 collected,
// takes pods of both nodes, and says once the hypothesis that the 5 share.
func TestManyReplicas(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("set TRIAGEM_KUBECONFIG to the ServiceAccount kubeconfig (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	for {
		p, err := collect.New(cs).CollectDeployment(ctx, ns, "rollout", 5)
		if err == nil {
			err = rolloutStopped(p)
		}
		if err == nil {
			dir, werr := report.Write(t.TempDir(), p, time.UTC)
			if werr != nil {
				t.Fatal(werr)
			}
			summary, rerr := os.ReadFile(filepath.Join(dir, "summary.md"))
			if rerr != nil {
				t.Fatal(rerr)
			}
			// A log that could not be read in time changes the text of one pod, and keeps it apart.
			n := strings.Count(string(summary), "\n### "+evidence.FindingContainerCrashing+":")
			if n == 1 {
				checkNoLeak(t, dir)
				checkCitations(t, dir, p)
				return
			}
			err = fmt.Errorf("summary.md has the hypothesis %d times, want 1", n)
		}
		select {
		case <-ctx.Done():
			t.Fatalf("the rollout did not reach the expected state in time: %v", err)
		case <-time.After(10 * time.Second):
		}
	}
}

// rolloutStopped tells what is missing in the package of the stopped rollout.
func rolloutStopped(p *evidence.Package) error {
	ready, failing := map[string]int{}, map[string]int{} // pods by revision
	nodes := map[string]bool{}                           // with failing pods
	for _, g := range p.Deployment.PodGroups {
		if g.State == evidence.PodStateReady {
			ready[g.Revision] += g.Count
			continue
		}
		failing[g.Revision] += g.Count
		nodes[g.Node] = true
	}
	if len(ready) != 1 || len(failing) != 1 || len(nodes) != 2 {
		return fmt.Errorf("want ready pods of one revision, and failing pods of another on 2 nodes: %+v", p.Deployment.PodGroups)
	}
	for rev, n := range ready {
		if n != 21 || failing[rev] != 0 {
			return fmt.Errorf("want 21 ready pods, all of the old revision: %+v", p.Deployment.PodGroups)
		}
	}
	for _, n := range failing {
		if n != 14 {
			return fmt.Errorf("want 14 failing pods: %+v", p.Deployment.PodGroups)
		}
	}

	collected := map[string]bool{}
	for _, sp := range p.Subpackages {
		if sp.Package.Node != nil {
			collected[sp.Package.Node.Name] = true
		}
	}
	if len(p.Subpackages) != 5 || len(collected) != 2 {
		return fmt.Errorf("want 5 pods collected, of 2 nodes: %d pods, nodes %v", len(p.Subpackages), collected)
	}
	codes := findingCodes(p)
	if len(codes) != 5 {
		return fmt.Errorf("want one hypothesis for each collected pod: %v", codes)
	}
	for _, c := range codes {
		if c != evidence.FindingContainerCrashing {
			return fmt.Errorf("want only %s: %v", evidence.FindingContainerCrashing, codes)
		}
	}
	return nil
}
