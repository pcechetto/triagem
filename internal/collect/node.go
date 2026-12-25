package collect

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sort"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	resourcehelper "k8s.io/component-helpers/resource"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Node events that go into a pod's package: lifecycle and pressure. Routine
// ones (NodeHasSufficientMemory, RegisteredNode, NodeAllocatableEnforced...)
// only confirm a normal state and stay in the node's own package.
var nodeEventsRelevantToPod = map[string]bool{
	"Starting": true, "Rebooted": true, "NodeNotReady": true, "NodeReady": true,
	"NodeNotSchedulable": true, "EvictionThresholdMet": true, "SystemOOM": true,
	"NodeHasInsufficientMemory": true, "NodeHasDiskPressure": true, "NodeHasInsufficientPID": true,
	"ContainerGCFailed": true, "ImageGCFailed": true, "FreeDiskSpaceFailed": true,
}

// CollectNode builds the package of a node.
func (c *Collector) CollectNode(ctx context.Context, name string) (*evidence.Package, error) {
	run := c.newRun("node", name)
	if err := c.collectNode(ctx, name, "", run); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, &apierrors.StatusError{ErrStatus: metav1.Status{Reason: metav1.StatusReasonNotFound, Code: http.StatusNotFound,
				Message: c.Msg.Tf("node %s not found (check the name and the context)", name) + c.likeNodes(ctx, name)}}
		}
		return nil, fmt.Errorf(c.Msg.T("reading node %s: %w"), name, err)
	}
	run.finish()
	return run.p, nil
}

// likeNodes completes the error of a node that was not found with the ones that the person
// may have meant: an alert may have only the start of the name, a longer one with the domain,
// or the address. "" when there is none or the nodes cannot be listed.
func (c *Collector) likeNodes(ctx context.Context, name string) string {
	if len(name) < 3 {
		return ""
	}
	list, err := c.CS.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return ""
	}
	const most = 5
	var like []string
	for _, n := range list.Items {
		if strings.Contains(n.Name, name) || strings.HasPrefix(name, n.Name+".") ||
			slices.ContainsFunc(n.Status.Addresses, func(a corev1.NodeAddress) bool { return a.Address == name }) {
			like = append(like, n.Name)
		}
	}
	if len(like) == 0 {
		return ""
	}
	more := ""
	if len(like) > most {
		like, more = like[:most], fmt.Sprintf(", ... (%d)", len(like))
	}
	return c.Msg.Tf("; the cluster has: %s", strings.Join(like, ", ")+more)
}

// collectNode fills p.Node. Empty podNS = the node's own package (complete); with
// a namespace = the node as seen from a pod in that namespace (reduced to what
// helps understand the pod). It returns an error only if the Node cannot be read.
func (c *Collector) collectNode(ctx context.Context, name, podNS string, run *collectRun) error {
	node, err := c.readNode(ctx, run.reads, name)
	if err != nil {
		return err
	}
	p := run.p
	r := summarizeNode(node)
	p.Node = r

	if podNS == "" {
		if data, err := NodeYAML(node); err == nil {
			p.AddFile("node.yaml", data)
		} else {
			p.Gap(evidence.GapRawManifestFailed, c.Msg.Tf("node.yaml not generated: %v", err))
		}
	}

	list, err := readOnce(run.reads, readNodePods, "", name, func() (*corev1.PodList, error) {
		return c.CS.CoreV1().Pods(metav1.NamespaceAll).List(ctx, metav1.ListOptions{
			FieldSelector: fields.OneTermEqualSelector("spec.nodeName", name).String(),
		})
	})
	if err != nil {
		run.unread(evidence.GapPodsNotListed, err, c.Msg.Tf("pods of node %s not listed: %v", name, err))
	} else {
		var pods []corev1.Pod
		for _, pod := range list.Items {
			if pod.Spec.NodeName == name { // the fake ignores field selectors
				pods = append(pods, pod)
			}
		}
		r.Allocation = allocation(node.Status.Allocatable, pods)
		all := nodePods(pods, 0)
		if podNS == "" {
			r.Pods = all
		} else {
			r.Pods = selectNodePods(all, podNS, c.MaxNodePods)
			r.PodSelection = c.Msg.Tf("pods in namespace %s, pods with restarts or not ready, those of the network plugin, and the %d largest by memory request", podNS, c.MaxNodePods)
			r.PodsOmitted = len(all) - len(r.Pods)
		}
	}

	if evs, err := c.nodeEvents(ctx, run.reads, name); err == nil {
		if podNS != "" {
			var rel []corev1.Event
			for _, ev := range evs {
				if ev.Type == corev1.EventTypeWarning || nodeEventsRelevantToPod[ev.Reason] {
					rel = append(rel, ev)
				}
			}
			evs = rel
		}
		run.addEvents(evs)
	} else {
		run.unread(evidence.GapEventsNotListed, err, c.Msg.Tf("events of node %s not listed: %v", name, err))
	}

	m, err := readOnce(run.reads, readNodeMetrics, "", name, func() (*evidence.NodeMetrics, error) {
		return c.NodeMetrics(ctx, name)
	})
	if err == nil {
		r.Metrics = m
	} else {
		c.metricsGap(ctx, run, "Node/"+name, err)
	}
	return nil
}

