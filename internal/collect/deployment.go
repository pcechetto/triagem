package collect

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

const revisionAnnotation = "deployment.kubernetes.io/revision"

// CollectDeployment builds the package of a Deployment: rollout status,
// ReplicaSets, events and one subpackage per problematic pod (up to maxPods).
func (c *Collector) CollectDeployment(ctx context.Context, ns, name string, maxPods int) (*evidence.Package, error) {
	return c.collectDeployment(ctx, ns, name, maxPods, "", reads{})
}

// oldPod: name of a pod that no longer exists; its events are still looked up by name.
// rd: what the collection has already read, the Deployment for example.
func (c *Collector) collectDeployment(ctx context.Context, ns, name string, maxPods int, oldPod string, rd reads) (*evidence.Package, error) {
	d, err := c.readDeployment(ctx, rd, ns, name)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return nil, fmt.Errorf(c.Msg.T("deployment %s/%s not found (check namespace and context)"), ns, name)
		}
		return nil, fmt.Errorf(c.Msg.T("reading deployment %s/%s: %w"), ns, name, err)
	}

	run := c.newRun("deploy", ns+"/"+name)
	run.reads = rd
	run.p.Parameters.MaxPods = maxPods
	p := run.p
	r := &evidence.Deployment{
		Namespace:   d.Namespace,
		Name:        d.Name,
		UID:         string(d.UID),
		Revision:    d.Annotations[revisionAnnotation],
		Strategy:    string(d.Spec.Strategy.Type),
		CreatedAt:   d.CreationTimestamp.Time.UTC(),
		Desired:     1,
		Ready:       d.Status.ReadyReplicas,
		Updated:     d.Status.UpdatedReplicas,
		Available:   d.Status.AvailableReplicas,
		Unavailable: d.Status.UnavailableReplicas,
	}
	if d.Spec.Replicas != nil {
		r.Desired = *d.Spec.Replicas
	}
	for _, cnd := range d.Status.Conditions {
		r.Conditions = append(r.Conditions, evidence.Condition{
			Type: string(cnd.Type), Status: string(cnd.Status),
			Reason: cnd.Reason, Message: maskMessage(cnd.Message),
			LastTransition: utc(cnd.LastTransitionTime.Time),
		})
	}
	p.Deployment = r

	if data, err := DeploymentYAML(d); err == nil {
		p.AddFile("deployment.yaml", data)
	} else {
		p.Gap(evidence.GapRawManifestFailed, c.Msg.Tf("deployment.yaml not generated: %v", err))
	}
	if evs, err := c.eventsByUID(ctx, run.reads, ns, d.UID); err == nil {
		run.addEvents(evs)
	} else {
		run.unread(evidence.GapEventsNotListed, err, c.Msg.Tf("deployment events not listed: %v", err))
	}

	selector, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	if err != nil {
		p.Gap(evidence.GapInvalidSelector, c.Msg.Tf("invalid deployment selector: %v", err))
		run.finish()
		return p, nil
	}
	logOpts := metav1.ListOptions{LabelSelector: selector.String()}

	// ReplicaSets: filter by controller owner, not only by label (another
	// controller could use the same labels).
	revisions := map[types.UID]string{}
	list, rsErr := c.CS.AppsV1().ReplicaSets(ns).List(ctx, logOpts)
	if rsErr == nil {
		for i := range list.Items {
			rs := &list.Items[i]
			if !metav1.IsControlledBy(rs, d) {
				continue
			}
			revisions[rs.UID] = rs.Annotations[revisionAnnotation]
			r.ReplicaSets = append(r.ReplicaSets, summarizeRS(rs, r.Revision))
			if evs, err := c.eventsByUID(ctx, run.reads, ns, rs.UID); err == nil {
				run.addEvents(evs)
			} else {
				run.unread(evidence.GapEventsNotListed, err, c.Msg.Tf("events of ReplicaSet %s not listed: %v", rs.Name, err))
			}
		}
		sort.SliceStable(r.ReplicaSets, func(i, j int) bool {
			a, _ := strconv.Atoi(r.ReplicaSets[i].Revision)
			b, _ := strconv.Atoi(r.ReplicaSets[j].Revision)
			return a > b
		})
	}

	podList, err := c.CS.CoreV1().Pods(ns).List(ctx, logOpts)
	var pods []corev1.Pod
	unknown := 0 // pods that may be of the deployment, without its ReplicaSets to tell
	if err == nil {
		for _, pod := range podList.Items {
			if rsErr == nil {
				if ref := metav1.GetControllerOf(&pod); ref != nil {
					if _, ok := revisions[ref.UID]; ok {
						pods = append(pods, pod)
					}
				}
				continue
			}
			switch owner := controllerOf(&pod); {
			case owner == "Deployment/"+name:
				pods = append(pods, pod)
			case strings.HasPrefix(owner, "ReplicaSet/"):
				unknown++
			}
		}
	}
	if rsErr != nil {
		text := c.Msg.Tf("ReplicaSets not listed: %v", rsErr)
		if len(pods) > 0 {
			text += c.Msg.T("; the pods were recognized by the name of their ReplicaSet, <deployment>-<pod-template-hash>")
		}
		if unknown > 0 {
			text += c.Msg.Tf("; %d pod(s) that match the selector were left out, as the name of their ReplicaSet does not tell whether they are of the deployment", unknown)
		}
		run.unread(evidence.GapReplicaSetsNotListed, rsErr, text)
	}
	if err != nil {
		run.unread(evidence.GapPodsNotListed, err, c.Msg.Tf("deployment pods not listed: %v", err))
	} else {
		r.PodsTotal = len(pods)
		for i := range pods {
			if !terminated(pods[i]) && pods[i].DeletionTimestamp == nil {
				r.PodsActive++
			}
		}
		r.PodGroups = podGroups(pods, revisions)
		chosen, criteria := pickPods(pods, maxPods, c.Msg)
		if len(pods) == 0 && unknown > 0 {
			criteria = c.Msg.T("the pods of the deployment are not known, as its ReplicaSets were not listed")
		}
		r.PodSelection = criteria
		r.SelectedPods = nodePods(chosen, 0)
		for i, pod := range chosen {
			if c.Progress != nil && ctx.Err() == nil {
				c.Progress(i+1, len(chosen), pod.Name)
			}
			sp, err := c.collectPod(ctx, ns, pod.Name, run.reads)
			if err != nil {
				run.unread(evidence.GapPodNotCollected, err, c.Msg.Tf("pod %s not collected: %v", pod.Name, err))
				continue
			}
			p.AddSubpackage("pods/"+pod.Name, sp)
			p.Interrupted = p.Interrupted || sp.Interrupted
		}
	}

	if oldPod != "" {
		if evs, err := c.eventsByName(ctx, ns, "Pod", oldPod); err == nil {
			run.addEvents(evs)
			if len(evs) == 0 {
				p.Gap(evidence.GapEventsExpired, c.Msg.Tf("no events of pod %s in namespace %s (events expire, 1h by default)", oldPod, ns))
			}
		} else {
			run.unread(evidence.GapEventsNotListed, err, c.Msg.Tf("events of pod %s not listed: %v", oldPod, err))
		}
	}

	run.finish()
	// Lift the container and log facts of the collected pods to the top: whoever
	// reads only the deployment summary (person or AI) must not miss the pod's OOMKilled.
	// A hypothesis about a node comes once for the node, with all its pods.
	onNode := map[string][]string{}
	for _, sp := range p.Subpackages {
		for _, h := range sp.Package.Findings {
			if strings.HasPrefix(h.Object, "Node/") {
				onNode[h.Code+h.Object] = append(onNode[h.Code+h.Object], sp.Package.Pod.Name)
			}
		}
	}
	for _, sp := range p.Subpackages {
		// The pod list of the deployment is as stale as the pod's package.
		for _, n := range sp.Package.Notes {
			if n.Code == evidence.NotePodStatusStale && !slices.Contains(p.Notes, n) {
				p.Notes = append(p.Notes, n)
			}
		}
		for _, f := range sp.Package.KeyFacts {
			if f.Category == "container" || f.Category == "log" {
				f.Text = c.Msg.Tf("pod %s: %s", sp.Package.Pod.Name, f.Text)
				p.KeyFacts = append(p.KeyFacts, f)
			}
		}
		// And the pod's strongest Warning event, which often holds the cause
		// no rule reads: configmap "x" not found, FailedMount, a startup probe.
		// Its text already names the pod.
		if f, ok := strongestPodEvent(sp.Package); ok {
			p.KeyFacts = append(p.KeyFacts, f)
		}
		// The same for the hypotheses, with the citations pointing into the subpackage.
		for _, h := range sp.Package.Findings {
			if pods := onNode[h.Code+h.Object]; len(pods) > 1 {
				if pods[0] != sp.Package.Pod.Name {
					continue
				}
				h.Text = c.Msg.Tf("pods %s: %s", strings.Join(pods, ", "), h.Text)
			} else {
				h.Text = c.Msg.Tf("pod %s: %s", sp.Package.Pod.Name, h.Text)
			}
			ev := make([]evidence.Citation, len(h.Evidence))
			for i, ci := range h.Evidence {
				ci.File = sp.Dir + "/" + ci.File
				ev[i] = ci
			}
			h.Evidence = ev
			p.Findings = append(p.Findings, h)
		}
	}
	// A node that is not ready comes first, as in the packages of its pods: the
	// replacements of its pods, often Pending, are a consequence.
	sort.SliceStable(p.Findings, func(i, j int) bool {
		return p.Findings[i].Code == evidence.FindingNodeNotReady && p.Findings[j].Code != evidence.FindingNodeNotReady
	})
	return p, nil
}

