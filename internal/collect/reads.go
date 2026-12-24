package collect

import (
	"context"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// reads keeps the answers of the API server during one collection. The pods of a
// Deployment have the same owners, and often the same node: without it, each pod asks for
// them again, one request at a time. It must not outlive the collection, whose package
// says when it was made, and only one goroutine uses it.
//
// The packages of all the pods share the answers: nothing may change them.
type reads map[readKey]answer

type readKey struct{ kind, ns, name string }

type answer struct {
	value any
	err   error
}

// Kinds of what is read about a node.
const (
	readNode        = "node"
	readNodePods    = "pods of node"
	readNodeEvents  = "events of node"
	readNodeMetrics = "metrics of node"
)

// readOnce returns the answer that the collection already has, or asks for it. A refusal
// and an object that does not exist are answers too. Any other error may not happen again,
// so the next pod asks again.
func readOnce[T any](rd reads, kind, ns, name string, ask func() (T, error)) (T, error) {
	key := readKey{kind, ns, name}
	if a, ok := rd[key]; ok {
		return a.value.(T), a.err
	}
	v, err := ask()
	if err == nil || apierrors.IsNotFound(err) || apierrors.IsForbidden(err) {
		rd[key] = answer{v, err}
	}
	return v, err
}

// forgetNode makes the next pod read the node again: its kubelet did not answer, and the
// node may have lost contact after it was read.
func (rd reads) forgetNode(name string) {
	for _, kind := range []string{readNode, readNodePods, readNodeEvents, readNodeMetrics} {
		delete(rd, readKey{kind, "", name})
	}
}

func (c *Collector) readPod(ctx context.Context, rd reads, ns, name string) (*corev1.Pod, error) {
	return readOnce(rd, "pod", ns, name, func() (*corev1.Pod, error) {
		return c.CS.CoreV1().Pods(ns).Get(ctx, name, metav1.GetOptions{})
	})
}

func (c *Collector) readClaim(ctx context.Context, rd reads, ns, name string) (*corev1.PersistentVolumeClaim, error) {
	return readOnce(rd, "claim", ns, name, func() (*corev1.PersistentVolumeClaim, error) {
		return c.CS.CoreV1().PersistentVolumeClaims(ns).Get(ctx, name, metav1.GetOptions{})
	})
}

func (c *Collector) readReplicaSet(ctx context.Context, rd reads, ns, name string) (*appsv1.ReplicaSet, error) {
	return readOnce(rd, "replicaset", ns, name, func() (*appsv1.ReplicaSet, error) {
		return c.CS.AppsV1().ReplicaSets(ns).Get(ctx, name, metav1.GetOptions{})
	})
}

func (c *Collector) readDeployment(ctx context.Context, rd reads, ns, name string) (*appsv1.Deployment, error) {
	return readOnce(rd, "deployment", ns, name, func() (*appsv1.Deployment, error) {
		return c.CS.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
	})
}

func (c *Collector) readNode(ctx context.Context, rd reads, name string) (*corev1.Node, error) {
	return readOnce(rd, readNode, "", name, func() (*corev1.Node, error) {
		return c.CS.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	})
}