func summarizeNode(node *corev1.Node) *evidence.Node {
	ni := node.Status.NodeInfo
	r := &evidence.Node{
		Name:          node.Name,
		Unschedulable: node.Spec.Unschedulable,
		Capacity:      resources(node.Status.Capacity),
		Allocatable:   resources(node.Status.Allocatable),
		Info: &evidence.NodeInfo{
			Kernel: ni.KernelVersion, OS: ni.OSImage, Kubelet: ni.KubeletVersion,
			Runtime: ni.ContainerRuntimeVersion, Architecture: ni.Architecture,
		},
	}
	for _, cnd := range node.Status.Conditions {
		r.Conditions = append(r.Conditions, evidence.Condition{
			Type: string(cnd.Type), Status: string(cnd.Status),
			Reason: cnd.Reason, Message: maskMessage(cnd.Message),
			LastTransition: utc(cnd.LastTransitionTime.Time),
		})
	}
	for _, t := range node.Spec.Taints {
		s := t.Key
		if t.Value != "" {
			s += "=" + t.Value
		}
		r.Taints = append(r.Taints, s+":"+string(t.Effect))
	}
	return r
}

// selectNodePods keeps, in a pod's package: those in the same namespace, those in
// any namespace with restarts or not ready (one that ended is not), those of the network
// plugin, which the pod needs to start, and the max largest by memory request (the
// neighbors that reserve the most). The rest becomes a count.
func selectNodePods(all []evidence.PodSummary, ns string, max int) []evidence.PodSummary {
	keep := map[int]bool{}
	for i, pd := range all {
		if pd.Namespace == ns || pd.Restarts > 0 || pd.NetworkPlugin() || ((pd.Phase == "Running" || pd.Phase == "Pending") && notAllReady(pd.Ready)) {
			keep[i] = true
		}
	}
	idx := make([]int, len(all))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		qa, _ := resource.ParseQuantity(orDefault(all[idx[a]].MemoryRequest, "0"))
		qb, _ := resource.ParseQuantity(orDefault(all[idx[b]].MemoryRequest, "0"))
		return qa.Cmp(qb) > 0
	})
	for n, i := range idx {
		if n >= max {
			break
		}
		keep[i] = true
	}
	var out []evidence.PodSummary
	for i, pd := range all {
		if keep[i] {
			out = append(out, pd)
		}
	}
	return out
}

func notAllReady(ready string) bool {
	var a, b int
	if _, err := fmt.Sscanf(ready, "%d/%d", &a, &b); err != nil {
		return false
	}
	return a < b
}

func terminated(pod corev1.Pod) bool {
	return pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed
}