// strongestPodEvent picks, among the pod's own Warning events (not those of
// its claims or node), the one with the most occurrences; the facts come
// sorted that way. BackOff is skipped: it only restates the crash loop or the
// image pull the container facts already show.
func strongestPodEvent(pp *evidence.Package) (evidence.Fact, bool) {
	if pp.Pod == nil {
		return evidence.Fact{}, false
	}
	for _, f := range pp.KeyFacts {
		if f.Code == evidence.FactWarningEvent && f.Object == "Pod/"+pp.Pod.Name && f.Reason != "BackOff" {
			return f, true
		}
	}
	return evidence.Fact{}, false
}

func summarizeRS(rs *appsv1.ReplicaSet, currentRevision string) evidence.ReplicaSetSummary {
	r := evidence.ReplicaSetSummary{
		Name:      rs.Name,
		Revision:  rs.Annotations[revisionAnnotation],
		Ready:     rs.Status.ReadyReplicas,
		CreatedAt: rs.CreationTimestamp.Time.UTC(),
		Images:    []string{},
	}
	r.Current = r.Revision != "" && r.Revision == currentRevision
	if rs.Spec.Replicas != nil {
		r.Desired = *rs.Spec.Replicas
	}
	for _, ct := range rs.Spec.Template.Spec.Containers {
		r.Images = append(r.Images, ct.Name+"="+ct.Image)
	}
	return r
}

