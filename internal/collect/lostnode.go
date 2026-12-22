package collect

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/pcechetto/triagem/internal/evidence"
)

// OnlyLostNode returns the node of a pod about which the rules say nothing but that its
// node lost contact, or "". It reads the pod, its events and the node: what the rules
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
	evs, err := c.eventsByUID(ctx, ns, pod.UID)
	if err != nil {
		return ""
	}
	run.addEvents(evs)
	if pod.Status.Phase == corev1.PodPending {
		c.collectClaims(ctx, pod, run) // of a volume that is not bound
	}
	run.finish()
	return LostNodeOf(run.p)
}

// LostNodeOf is the same question about a collected package. An interrupted one may lack
// what the rules need to say more.
func LostNodeOf(p *evidence.Package) string {
	if p.Kind != "pod" || p.Interrupted || !p.Node.LostContact() || len(p.Findings) != 1 || p.Findings[0].Code != evidence.FindingNodeNotReady {
		return ""
	}
	return p.Node.Name
}