// allocation sums requests and limits of non-terminated pods, like
// "kubectl describe node". It is this sum of requests, not the real usage, that
// the scheduler compares with allocatable.
func allocation(allocatable corev1.ResourceList, pods []corev1.Pod) []evidence.Allocation {
	req, lim := corev1.ResourceList{}, corev1.ResourceList{}
	active := 0
	for i := range pods {
		if terminated(pods[i]) {
			continue
		}
		active++
		sum(req, resourcehelper.PodRequests(&pods[i], resourcehelper.PodResourcesOptions{}))
		sum(lim, resourcehelper.PodLimits(&pods[i], resourcehelper.PodResourcesOptions{}))
	}

	var out []evidence.Allocation
	for _, name := range []corev1.ResourceName{corev1.ResourceCPU, corev1.ResourceMemory, corev1.ResourceEphemeralStorage, corev1.ResourcePods} {
		total, ok := allocatable[name]
		if !ok {
			continue
		}
		a := evidence.Allocation{Resource: string(name), Allocatable: total.String()}
		if name == corev1.ResourcePods {
			q := resource.NewQuantity(int64(active), resource.DecimalSI)
			a.Requests, a.PctRequests = q.String(), pct(*q, total)
		} else {
			rq, lm := req[name], lim[name]
			a.Requests, a.PctRequests = rq.String(), pct(rq, total)
			a.Limits, a.PctLimits = lm.String(), pct(lm, total)
		}
		out = append(out, a)
	}
	return out
}

func sum(dst, src corev1.ResourceList) {
	for k, v := range src {
		current := dst[k]
		current.Add(v)
		dst[k] = current
	}
}

func pct(v, total resource.Quantity) float64 {
	t := total.AsApproximateFloat64()
	if t == 0 {
		return 0
	}
	return math.Round(v.AsApproximateFloat64()/t*1000) / 10
}

func nodePods(pods []corev1.Pod, max int) []evidence.PodSummary {
	out := make([]evidence.PodSummary, 0, len(pods))
	for _, pod := range pods {
		var restarts int32
		var reason string
		var latest metav1.Time
		sidecars := sidecarNames(&pod)
		all := append(append([]corev1.ContainerStatus{}, pod.Status.InitContainerStatuses...), pod.Status.ContainerStatuses...)
		for i, st := range all {
			// The restarts of an init container that did its work are a problem that ended.
			if t := st.State.Terminated; i < len(pod.Status.InitContainerStatuses) && !sidecars[st.Name] && t != nil && t.ExitCode == 0 {
				continue
			}
			restarts += st.RestartCount
			if t := st.LastTerminationState.Terminated; t != nil && !t.FinishedAt.Before(&latest) {
				latest, reason = t.FinishedAt, t.Reason
			}
		}
		for _, st := range all {
			// The init containers come first: the others wait for them, with PodInitializing.
			if reason == "" && st.State.Waiting != nil {
				reason = st.State.Waiting.Reason
			}
		}
		if reason == "" {
			reason = pod.Status.Reason // Evicted, for one
		}
		for _, cnd := range pod.Status.Conditions {
			if reason == "" && cnd.Type == corev1.PodScheduled && cnd.Status == corev1.ConditionFalse {
				reason = cnd.Reason // Unschedulable or SchedulingGated
			}
		}
		pd := evidence.PodSummary{
			Deleting:  pod.DeletionTimestamp != nil,
			Namespace: pod.Namespace, Name: pod.Name, Phase: string(pod.Status.Phase),
			Ready:    readyCount(&pod),
			Restarts: restarts, LastReason: reason,
		}
		if q, ok := resourcehelper.PodRequests(&pod, resourcehelper.PodResourcesOptions{})[corev1.ResourceMemory]; ok {
			pd.MemoryRequest = q.String()
		}
		out = append(out, pd)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Restarts != out[j].Restarts {
			return out[i].Restarts > out[j].Restarts
		}
		if out[i].Namespace != out[j].Namespace {
			return out[i].Namespace < out[j].Namespace
		}
		return out[i].Name < out[j].Name
	})
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	return out
}