// stuckDeleting: how long after the end of its grace period a pod that is still there is a
// problem, held by a finalizer or by a node that does not answer.
const stuckDeleting = 5 * time.Minute

// podState tells what a pod shows of its problem, the reason that Kubernetes gives for it, and
// its restarts. An ended pod, such as an evicted one, was already replaced, and may stay in the
// API for weeks; one being deleted is not ready because of that. The native sidecars count as
// the regular containers; the other init containers do not, as one that restarted and then
// finished is no longer a problem.
func podState(pod corev1.Pod) (state, reason string, restarts int32) {
	waiting := false
	count := func(st corev1.ContainerStatus) {
		restarts += st.RestartCount
		waiting = waiting || st.State.Waiting != nil
	}
	for _, st := range pod.Status.ContainerStatuses {
		count(st)
	}
	sidecars := sidecarNames(&pod)
	for _, st := range pod.Status.InitContainerStatuses {
		if sidecars[st.Name] {
			count(st)
		}
	}
	pending := pod.Status.Phase == corev1.PodPending
	switch {
	case pod.DeletionTimestamp != nil && time.Since(pod.DeletionTimestamp.Time) > stuckDeleting:
		return evidence.PodStateDeletionStuck, "", restarts
	case terminated(pod):
		return evidence.PodStateEnded, cmp.Or(pod.Status.Reason, string(pod.Status.Phase)), restarts
	case pod.DeletionTimestamp != nil:
		return evidence.PodStateDeleting, "", restarts
	case pending || waiting:
		if reason := waitingReason(pod); reason != "" || !pending {
			return evidence.PodStateWaiting, reason, restarts
		}
		return evidence.PodStatePending, unscheduledReason(pod), restarts
	case !podReady(pod) && restarts > 0:
		return evidence.PodStateNotReadyRestarted, "", restarts
	case !podReady(pod):
		return evidence.PodStateNotReady, "", restarts
	case restarts > 0:
		return evidence.PodStateRestarted, "", restarts
	}
	return evidence.PodStateReady, "", restarts
}

