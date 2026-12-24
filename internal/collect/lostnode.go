package collect

import (
	"context"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/pcechetto/triagem/internal/evidence"
)

// OnlyLostNode returns the node of a pod about which the rules say nothing but that its
// node lost contact, or an old kill for memory; otherwise "". It reads the pod, its events and the node: what the rules
// need, and a fraction of a collection. All the pods of a node that goes down alert
// together, and the client has a limit of requests per second.
//
// An error also returns "": the collection that follows says what is wrong.
func (c *Collector) OnlyLostNode(ctx context.Context, ns, name string) string {
	pod, err := c.CS.CoreV1().Pods(ns).Get(ctx, name, metav1.GetOptions{})
	if err != nil || pod.Spec.NodeName == "" {
		return ""
	}
	node, err := c.CS.CoreV1().Nodes().Get(ctx, pod.Spec.NodeName, metav1.GetOptions{})
	if err != nil {
		return ""
	}
	run := c.newRun("pod", ns+"/"+name)
	run.p.Node = summarizeNode(node)
	if !run.p.Node.LostContact() {
		return ""
	}
	run.p.Pod = summarizePod(pod)
	for _, uid := range podUIDs(pod) {
		evs, err := c.eventsByUID(ctx, run.reads, ns, uid)
		if err != nil {
			return ""
		}
		run.addEvents(evs)
	}
	if pod.Status.Phase == corev1.PodPending {
		c.collectClaims(ctx, pod, run) // of a volume that is not bound
	}
	run.finish()
	return LostNodeOf(run.p)
}

// LostNodeOf is the same question about a collected package. An interrupted one may lack
// what the rules need to say more.
func LostNodeOf(p *evidence.Package) string {
	if p.Kind != "pod" || p.Interrupted || !p.Node.LostContact() {
		return ""
	}
	for _, f := range p.Findings {
		if f.Code != evidence.FindingNodeNotReady && !oldMemoryKill(p, f) {
			return ""
		}
	}
	return p.Node.Name
}

// oldKill is how long before its node went down a kill for memory is another matter.
const oldKill = time.Hour

// oldMemoryKill tells whether the finding is about a container that was killed for memory
// long before the node went down, and ran since then: Kubernetes shows its last
// termination for as long as it runs.
func oldMemoryKill(p *evidence.Package, f evidence.Finding) bool {
	if f.Code != evidence.FindingMemoryLimitExceeded {
		return false
	}
	var down *time.Time
	for _, c := range p.Node.Conditions {
		if c.Type == "Ready" {
			down = c.LastTransition
		}
	}
	for _, c := range p.Pod.Containers {
		if c.Name == f.Container {
			t := c.LastTermination
			return down != nil && c.State.Type == "running" && t != nil && t.FinishedAt != nil && down.Sub(*t.FinishedAt) >= oldKill
		}
	}
	return false
}
