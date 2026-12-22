package collect

import (
	"context"
	"regexp"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The attach/detach controller names the pods that hold a volume when they are in
// the namespace of the waiting pod. The beginning of the message changed ("Multi-Attach
// error for volume", then "Waiting for detach for volume"); this part did not.
var volumeInUse = regexp.MustCompile(`for volume "([^"]+)" Volume is already used by pod\(s\) (.+?)(?: and \d+ pod\(s\) in different namespaces)?$`)

// maxHolders limits the extra reads. A ReadWriteOnce volume has more than one holder
// only when they share a node.
const maxHolders = 3

// collectHolders reads the pods that keep a volume of the pod attached to another
// node, and whether that node is ready. It only reads something when an event names
// them. A pod that is gone by now is not a gap: the event is older than its removal.
func (c *Collector) collectHolders(ctx context.Context, pod *corev1.Pod, run *collectRun) {
	if pod.Status.Phase != corev1.PodPending {
		return // the volumes are mounted by now
	}
	p := run.p
	nodes := map[string]string{} // name -> status of the condition Ready
	for i := range p.Pod.Claims {
		cl := &p.Pod.Claims[i]
		for _, name := range holderNames(p.Events, cl.VolumeName) {
			h, err := c.CS.CoreV1().Pods(pod.Namespace).Get(ctx, name, metav1.GetOptions{})
			if apierrors.IsNotFound(err) {
				continue
			}
			if err != nil {
				run.unread(evidence.GapVolumeHolderNotRead, err, c.Msg.Tf("pod %s, which holds volume %s, not read: %v", name, cl.VolumeName, err))
				continue
			}
			held := evidence.Holder{Pod: h.Name, Phase: string(h.Status.Phase), Owner: controllerOf(h), Node: h.Spec.NodeName}
			if h.DeletionTimestamp != nil {
				held.DeletionTimestamp = utc(h.DeletionTimestamp.Time)
			}
			if held.Node != "" {
				ready, seen := nodes[held.Node]
				if !seen {
					if ready, err = c.nodeReady(ctx, held.Node); err != nil {
						run.unread(evidence.GapVolumeHolderNotRead, err, c.Msg.Tf("node %s, to which volume %s is attached, not read: %v", held.Node, cl.VolumeName, err))
					}
					nodes[held.Node] = ready
				}
				held.NodeReady = ready
			}
			cl.HeldBy = append(cl.HeldBy, held)
		}
	}
}

// holderNames returns the pods named in the latest event about who uses the volume.
func holderNames(events []evidence.Event, volume string) []string {
	var last *evidence.Event
	var names []string
	for i := range events {
		e := &events[i]
		if volume == "" || e.Reason != "FailedAttachVolume" || last != nil && e.At().Before(last.At()) {
			continue
		}
		if m := volumeInUse.FindStringSubmatch(e.Message); m != nil && m[1] == volume {
			last, names = e, strings.Split(m[2], ", ")
		}
	}
	return names[:min(len(names), maxHolders)]
}

func (c *Collector) nodeReady(ctx context.Context, name string) (string, error) {
	n, err := c.CS.CoreV1().Nodes().Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(n.Status.Conditions, func(cnd corev1.NodeCondition) bool { return cnd.Type == corev1.NodeReady })
	if i < 0 {
		return "", nil
	}
	return string(n.Status.Conditions[i].Status), nil
}

// controllerOf returns Kind/name of the pod's controller. The ReplicaSet of a
// Deployment is named <deployment>-<pod-template-hash>, so no other read is needed.
func controllerOf(pod *corev1.Pod) string {
	ref := metav1.GetControllerOf(pod)
	if ref == nil {
		return ""
	}
	if hash := pod.Labels["pod-template-hash"]; ref.Kind == "ReplicaSet" && hash != "" {
		if d, ok := strings.CutSuffix(ref.Name, "-"+hash); ok {
			return "Deployment/" + d
		}
	}
	return ref.Kind + "/" + ref.Name
}