// waitingReason is why a container waits, apart from the ones that only wait for the init
// containers.
func waitingReason(pod corev1.Pod) string {
	for _, st := range slices.Concat(pod.Status.InitContainerStatuses, pod.Status.ContainerStatuses) {
		if st.State.Waiting != nil && st.State.Waiting.Reason != "PodInitializing" {
			return st.State.Waiting.Reason
		}
	}
	return ""
}

// unscheduledReason is Unschedulable or SchedulingGated, for a pod without a node.
func unscheduledReason(pod corev1.Pod) string {
	for _, cnd := range pod.Status.Conditions {
		if cnd.Type == corev1.PodScheduled && cnd.Status == corev1.ConditionFalse {
			return cnd.Reason
		}
	}
	return ""
}

// severity ranks pods for collection: 4 Pending or container in waiting,
// 3 not ready or stuck in its removal, 2 with restarts, 1 ended (Failed or Succeeded) or
// being deleted, 0 healthy.
func severity(pod corev1.Pod) (int, int32) {
	state, _, restarts := podState(pod)
	switch state {
	case evidence.PodStateWaiting, evidence.PodStatePending:
		return 4, restarts
	case evidence.PodStateNotReady, evidence.PodStateNotReadyRestarted, evidence.PodStateDeletionStuck:
		return 3, restarts
	case evidence.PodStateRestarted:
		return 2, restarts
	case evidence.PodStateEnded, evidence.PodStateDeleting:
		return 1, restarts
	}
	return 0, restarts
}

// podGroups counts all the pods by state, revision and node: only a few of them are
// collected, and what they have in common often tells the cause, such as one node.
// revisions: the revision of each ReplicaSet of the Deployment.
func podGroups(pods []corev1.Pod, revisions map[types.UID]string) []evidence.PodGroup {
	count := map[evidence.PodGroup]int{}
	for i := range pods {
		g := evidence.PodGroup{Node: pods[i].Spec.NodeName}
		g.State, g.Reason, _ = podState(pods[i])
		if ref := metav1.GetControllerOf(&pods[i]); ref != nil {
			g.Revision = revisions[ref.UID]
		}
		count[g]++
	}
	groups := make([]evidence.PodGroup, 0, len(count))
	for g, n := range count {
		g.Count = n
		groups = append(groups, g)
	}
	slices.SortFunc(groups, func(a, b evidence.PodGroup) int {
		return cmp.Or(
			cmp.Compare(slices.Index(evidence.PodStates, a.State), slices.Index(evidence.PodStates, b.State)),
			cmp.Compare(b.Count, a.Count), cmp.Compare(a.Reason, b.Reason),
			cmp.Compare(a.Revision, b.Revision), cmp.Compare(a.Node, b.Node))
	})
	return groups
}

func podReady(pod corev1.Pod) bool {
	for _, cnd := range pod.Status.Conditions {
		if cnd.Type == corev1.PodReady {
			return cnd.Status == corev1.ConditionTrue
		}
	}
	return false
}

// look is what a pod shows of its problem. The pods that look the same are, most of the
// time, copies of one problem.
func look(pod corev1.Pod) string {
	state, reason, _ := podState(pod)
	return state + "/" + reason
}

// place is where the pod comes from: its ReplicaSet, which is a revision, and its node.
func place(pod corev1.Pod) string {
	var rs types.UID
	if ref := metav1.GetControllerOf(&pod); ref != nil {
		rs = ref.UID
	}
	return string(rs) + "/" + pod.Spec.NodeName
}

// newer orders the pods from the newest to the oldest. The API keeps the time in seconds, and
// a ReplicaSet creates many pods in one: the name decides between them.
func newer(a, b corev1.Pod) int {
	return cmp.Or(b.CreationTimestamp.Compare(a.CreationTimestamp.Time), cmp.Compare(a.Name, b.Name))
}

// pickPods returns the problematic pods, up to max. When they do not fit, one of each look
// comes first: 5 pods waiting for a node would leave out the one that crashes. Then one of
// each look in each place, as the same look on another node or in another revision may have
// another cause. When no pod has a problem now, only restarts or ended pods, a healthy one
// goes along as reference, as the others do not tell how the app is: the newest, which in a
// rollout is usually of the new revision.
//
// A pod in its normal removal, as in a scale-down, is not a problem: it only takes a slot
// that nothing else needs.
func pickPods(pods []corev1.Pod, max int, msg i18n.Printer) ([]corev1.Pod, string) {
	if len(pods) == 0 {
		return nil, msg.T("no pods found for the deployment")
	}
	type item struct {
		pod      corev1.Pod
		g        int
		restarts int32
	}
	var problematic, deleting []item
	var ref *corev1.Pod
	for i, pod := range pods {
		state, _, _ := podState(pod)
		g, r := severity(pod)
		switch {
		case state == evidence.PodStateDeleting:
			deleting = append(deleting, item{pod, g, r})
		case g > 0:
			problematic = append(problematic, item{pod, g, r})
		case ref == nil || newer(pod, *ref) < 0:
			ref = &pods[i]
		}
	}
	bySeverity := func(a, b item) int {
		return cmp.Or(cmp.Compare(b.g, a.g), cmp.Compare(b.restarts, a.restarts), cmp.Compare(a.pod.Name, b.pod.Name))
	}
	slices.SortStableFunc(problematic, bySeverity)
	slices.SortStableFunc(deleting, bySeverity)

	var criteria string
	switch {
	case len(problematic) > 0:
		criteria = msg.Tf("problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): %d of %d", len(problematic), len(pods))
	case ref != nil:
		criteria = msg.Tf("no problematic pods among %d; 1 collected as reference", len(pods))
	default:
		criteria = msg.Tf("no problematic pods among %d", len(pods))
	}
	if max > 0 && len(problematic) > max {
		criteria += msg.Tf("; collected %d, the most severe of each state first, then of each revision and node (--max-pods)", max)
		var first, second, repeated []item
		looks, places := map[string]bool{}, map[string]bool{}
		for _, it := range problematic {
			if l := look(it.pod); !looks[l] {
				looks[l], places[l+"/"+place(it.pod)] = true, true
				first = append(first, it)
			} else {
				repeated = append(repeated, it)
			}
		}
		repeated = slices.DeleteFunc(repeated, func(it item) bool {
			k := look(it.pod) + "/" + place(it.pod)
			if places[k] {
				return false
			}
			places[k] = true
			second = append(second, it)
			return true
		})
		problematic = slices.Concat(first, second, repeated)[:max]
		slices.SortStableFunc(problematic, bySeverity)
	}
	if n := len(problematic); ref != nil && max > 0 && n == max && n > 1 && problematic[0].g == 1 {
		problematic = problematic[:n-1]
	}
	out := make([]corev1.Pod, 0, len(problematic)+1)
	for _, it := range problematic {
		out = append(out, it.pod)
	}
	switch {
	case ref == nil:
	case len(problematic) == 0:
		out = append(out, *ref)
	case problematic[0].g <= 2 && (max <= 0 || len(out) < max):
		out = append(out, *ref)
		criteria += msg.T("; and 1 healthy pod as reference")
	}
	if n := len(deleting); n > 0 {
		if max > 0 {
			n = min(n, max-len(out))
		}
		for _, it := range deleting[:n] {
			out = append(out, it.pod)
		}
		criteria += msg.Tf("; being deleted, which is not a problem in itself: %d, and %d of them collected", len(deleting), n)
	}
	return out, criteria
}
