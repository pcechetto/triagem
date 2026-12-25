// Package diagnose raises hypotheses from an evidence package with fixed rules,
// documented in docs/evidence.md. It reads only the package, never the cluster.
// Each hypothesis cites the values it rests on (file, JSON pointer or log line,
// and the value), so a person can check it; none is a confirmed root cause.
package diagnose

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// Run applies the rules to a package: the pod rules when there is a pod, and the
// node rule to the node (the target of a node package, or the pod's node). A
// deployment package has one of its own, about the pods that it does not have, and
// lifts its pods' hypotheses.
func Run(p *evidence.Package, msg i18n.Printer) []evidence.Finding {
	r := &rules{p: p, pod: p.Pod, msg: msg, out: []evidence.Finding{}, explained: map[string]bool{}}
	// First: on a node that lost contact, what the other rules read is only the last
	// status reported.
	r.nodeNotReady()
	r.podCreationFailing()
	if r.pod != nil {
		// Before podUnschedulable: an unbound claim explains a volume reason of the scheduler.
		r.volumeClaimNotBound()
		r.podUnschedulable()
		// Before nodeUnderPressure: a pressure eviction already cites the node condition.
		r.podEvicted()
		r.imagePullFailing()
		r.configMapOrSecretMissing()
		r.volumeNotMounting()
		r.podSandboxFailing()
		r.initContainerNotFinishing()
		r.sidecarNotStarted()
		r.memoryLimitExceeded()
		r.livenessProbeFailing()
		r.startupProbeFailing()
		r.readinessProbeFailing()
		r.readinessGateNotMet()
		r.removalHeldByFinalizer()
		r.containerNotStarting()
		// Last: OOM, liveness and startup already explain the restarts of their containers.
		r.containerCrashing()
		r.containerCompletesInLoop()
		r.containerExitedWithError()
	}
	r.nodeUnderPressure()
	return r.out
}

type rules struct {
	p         *evidence.Package
	pod       *evidence.Pod
	msg       i18n.Printer
	out       []evidence.Finding
	explained map[string]bool // containers whose restarts a rule already explains
	// claimsExplainScheduling: a VolumeClaimNotBound hypothesis covers the
	// scheduler's volume reasons; nodeExplained: a PodEvicted one cites the
	// node's pressure condition; networkExplained: a NodeNotReady one says that the
	// network plugin of the node is not working.
	claimsExplainScheduling, nodeExplained, networkExplained bool
}

func (r *rules) add(code, container, text string, ev []evidence.Citation, next []string) {
	r.addFor("Pod/"+r.pod.Name, code, container, text, ev, next)
}

func (r *rules) addFor(object, code, container, text string, ev []evidence.Citation, next []string) {
	if next == nil {
		next = []string{}
	}
	r.out = append(r.out, evidence.Finding{
		Code: code, Object: object, Container: container,
		Text: text, Evidence: ev, NextSteps: next,
	})
}

// kubectl formats a read-only command in the namespace of the pod, or of the target
// Deployment, as inline code.
func (r *rules) kubectl(format string, args ...any) string {
	ns := ""
	if r.pod != nil {
		ns = r.pod.Namespace
	} else if r.p.Deployment != nil {
		ns = r.p.Deployment.Namespace
	}
	return "`kubectl -n " + ns + " " + fmt.Sprintf(format, args...) + "`"
}

// pointer builds a JSON pointer (RFC 6901) into evidence.json.
func pointer(parts ...any) string {
	var b strings.Builder
	for _, part := range parts {
		s := fmt.Sprint(part)
		s = strings.ReplaceAll(s, "~", "~0")
		s = strings.ReplaceAll(s, "/", "~1")
		b.WriteString("/" + s)
	}
	return b.String()
}

// at cites a value of evidence.json.
func at(value string, parts ...any) evidence.Citation {
	return evidence.Citation{File: evidence.EvidenceFile, Path: pointer(parts...), Value: clip(value)}
}

func clip(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if r := []rune(s); len(r) > 200 {
		return string(r[:200]) + "…"
	}
	return s
}

// clipStart is clip for a message whose end tells the most, such as an error that wraps others.
func clipStart(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if r := []rune(s); len(r) > 200 {
		return "…" + string(r[len(r)-200:])
	}
	return s
}

// times words how many times something happened.
func (r *rules) times(n int32) string {
	if n == 1 {
		return r.msg.T("once")
	}
	return r.msg.Tf("%d times", n)
}

func itoa[T ~int32 | ~int](n T) string { return strconv.Itoa(int(n)) }

// --- PodUnschedulable ----------------------------------------------------

// Classes of the scheduler's reasons, in "N <reason>" items of its message.
const (
	schedResource    = "resource"
	schedTaint       = "taint"
	schedNodeAff     = "nodeAffinity"
	schedPodAff      = "podAffinity"
	schedVolume      = "volume"
	schedUnschedNode = "cordon"
	schedPorts       = "ports"
	schedOnePod      = "readWriteOncePod"
	schedSpread      = "topologySpread"
	schedKeptAway    = "existingPodsAntiAffinity"
	schedMaxVolumes  = "maxVolumes"
	schedLostVolume  = "lostVolume"
	schedNoSpace     = "freeStorage"
)

// controlPlaneTaints are the roles that a node of the control plane has in its taints: kubeadm
// and most distributions, RKE, and the older name. The end of the key is free, and any other
// role, such as infra, may be of a worker.
var controlPlaneTaints = []string{
	"node-role.kubernetes.io/control-plane", "node-role.kubernetes.io/controlplane",
	"node-role.kubernetes.io/master", "node-role.kubernetes.io/etcd",
}

// schedVolumeText has the reasons about the volume of a bound claim, or about a claim
// that binds when the pod is scheduled. "volume node affinity conflict" became "didn't
// match PersistentVolume's node affinity".
var schedVolumeText = regexp.MustCompile(`volume node affinity conflict|PersistentVolume's node affinity|available persistent volumes to bind|available volume zone`)

// The taint of a "had untolerated taint {key: value}" item. Newer schedulers do not name it.
var (
	schedTaintKey = regexp.MustCompile(`taint \{([^:}\s]+)`)
	schedNoClaim  = regexp.MustCompile(`persistentvolumeclaim "([^"]+)" not found`)
)

type schedItem struct {
	nodes    int
	text     string
	class    string
	resource string // for schedResource: memory, cpu, pods, ...; for schedTaint: its key, if the scheduler names it
}

// parseScheduler splits a FailedScheduling message such as "0/3 nodes are
// available: 1 node(s) had untolerated taint(s), 2 Insufficient memory.
// preemption: ..." into its items, keeping the message order.
func parseScheduler(m string) []schedItem {
	_, rest, ok := strings.Cut(m, "nodes are available: ")
	if !ok {
		return nil
	}
	rest, _, _ = strings.Cut(rest, " preemption:")
	// The scheduler says so when a plugin, such as the one of DRA, tried to make room.
	rest = strings.TrimSuffix(strings.TrimSpace(rest), " still not schedulable,")
	// A claim that does not exist: `persistentvolumeclaim "x" not found. not found`.
	rest = strings.TrimSuffix(strings.TrimSuffix(rest, ". not found"), ".")
	var items []schedItem
	for _, part := range strings.Split(rest, ", ") {
		n, text, _ := strings.Cut(strings.TrimSpace(part), " ")
		it := schedItem{text: strings.TrimSpace(part)}
		if v, err := strconv.Atoi(n); err == nil {
			it.nodes = v
		} else {
			text = it.text
		}
		switch {
		case strings.HasPrefix(text, "Insufficient "):
			it.class, it.resource = schedResource, strings.TrimPrefix(text, "Insufficient ")
		case strings.Contains(text, "Too many pods"):
			it.class, it.resource = schedResource, "pods"
		case strings.Contains(text, "taint"):
			it.class = schedTaint
			if m := schedTaintKey.FindStringSubmatch(text); m != nil {
				it.resource = m[1]
			}
		case strings.Contains(text, "ReadWriteOncePod"):
			it.class = schedOnePod
		case strings.Contains(text, "topology spread constraints"):
			it.class = schedSpread
		case strings.Contains(text, "existing pods anti-affinity"):
			it.class = schedKeptAway
		case strings.Contains(strings.ToLower(text), "persistentvolumeclaim") || schedVolumeText.MatchString(text):
			it.class = schedVolume
		case strings.Contains(text, "exceed max volume count"):
			it.class = schedMaxVolumes
		case strings.Contains(text, "bound to non-existent"):
			it.class = schedLostVolume
		case strings.Contains(text, "enough free storage"):
			it.class = schedNoSpace
		case strings.Contains(text, "node affinity/selector"):
			it.class = schedNodeAff
		case strings.Contains(text, "pod affinity") || strings.Contains(text, "pod anti-affinity"):
			it.class = schedPodAff
		case strings.Contains(text, "were unschedulable"):
			it.class = schedUnschedNode
		case strings.Contains(text, "free ports"):
			it.class = schedPorts
		}
		items = append(items, it)
	}
	return items
}

// unschedulable returns the index of the pod's PodScheduled=False/Unschedulable
// condition (-1 if none) and the scheduler's message there.
func (r *rules) unschedulable() (int, string) {
	if r.pod.NodeName != "" {
		return -1, ""
	}
	for k, c := range r.pod.Conditions {
		if c.Type == "PodScheduled" && c.Status == "False" && c.Reason == "Unschedulable" {
			return k, c.Message
		}
	}
	return -1, ""
}

func (r *rules) podUnschedulable() {
	if r.pod.NodeName != "" {
		return
	}
	var ev []evidence.Citation
	k, schedMsg := r.unschedulable()
	if k >= 0 {
		ev = append(ev, at(r.pod.Conditions[k].Reason, "pod", "conditions", k, "reason"))
		if schedMsg != "" {
			ev = append(ev, at(schedMsg, "pod", "conditions", k, "message"))
		}
	}
	// The event usually repeats the condition's message (and expires); it is
	// cited only when it adds something.
	if k := r.latestEvent("FailedScheduling"); k >= 0 && r.p.Events[k].Message != schedMsg {
		e := r.p.Events[k]
		ev = append(ev, at(e.Message, "events", k, "message"))
		if schedMsg == "" {
			schedMsg = e.Message
		}
	}
	if len(ev) == 0 {
		return
	}

	items := parseScheduler(schedMsg)
	if r.claimsExplainScheduling && onlyVolume(items) {
		return
	}
	var texts []string
	for _, it := range items {
		texts = append(texts, it.text)
	}
	var text string
	if len(items) > 0 {
		text = r.msg.Tf("the pod cannot be scheduled: no node meets its requirements (%s)", strings.Join(texts, ", "))
	} else {
		text = r.msg.Tf("the pod cannot be scheduled: %s", clip(schedMsg))
	}

	// The reasons that rule out the most nodes first: they are the likely cause
	// (a taint on the control plane alone is expected).
	byNodes := append([]schedItem(nil), items...)
	sort.SliceStable(byNodes, func(i, j int) bool { return byNodes[i].nodes > byNodes[j].nodes })
	var details, next []string
	seen := map[string]bool{}
	for _, it := range byNodes {
		key := it.class + "/" + it.resource
		if it.class == "" || seen[key] {
			continue
		}
		seen[key] = true
		switch it.class {
		case schedResource:
			var reqs []string
			for i, c := range r.pod.Containers {
				if v, ok := c.Requests[it.resource]; ok {
					reqs = append(reqs, c.Name+"="+v)
					ev = append(ev, at(v, "pod", "containers", i, "requests", it.resource))
				}
			}
			if len(reqs) > 0 {
				details = append(details, r.msg.Tf("the pod requests more %s than the nodes have free (%s)", it.resource, strings.Join(reqs, ", ")))
			} else {
				details = append(details, r.msg.Tf("the nodes do not have enough free %s for the pod", it.resource))
			}
			next = appendNew(next,
				r.msg.Tf("compare the requests with what each node already has allocated: %s", "`kubectl describe nodes`"),
				r.msg.T("then lower the requests, or add capacity to the cluster"))
		case schedTaint:
			switch key := it.resource; {
			case key == "":
				details = append(details, r.msg.T("some nodes have taints the pod does not tolerate, and the scheduler does not say which ones"))
			case slices.Contains(controlPlaneTaints, key):
				details = append(details, r.msg.Tf("some nodes have the taint %s, which the pod does not tolerate (expected on control plane nodes)", key))
			case key == "node.kubernetes.io/unschedulable":
				details = append(details, r.msg.T("some nodes are cordoned"))
			case key == "node.kubernetes.io/out-of-service":
				details = append(details, r.msg.Tf("some nodes have the taint %s, which someone puts by hand on a node that was shut down", key))
			case strings.HasPrefix(key, "node.kubernetes.io/"):
				details = append(details, r.msg.Tf("some nodes have the taint %s, which Kubernetes sets when the node has a problem", key))
			default:
				details = append(details, r.msg.Tf("some nodes have the taint %s, which the pod does not tolerate", key))
			}
			next = appendNew(next, r.msg.Tf("list the taints of each node: %s", "`kubectl get nodes -o 'custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key'`"))
		case schedNodeAff:
			details = append(details, r.msg.T("some nodes do not match the pod's nodeSelector or node affinity"))
			next = append(next, r.msg.Tf("compare the node labels with the pod's nodeSelector and affinity: %s", "`kubectl get nodes --show-labels`"))
		case schedPodAff:
			details = append(details, r.msg.T("the pod's affinity or anti-affinity with other pods rules out some nodes"))
			next = append(next, r.msg.Tf("see where the pods it refers to run: %s", r.kubectl("get pods -o wide")))
		case schedKeptAway:
			details = append(details, r.msg.T("the anti-affinity of pods that already run on some nodes keeps this pod away from them"))
			next = append(next, r.msg.Tf("see the pods of the namespace and their nodes, then the podAntiAffinity of the ones on those nodes: %s", r.kubectl("get pods -o wide")))
		case schedSpread:
			details = append(details, r.msg.T("the topologySpreadConstraints of the pod rule out some nodes"))
			if strings.Contains(it.text, "missing required label") {
				details[len(details)-1] = r.msg.T("some nodes do not have the label that the topologySpreadConstraints of the pod ask for")
			}
			next = append(next, r.msg.Tf("see the constraints of the pod, and compare them with where the similar pods run: %s and %s",
				r.kubectl("get pod %s -o jsonpath='{.spec.topologySpreadConstraints}'", r.pod.Name), r.kubectl("get pods -o wide")))
		case schedOnePod:
			var names []string
			for i, c := range r.pod.Claims {
				if k := slices.Index(c.AccessModes, "ReadWriteOncePod"); k >= 0 {
					names = append(names, c.Name)
					ev = append(ev, at(c.AccessModes[k], "pod", "claims", i, "accessModes", k))
				}
			}
			switch len(names) {
			case 0:
				details = append(details, r.msg.T("a PersistentVolumeClaim of the pod is ReadWriteOncePod, and another pod already uses it"))
				next = append(next, r.msg.Tf("see the claims and their status: %s", r.kubectl("get pvc")))
			case 1:
				details = append(details, r.msg.Tf("PersistentVolumeClaim %s is ReadWriteOncePod, and another pod already uses it", names[0]))
				next = append(next, r.msg.Tf("see which pod uses the claim, in Used By: %s", r.kubectl("describe pvc %s", names[0])))
			default: // the scheduler does not say which one
				details = append(details, r.msg.Tf("the PersistentVolumeClaims %s are ReadWriteOncePod, and another pod already uses at least one of them", strings.Join(names, ", ")))
				next = append(next, r.msg.Tf("see which pod uses each claim, in Used By: %s", r.kubectl("describe pvc %s", strings.Join(names, " "))))
			}
		case schedVolume:
			if m := schedNoClaim.FindStringSubmatch(it.text); m != nil {
				details = append(details, r.msg.Tf("PersistentVolumeClaim %s does not exist in namespace %s", m[1], r.pod.Namespace))
				next = append(next, r.msg.Tf("list the claims of the namespace: %s", r.kubectl("get pvc")))
				break
			}
			if vols, cites := r.boundVolumes(); len(vols) > 0 {
				ev = append(ev, cites...)
				details = append(details, r.msg.Tf("volume %s of the pod can only be used from some nodes, and none of them can take the pod", strings.Join(vols, ", ")))
				next = append(next, r.msg.Tf("see from which nodes or zone the volume can be used: %s", "`kubectl get pv "+strings.Join(vols, " ")+" -o jsonpath='{..nodeAffinity}'`"),
					r.msg.T("then see why those nodes do not take the pod: they may be down, cordoned or full, or excluded by its nodeSelector"))
				break
			}
			details = append(details, r.msg.T("a PersistentVolumeClaim of the pod is not bound, or its volume is tied to other nodes"))
			next = append(next, r.msg.Tf("see the claims and their status: %s", r.kubectl("get pvc")))
		case schedMaxVolumes:
			details = append(details, r.msg.T("some nodes already have as many volumes attached as their CSI driver allows"))
			next = append(next, r.msg.Tf("see the limit of each node, in allocatable, and what is attached: %s and %s", "`kubectl get csinode -o yaml`", "`kubectl get volumeattachment`"))
		case schedLostVolume:
			details = append(details, r.msg.T("a PersistentVolumeClaim of the pod is bound to a PersistentVolume that does not exist any more"))
			next = append(next, r.msg.Tf("see the claims and their status: %s", r.kubectl("get pvc")))
		case schedNoSpace:
			details = append(details, r.msg.T("the storage that some nodes can use has less free space than a PersistentVolumeClaim of the pod asks for"))
			next = append(next, r.msg.Tf("compare the size of the claim with the free space that the CSI driver reports: %s and %s", r.kubectl("get pvc"), "`kubectl get csistoragecapacity -A`"))
		case schedUnschedNode:
			details = append(details, r.msg.T("some nodes are cordoned"))
			next = append(next, r.msg.Tf("see which nodes are cordoned: %s", "`kubectl get nodes`"))
		case schedPorts:
			details = append(details, r.msg.T("some nodes already use a hostPort the pod asks for"))
			next = append(next, r.msg.Tf("see the pods on each node: %s", "`kubectl get pods -A -o wide`"))
		}
	}
	if len(details) > 0 {
		text += "; " + strings.Join(details, "; ")
	}
	if len(next) == 0 {
		next = append(next, r.msg.Tf("see the scheduler's latest message: %s", r.kubectl("describe pod %s", r.pod.Name)))
	}
	r.add(evidence.FindingPodUnschedulable, "", text, ev, next)
}

// boundVolumes returns the volumes of the claims of the pod, if all of them are bound.
func (r *rules) boundVolumes() (names []string, ev []evidence.Citation) {
	for i, c := range r.pod.Claims {
		if c.Phase != "Bound" || c.VolumeName == "" {
			return nil, nil
		}
		names = append(names, c.VolumeName)
		ev = append(ev, at(c.Phase, "pod", "claims", i, "phase"), at(c.VolumeName, "pod", "claims", i, "volumeName"))
	}
	return names, ev
}

// onlyVolume reports whether every reason of the scheduler is about volumes.
func onlyVolume(items []schedItem) bool {
	for _, it := range items {
		if it.class != schedVolume {
			return false
		}
	}
	return len(items) > 0
}

// latestEvent returns the index of the latest Warning event of the pod with the
// reason and, when prefixes are given, a message starting with one of them; -1 if none.
func (r *rules) latestEvent(reason string, prefixes ...string) int {
	return r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
		if e.Type != "Warning" || e.Reason != reason {
			return false
		}
		match := len(prefixes) == 0
		for _, pfx := range prefixes {
			if strings.HasPrefix(eventMessage(e), pfx) {
				match = true
			}
		}
		return match
	})
}

// latestOf returns the index of the latest event of the object that matches; -1 if none.
func (r *rules) latestOf(object string, match func(evidence.Event) bool) int {
	best := -1
	for k, e := range r.p.Events {
		if e.Object == object && match(e) && (best < 0 || !e.At().Before(r.p.Events[best].At())) {
			best = k
		}
	}
	return best
}

// --- VolumeClaimNotBound ---------------------------------------------------

var classNotFound = regexp.MustCompile(`storageclass\.storage\.k8s\.io "([^"]+)" not found`)

func (r *rules) volumeClaimNotBound() {
	schedK, schedMsg := r.unschedulable()
	volumeSched := false
	for _, it := range parseScheduler(schedMsg) {
		volumeSched = volumeSched || it.class == schedVolume
	}
	for i, cl := range r.pod.Claims {
		object := "PersistentVolumeClaim/" + cl.Name
		// The latest Warning of the claim; without one, the FailedBinding that
		// the PV controller records as Normal when no class is set.
		k := r.latestOf(object, func(e evidence.Event) bool { return e.Type == "Warning" })
		if k < 0 {
			k = r.latestOf(object, func(e evidence.Event) bool { return e.Reason == "FailedBinding" })
		}
		var ev []evidence.Citation
		var text string
		var next []string
		describe := r.msg.Tf("see the claim's status and events: %s", r.kubectl("describe pvc %s", cl.Name))
		switch {
		case cl.Missing:
			ev = append(ev, at("true", "pod", "claims", i, "missing"))
			text = r.msg.Tf("volume %s of the pod uses PersistentVolumeClaim %s, which does not exist in namespace %s, so the pod cannot start",
				cl.Volume, cl.Name, r.pod.Namespace)
			if run := r.running(); run >= 0 {
				ev = append(ev, at(r.pod.Containers[run].State.Type, "pod", "containers", run, "state", "type"))
				text = r.msg.Tf("volume %s of the pod uses PersistentVolumeClaim %s, which no longer exists in namespace %s: the pod is running, but a new one will not start",
					cl.Volume, cl.Name, r.pod.Namespace)
			}
			next = append(next,
				r.msg.Tf("list the claims of the namespace: %s", r.kubectl("get pvc")),
				r.msg.T("create the claim, or fix claimName in the workload spec"))
		case cl.Phase == "Lost":
			ev = append(ev, at(cl.Phase, "pod", "claims", i, "phase"))
			if cl.VolumeName != "" {
				ev = append(ev, at(cl.VolumeName, "pod", "claims", i, "volumeName"))
			}
			volume := strings.TrimSpace("PersistentVolume " + cl.VolumeName)
			text = r.msg.Tf("PersistentVolumeClaim %s lost its %s (deleted or no longer available): the pod cannot mount it, and the data may be gone", cl.Name, volume)
			if run := r.running(); run >= 0 {
				ev = append(ev, at(r.pod.Containers[run].State.Type, "pod", "containers", run, "state", "type"))
				text = r.msg.Tf("PersistentVolumeClaim %s lost its %s (deleted or no longer available): the pod is running, but a new one will not start, and the data may be gone", cl.Name, volume)
			}
			next = append(next, describe)
			if cl.VolumeName != "" {
				next = append(next, r.msg.Tf("check whether the volume still exists: %s", "`kubectl get pv "+cl.VolumeName+"`"))
			}
		case cl.Phase == "Pending" && (k >= 0 || volumeSched):
			ev = append(ev, at(cl.Phase, "pod", "claims", i, "phase"))
			if cl.StorageClass != "" {
				ev = append(ev, at(cl.StorageClass, "pod", "claims", i, "storageClass"))
			}
			var m string
			if k >= 0 {
				m = r.p.Events[k].Message
				ev = append(ev, at(m, "events", k, "message"))
			}
			next = append(next, describe)
			switch sc := classNotFound.FindStringSubmatch(m); {
			case sc != nil:
				text = r.msg.Tf("PersistentVolumeClaim %s asks for StorageClass %s, which does not exist, so no volume is provisioned for it and the pod waits", cl.Name, sc[1])
				next = append(next,
					r.msg.Tf("list the classes the cluster has (the default one is marked): %s", "`kubectl get storageclass`"),
					r.msg.T("storageClassName cannot change in an existing claim: create the claim again with an existing class, or create the missing class"))
			case cl.StorageClass == "" && strings.Contains(m, "no storage class is set"):
				text = r.msg.Tf("PersistentVolumeClaim %s has no StorageClass, the cluster has no default one, and no existing PersistentVolume matches it, so the pod waits", cl.Name)
				next = append(next,
					r.msg.Tf("see whether a class is marked as default: %s", "`kubectl get storageclass`"),
					r.msg.Tf("see the free volumes, their size and access modes: %s", "`kubectl get pv`"))
			case k >= 0 && r.p.Events[k].Reason == "ProvisioningFailed":
				text = r.msg.Tf("the provisioner of StorageClass %s failed to create the volume of PersistentVolumeClaim %s (%s), so the pod waits",
					orDash(cl.StorageClass), cl.Name, clip(m))
				next = append(next, r.msg.T("check the pods and logs of the provisioner (CSI driver) named in the class"))
			default:
				text = r.msg.Tf("PersistentVolumeClaim %s is still Pending: no volume is bound to it, so the pod waits", cl.Name)
				next = append(next,
					r.msg.Tf("see the classes and the free volumes: %s and %s", "`kubectl get storageclass`", "`kubectl get pv`"))
			}
		default:
			continue
		}
		if volumeSched && schedK >= 0 {
			ev = append(ev, at(schedMsg, "pod", "conditions", schedK, "message"))
			r.claimsExplainScheduling = true
		}
		r.addFor(object, evidence.FindingVolumeClaimNotBound, "", text, ev, next)
	}
}

// running returns the first container that is running, or -1.
func (r *rules) running() int {
	return slices.IndexFunc(r.pod.Containers, func(c evidence.Container) bool { return c.State.Type == "running" })
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// --- PodEvicted ------------------------------------------------------------

// pressureOf maps a resource of the kubelet's eviction messages to the node
// condition that signals it.
var pressureOf = map[string]string{
	"memory": "MemoryPressure", "ephemeral-storage": "DiskPressure", "nodefs": "DiskPressure",
	"imagefs": "DiskPressure", "inodes": "DiskPressure", "pids": "PIDPressure",
}

var (
	hadCondition = regexp.MustCompile(`The node had condition: \[([^\]]*)\]`)
	lowResource  = regexp.MustCompile(`The node was low on resource: ([a-z.-]+)`)
)

func (r *rules) podEvicted() {
	if r.pod.Reason != "Evicted" {
		return
	}
	ev := []evidence.Citation{at(r.pod.Reason, "pod", "reason")}
	m := r.pod.Message
	if m != "" {
		ev = append(ev, at(m, "pod", "message"))
	} else if k := r.latestEvent("Evicted"); k >= 0 {
		m = r.p.Events[k].Message
		ev = append(ev, at(m, "events", k, "message"))
	}
	node := orDash(r.pod.NodeName)
	if r.pod.NodeName != "" {
		ev = append(ev, at(r.pod.NodeName, "pod", "nodeName"))
	}
	var text string
	var next []string
	nodeSteps := func() {
		next = append(next,
			r.msg.Tf("see the node's conditions, eviction events and allocated resources: %s", "`kubectl describe node "+r.pod.NodeName+"`"),
			r.msg.Tf("see what runs on the node: %s", "`kubectl get pods -A -o wide --field-selector spec.nodeName="+r.pod.NodeName+"`"))
	}
	switch {
	case hadCondition.MatchString(m):
		conds := strings.Fields(hadCondition.FindStringSubmatch(m)[1])
		text = r.msg.Tf("the kubelet of node %s rejected the pod on arrival because the node had condition %s, so the pod never started",
			node, strings.Join(conds, ", "))
		r.citePressure(&ev, conds)
		nodeSteps()
		next = append(next, thresholdStep(r.msg))
	case lowResource.MatchString(m):
		res := strings.TrimSuffix(lowResource.FindStringSubmatch(m)[1], ".")
		// Nobody requests inodes or process IDs, so only the Priority counts for them.
		counted := res == "inodes" || res == "pids"
		text = r.msg.Tf("the kubelet of node %s evicted the pod because the node ran low on %s; under pressure it evicts first the pods that use more than they request, lowest Priority first", node, res)
		if counted {
			text = r.msg.Tf("the kubelet of node %s evicted the pod because the node ran low on %s; under this pressure it evicts first the pods with the lowest Priority", node, res)
		}
		if c := pressureOf[res]; c != "" {
			r.citePressure(&ev, []string{c})
		}
		nodeSteps()
		if !counted {
			next = append(next, r.msg.T("compare each container's usage with its requests: the eviction message says how much the pod was using"))
		}
		next = append(next, thresholdStep(r.msg))
	case strings.Contains(m, "ephemeral local storage usage exceeds") || strings.Contains(m, "local ephemeral storage limit"):
		for i, c := range r.pod.Containers {
			if v, ok := c.Limits["ephemeral-storage"]; ok {
				ev = append(ev, at(v, "pod", "containers", i, "limits", "ephemeral-storage"))
			}
		}
		text = r.msg.T("the kubelet evicted the pod because it wrote more to the node's local disk than its ephemeral-storage limit allows (the container's writable layer, its logs and emptyDir volumes count)")
		next = append(next, r.msg.T("find what the app writes to local disk (log files, /tmp, caches), then raise the ephemeral-storage limit or move that data to a volume"))
	case strings.Contains(m, "Usage of EmptyDir volume"):
		text = r.msg.T("the kubelet evicted the pod because an emptyDir volume grew past its sizeLimit")
		next = append(next, r.msg.T("find what the app writes to that volume, then raise sizeLimit or clean it up"))
	default:
		text = r.msg.Tf("the kubelet evicted the pod: %s", clip(m))
		if r.pod.NodeName != "" {
			nodeSteps()
		}
	}
	if len(r.pod.Owners) > 0 {
		next = append(next, r.msg.Tf("an evicted pod stays as Failed until it is deleted, and its controller creates a replacement: %s", r.kubectl("get pods -o wide")))
	} else {
		next = append(next, r.msg.T("a pod without a controller is not recreated after an eviction: it must be created again"))
	}
	r.add(evidence.FindingPodEvicted, "", text, ev, next)
}

// citePressure cites the conditions of the pod's node that are still True.
func (r *rules) citePressure(ev *[]evidence.Citation, conds []string) {
	if r.p.Node == nil || r.p.Node.Name != r.pod.NodeName {
		return
	}
	for k, c := range r.p.Node.Conditions {
		for _, want := range conds {
			if c.Type == want && c.Status == "True" {
				*ev = append(*ev, at(c.Type, "node", "conditions", k, "type"), at(c.Status, "node", "conditions", k, "status"))
				r.nodeExplained = true
			}
		}
	}
}

// thresholdStep points to the kubelet's eviction thresholds, which the package
// does not have (reading the kubelet configuration needs nodes/proxy).
func thresholdStep(msg i18n.Printer) string {
	return msg.T("compare with the kubelet's eviction thresholds (evictionHard in its configuration): a threshold set too high also causes this")
}

// --- NodeUnderPressure -----------------------------------------------------

var pressureTaint = map[string]string{
	"MemoryPressure": "node.kubernetes.io/memory-pressure",
	"DiskPressure":   "node.kubernetes.io/disk-pressure",
	"PIDPressure":    "node.kubernetes.io/pid-pressure",
}

func (r *rules) nodeUnderPressure() {
	n := r.p.Node
	if n == nil || r.nodeExplained {
		return
	}
	for k, c := range n.Conditions {
		taint, ok := pressureTaint[c.Type]
		if !ok || c.Status != "True" {
			continue
		}
		ev := []evidence.Citation{at(c.Type, "node", "conditions", k, "type"), at(c.Status, "node", "conditions", k, "status")}
		if c.Message != "" {
			ev = append(ev, at(c.Message, "node", "conditions", k, "message"))
		}
		for j, t := range n.Taints {
			if strings.HasPrefix(t, taint) {
				ev = append(ev, at(t, "node", "taints", j))
			}
		}
		var text string
		next := []string{r.msg.Tf("see the node's conditions, eviction events and allocated resources: %s", "`kubectl describe node "+n.Name+"`")}
		switch c.Type {
		case "MemoryPressure":
			if v := n.Allocatable["memory"]; v != "" {
				ev = append(ev, at(v, "node", "allocatable", "memory"))
			}
			if n.Metrics != nil && n.Metrics.Usage["memory"] != "" {
				ev = append(ev, at(n.Metrics.Usage["memory"], "node", "metrics", "usage", "memory"))
			}
			text = r.msg.Tf("node %s reports MemoryPressure: its available memory is below the kubelet's eviction threshold, so the kubelet evicts pods (first those using more memory than they request, lowest Priority first) and rejects new BestEffort pods, and a taint keeps new pods away; likely pods far above their memory requests, or processes outside Kubernetes", n.Name)
			next = append(next, r.msg.Tf("see which pods use the most memory and compare with their requests: %s", "`kubectl top pods -A --sort-by=memory`"))
		case "DiskPressure":
			text = r.msg.Tf("node %s reports DiskPressure: free space on its filesystem or image filesystem is below the kubelet's eviction threshold, so the kubelet removes unused images and dead containers, then evicts pods, and rejects new ones; likely images, container logs or emptyDir volumes filling the disk", n.Name)
			next = append(next, r.msg.T("check what fills the node's disk: images, container logs and emptyDir volumes (on the node, e.g. crictl images and du)"))
		case "PIDPressure":
			text = r.msg.Tf("node %s reports PIDPressure: the available process IDs are below the kubelet's eviction threshold, so the kubelet evicts pods and rejects new ones; likely a pod that creates too many processes or threads", n.Name)
			next = append(next, r.msg.T("find the pod with the most processes (on the node, e.g. crictl stats or ps), and consider a PID limit per pod"))
		}
		next = append(next,
			r.msg.Tf("see what runs on the node: %s", "`kubectl get pods -A -o wide --field-selector spec.nodeName="+n.Name+"`"),
			thresholdStep(r.msg))
		r.addFor("Node/"+n.Name, evidence.FindingNodeUnderPressure, "", text, ev, next)
	}
}

// --- NodeNotReady ----------------------------------------------------------

// nodeNotReady: the condition Ready of a node is not True. With Unknown, the
// control plane marked it after about 50 seconds without news of the kubelet
// (node-monitor-grace-period). With False, the kubelet itself reports that it
// cannot run pods, and says why. In both cases a taint keeps new pods away, and
// after 5 minutes, by default, the pods of the node are marked for deletion.
func (r *rules) nodeNotReady() {
	n := r.p.Node
	if n == nil {
		return
	}
	k := slices.IndexFunc(n.Conditions, func(c evidence.Condition) bool { return c.Type == "Ready" })
	if k < 0 || n.Conditions[k].Status == "True" {
		return
	}
	c, lost := n.Conditions[k], n.LostContact()
	ev := []evidence.Citation{at(c.Status, "node", "conditions", k, "status")}
	if c.Reason != "" {
		ev = append(ev, at(c.Reason, "node", "conditions", k, "reason"))
	}
	if c.Message != "" {
		ev = append(ev, at(c.Message, "node", "conditions", k, "message"))
	}
	since := "-"
	if c.LastTransition != nil {
		since = minutes(r.p.CollectedAt.Sub(*c.LastTransition))
		ev = append(ev,
			at(c.LastTransition.Format(time.RFC3339Nano), "node", "conditions", k, "lastTransition"),
			at(r.p.CollectedAt.Format(time.RFC3339Nano), "collectedAt"))
	}
	for j, t := range n.Taints {
		if strings.HasPrefix(t, "node.kubernetes.io/unreachable") || strings.HasPrefix(t, "node.kubernetes.io/not-ready") {
			ev = append(ev, at(t, "node", "taints", j))
		}
	}
	if e := r.latestOf("Node/"+n.Name, func(e evidence.Event) bool {
		// Not the event of an earlier time it was not ready.
		return e.Reason == "NodeNotReady" && (c.LastTransition == nil || !e.At().Before(c.LastTransition.Add(-time.Minute)))
	}); e >= 0 {
		ev = append(ev, at(r.p.Events[e].Message, "events", e, "message"))
	}

	message := clip(strings.TrimSuffix(strings.TrimSpace(c.Message), "."))
	network := !lost && networkNotReady.MatchString(c.Message)
	r.networkExplained = network
	var text string
	switch {
	case c.Reason == "NodeStatusNeverUpdated":
		text = r.msg.Tf("the kubelet of node %s never reported its status (%s): the machine did not finish joining the cluster, or its kubelet cannot reach the control plane", n.Name, orDash(message))
	case lost:
		text = r.msg.Tf("node %s lost contact with the control plane %s ago (%s): likely the machine is off, its kubelet stopped, or the network between them failed; the phase and the container states of its pods are the last ones reported", n.Name, since, orDash(message))
	case network:
		text = r.msg.Tf("node %s has not been ready for %s because its network plugin (CNI) is not working, so new pods do not start there; its kubelet says: %s", n.Name, since, message)
	default:
		text = r.msg.Tf("node %s has not been ready for %s; its kubelet still reports, and says why: %s", n.Name, since, orDash(message))
	}
	if n.Unschedulable {
		ev = append(ev, at("true", "node", "unschedulable"))
		text += "; " + r.msg.T("the node is also cordoned, so this may be planned maintenance")
	}
	if lost && r.pod != nil && r.pod.DeletionTimestamp != nil {
		ev = append(ev, at(r.pod.DeletionTimestamp.Format(time.RFC3339Nano), "pod", "deletionTimestamp"))
		text += "; " + r.msg.T("a pod of this node marked for deletion stays Terminating until the node returns, as only its kubelet can confirm that it ended")
	}

	next := []string{
		r.msg.Tf("see whether other nodes are not ready too, which points to the network or the control plane instead of this machine: %s", "`kubectl get nodes`"),
		r.msg.Tf("see the node's conditions, taints and events: %s", "`kubectl describe node "+n.Name+"`"),
	}
	switch {
	case lost:
		next = append(next, r.msg.Tf("check that the machine is on and, on it, the kubelet: %s", "`systemctl status kubelet`, `journalctl -u kubelet -n 100`"))
	case network:
		next = append(next, r.msg.Tf("check the pods of the network plugin on the node: %s", "`kubectl get pods -A -o wide --field-selector spec.nodeName="+n.Name+"`"))
	default:
		next = append(next, r.msg.Tf("on the node, check the kubelet and the container runtime: %s", "`systemctl status kubelet containerd`, `journalctl -u kubelet -n 100`"))
	}
	if !network { // that step already lists them
		next = append(next, r.msg.Tf("see what runs on the node: %s", "`kubectl get pods -A -o wide --field-selector spec.nodeName="+n.Name+"`"))
	}
	if lost && r.pod != nil {
		if sts := r.owner("StatefulSet"); sts != "" {
			next = append(next, r.msg.Tf("StatefulSet %s only replaces pod %s after it is removed; before anyone deletes it by force, confirm that the machine is off, or two copies may write to the same volume", sts, r.pod.Name))
		}
	}
	r.addFor("Node/"+n.Name, evidence.FindingNodeNotReady, "", text, ev, next)
}

// networkNotReady matches the kubelet's message when the runtime has no network
// plugin: "container runtime network not ready: NetworkReady=false
// reason:NetworkPluginNotReady message:... cni plugin not initialized".
var networkNotReady = regexp.MustCompile(`(?i)NetworkReady=false|network plugin|\bcni\b`)

// --- ImagePullFailing ------------------------------------------------------

var pullReasons = map[string]bool{"ImagePullBackOff": true, "ErrImagePull": true, "InvalidImageName": true, "ErrImageNeverPull": true}

// The error of a pull has names in it: the image, addresses, digests. These words count
// only on their own: auth-denied, app:1.403 or haproxy-tls:1.2 is a name, not a cause.
var (
	pullRefused = regexp.MustCompile(`(?:^|[^a-z0-9._/:@-])(?:unauthorized(?:_client)?|(?:(?:access|permission)_?)?denied)(?:exception)?(?:$|[^a-z0-9._/:@-]|[.:](?:$|[^a-z0-9]))`)
	// 403 as the code of an HTTP response, and not as a size, a port or a tag.
	pull403 = regexp.MustCompile(`(?:^|[^a-z0-9._/:@-])403 \(?forbidden|: 403(?:$|[\s"])|\b(?:http|status|(?:status)?code|registry|response|error)(?:[:=]? +|=|["\\]+ ?: ?["\\]*)\(?403\b`)
	// No image for the platform of the node, as containerd ("no match for platform in
	// manifest: not found"), Docker and CRI-O say it.
	pullPlatform = regexp.MustCompile(`no match for platform|no matching manifest for|does not match the specified platform|no image found in (?:manifest list|image index) for architecture`)
	pullTLS      = regexp.MustCompile(`(?:^|[^a-z0-9._/:@-])tls: `)
	// The certificate came, so the node did reach the registry.
	pullCertificate = regexp.MustCompile(`(?:^|[^a-z0-9._/:@-])x509: |tls: failed to verify certificate`)
	// The registry says that it does not have the image. A "not found" alone is not enough:
	// containerd also says it of its own storage on the node.
	pullNoImage = regexp.MustCompile(`manifest unknown|failed to resolve reference .*not found|manifest for \S+ not found|repository \S+ not found|code = notfound desc = .*failed to resolve`)
	// The server that gives the token for the pull, and not the registry, is what did not find.
	pullNoToken = regexp.MustCompile(`failed to (?:authorize|fetch (?:anonymous|oauth) token).*\b404 not found`)
	// The registry, or its server of tokens, got too many requests.
	pullLimit = regexp.MustCompile(`(?:^|[^a-z0-9._/:@"-])(?:toomanyrequests(?::|$|\s)|429 too many requests)|\bcode[\\" ]*:[\\" ]*toomanyrequests\b`)
	// The registry does not have the repository, whatever the tag (NAME_UNKNOWN of the protocol).
	pullNoName  = regexp.MustCompile(`(?:^|[^a-z0-9._/:@"-])name unknown(?::|$|\s)|\bcode[\\" ]*:[\\" ]*name_unknown\b`)
	pullSecrets = regexp.MustCompile(`image pull secrets \(([^)]+)\)`)
	pullPrefix  = regexp.MustCompile(`^Failed to pull image "[^"]*": `)
)

// Classes of what the runtime says of a pull that failed, in the order in which they are looked for.
const (
	pullOfPlatform    = "platform" // before noImage, which containerd also writes
	pullOfCertificate = "certificate"
	pullOfHTTP        = "http"
	pullOfProxy       = "proxy" // before refused, which also asks for authentication
	pullOfLimit       = "limit"
	pullOfNoToken     = "no token"      // before noImage, as it is also a not found
	pullOfNoName      = "no repository" // before noImage, which some registries also write
	pullOfNoImage     = "no image"
	pullOfRefusal     = "refused"
	pullOfNetwork     = "network"
	pullOfOther       = ""
)

// pullCause is the class of a message of a failed pull of the image.
func pullCause(message, image string) string {
	d := strings.ToLower(message)
	switch {
	case pullPlatform.MatchString(d):
		return pullOfPlatform
	case pullCertificate.MatchString(d): // before the network, as it is also an error of TLS
		return pullOfCertificate
	case strings.Contains(d, "server gave http response to https client"):
		return pullOfHTTP
	case strings.Contains(d, "proxy authentication required"):
		return pullOfProxy
	case pullLimit.MatchString(d):
		return pullOfLimit
	case pullNoToken.MatchString(d):
		return pullOfNoToken
	case pullNoName.MatchString(d):
		return pullOfNoName
	case pullNoImage.MatchString(d) || strings.Contains(d, strings.ToLower(image)+": not found"):
		return pullOfNoImage
	case pullRefused.MatchString(d) || pull403.MatchString(d) || strings.Contains(d, "authentication required"):
		return pullOfRefusal
	case strings.Contains(d, "no such host") || strings.Contains(d, "i/o timeout") || strings.Contains(d, "connection refused") || pullTLS.MatchString(d) || strings.Contains(d, "dial tcp"):
		return pullOfNetwork
	}
	return pullOfOther
}

func (r *rules) imagePullFailing() {
	for i, c := range r.pod.Containers {
		if c.State.Type != "waiting" || !pullReasons[c.State.Reason] {
			continue
		}
		ev := []evidence.Citation{
			at(c.State.Reason, "pod", "containers", i, "state", "reason"),
			at(c.Image, "pod", "containers", i, "image"),
		}
		cause := pullCause(c.State.Message, c.Image)
		detail, full := c.State.Message, c.State.Message
		if c.State.Message != "" {
			ev = append(ev, at(c.State.Message, "pod", "containers", i, "state", "message"))
		}
		// In a message, the tag of an image such as sshpass:1.10 is masked, as if it were a password.
		name := c.Image
		if k := strings.LastIndexByte(name, ':'); k >= 0 {
			name = name[:k]
		}
		var tried time.Time // the last pull that failed
		if k := r.latestEvent("Failed", `Failed to pull image "`+c.Image+`"`, `Failed to pull image "`+name+`:[MASKED]"`); k >= 0 {
			tried = r.p.Events[k].At()
			// The state is of now, and the kubelet does not send all the events of a long loop: the
			// last one may be of a cause that is over.
			if of := pullCause(r.p.Events[k].Message, c.Image); cause == pullOfOther || cause == of {
				cause, detail = of, r.p.Events[k].Message
				full = pullPrefix.ReplaceAllString(eventMessage(r.p.Events[k]), "")
				ev = append(ev, at(r.p.Events[k].Message, "events", k, "message"))
			}
		}
		d := strings.ToLower(detail)
		var text string
		var next []string
		switch {
		case c.State.Reason == "InvalidImageName":
			text = r.msg.Tf("the image name %s of container %s is invalid", c.Image, c.Name)
			next = append(next, r.msg.T("fix the image reference in the workload spec (registry/name:tag or @sha256 digest)"))
		case cause == pullOfPlatform:
			text = r.msg.Tf("the registry has the image %s of container %s, but not for the architecture of the node", c.Image, c.Name)
			next = append(next, r.msg.Tf("see for which architectures the image was built, e.g. %s", "`docker manifest inspect "+c.Image+"`"))
			if r.pod.NodeName != "" {
				next = append(next, r.msg.Tf("compare with the one of the node: %s", "`kubectl get node "+r.pod.NodeName+" -o jsonpath='{.status.nodeInfo.architecture}'`"))
			}
			next = append(next, r.msg.T("build the image for that architecture too (docker buildx build --platform), or keep the pod on nodes of the other one with a nodeSelector on kubernetes.io/arch"))
		case c.State.Reason == "ErrImageNeverPull":
			text = r.msg.Tf("the image %s of container %s is not on the node, and imagePullPolicy Never forbids pulling it", c.Image, c.Name)
			next = append(next, r.msg.T("load the image on the node, or change imagePullPolicy in the workload spec"))
		case cause == pullOfCertificate:
			why := clipStart(full)
			switch {
			case strings.Contains(d, "unknown authority"):
				why = r.msg.T("the node does not trust the CA that signed it, which may be the one of the registry or of a proxy on the way")
			case strings.Contains(d, "has expired or is not yet valid"):
				why = r.msg.T("it expired or is not valid yet, or the clock of the node is wrong")
			}
			text = r.msg.Tf("the node refused the TLS certificate of the registry of the image %s of container %s: %s", c.Image, c.Name, why)
			next = append(next,
				r.msg.Tf("see the whole error: %s", r.kubectl("describe pod %s", r.pod.Name)),
				r.msg.Tf("see the certificate and who signed it, from the node: %s", "`openssl s_client -connect "+registryOf(c.Image)+" -showcerts </dev/null`"))
		case cause == pullOfHTTP:
			text = r.msg.Tf("the registry of the image %s of container %s answers in HTTP, and the node only accepts HTTPS from it", c.Image, c.Name)
			next = append(next, r.msg.T("give the registry a certificate, or allow this registry without TLS in the container runtime of each node (hosts.toml, in containerd)"))
		case cause == pullOfProxy:
			text = r.msg.Tf("the proxy between the node and the registry of the image %s of container %s asked for authentication, so the pull did not get to the registry", c.Image, c.Name)
			next = append(next,
				r.msg.T("check the proxy settings of the container runtime on the node (HTTP_PROXY, HTTPS_PROXY and NO_PROXY of its service): a registry that the node reaches directly goes in NO_PROXY"),
				r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)))
		case cause == pullOfLimit:
			text = r.msg.Tf("the registry of the image %s of container %s limited the pulls: it got too many from this address or account in a short time, so the image itself may be right", c.Image, c.Name)
			next = append(next,
				r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)),
				r.msg.Tf("see whether the pod has a pull Secret (names only), as the limit is usually lower without a credential: %s", r.kubectl("get pod %s -o jsonpath='{.spec.imagePullSecrets}'", r.pod.Name)),
				r.msg.T("pull with a credential of the registry (imagePullSecrets), or from a mirror or a registry of your own; the kubelet keeps trying, so the pull may also work once the limit resets"))
		case cause == pullOfNoToken:
			text = r.msg.Tf("the token server of the registry answered not found for the image %s of container %s: the address of the registry or the name of the image is likely wrong", c.Image, c.Name)
			next = append(next,
				r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)),
				r.msg.Tf("check the name of the image, from a machine with access to the registry, e.g. %s", "`docker manifest inspect "+c.Image+"`"))
		case cause == pullOfNoName:
			text = r.msg.Tf("the registry does not have the repository of the image %s of container %s, whatever the tag: the name is likely wrong, or the repository was not created", c.Image, c.Name)
			next = append(next,
				r.msg.T("check the name and the path of the repository in the registry"),
				r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)))
		case cause == pullOfNoImage:
			text = r.msg.Tf("the registry does not have the image %s of container %s: the tag or the name is likely wrong", c.Image, c.Name)
			next = append(next, r.msg.Tf("check that the tag exists in the registry, e.g. %s", "`docker manifest inspect "+c.Image+"`"))
		case cause == pullOfRefusal:
			text = r.msg.Tf("the registry refused to serve the image %s of container %s: the pull credentials (imagePullSecrets) are likely missing or invalid", c.Image, c.Name)
			next = append(next,
				r.msg.Tf("see which pull secrets the pod uses (names only): %s", r.kubectl("get pod %s -o jsonpath='{.spec.imagePullSecrets}'", r.pod.Name)),
				r.msg.T("confirm that the secret holds valid credentials for that registry (triagem does not read secrets)"))
			// Docker Hub, for one, does not tell an image that does not exist from one that needs a
			// login. containerd starts every refusal with the same words, and then says when it was
			// the node that had no credential to send, as with ECR.
			if strings.Contains(d, "repository does not exist or may require") && !strings.Contains(d, "no basic auth credentials") {
				text = r.msg.Tf("the registry refused to serve the image %s of container %s: its answer is the same when the name of the image is wrong and when the pull credentials (imagePullSecrets) are missing or invalid", c.Image, c.Name)
				next = append(next, r.msg.Tf("check the name of the image, from a machine with access to the registry, e.g. %s", "`docker manifest inspect "+c.Image+"`"))
			}
			// The kubelet tries without the Secret, which is enough for a public image: with a
			// refusal too, the Secret is likely the cause.
			if k := r.latestEvent("FailedToRetrieveImagePullSecret"); k >= 0 {
				if m := pullSecrets.FindStringSubmatch(r.p.Events[k].Message); m != nil {
					ev = append(ev, at(r.p.Events[k].Message, "events", k, "message"))
					// The kubelet looks for the Secret in each attempt, so an older event may be of
					// before someone created it. It does not send all the events of a long loop,
					// so the Secret may also still be missing.
					if when := r.p.Events[k].At(); when.IsZero() || tried.Sub(when) <= 10*time.Second {
						text += r.msg.Tf("; the kubelet could not read the pull Secret that the pod names (%s), so it asked without those credentials", m[1])
					} else {
						text += r.msg.Tf("; %s ago the kubelet could not read the pull Secret that the pod names (%s): if that is still so, it asks without those credentials", minutes(r.p.CollectedAt.Sub(when)), m[1])
					}
					next = append([]string{r.msg.Tf("check whether the Secret exists in the namespace (only names and types): %s", r.kubectl("get secret %s", strings.ReplaceAll(m[1], ", ", " ")))}, next...)
				}
			}
		case cause == pullOfNetwork:
			text = r.msg.Tf("the node could not reach the registry of the image %s of container %s: likely DNS, proxy or firewall between the nodes and the registry", c.Image, c.Name)
			next = append(next, r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)))
		default:
			text = r.msg.Tf("the image %s of container %s cannot be pulled (%s)", c.Image, c.Name, c.State.Reason)
			if full != "" {
				text += ": " + clipStart(full)
			}
			next = append(next, r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)))
		}
		if dep := r.owner("Deployment"); dep != "" {
			next = append(next, r.msg.Tf("compare with the image of the previous revisions: %s", r.kubectl("rollout history deployment/%s", dep)))
		}
		r.add(evidence.FindingImagePullFailing, c.Name, text, ev, next)
	}
}

// registryOf is the address of the registry of an image, with the port.
func registryOf(image string) string {
	host, _, ok := strings.Cut(image, "/")
	if !ok || !strings.ContainsAny(host, ".:") && host != "localhost" || host == "docker.io" || host == "index.docker.io" {
		host = "registry-1.docker.io"
	}
	if !strings.Contains(host, ":") {
		host += ":443"
	}
	return host
}

func (r *rules) owner(kind string) string {
	for _, o := range r.pod.Owners {
		if o.Kind == kind {
			return o.Name
		}
	}
	return ""
}

// --- ConfigMapOrSecretMissing ----------------------------------------------

// How the kubelet says it cannot find a ConfigMap or a Secret the pod
// references: `configmap "x" not found` (also configmaps, secret, secrets) and,
// for a key, `couldn't find key k in ConfigMap ns/x`. An optional reference
// never fails, so it never shows up here.
var (
	objectNotFound = regexp.MustCompile(`(?i)\b(configmaps?|secrets?) "([^"]+)" not found`)
	keyNotFound    = regexp.MustCompile(`couldn't find key (\S+) in (ConfigMap|Secret) [^/\s]+/([^\s,\]]+)`)
	mountVolume    = regexp.MustCompile(`for volume "([^"]+)"`)
)

type missingRef struct{ kind, name, key string } // kind: ConfigMap or Secret

func missingRefs(msg string) []missingRef {
	var out []missingRef
	seen := map[missingRef]bool{}
	add := func(m missingRef) {
		if !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	for _, m := range objectNotFound.FindAllStringSubmatch(msg, -1) {
		kind := "ConfigMap"
		if strings.HasPrefix(strings.ToLower(m[1]), "secret") {
			kind = "Secret"
		}
		add(missingRef{kind: kind, name: m[2]})
	}
	for _, m := range keyNotFound.FindAllStringSubmatch(msg, -1) {
		add(missingRef{kind: m[2], name: m[3], key: m[1]})
	}
	return out
}

// usedBy tells whether an env[].source, as the collection writes it ("configMap
// x/key", "envFrom secret x"), uses the reference.
func (m missingRef) usedBy(source string) bool {
	kw := map[string]string{"ConfigMap": "configMap", "Secret": "secret"}[m.kind]
	if m.key != "" {
		return source == kw+" "+m.name+"/"+m.key
	}
	return strings.HasPrefix(source, kw+" "+m.name+"/") || source == "envFrom "+kw+" "+m.name
}

func (r *rules) describeRefs(refs []missingRef) string {
	var parts []string
	for _, m := range refs {
		if m.key != "" {
			parts = append(parts, r.msg.Tf("key %s of %s %s", m.key, m.kind, m.name))
		} else {
			parts = append(parts, m.kind+" "+m.name)
		}
	}
	return strings.Join(parts, ", ")
}

func (r *rules) missingRefSteps(refs []missingRef) []string {
	var next []string
	for i, m := range refs {
		if i == 3 {
			break
		}
		if m.key != "" {
			next = append(next, r.msg.Tf("see which keys %s %s has (for a Secret, only names and sizes): %s", m.kind, m.name, r.kubectl("describe %s %s", strings.ToLower(m.kind), m.name)))
		} else {
			next = append(next, r.msg.Tf("check whether %s %s exists in the namespace: %s", m.kind, m.name, r.kubectl("get %s %s", strings.ToLower(m.kind), m.name)))
		}
	}
	next = append(next, r.msg.T("if a deploy step creates it (Helm, Kustomize, External Secrets or another operator), check that step for this namespace; triagem does not read ConfigMaps or Secrets"))
	if dep := r.owner("Deployment"); dep != "" {
		next = append(next, r.msg.Tf("see whether the reference came with a new revision: %s", r.kubectl("rollout history deployment/%s", dep)))
	}
	return next
}

func (r *rules) configMapOrSecretMissing() {
	// In the container's configuration (env, envFrom): the kubelet does not
	// create the container, which waits in CreateContainerConfigError.
	for i, c := range r.pod.Containers {
		if c.State.Type != "waiting" || c.State.Reason != "CreateContainerConfigError" {
			continue
		}
		ev := []evidence.Citation{at(c.State.Reason, "pod", "containers", i, "state", "reason")}
		refs := missingRefs(c.State.Message)
		if len(refs) > 0 {
			ev = append(ev, at(c.State.Message, "pod", "containers", i, "state", "message"))
		}
		// The Failed event repeats the message, without naming the container.
		k := r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
			msg := strings.TrimPrefix(e.Message, "Error: ")
			return e.Type == "Warning" && e.Reason == "Failed" && len(missingRefs(msg)) > 0 &&
				(c.State.Message == "" || msg == c.State.Message)
		})
		if k >= 0 {
			if len(refs) == 0 {
				refs = missingRefs(r.p.Events[k].Message)
			}
			ev = append(ev, at(r.p.Events[k].Message, "events", k, "message"))
		}
		if len(refs) == 0 {
			continue // another configuration error, e.g. runAsNonRoot with an image that runs as root
		}
		for j, e := range c.Env {
			for _, m := range refs {
				if m.usedBy(e.Source) {
					ev = append(ev, at(e.Source, "pod", "containers", i, "env", j, "source"))
					break
				}
			}
		}
		text := r.msg.Tf("container %s does not start: it references %s, not found in namespace %s", c.Name, r.describeRefs(refs), r.pod.Namespace)
		if len(refs) > 1 {
			text = r.msg.Tf("container %s does not start: it references %s, none of them found in namespace %s", c.Name, r.describeRefs(refs), r.pod.Namespace)
		}
		r.add(evidence.FindingConfigMapOrSecretMissing, c.Name, text, ev, r.missingRefSteps(refs))
	}

	// In a volume: the kubelet cannot mount it, and the containers wait to be
	// created. Only while one still waits, as the event outlives the fix.
	waiting := r.waitingToBeCreated()
	if waiting < 0 {
		return
	}
	latest, volumes := r.volumeFailures()
	var last time.Time // of any volume, whatever the cause
	for _, k := range latest {
		if e := r.p.Events[k]; e.At().After(last) {
			last = e.At()
		}
	}
	var refs []missingRef
	var ev []evidence.Citation
	var names []string
	var ages []string // of the last failure of the ones that may be there by now
	old := map[string][]missingRef{}
	var missing []missingRef // the ones that failed in the last attempts
	for _, name := range volumes {
		k := latest[name]
		e := r.p.Events[k]
		if e.Reason != "FailedMount" || len(missingRefs(e.Message)) == 0 || r.volumesMounted(e) {
			continue
		}
		// The kubelet tries each volume again after two minutes at most, but after 25 events
		// about the pod it sends one every 5 minutes: without a newer failure, the object may
		// have been created, or only its event is missing.
		if !e.At().IsZero() && last.Sub(e.At()) > 3*time.Minute {
			age := minutes(r.p.CollectedAt.Sub(e.At()))
			ages = appendNew(ages, age)
			old[age] = appendNew(old[age], missingRefs(e.Message)...)
		} else {
			missing = append(missing, missingRefs(e.Message)...)
		}
		refs = appendNew(refs, missingRefs(e.Message)...)
		ev = append(ev, at(e.Message, "events", k, "message"), at(strconv.Itoa(int(e.Count)), "events", k, "count"))
		if v := mountVolume.FindStringSubmatch(e.Message); v != nil {
			names = append(names, v[1])
		}
	}
	if len(refs) == 0 {
		return
	}
	ev = append(ev, at(r.pod.Containers[waiting].State.Reason, "pod", "containers", waiting, "state", "reason"))
	volume := r.msg.T("a volume")
	if len(names) > 0 {
		volume = r.msg.Tf("volume %s", names[0])
	}
	text := r.msg.Tf("the pod does not start: %s references %s, not found in namespace %s", volume, r.describeRefs(refs), r.pod.Namespace)
	switch {
	case len(names) > 1:
		text = r.msg.Tf("the pod does not start: volumes %s reference %s, none of them found in namespace %s", strings.Join(names, ", "), r.describeRefs(refs), r.pod.Namespace)
	case len(refs) > 1:
		text = r.msg.Tf("the pod does not start: %s references %s, none of them found in namespace %s", volume, r.describeRefs(refs), r.pod.Namespace)
	}
	for _, age := range ages {
		// Another volume may have the same reference, and still fail for it.
		switch maybe := slices.DeleteFunc(old[age], func(m missingRef) bool { return slices.Contains(missing, m) }); len(maybe) {
		case 0:
		case 1:
			text += r.msg.Tf("; the last failure of %s was %s ago, so it may have been created since", r.describeRefs(maybe), age)
		default:
			text += r.msg.Tf("; the last failures of %s were %s ago, so they may have been created since", r.describeRefs(maybe), age)
		}
	}
	r.add(evidence.FindingConfigMapOrSecretMissing, "", text, ev, r.missingRefSteps(refs))
}

// waitingToBeCreated returns the first container the kubelet has not created yet, or
// -1. It creates them only after it mounts all the volumes of the pod.
func (r *rules) waitingToBeCreated() int {
	return slices.IndexFunc(r.pod.Containers, func(c evidence.Container) bool {
		return c.State.Type == "waiting" && (c.State.Reason == "ContainerCreating" || c.State.Reason == "PodInitializing")
	})
}

// --- VolumeNotMounting -----------------------------------------------------

// A volume gets to a container in two steps, and the reason of the event tells
// which one failed. Attach links the disk to the node: the control plane does it,
// and records FailedAttachVolume. Mount, or map for a raw block volume, is done by
// the kubelet of the node, which records FailedMount or FailedMapVolume.
var (
	volumeReasons = map[string]bool{"FailedAttachVolume": true, "FailedMount": true, "FailedMapVolume": true}

	// "Multi-Attach error for volume" became "Waiting for detach for volume".
	volumeElsewhere = regexp.MustCompile(`^(?:Multi-Attach error|Waiting for detach) for volume `)
	volumeUsedBy    = regexp.MustCompile(`already used by pod\(s\) (.+?)(?: and \d+ pod\(s\) in different namespaces)?$`)
	noAttacher      = regexp.MustCompile(`timed out waiting for external-attacher of (\S+) CSI driver`)
	noDriver        = regexp.MustCompile(`driver name (\S+) not found in the list of registered CSI drivers`)
	noPath          = regexp.MustCompile(`path "([^"]+)" does not exist`)
	wrongPath       = regexp.MustCompile(`hostPath type check failed: (\S+) is not an? ([a-z ]+), it's an? (\S+)`)
	mountOutput     = regexp.MustCompile(`(?s)\nOutput: (.+)$`)
	unmounted       = regexp.MustCompile(`unmounted volumes=\[([^\]]+)\]`)
	volumePrefix    = regexp.MustCompile(`^.*?for volume "[^"]+" ?:? *`)
	mountPoint      = regexp.MustCompile(` on /var/lib/kubelet/\S+`) // of no use to who reads the error
)

// volumeFailures has the latest failure of each volume of the pod, in the order they started
// to fail. Older kubelets also record a summary, without a volume name and without the cause.
func (r *rules) volumeFailures() (latest map[string]int, volumes []string) {
	latest = map[string]int{}
	for k, e := range r.p.Events {
		if e.Object != "Pod/"+r.pod.Name || e.Type != "Warning" || !volumeReasons[e.Reason] {
			continue
		}
		name := ""
		if m := mountVolume.FindStringSubmatch(e.Message); m != nil {
			name = m[1]
		}
		best, seen := latest[name]
		if !seen {
			volumes = append(volumes, name)
		}
		if !seen || !e.At().Before(r.p.Events[best].At()) {
			latest[name] = k
		}
	}
	return latest, volumes
}

// later tells whether an event of the pod that matches came with or after the other one.
func (r *rules) later(than evidence.Event, match func(evidence.Event) bool) bool {
	return slices.ContainsFunc(r.p.Events, func(e evidence.Event) bool {
		return e.Object == "Pod/"+r.pod.Name && match(e) && !e.At().Before(than.At())
	})
}

// volumesMounted tells whether the volumes of the pod were mounted after the failure: the
// kubelet creates the sandbox, and then pulls the images, only after that.
func (r *rules) volumesMounted(failure evidence.Event) bool {
	return r.running() >= 0 || slices.ContainsFunc(r.pod.Conditions, func(c evidence.Condition) bool {
		return c.Type == "PodReadyToStartContainers" && c.Status == "True"
	}) || r.later(failure, func(e evidence.Event) bool {
		switch e.Reason {
		case "FailedCreatePodSandBox", "SandboxChanged", "Pulling", "Pulled", "Created":
			return true
		}
		return false
	})
}

func (r *rules) volumeNotMounting() {
	waiting := r.waitingToBeCreated()
	if waiting < 0 {
		return
	}
	latest, volumes := r.volumeFailures()
	for _, name := range volumes {
		e := r.p.Events[latest[name]]
		if name == "" && len(volumes) > 1 || len(missingRefs(e.Message)) > 0 {
			continue // another event tells the cause, or ConfigMapOrSecretMissing does
		}
		if r.volumesMounted(e) || e.Reason == "FailedAttachVolume" && r.later(e, func(o evidence.Event) bool {
			m := mountVolume.FindStringSubmatch(o.Message)
			return o.Reason == "SuccessfulAttachVolume" && m != nil && m[1] == name
		}) {
			continue
		}
		r.volumeFailure(name, latest[name], waiting)
	}
}

// volumeFailure raises the hypothesis of one volume from its latest event.
func (r *rules) volumeFailure(name string, k, waiting int) {
	e, node := r.p.Events[k], orDash(r.pod.NodeName)
	ev := []evidence.Citation{at(e.Message, "events", k, "message"), at(itoa(e.Count), "events", k, "count")}
	// The wait starts when the pod gets its node. The first event may come minutes
	// later, as an attach or a mount that hangs only fails at its timeout.
	since := e.At()
	if j := slices.IndexFunc(r.pod.Conditions, func(c evidence.Condition) bool {
		return c.Type == "PodScheduled" && c.Status == "True" && c.LastTransition != nil
	}); j >= 0 {
		since = *r.pod.Conditions[j].LastTransition
		ev = append(ev, at(since.Format(time.RFC3339Nano), "pod", "conditions", j, "lastTransition"), at(r.p.CollectedAt.Format(time.RFC3339Nano), "collectedAt"))
	}
	ev = append(ev, at(r.pod.Containers[waiting].State.Reason, "pod", "containers", waiting, "state", "reason"))

	volume := r.msg.Tf("volume %s", name)
	claim := slices.IndexFunc(r.pod.Claims, func(c evidence.Claim) bool { return name != "" && (c.VolumeName == name || c.Volume == name) })
	if claim >= 0 {
		volume = r.msg.Tf("volume %s (PersistentVolumeClaim %s)", name, r.pod.Claims[claim].Name)
	}

	detail := volumePrefix.ReplaceAllString(e.Message, "")
	var cause string
	var next []string
	describe := r.msg.Tf("see the volumes and the events of the pod: %s", r.kubectl("describe pod %s", r.pod.Name))
	switch {
	case name == "":
		if m := unmounted.FindStringSubmatch(e.Message); m != nil {
			volume = r.msg.Tf("volume %s", strings.Join(strings.Fields(m[1]), ", "))
		} else {
			volume = r.msg.T("a volume")
		}
		cause = r.msg.T("the kubelet gave up waiting for it, and no event that tells the cause was collected")
	case volumeElsewhere.MatchString(e.Message):
		var more []evidence.Citation
		cause, more, next = r.volumeHeld(claim, e.Message)
		ev = append(ev, more...)
	case noAttacher.MatchString(detail):
		driver := noAttacher.FindStringSubmatch(detail)[1]
		cause = r.msg.Tf("it was not attached to node %s, because the controller of CSI driver %s (external-attacher) did not answer in time", node, driver)
		next = append(next,
			r.msg.T("check the pods and logs of the controller of the CSI driver"),
			r.msg.Tf("see the drivers of the cluster and what is attached: %s", "`kubectl get csidriver,volumeattachment`"))
	case noDriver.MatchString(detail):
		driver := noDriver.FindStringSubmatch(detail)[1]
		cause = r.msg.Tf("CSI driver %s is not registered on node %s, so the pod of the driver on that node is missing or not ready", driver, node)
		next = append(next,
			r.msg.Tf("see the drivers registered on the node: %s", "`kubectl get csinode "+node+" -o yaml`"),
			r.msg.T("check the DaemonSet of the driver on that node, including its tolerations and nodeSelector"))
	case wrongPath.MatchString(detail):
		m := wrongPath.FindStringSubmatch(detail)
		cause = r.msg.Tf("path %s of node %s is not what the hostPath type asks for (%s): it is a %s", m[1], node, m[2], m[3])
		next = append(next, r.msg.T("fix the path or the type of the hostPath in the workload spec"))
	case noPath.MatchString(detail):
		cause = r.msg.Tf("path %s does not exist on node %s", noPath.FindStringSubmatch(detail)[1], node)
		next = append(next, r.msg.T("on the node, check the path: it may be wrong in the spec, exist only on other nodes, or be on a disk that is not mounted"))
	default:
		if m := mountOutput.FindStringSubmatch(detail); m != nil {
			lines := strings.Split(strings.TrimSpace(m[1]), "\n")
			detail = mountPoint.ReplaceAllString(lines[len(lines)-1], "")
			if strings.Contains(e.Message, "mount.nfs") {
				next = append(next, r.msg.T("from that node, check the name, the port (2049) and the export permissions of the NFS server"))
			}
		}
		detail = clip(strings.TrimSuffix(strings.TrimSpace(detail), "."))
		if e.Reason == "FailedAttachVolume" {
			cause = r.msg.Tf("it could not be attached to node %s: %s", node, detail)
			next = append(next, r.msg.T("check the pods and logs of the controller of the CSI driver"))
		} else {
			cause = r.msg.Tf("node %s could not mount it: %s", node, detail)
		}
	}
	text := r.msg.Tf("the pod does not start, and has been waiting for %s for %s: %s", volume, minutes(r.p.CollectedAt.Sub(since)), cause)
	if e.Reason != "FailedAttachVolume" && e.Count > 1 { // an attach records its event once
		text += r.msg.Tf(" (%d failed attempts)", e.Count)
	}
	r.add(evidence.FindingVolumeNotMounting, "", text, ev, append(next, describe))
}

// volumeHeld explains a volume that is still attached to another node.
func (r *rules) volumeHeld(claim int, message string) (string, []evidence.Citation, []string) {
	attachments := r.msg.Tf("see to which node it is attached: %s", "`kubectl get volumeattachment`")
	if claim < 0 || len(r.pod.Claims[claim].HeldBy) == 0 {
		if m := volumeUsedBy.FindStringSubmatch(message); m != nil {
			return r.msg.Tf("it was still in use on another node, for pod %s", m[1]), nil, []string{attachments}
		}
		return r.msg.T("it is still attached to another node, which the event does not name, and only one node can use it at a time"), nil, []string{attachments, r.msg.T("once the pod that used the volume is removed, Kubernetes takes about 6 minutes to release it from a node that lost contact")}
	}
	c := r.pod.Claims[claim]
	// One that explains the wait: on a lost node, then one being deleted.
	j := slices.IndexFunc(c.HeldBy, func(h evidence.Holder) bool { return h.NodeReady == "Unknown" })
	if j < 0 {
		j = max(0, slices.IndexFunc(c.HeldBy, func(h evidence.Holder) bool { return h.DeletionTimestamp != nil }))
	}
	h := c.HeldBy[j]
	cite := func(value, field string) evidence.Citation {
		return at(value, "pod", "claims", claim, "heldBy", j, field)
	}
	ev := []evidence.Citation{at(c.VolumeName, "pod", "claims", claim, "volumeName"), cite(h.Pod, "pod")}
	for i, m := range c.AccessModes {
		ev = append(ev, at(m, "pod", "claims", claim, "accessModes", i))
	}
	if h.Node != "" {
		ev = append(ev, cite(h.Node, "node"))
	}
	if h.NodeReady != "" {
		ev = append(ev, cite(h.NodeReady, "nodeReady"))
	}
	if h.DeletionTimestamp != nil {
		ev = append(ev, cite(h.DeletionTimestamp.Format(time.RFC3339Nano), "deletionTimestamp"))
	}
	see := r.msg.Tf("see the pod that holds it: %s", r.kubectl("get pod %s -o wide", h.Pod))
	dep := r.owner("Deployment")
	switch {
	case h.NodeReady == "Unknown":
		return r.msg.Tf("it is still attached to node %s for pod %s, and that node lost contact with the control plane: Kubernetes keeps the volume there while that pod exists, because it cannot tell whether the node still writes to it", h.Node, h.Pod), ev,
			[]string{
				r.msg.Tf("see the node's conditions, taints and events: %s", "`kubectl describe node "+h.Node+"`"),
				r.msg.Tf("before anyone deletes pod %s by force or marks the node as out of service, confirm that the machine is off, or two nodes may write to the same volume", h.Pod),
				r.msg.T("once the pod that used the volume is removed, Kubernetes takes about 6 minutes to release it from a node that lost contact"),
				attachments,
			}
	case h.DeletionTimestamp != nil:
		return r.msg.Tf("it stays attached to node %s until pod %s, which is being deleted, ends", orDash(h.Node), h.Pod), ev,
			[]string{see, r.msg.T("if that pod takes too long to end, check its finalizers and its terminationGracePeriodSeconds")}
	case dep != "" && h.Owner == "Deployment/"+dep:
		ev = append(ev, cite(h.Owner, "owner"))
		return r.msg.Tf("it is attached to node %s for pod %s, also of Deployment %s, and only one node can use it at a time: either the replicas share the volume, or a rolling update waits for the new pod before it removes the old one", orDash(h.Node), h.Pod, dep), ev,
			[]string{
				see,
				r.msg.Tf("see the strategy and the replicas of the Deployment: %s", r.kubectl("get deployment %s -o jsonpath='{.spec.strategy}{\" \"}{.spec.replicas}'", dep)),
				r.msg.T("a ReadWriteOnce volume needs one replica and the strategy Recreate; for replicas on more than one node, use a ReadWriteMany volume or a StatefulSet with one claim for each pod"),
			}
	default:
		if h.Owner != "" {
			ev = append(ev, cite(h.Owner, "owner"))
		}
		return r.msg.Tf("it is attached to node %s for pod %s (%s), and only one node can use it at a time", orDash(h.Node), h.Pod, orDash(h.Owner)), ev,
			[]string{see, attachments}
	}
}

// --- PodSandboxFailing -----------------------------------------------------

// The sandbox holds the network of the pod. After the volumes and before any
// container, the kubelet asks the runtime for it, and the runtime calls the network
// plugin (CNI), which gives the pod its interface and its IP. The kubelet records
// FailedCreatePodSandBox with the error of whichever of them failed.
var (
	// What containerd, CRI-O and cri-dockerd say when the network is what failed.
	sandboxNetwork = regexp.MustCompile(`failed to setup network for sandbox|failed to create pod network sandbox|network for pod "|networkPlugin \S+ failed|cni config not initialized`)
	sandboxPrefix  = regexp.MustCompile(`^(?:\(combined from similar events\): )?Failed to create pod sandbox: (?:rpc error: code = \w+ desc = )?`)
	// The runtime's words before the error, with an ID that changes at each attempt.
	networkPrefix = regexp.MustCompile(`^(?:failed to setup network for sandbox "[^"]*": |failed to create pod network sandbox \S+: (?:error adding pod \S+ to CNI network "[^"]*": )?|failed to set up sandbox container "[^"]*" network for pod "[^"]*": (?:networkPlugin \S+ failed to set up pod "[^"]*" network: )?)`)
	sandboxID     = regexp.MustCompile(`(sandbox) "[0-9a-f]{64}"`)
	cniPlugin     = regexp.MustCompile(`plugin type="([^"]+)"(?: name="[^"]*")? failed \(add\): `)

	// Verified in the source of the plugins: AWS VPC CNI, host-local (flannel, kindnet and
	// others), Calico and Cilium.
	noFreeIP = regexp.MustCompile(`failed to assign an IP address to container|no IP addresses available in range set|Assigned 0 out of \d+ requested IPv|per host block limit|range is full`)
	// Calico's nodename and flannel's subnet.env are files that the agent writes. The
	// others are the socket or the port of the agent (Cilium, AWS, Multus).
	agentDown = regexp.MustCompile(`/calico/nodename|subnet\.env|Cilium agent|failed to connect to backend server|AddNetwork gRPC call: .*code = Unavailable|dial unix \S+: connect: `)
	agentAuth = regexp.MustCompile(`(?i)error getting ClusterInformation: .*unauthorized`)
	noPlugin  = regexp.MustCompile(`failed to find plugin "([^"]+)" in path \[?([^\]]+)\]?`)
	bandwidth = regexp.MustCompile(`(?:reading pod bandwidth annotations|failed to parse (?:in|e)gress bandwidth): (.+)$`)

	noHandler    = regexp.MustCompile(`no runtime for "([^"]+)" is configured|failed to find runtime handler (\S+) from runtime list`)
	sandboxImage = regexp.MustCompile(`failed to (?:get|pull) sandbox image "([^"]+)": (.+)$`)
)

func (r *rules) podSandboxFailing() {
	k := r.latestEvent("FailedCreatePodSandBox")
	if k < 0 || r.pod.Phase == "Failed" || r.pod.Phase == "Succeeded" ||
		slices.ContainsFunc(r.pod.Containers, func(c evidence.Container) bool { return c.State.Type == "running" }) {
		return
	}
	ready := slices.IndexFunc(r.pod.Conditions, func(c evidence.Condition) bool { return c.Type == "PodReadyToStartContainers" })
	if ready >= 0 && r.pod.Conditions[ready].Status == "True" {
		return
	}
	// Without the condition (an older Kubernetes), a container that waits for something
	// else, such as its image, shows that the sandbox exists.
	if ready < 0 && slices.ContainsFunc(r.pod.Containers, func(c evidence.Container) bool {
		return c.State.Type == "waiting" && c.State.Reason != "ContainerCreating" && c.State.Reason != "PodInitializing"
	}) {
		return
	}
	e := r.p.Events[k]
	// The steps after the sandbox show that it was created. A volume that fails later
	// shows that the kubelet started again from the step before. SandboxChanged shows
	// neither: it comes back at each attempt.
	if slices.ContainsFunc(r.p.Events, func(o evidence.Event) bool {
		if o.Object != e.Object || !o.At().After(e.At()) {
			return false
		}
		switch o.Reason {
		case "Pulling", "Pulled", "Created", "Started":
			return true
		}
		return volumeReasons[o.Reason]
	}) {
		return
	}
	detail := sandboxPrefix.ReplaceAllString(strings.TrimSpace(strings.ReplaceAll(e.Message, "\n", " ")), "")
	network := sandboxNetwork.MatchString(detail)
	if network && r.networkExplained {
		return
	}

	node := orDash(r.pod.NodeName)
	ev := []evidence.Citation{at(e.Message, "events", k, "message")}
	if r.pod.NodeName != "" {
		ev = append(ev, at(r.pod.NodeName, "pod", "nodeName"))
	}
	// Since when the pod has no sandbox: for one that was running, since it lost it.
	since := e.At()
	if ready < 0 {
		ready = slices.IndexFunc(r.pod.Conditions, func(c evidence.Condition) bool { return c.Type == "PodScheduled" && c.Status == "True" })
	}
	if ready >= 0 && r.pod.Conditions[ready].LastTransition != nil {
		since = *r.pod.Conditions[ready].LastTransition
		ev = append(ev, at(since.Format(time.RFC3339Nano), "pod", "conditions", ready, "lastTransition"), at(r.p.CollectedAt.Format(time.RFC3339Nano), "collectedAt"))
	}
	lost := false
	if i := r.waitingToBeCreated(); i >= 0 {
		ev = append(ev, at(r.pod.Containers[i].State.Reason, "pod", "containers", i, "state", "reason"))
	} else if i := slices.IndexFunc(r.pod.Containers, func(c evidence.Container) bool { return !c.Init && c.State.Termination != nil }); i >= 0 {
		lost = true
		ev = append(ev, at(itoa(r.pod.Containers[i].State.Termination.ExitCode), "pod", "containers", i, "state", "termination", "exitCode"))
	}

	var cause string
	var more []evidence.Citation
	var next []string
	if network {
		cause, more, next = r.sandboxNetworkFailure(detail, node)
	} else {
		cause, more, next = r.sandboxRuntimeFailure(detail, node)
	}
	text := r.msg.Tf("the pod does not start: for %s, node %s has not been able to create its sandbox, which holds its network and comes before any container: %s", minutes(r.p.CollectedAt.Sub(since)), node, cause)
	if lost {
		text = r.msg.Tf("the pod lost its sandbox, which holds its network, %s ago: its containers stopped, and node %s has not been able to create another: %s", minutes(r.p.CollectedAt.Sub(since)), node, cause)
	}
	r.add(evidence.FindingPodSandboxFailing, "", text, append(ev, more...), append(next, r.msg.Tf("see the events of the pod: %s", r.kubectl("describe pod %s", r.pod.Name))))
}

// sandboxNetworkFailure explains a sandbox whose network could not be set up.
func (r *rules) sandboxNetworkFailure(detail, node string) (cause string, ev []evidence.Citation, next []string) {
	// A plugin may call another one (Multus, for example): the last one is what failed.
	plugin := ""
	if all := cniPlugin.FindAllStringSubmatchIndex(detail, -1); len(all) > 0 {
		m := all[len(all)-1]
		plugin, detail = " "+detail[m[2]:m[3]], detail[m[1]:]
	}
	detail = networkPrefix.ReplaceAllString(detail, "")

	if m := bandwidth.FindStringSubmatch(detail); m != nil {
		cause = r.msg.Tf("the bandwidth annotation of the pod is not valid (%s)", clip(m[1]))
		return cause, r.podYAML("-bandwidth: "), []string{
			r.msg.Tf("see the annotations of the pod: %s", r.kubectl("get pod %s -o jsonpath='{.metadata.annotations}'", r.pod.Name)),
			r.msg.T("fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M"),
		}
	}

	switch {
	case noFreeIP.MatchString(detail):
		cause = r.msg.Tf("the network plugin%s has no free IP address for it on this node (%s)", plugin, clip(detail))
		if r.p.Node != nil {
			for k, a := range r.p.Node.Allocation {
				used, err1 := strconv.Atoi(a.Requests)
				total, err2 := strconv.Atoi(a.Allocatable)
				if a.Resource == "pods" && err1 == nil && err2 == nil && used < total {
					cause += "; " + r.msg.Tf("the node has %d of the %d pods it accepts, so the IP addresses ran out before that limit", used, total)
					ev = append(ev, at(a.Requests, "node", "allocation", k, "requests"), at(a.Allocatable, "node", "allocation", k, "allocatable"))
				}
			}
		}
		switch {
		case strings.Contains(detail, "available in range set"): // host-local, also under other plugins: Canal calls it from the one of Calico
			next = append(next,
				r.msg.Tf("see the range of the node: %s", "`kubectl get node "+node+" -o jsonpath='{.spec.podCIDR}'`"),
				r.msg.T("with few pods on the node, the range may be full of reservations of pods that no longer exist: on the node, compare them with its pods (host-local keeps one file for each IP address, in /var/lib/cni/networks or in the dataDir of the files in /etc/cni/net.d)"))
		case strings.Contains(plugin, "aws-cni"):
			next = append(next,
				r.msg.Tf("see how many IP addresses are free in the subnets of the nodes: %s", "`aws ec2 describe-subnets --query 'Subnets[].[SubnetId,AvailableIpAddressCount]'`"),
				r.msg.T("compare with the instance type of the node, which limits its network interfaces and the IP addresses of each one"))
		case strings.Contains(plugin, "calico"):
			next = append(next, r.msg.Tf("see the blocks of IP addresses and how much of each is in use: %s", "`calicoctl ipam show --show-blocks`"))
		case strings.Contains(plugin, "cilium"):
			next = append(next, r.msg.Tf("see the range of the node: %s", "`kubectl get ciliumnode "+node+" -o yaml`"))
		}
	case agentAuth.MatchString(detail):
		cause = r.msg.Tf("the network plugin%s could not authenticate to the API server (%s): its agent on the node renews that credential, and may have stopped doing it", plugin, clip(detail))
	case agentDown.MatchString(detail):
		cause = r.msg.Tf("the network plugin%s depends on its agent on this node, which did not answer or had not finished starting (%s)", plugin, clip(detail))
	case noPlugin.MatchString(detail):
		m := noPlugin.FindStringSubmatch(detail)
		cause = r.msg.Tf("the program of the network plugin %s is not on the node, in %s", m[1], m[2])
		next = append(next, r.msg.Tf("the agent of the network plugin usually installs its programs when it starts; on the node, see which ones are there: %s", "`ls -l "+m[2]+"`"))
	default:
		cause = r.msg.Tf("the network plugin%s failed: %s", plugin, clip(detail))
	}

	agent := false
	if r.p.Node != nil {
		for k, p := range r.p.Node.Pods {
			if !p.NetworkPlugin() {
				continue
			}
			agent = true
			have, want, _ := strings.Cut(p.Ready, "/")
			if have != want || p.Restarts > 0 {
				state := r.msg.T("is not ready")
				if have == want {
					state = r.msg.T("is ready now, but was restarted")
				}
				cause += "; " + r.msg.Tf("the pod of the network plugin on this node, %s, %s (%s, %d restarts, %s)", p.Namespace+"/"+p.Name, state, p.Ready, p.Restarts, orDash(p.LastReason))
				ev = append(ev, at(p.Name, "node", "pods", k, "name"), at(p.Ready, "node", "pods", k, "ready"), at(itoa(p.Restarts), "node", "pods", k, "restarts"))
				if p.LastReason != "" {
					ev = append(ev, at(p.LastReason, "node", "pods", k, "lastReason"))
				}
			}
			next = append(next, r.msg.Tf("see the log of the network plugin on this node: %s", "`kubectl -n "+p.Namespace+" logs "+p.Name+" --all-containers --tail=50`"))
		}
	}
	if !agent {
		next = append(next, r.msg.Tf("check the pods of the network plugin on the node: %s", "`kubectl get pods -A -o wide --field-selector spec.nodeName="+node+"`"))
	}
	return cause, ev, next
}

// sandboxRuntimeFailure explains a sandbox that failed for something else.
func (r *rules) sandboxRuntimeFailure(detail, node string) (string, []evidence.Citation, []string) {
	logs := r.msg.Tf("on the node, see the log of the kubelet and of the container runtime: %s", "`journalctl -u kubelet -u containerd -n 100`")
	if m := noHandler.FindStringSubmatch(detail); m != nil {
		return r.msg.Tf("its RuntimeClass asks for the handler %s, which the container runtime of this node does not have", m[1]+m[2]), r.podYAML("runtimeClassName: "),
			[]string{
				r.msg.Tf("see the handler of each RuntimeClass, and compare it with the ones in the runtime configuration of the node: %s", "`kubectl get runtimeclass`"),
				r.msg.T("if only some nodes have that handler, the RuntimeClass needs a nodeSelector for them (scheduling.nodeSelector)"),
			}
	}
	if m := sandboxImage.FindStringSubmatch(detail); m != nil {
		return r.msg.Tf("the node could not get image %s, of the container that holds the sandbox (pause): %s", m[1], clip(m[2])), nil,
			[]string{r.msg.T("check that the node reaches that registry (DNS, proxy, firewall, credentials of the runtime): the imagePullSecrets of the pod do not apply to this image"), logs}
	}
	return clip(sandboxID.ReplaceAllString(detail, "$1")), nil, []string{logs}
}

// podYAML cites the lines of the raw pod that have the text.
func (r *rules) podYAML(text string) (ev []evidence.Citation) {
	for _, f := range r.p.Files {
		if f.Name != "pod.yaml" {
			continue
		}
		for i, l := range strings.Split(string(f.Content), "\n") {
			if strings.Contains(l, text) {
				ev = append(ev, evidence.Citation{File: evidence.RawDir + "/" + f.Name, Path: "L" + strconv.Itoa(i+1), Value: clip(l)})
			}
		}
	}
	return ev
}

// --- InitContainerNotFinishing ---------------------------------------------

// initRunningFor is how long an init container must have been running before
// the rule raises it. Kubernetes sets no time limit on init containers, and they
// are meant for short tasks (wait for a dependency, migrate, render a file);
// the text says for how long, so a long migration can be told from a wait.
const initRunningFor = time.Minute

// initContainerNotFinishing: init containers run one at a time, each must end
// with code 0 before the next starts, and the pod's containers start only after
// the last one. One that keeps running holds the pod in Pending
// (Initialized=False), with its containers waiting in PodInitializing. A native
// sidecar (restartPolicy Always) never ends, by design, so it is left out. An
// init container that fails is restarted, and ContainerCrashing explains that.
//
// A node that lost contact (Ready=Unknown) no longer updates the pod's status:
// "running" is only the last thing its kubelet said, so nothing is raised.
func (r *rules) initContainerNotFinishing() {
	if r.pod.Phase != "Pending" || r.p.Node.LostContact() {
		return
	}
	for i, c := range r.pod.Containers {
		if !c.Init || c.Sidecar || c.State.Type != "running" || c.State.StartedAt == nil {
			continue
		}
		running := r.p.CollectedAt.Sub(*c.State.StartedAt)
		if running < initRunningFor {
			continue
		}
		ev := []evidence.Citation{
			at(c.State.StartedAt.Format(time.RFC3339Nano), "pod", "containers", i, "state", "startedAt"),
			at(r.p.CollectedAt.Format(time.RFC3339Nano), "collectedAt"), // as encoding/json writes them
		}
		for k, cond := range r.pod.Conditions {
			if cond.Type == "Initialized" && cond.Status == "False" && cond.Message != "" {
				ev = append(ev, at(cond.Message, "pod", "conditions", k, "message"))
			}
		}
		for j, w := range r.pod.Containers {
			if !w.Init && w.State.Type == "waiting" && w.State.Reason == "PodInitializing" {
				ev = append(ev, at(w.State.Reason, "pod", "containers", j, "state", "reason"))
				break
			}
		}
		file := "logs/" + c.Name + ".log"
		line, n := r.lastLine(file)
		var text string
		if n > 0 {
			ev = append(ev, evidence.Citation{File: evidence.RawDir + "/" + file, Path: "L" + strconv.Itoa(n), Value: clip(line)})
			text = r.msg.Tf("init container %s has been running for %s without finishing, and the pod's containers only start after it ends; the last line of its log is: %s",
				c.Name, minutes(running), quote(line))
		} else {
			text = r.msg.Tf("init container %s has been running for %s without finishing, and the pod's containers only start after it ends; the package has no log line from it, so look at what its command does",
				c.Name, minutes(running))
		}
		next := []string{
			r.msg.Tf("follow its log to see whether it is waiting or making progress: %s", r.kubectl("logs %s -c %s -f --tail=20", r.pod.Name, c.Name)),
			r.msg.Tf("see its command and arguments, which say what it waits for: %s", r.kubectl("describe pod %s", r.pod.Name)),
			r.msg.Tf("if it waits for a dependency, such as a database or another Service, check that its Service exists and has ready endpoints: %s", r.kubectl("get service,endpointslices")),
		}
		if dep := r.owner("Deployment"); dep != "" {
			next = append(next, r.msg.Tf("see whether the init container came with a new revision: %s", r.kubectl("rollout history deployment/%s", dep)))
		}
		r.add(evidence.FindingInitContainerNotFinishing, c.Name, text, ev, next)
	}
}

// sidecarNotStarted: the init containers run in order, and the next one, or the pod's
// containers, only starts when a native sidecar has started, which takes its startup probe
// to pass. Until the first restart nothing else tells that the app waits for it; after it,
// StartupProbeFailing does. A check that errored has its own text (startupProbeNotRun).
func (r *rules) sidecarNotStarted() {
	if r.pod.Phase != "Pending" || r.pod.DeletionTimestamp != nil || r.p.Node.LostContact() {
		return
	}
	for i, c := range r.pod.Containers {
		if !c.Sidecar || c.Ready || c.RestartCount > 0 || c.State.Type != "running" || c.State.StartedAt == nil || i+1 == len(r.pod.Containers) {
			continue
		}
		// Once the sidecar starts, the next one leaves this state.
		if w := r.pod.Containers[i+1].State; w.Type != "waiting" || w.Reason != "PodInitializing" {
			continue
		}
		j, k := r.failingProbe(c, "startup")
		if k < 0 {
			continue
		}
		p, e := c.Probes[j], r.p.Events[k]
		ev := []evidence.Citation{
			at(e.Message, "events", k, "message"),
			at(itoa(e.Count), "events", k, "count"),
			at(p.Action, "pod", "containers", i, "probes", j, "action"),
			at(itoa(p.InitialDelay), "pod", "containers", i, "probes", j, "initialDelaySeconds"),
			at(itoa(p.FailureThreshold), "pod", "containers", i, "probes", j, "failureThreshold"),
			at(itoa(p.Period), "pod", "containers", i, "probes", j, "periodSeconds"),
			at(c.State.StartedAt.Format(time.RFC3339Nano), "pod", "containers", i, "state", "startedAt"),
			at(r.p.CollectedAt.Format(time.RFC3339Nano), "collectedAt"),
			at("PodInitializing", "pod", "containers", i+1, "state", "reason"),
		}
		text := r.msg.Tf("container %s only starts after the native sidecar %s passes its startup probe, which fails (%s)", r.pod.Containers[i+1].Name, c.Name, r.probeMessage(e, "startup"))
		program := probeLacks(e, "startup", p.Action)
		if program != "" {
			text += r.lacks(program, p.Action)
		}
		budget, running := startupBudget(p), r.p.CollectedAt.Sub(*c.State.StartedAt)
		text += r.msg.Tf("; the probe (%s) gives it %d s to start (initialDelaySeconds %d + failureThreshold %d × periodSeconds %d)", p.Action, budget, p.InitialDelay, p.FailureThreshold, p.Period)
		killed := r.probeKill(c, "startup")
		left := budget - int64(running/time.Second)
		switch {
		case killed >= 0:
			ev = append(ev, at(r.p.Events[killed].Message, "events", killed, "message"))
			text += r.msg.T(", which are over: the kubelet is stopping it, to restart it")
		case left > 0:
			text += r.msg.Tf(", of which about %d s are left before the kubelet restarts it", left)
			if program == "" {
				text += r.msg.T("; a sidecar that is only slow also fails the first checks")
			}
		default:
			text += r.msg.T(", which are over, so the kubelet is likely about to restart it")
		}
		if program != "" {
			r.add(evidence.FindingSidecarNotStarted, c.Name, text, ev, r.probeNotRunSteps())
			continue
		}
		r.add(evidence.FindingSidecarNotStarted, c.Name, text, ev, []string{
			r.msg.Tf("see what the sidecar is logging: %s", r.kubectl("logs %s -c %s", r.pod.Name, c.Name)),
			r.msg.Tf("see the probe settings and the recent events: %s", r.kubectl("describe pod %s", r.pod.Name)),
			r.msg.T("check that the probe's port and path exist in the sidecar, and that failureThreshold × periodSeconds covers its real start time"),
		})
	}
}

// startupBudget is how many seconds the startup probe gives the container to start.
func startupBudget(p evidence.Probe) int64 {
	return int64(p.InitialDelay) + int64(p.FailureThreshold)*int64(p.Period)
}

// minutes writes a duration as whole minutes ("1 min", "2 h 5 min", "3 d 1 h"), the
// same in every language of the catalog.
func minutes(d time.Duration) string {
	m := int(d / time.Minute)
	if m < 1 {
		return "<1 min"
	}
	if m < 60 {
		return strconv.Itoa(m) + " min"
	}
	if h := m / 60; h >= 48 {
		return strconv.Itoa(h/24) + " d " + strconv.Itoa(h%24) + " h"
	}
	return strconv.Itoa(m/60) + " h " + strconv.Itoa(m%60) + " min"
}

// --- MemoryLimitExceeded ---------------------------------------------------

func (r *rules) memoryLimitExceeded() {
	for i, c := range r.pod.Containers {
		var t *evidence.Termination
		var where []any
		switch {
		case c.LastTermination != nil && c.LastTermination.Reason == "OOMKilled":
			t, where = c.LastTermination, []any{"lastTermination"}
		case c.State.Termination != nil && c.State.Termination.Reason == "OOMKilled":
			t, where = c.State.Termination, []any{"state", "termination"}
		default:
			continue
		}
		path := func(leaf string) []any {
			return append(append([]any{"pod", "containers", i}, where...), leaf)
		}
		ev := []evidence.Citation{at(t.Reason, path("reason")...), at(itoa(t.ExitCode), path("exitCode")...)}
		// It stays there for as long as the next run lasts, which may be weeks.
		when := ""
		if t.FinishedAt != nil {
			when = r.msg.Tf(", %s ago", minutes(r.p.CollectedAt.Sub(*t.FinishedAt)))
			ev = append(ev, at(t.FinishedAt.Format(time.RFC3339Nano), path("finishedAt")...))
		}
		// OOMKilled does not tell which limit was reached: the one of the container, the one of
		// the pod or the memory of the node. With more than one, the text has all of them.
		own, pod, system := c.Limits["memory"], r.pod.Limits["memory"], r.systemOOM(t)
		var causes, next []string
		if own != "" {
			ev = append(ev, at(own, "pod", "containers", i, "limits", "memory"))
			causes = append(causes, r.msg.Tf("it went over its limit (%s)", own))
		}
		if pod != "" {
			ev = append(ev, at(pod, "pod", "limits", "memory"))
			causes = append(causes, r.msg.Tf("the containers of the pod together went over the limit of the pod (%s)", pod))
		}
		if system >= 0 {
			ev = append(ev, at(r.p.Events[system].Message, "events", system, "message"))
			causes = append(causes, r.msg.T("the node ran out of memory, which reported SystemOOM at that time"))
		}
		var text string
		switch {
		case len(causes) > 1:
			text = r.msg.Tf("container %s was killed for lack of memory%s: either %s", c.Name, when, strings.Join(causes, r.msg.T(", or ")))
		case own != "":
			text = r.msg.Tf("container %s was killed for using more memory than its limit (%s)%s: the process likely needs more memory than that, or it leaks", c.Name, own, when)
		case pod != "":
			text = r.msg.Tf("container %s was killed for lack of memory%s: it has no memory limit of its own, but the pod has one for all its containers (%s), which was likely reached", c.Name, when, pod)
		case system >= 0:
			text = r.msg.Tf("container %s was killed for lack of memory%s, and has no memory limit: %s", c.Name, when, causes[0])
		default:
			text = r.msg.Tf("container %s was killed for lack of memory%s, and has no memory limit: the node likely ran out of memory", c.Name, when)
		}
		if system >= 0 || own == "" && pod == "" {
			if r.pod.NodeName != "" {
				ev = append(ev, at(r.pod.NodeName, "pod", "nodeName"))
				next = append(next, r.msg.Tf("check memory pressure and allocation on the node: %s", "`kubectl describe node "+r.pod.NodeName+"`"))
			}
			if own == "" && pod == "" {
				next = append(next, r.msg.Tf("see which pods use the most memory: %s", "`kubectl top pods -A --sort-by=memory`"))
			}
		}
		// A container that was not restarted, as the one of a Job, has no current usage.
		if !r.podEnded() && (c.State.Type != "terminated" || c.LastTermination != nil) {
			next = append(next, r.usageSteps(c)...)
		}
		if own != "" {
			readLog := r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name)
			if t != c.LastTermination { // the run that was killed is the one of the current log
				readLog = r.kubectl("logs %s -c %s", r.pod.Name, c.Name)
			}
			next = append(next,
				r.msg.Tf("see what the container did before it was killed: %s", readLog),
				r.msg.T("then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)"))
		}
		if pod != "" {
			next = append(next, r.msg.T("then raise the limit of the pod (spec.resources), or find which container grows"))
		}
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))
		r.explained[c.Name] = true
		r.add(evidence.FindingMemoryLimitExceeded, c.Name, text, ev, next)
	}
}

// usageSteps compares the memory in use with the limits that the container is under.
func (r *rules) usageSteps(c evidence.Container) []string {
	top := r.kubectl("top pod %s --containers", r.pod.Name)
	switch {
	case r.pod.Limits["memory"] != "":
		return []string{r.msg.Tf("compare the current usage of all the containers with the limit of the pod: %s", top)}
	case c.Limits["memory"] != "":
		return []string{r.msg.Tf("compare the current usage with the limit: %s", top)}
	}
	return nil
}

// systemOOM is the event in which the kubelet says that the whole node ran out of memory when
// the run ended, or -1. OOMKilled alone does not tell the limit of a container from that.
func (r *rules) systemOOM(run *evidence.Termination) int {
	if run.FinishedAt == nil || r.pod.NodeName == "" {
		return -1
	}
	return r.latestOf("Node/"+r.pod.NodeName, func(e evidence.Event) bool {
		return e.Reason == "SystemOOM" && e.At().Sub(*run.FinishedAt).Abs() <= time.Minute
	})
}

// --- PodCreationFailing ----------------------------------------------------

// What the API server answers to the ReplicaSet controller. The start tells the refusals
// of Kubernetes itself from a text of an admission webhook.
var (
	podForbidden   = regexp.MustCompile(`^pods "[^"]*" is forbidden: `)
	quotaExceeded  = regexp.MustCompile(`^exceeded quota: ([^,\s]+), requested: (\S+), used: (\S+), limited: (\S+)`)
	quotaRequires  = regexp.MustCompile(`^failed quota: ([^:\s]+): must specify (.+)`)
	podSecurity    = regexp.MustCompile(`^violates PodSecurity "([^"]+)": (.+)`)
	noAccountFound = regexp.MustCompile(`^error looking up service account [^:\s]+: serviceaccount "([^"]+)" not found`)
	// The containers and the fields of each item of podSecurity. The API server cuts a
	// long message, sometimes inside them.
	securityFields = regexp.MustCompile(` \([^()]*(?:\)|$)`)
)

// podCreationFailing: the ReplicaSet controller creates the pods, and the API server may
// refuse them, so there is no pod with the cause. While it does, the ReplicaSet has the
// condition ReplicaFailure, which the next pod created takes away, and which the
// Deployment copies. The events alone do not tell: they stay for an hour after the
// problem ends. A paused Deployment does not refresh its conditions, so a pod that lacks is
// required too: one that is there and not ready has another cause.
func (r *rules) podCreationFailing() {
	d := r.p.Deployment
	if d == nil {
		return
	}
	failure := slices.IndexFunc(d.Conditions, func(c evidence.Condition) bool {
		return c.Type == "ReplicaFailure" && c.Status == "True" && c.Reason == "FailedCreate"
	})
	short := slices.IndexFunc(d.ReplicaSets, func(rs evidence.ReplicaSetSummary) bool { return rs.Ready < rs.Desired })
	if failure < 0 || d.Ready >= d.Desired && short < 0 {
		return
	}
	// A pod that ended or is being deleted does not count for its ReplicaSet. Without the
	// ReplicaSets, there is no telling how many pods they want, only how many the Deployment
	// does: a rollout wants more, but then the pods that are there tell why they are not ready.
	wanted := int(d.Desired)
	if len(d.ReplicaSets) > 0 {
		wanted = 0
		for _, rs := range d.ReplicaSets {
			wanted += int(rs.Desired)
		}
	}
	if d.PodsActive >= wanted {
		return
	}
	ev := []evidence.Citation{at(d.Conditions[failure].Reason, "deployment", "conditions", failure, "reason")}
	see := r.kubectl("describe deployment %s", d.Name)
	if short >= 0 {
		see = r.kubectl("describe replicaset %s", d.ReplicaSets[short].Name)
	}
	// The condition keeps its first message while the creation fails, so the latest event
	// tells the cause of now.
	latest := -1
	for i, rs := range d.ReplicaSets {
		k := r.latestOf("ReplicaSet/"+rs.Name, func(e evidence.Event) bool { return e.Type == "Warning" && e.Reason == "FailedCreate" })
		if k >= 0 && rs.Ready < rs.Desired && (latest < 0 || r.p.Events[k].At().After(r.p.Events[latest].At())) {
			latest, see = k, r.kubectl("describe replicaset %s", d.ReplicaSets[i].Name)
		}
	}
	message, when := d.Conditions[failure].Message, ""
	if latest >= 0 {
		e := r.p.Events[latest]
		message = strings.TrimPrefix(eventMessage(e), "Error creating: ")
		ev = append(ev, at(e.Message, "events", latest, "message"), at(itoa(e.Count), "events", latest, "count"))
		// The ReplicaSet waits longer and longer to try again, so the cause may have ended.
		if e.LastSeen != nil {
			when = r.msg.Tf(", last refusal %s ago", minutes(r.p.CollectedAt.Sub(*e.LastSeen)))
			ev = append(ev, at(e.LastSeen.Format(time.RFC3339Nano), "events", latest, "lastSeen"))
		}
	} else if message != "" {
		ev = append(ev, at(message, "deployment", "conditions", failure, "message"))
	}
	ev = append(ev, at(itoa(d.Ready), "deployment", "ready"), at(itoa(d.Desired), "deployment", "desired"))
	if d.Ready >= d.Desired {
		rs := d.ReplicaSets[short]
		ev = append(ev, at(itoa(rs.Ready), "deployment", "replicaSets", short, "ready"), at(itoa(rs.Desired), "deployment", "replicaSets", short, "desired"))
	}

	cause, next := r.refusal(message[len(podForbidden.FindString(message)):], see)
	r.addFor("Deployment/"+d.Name, evidence.FindingPodCreationFailing, "",
		r.msg.Tf("Kubernetes refuses to create pods of Deployment %s (%d of %d ready%s): %s", d.Name, d.Ready, d.Desired, when, cause), ev, next)
}

// refusal words why the API server refuses a pod, with the steps; see is the command that
// shows the whole message.
func (r *rules) refusal(message, see string) (string, []string) {
	ns := r.p.Deployment.Namespace
	if m := quotaExceeded.FindStringSubmatch(message); m != nil {
		return r.msg.Tf("ResourceQuota %s of namespace %s has no room for them (requested %s, used %s, limit %s)", m[1], ns, m[2], m[3], m[4]), []string{
			r.msg.Tf("see the use and the limits of the quota: %s", r.kubectl("describe resourcequota %s", m[1])),
			r.msg.T("then lower the requests or the replicas, remove what the namespace no longer uses, or raise the quota"),
		}
	}
	if m := quotaRequires.FindStringSubmatch(message); m != nil {
		return r.msg.Tf("ResourceQuota %s of namespace %s only accepts pods that declare what it counts: %s", m[1], ns, clip(m[2])), []string{
			r.msg.Tf("see the use and the limits of the quota: %s", r.kubectl("describe resourcequota %s", m[1])),
			r.msg.T("then set these requests and limits in the containers, or default values for the namespace in a LimitRange"),
		}
	}
	if m := podSecurity.FindStringSubmatch(message); m != nil {
		return r.msg.Tf("the PodSecurity level %s of namespace %s does not accept them: %s", m[1], ns, clip(securityFields.ReplaceAllString(m[2], ""))), []string{
			r.msg.Tf("see the PodSecurity level in the labels of the namespace: %s", "`kubectl get namespace "+ns+" --show-labels`"),
			r.msg.T("then set what is missing in the securityContext of the pod template; a workload that cannot run that way needs a namespace with another level"),
			r.msg.Tf("see the whole message, with the containers and the fields: %s", see),
		}
	}
	if m := noAccountFound.FindStringSubmatch(message); m != nil {
		return r.msg.Tf("ServiceAccount %s does not exist in namespace %s", m[1], ns), []string{
			r.msg.Tf("see the ServiceAccounts of the namespace: %s", r.kubectl("get serviceaccounts")),
			r.msg.T("then check the name in serviceAccountName of the pod template, and the deploy step that creates the ServiceAccount"),
		}
	}
	return orDash(clip(message)), []string{r.msg.Tf("see the whole message and the recent events: %s", see)}
}

// --- probes --------------------------------------------------------------

// failingProbe finds the probe of the type (liveness, startup or readiness) of the
// container and the Unhealthy event that shows that it fails; -1 and -1 if none. The
// kubelet ignores a check that errored, as when its command is not in the image: it only
// keeps from ready a container that no check has found ready yet.
func (r *rules) failingProbe(c evidence.Container, probeType string) (probe, event int) {
	probe = slices.IndexFunc(c.Probes, func(p evidence.Probe) bool { return p.Type == probeType })
	if probe < 0 {
		return -1, -1
	}
	event = r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
		return r.checkOf(e, c, probeType, "failed") ||
			probeType == "readiness" && r.checkOf(e, c, probeType, "errored") && !containerWasStopped(e.Message)
	})
	if event < 0 {
		return -1, -1
	}
	return probe, event
}

// checkOf tells whether the event is about a check of a probe of the type, with the
// result (failed or errored), that may be of the container.
func (r *rules) checkOf(e evidence.Event, c evidence.Container, probeType, result string) bool {
	return e.Object == "Pod/"+r.pod.Name && e.Type == "Warning" && e.Reason == "Unhealthy" && mayBeAbout(e, c) &&
		strings.HasPrefix(eventMessage(e), probePrefix(probeType)+result)
}

// eventMessage is the message without the prefix of an event that combines similar ones.
func eventMessage(e evidence.Event) string {
	return strings.TrimPrefix(e.Message, evidence.CombinedEvents)
}

// mayBeAbout tells whether the event is about the container, as far as the package tells:
// a package of triagem v0.11.1 or older does not have the container of the events, and an
// event that combines similar ones never has it.
func mayBeAbout(e evidence.Event, c evidence.Container) bool {
	return e.Container == "" || e.Container == c.Name
}

// probePrefix starts the message of the kubelet about a check of a probe of the type.
func probePrefix(probeType string) string {
	return strings.ToUpper(probeType[:1]) + probeType[1:] + " probe "
}

// containerWasStopped tells whether a probe that errored only found the
// container stopped (containerd: "container is in CONTAINER_EXITED state" or
// "no running task found"; CRI-O: "not created or running"; others: "not
// running"). The probe did not fail: the container had already exited, which
// other rules explain.
func containerWasStopped(message string) bool {
	m := strings.ToLower(message)
	for _, s := range []string{"container_exited", "no running task", "not created or running", "not running"} {
		if strings.Contains(m, s) {
			return true
		}
	}
	return false
}

var probeErrored = regexp.MustCompile(`^\S+ probe errored(?: and resulted in unknown state)?: `)

// probeNotRun words why the command of a probe that errored never ran, or is empty when the
// message does not tell. The kubelet throws the result of such a check away.
func (r *rules) probeNotRun(e evidence.Event) string {
	switch f := probeStartFailure(e); {
	case f.notFound != "":
		return r.msg.Tf("the program %s is not in the PATH of the container", f.notFound)
	case f.missing != "":
		return r.msg.Tf("the program %s does not exist in the container", f.missing)
	case f.refused != "":
		return r.msg.Tf("the program %s cannot be executed", f.refused)
	}
	return ""
}

// probeStartFailure reads the error of a probe that errored; it is empty for any other event.
func probeStartFailure(e evidence.Event) startFailure {
	m := eventMessage(e)
	if !probeErrored.MatchString(m) {
		return startFailure{}
	}
	return readStartFailure(probeErrored.ReplaceAllString(m, ""))
}

// probeShell matches what the shell of a probe writes when it does not find a command: "sh: 1:
// curl: not found", "/bin/sh: curl: not found", "bash: line 1: curl: command not found".
var probeShell = regexp.MustCompile(`^(?:\S*/)?(?:sh|bash|dash|ash|ksh): (?:(?:line )?\d+: )?(\S+): (?:command )?not found$`)

// probeLacks is the program that the shell of an exec probe did not find, or empty. The shell
// itself runs, so the kubelet counts a check that failed. The action has to name the program, as a
// script may call another one and go on without it, and the output can have nothing else: in
// `curl ... || log`, the check fails for what curl says.
func probeLacks(e evidence.Event, probeType, action string) string {
	lines := strings.Split(strings.TrimSpace(strings.TrimPrefix(eventMessage(e), probePrefix(probeType)+"failed: ")), "\n")
	program := ""
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		m := probeShell.FindStringSubmatch(line)
		if m == nil {
			return ""
		}
		program = m[1]
	}
	if program == "" || !regexp.MustCompile(`(?:^|[^\w./-])`+regexp.QuoteMeta(program)+`(?:$|[^\w./-])`).MatchString(action) {
		return ""
	}
	return program
}

func (r *rules) lacks(program, action string) string {
	return r.msg.Tf(": the program %s, which the probe (%s) calls, is not in the PATH of the container, so the check likely fails whatever the state of the app", program, action)
}

// probeOver tells whether the restarts for the probe seem to be over, and for how long the
// container runs: it recovered, and no check of the probe failed in the last minutes.
func (r *rules) probeOver(c evidence.Container, probeType string) (time.Duration, bool) {
	up, ok := r.recovered(c)
	last := r.failedCheck(c, probeType)
	return up, ok && !last.IsZero() && r.p.CollectedAt.Sub(last) > recoveredAfter
}

func (r *rules) probeMessage(e evidence.Event, probeType string) string {
	m := strings.TrimPrefix(eventMessage(e)+" ", probePrefix(probeType)+"failed: ")
	if errored := probeErrored.ReplaceAllString(m, ""); errored != m {
		return clipStart(errored) // it wraps the error of the runtime, which comes last
	}
	m = strings.TrimSpace(m)
	if m == "" { // an exec probe such as test -f, which only tells by its exit code
		return r.msg.T("the command of the probe wrote nothing")
	}
	return clip(m)
}

// restartedByProbe tells whether the kubelet restarts the container for a failing
// probe of the type. The event of a failed check is not enough: a check also fails
// while an app that exits on its own later is starting. It takes the kubelet's
// Killing event or, as events expire, a last run that ended like a kill. The kubelet
// does not restart the containers of a pod that ended, as an evicted one.
func (r *rules) restartedByProbe(c evidence.Container, probeType string) bool {
	return c.RestartCount > 0 && !r.podEnded() &&
		(r.probeKill(c, probeType) >= 0 || r.endedByProbe(c, probeType, lastRun(c)) || r.endedWithCheck(c, probeType, lastRun(c)))
}

func (r *rules) podEnded() bool { return r.pod.Phase == "Failed" || r.pod.Phase == "Succeeded" }

// endedByProbe tells whether a probe of the type ended the run, as far as the package
// tells: the kubelet says so in an event of that time, or the run ended at a time when
// it kills for the probe, while the probe was failing, and with the exit code of a process
// that was stopped. When false, the run ended for another reason, even if the kubelet
// killed the container before.
func (r *rules) endedByProbe(c evidence.Container, probeType string, run *evidence.Termination) bool {
	// ContainerStatusUnknown: the kubelet lost the container, as in a restart of the node.
	if run != nil && (run.Reason == "OOMKilled" || run.Reason == "ContainerStatusUnknown") {
		return false
	}
	k := r.probeKill(c, probeType)
	if k >= 0 && during(run, r.p.Events[k].At()) {
		return true
	}
	stopped := run == nil || stopCode(run.ExitCode)
	switch {
	case r.otherProbe(c, probeType, run) || r.notKilled(c, run):
		return false
	// The time of the Killing event tells that it is of a run before.
	case !stopped && (k < 0 || timed(run) && !r.p.Events[k].At().IsZero()):
		return false
	case r.failsSince(c, probeType, run):
		return false
	}
	return slices.ContainsFunc(c.Probes, func(p evidence.Probe) bool {
		stop := defaultStop
		if stopped && (k >= 0 || r.failedAtKill(c, p, run)) {
			stop = longStop
		}
		return p.Type == probeType && couldKill(p, run, stop) && !r.quiet(c, p, run, stop)
	})
}

// endedWithCheck tells whether the run ended together with a failed check, at a time when
// the kubelet kills for it, with an exit code that does not tell a kill from a crash:
// some apps answer the SIGTERM with 1, 2 or 130. The Killing event may be missing in a
// long loop: the kubelet sends 25 Normal events about a pod at once, Pulled, Created and
// Started included, and then one every 5 minutes. An app that crashes just after a failed
// check looks the same.
func (r *rules) endedWithCheck(c evidence.Container, probeType string, run *evidence.Termination) bool {
	return !r.otherProbe(c, probeType, run) && !r.notKilled(c, run) && slices.ContainsFunc(c.Probes, func(p evidence.Probe) bool {
		return p.Type == probeType && r.failedAtKill(c, p, run) && run.Reason != "OOMKilled" && run.FinishedAt.Sub(r.failedCheck(c, probeType)) <= 2*time.Second
	})
}

// notKilled tells whether the events of the pod show that the kubelet did not kill the
// container during the run. It says so in an event, which lasts an hour by default and is
// only dropped after 25 events about the pod: with a recent run and fewer events than
// that, there was no kill. In a pod older than an hour, events that expired may have used
// the 25: only the Started event of the restart, sent after the Killing one, tells that
// they had not. The count and the time of the failed checks do not tell it when the
// current run has one too: all of them are in the same event, with its last time.
func (r *rules) notKilled(c evidence.Container, run *evidence.Termination) bool {
	if !timed(run) || r.p.CollectedAt.IsZero() || r.p.CollectedAt.Sub(*run.FinishedAt) > 30*time.Minute {
		return false
	}
	var sent int32
	known := r.p.CollectedAt.Sub(r.pod.CreatedAt) <= time.Hour
	for _, e := range r.p.Events {
		if e.Object != "Pod/"+r.pod.Name || e.Source != "kubelet" {
			continue
		}
		known = known || e.Reason == "Started" && mayBeAbout(e, c) && !e.At().Before(*run.FinishedAt)
		if e.Reason == "Killing" && mayBeAbout(e, c) && (e.At().IsZero() || !e.At().Before(*run.StartedAt)) {
			return false
		}
		sent += e.Count
	}
	return known && sent > 0 && sent < 25
}

// otherProbe tells whether an event of the time of the run rules out a probe of the type
// as what ended it: the kubelet killed for the other probe or for the postStart hook, or
// the startup probe had already succeeded, as the other probes only run after it.
func (r *rules) otherProbe(c evidence.Container, probeType string, run *evidence.Termination) bool {
	other := "startup"
	if probeType == "startup" {
		other = "liveness"
	}
	if k := r.probeKill(c, other); k >= 0 && during(run, r.p.Events[k].At()) {
		return true
	}
	if _, ended := r.hookFailure(c, run); ended {
		return true
	}
	return probeType == "startup" && slices.ContainsFunc(r.p.Events, func(e evidence.Event) bool {
		return e.Container == c.Name && during(run, e.At()) &&
			(r.checkOf(e, c, "liveness", "") || r.checkOf(e, c, "readiness", ""))
	})
}

// failsSince tells whether the probe only started to fail after the run: its failed
// checks are of the current one.
func (r *rules) failsSince(c evidence.Container, probeType string, run *evidence.Termination) bool {
	var first time.Time
	for _, e := range r.p.Events {
		if !r.checkOf(e, c, probeType, "failed") {
			continue
		}
		if e.FirstSeen == nil {
			return false
		}
		if first.IsZero() || e.FirstSeen.Before(first) {
			first = *e.FirstSeen
		}
	}
	switch {
	case first.IsZero():
		return false
	case run != nil && run.FinishedAt != nil:
		return first.After(*run.FinishedAt)
	default:
		return c.State.StartedAt != nil && !first.Before(*c.State.StartedAt)
	}
}

// quiet tells whether the probe was not failing when the run ended: the kubelet had time
// to kill for the failures that the package has, and the container up to stop to end, but
// the run went on. The checks that failed are the ones from the last that the package has
// or, when it is of a run before, the first ones of this run: the kubelet does not send
// all the events of a long loop. Without the time of a check, it is not known.
func (r *rules) quiet(c evidence.Container, p evidence.Probe, run *evidence.Termination, stop time.Duration) bool {
	last := r.failedCheck(c, p.Type)
	switch {
	case last.IsZero() || !timed(run):
		return false
	case last.Before(*run.StartedAt):
		return run.FinishedAt.Sub(*run.StartedAt) > startKillBy(p)+stop
	default:
		return run.FinishedAt.Sub(last) > seconds(0, int64(p.FailureThreshold)-1, max(p.Period, p.Timeout))+stop
	}
}

// failedAtKill tells whether the last failed check of the probe was during the run, and
// late enough for the kubelet to kill for it.
func (r *rules) failedAtKill(c evidence.Container, p evidence.Probe, run *evidence.Termination) bool {
	at := r.failedCheck(c, p.Type)
	return during(run, at) && at.Sub(*run.StartedAt) >= probeKillAfter(p)
}

// failedCheck is the time of the last failed check of a probe of the type, or zero.
func (r *rules) failedCheck(c evidence.Container, probeType string) time.Time {
	k := r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool { return r.checkOf(e, c, probeType, "failed") })
	if k < 0 {
		return time.Time{}
	}
	return r.p.Events[k].At()
}

func during(run *evidence.Termination, at time.Time) bool {
	return timed(run) && !at.Before(*run.StartedAt) && !at.After(*run.FinishedAt)
}

// timed tells whether the package has the start and the end of the run.
func timed(run *evidence.Termination) bool {
	return run != nil && run.StartedAt != nil && run.FinishedAt != nil
}

// stopCode tells whether a process that was asked to stop usually ends with the code:
// 137 (SIGKILL), 143 (SIGTERM), or 0 for an app that handles SIGTERM.
func stopCode(code int32) bool { return code == 0 || code == 137 || code == 143 }

// probeKill is the index of the latest event in which the kubelet says that it
// kills the container for a probe of the type, or -1. A native sidecar has its own text.
func (r *rules) probeKill(c evidence.Container, probeType string) int {
	return r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
		failed := "ontainer " + c.Name + " failed " + probeType + " probe"
		return e.Reason == "Killing" && (strings.Contains(e.Message, "C"+failed) || strings.Contains(e.Message, "Init c"+failed))
	})
}

// stopAfterCheck is probeKill for the last container of a pod that does not restart it: the
// kubelet stops the pod, and its event does not name the probe. The check that failed right
// before does. It proves nothing about a pod that is deleted or evicted, whose containers
// have the same event. It returns both events, or -1 and -1.
func (r *rules) stopAfterCheck(c evidence.Container, probeType string) (stop, check int) {
	_, check = r.failingProbe(c, probeType)
	stop = r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
		return e.Reason == "Killing" && e.Message == "Stopping container "+c.Name
	})
	if stop < 0 || check < 0 {
		return -1, -1
	}
	if after := r.p.Events[stop].At().Sub(r.p.Events[check].At()); after < 0 || after > 2*time.Second {
		return -1, -1
	}
	// The kubelet only kills with the failureThreshold-th failure: before it, something else
	// stopped the pod, such as a sandbox that died.
	var failures int32
	for _, e := range r.p.Events {
		if r.checkOf(e, c, probeType, "failed") {
			failures += max(e.Count, 1)
		}
	}
	if !slices.ContainsFunc(c.Probes, func(p evidence.Probe) bool {
		return p.Type == probeType && failures >= p.FailureThreshold && r.failedAtKill(c, p, lastRun(c))
	}) {
		return -1, -1
	}
	return stop, check
}

// lastRun is the run of the container that ended last, or nil.
func lastRun(c evidence.Container) *evidence.Termination {
	if c.State.Type == "terminated" && c.State.Termination != nil {
		return c.State.Termination
	}
	return c.LastTermination
}

// stoppingForLiveness is the index of the event in which the kubelet says that it stops the
// first run of the container for its liveness probe, while it still runs, or -1. The container
// has up to the terminationGracePeriodSeconds to end, and is restarted only then.
func (r *rules) stoppingForLiveness(c evidence.Container) int {
	if c.RestartCount > 0 || c.State.Type != "running" || r.podEnded() || r.pod.DeletionTimestamp != nil || r.p.Node.LostContact() {
		return -1
	}
	k := r.probeKill(c, "liveness")
	if k < 0 || r.p.Events[k].At().IsZero() || beforeRun(r.p.Events[k], c) {
		return -1
	}
	return k
}

func (r *rules) livenessProbeFailing() {
	for i, c := range r.pod.Containers {
		j, k := r.failingProbe(c, "liveness")
		if k < 0 {
			continue
		}
		if killed := r.stoppingForLiveness(c); killed >= 0 {
			e, kill, action := r.p.Events[k], r.p.Events[killed], c.Probes[j].Action
			text := r.msg.Tf("the kubelet is stopping container %s because its liveness probe failed (%s): the request to stop was sent %s ago, and the container still runs, as it has up to the terminationGracePeriodSeconds to end",
				c.Name, r.probeMessage(e, "liveness"), minutes(r.p.CollectedAt.Sub(kill.At())))
			ev := []evidence.Citation{
				at(kill.Message, "events", killed, "message"),
				at(e.Message, "events", k, "message"),
				at(itoa(e.Count), "events", k, "count"),
				at(action, "pod", "containers", i, "probes", j, "action"),
				at(c.State.Type, "pod", "containers", i, "state", "type"),
			}
			if kill.LastSeen != nil {
				ev = append(ev, at(kill.LastSeen.Format(time.RFC3339Nano), "events", killed, "lastSeen"))
			}
			if program := probeLacks(e, "liveness", action); program != "" {
				r.add(evidence.FindingLivenessProbeFailing, c.Name, text+r.lacks(program, action), ev, r.probeNotRunSteps())
				continue
			}
			text += r.msg.Tf("; the probe (%s) likely does not match what the app serves, or the app does not answer in time", action)
			r.add(evidence.FindingLivenessProbeFailing, c.Name, text, ev, []string{
				r.msg.Tf("see what the app is logging before it is stopped: %s", r.kubectl("logs %s -c %s", r.pod.Name, c.Name)),
				r.msg.Tf("see the probe settings and the recent events: %s", r.kubectl("describe pod %s", r.pod.Name)),
				r.msg.T("check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time"),
			})
			continue
		}
		if !r.restartedByProbe(c, "liveness") {
			continue
		}
		if r.endedByProbe(c, "liveness", lastRun(c)) {
			r.explained[c.Name] = true
		}
		e, action := r.p.Events[k], c.Probes[j].Action
		said := r.probeMessage(e, "liveness")
		text := r.msg.Tf("the kubelet restarts container %s because its liveness probe fails (%s)", c.Name, said)
		program := probeLacks(e, "liveness", action)
		up, over := r.probeOver(c, "liveness")
		switch {
		case program != "":
			text += r.lacks(program, action)
		case over:
			text = r.msg.Tf("the kubelet restarted container %s because its liveness probe failed (%s): the app likely did not answer the probe (%s), or answered with an error, at that time", c.Name, said, action) +
				r.msg.Tf("; it has been running and Ready for %s, so this may be over", minutes(up))
		default:
			text += r.msg.Tf(": the probe (%s) likely does not match what the app serves, or the app does not answer in time", action)
		}
		ev := []evidence.Citation{
			at(e.Message, "events", k, "message"),
			at(itoa(e.Count), "events", k, "count"),
			at(action, "pod", "containers", i, "probes", j, "action"),
			at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"),
		}
		if program != "" {
			r.add(evidence.FindingLivenessProbeFailing, c.Name, text, ev, r.probeNotRunSteps())
			continue
		}
		r.add(evidence.FindingLivenessProbeFailing, c.Name, text, ev, []string{
			r.msg.Tf("see the probe settings and the recent events: %s", r.kubectl("describe pod %s", r.pod.Name)),
			r.msg.Tf("see what the app logged before the restart: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name)),
			r.msg.T("check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time"),
		})
	}
}

// startupProbeFailing: while a startup probe has not succeeded, the kubelet
// runs no liveness or readiness probe; once it fails failureThreshold times in a
// row, the kubelet kills the container ("Container x failed startup probe, will
// be restarted") and restarts it. An app that handles SIGTERM then ends with
// code 0 (Completed), which reads like a clean exit but is the kubelet's kill.
func (r *rules) startupProbeFailing() {
	for i, c := range r.pod.Containers {
		r.startupProbeNotRun(i, c)
		j, k := r.failingProbe(c, "startup")
		if k < 0 || !r.restartedByProbe(c, "startup") {
			continue
		}
		p, e := c.Probes[j], r.p.Events[k]
		ev := []evidence.Citation{
			at(e.Message, "events", k, "message"),
			at(itoa(e.Count), "events", k, "count"),
			at(p.Action, "pod", "containers", i, "probes", j, "action"),
			at(itoa(p.InitialDelay), "pod", "containers", i, "probes", j, "initialDelaySeconds"),
			at(itoa(p.FailureThreshold), "pod", "containers", i, "probes", j, "failureThreshold"),
			at(itoa(p.Period), "pod", "containers", i, "probes", j, "periodSeconds"),
			at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"),
		}
		if r.endedByProbe(c, "startup", lastRun(c)) {
			r.explained[c.Name] = true
		}
		budget := startupBudget(p)
		said := r.probeMessage(e, "startup")
		text := r.msg.Tf("the kubelet restarts container %s because its startup probe fails (%s) before the app is up: the probe (%s) gives it %d s to start (initialDelaySeconds %d + failureThreshold %d × periodSeconds %d), so the app likely needs more time, or the probe's port or path is wrong",
			c.Name, said, p.Action, budget, p.InitialDelay, p.FailureThreshold, p.Period)
		program := probeLacks(e, "startup", p.Action)
		up, over := r.probeOver(c, "startup")
		switch {
		case program != "":
			text = r.msg.Tf("the kubelet restarts container %s because its startup probe fails (%s)", c.Name, said) + r.lacks(program, p.Action)
		case over:
			text = r.msg.Tf("the kubelet restarted container %s because its startup probe failed (%s) before the app was up: the probe (%s) gives it %d s to start (initialDelaySeconds %d + failureThreshold %d × periodSeconds %d), so the app likely needed more time",
				c.Name, said, p.Action, budget, p.InitialDelay, p.FailureThreshold, p.Period)
		}
		if killed := r.probeKill(c, "startup"); killed >= 0 {
			ev = append(ev, at(r.p.Events[killed].Message, "events", killed, "message"))
			if t := c.LastTermination; t != nil && r.endedByProbe(c, "startup", t) {
				ev = append(ev, at(itoa(t.ExitCode), "pod", "containers", i, "lastTermination", "exitCode"))
				text += r.msg.Tf("; its last termination (%s, code %d) is the kubelet stopping it, not the app failing on its own", orDash(t.Reason), t.ExitCode)
			}
		}
		if program != "" {
			r.add(evidence.FindingStartupProbeFailing, c.Name, text, ev, r.probeNotRunSteps())
			continue
		}
		if over {
			text += r.msg.Tf("; it has been running and Ready for %s, so this may be over", minutes(up))
		}
		r.add(evidence.FindingStartupProbeFailing, c.Name, text, ev, []string{
			r.msg.Tf("see the probe settings and the recent events: %s", r.kubectl("describe pod %s", r.pod.Name)),
			r.msg.Tf("see how far the app got before the kubelet stopped it: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name)),
			r.msg.T("check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds"),
		})
	}
}

// startupProbeNotRun: the command of the startup probe does not start, as when the image does
// not have its program. The kubelet throws the result away, so the probe neither passes nor
// fails: the container is not restarted, and never gets ready.
func (r *rules) startupProbeNotRun(i int, c evidence.Container) {
	if c.State.Type != "running" || c.Ready || r.pod.DeletionTimestamp != nil {
		return
	}
	j := slices.IndexFunc(c.Probes, func(p evidence.Probe) bool { return p.Type == "startup" })
	k := r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
		return r.checkOf(e, c, "startup", "") && !beforeRun(e, c)
	})
	if j < 0 || k < 0 {
		return
	}
	e, action := r.p.Events[k], c.Probes[j].Action
	cause := r.probeNotRun(e)
	if cause == "" {
		return
	}
	r.add(evidence.FindingStartupProbeFailing, c.Name,
		r.msg.Tf("the startup probe of container %s (%s) does not run: %s; the kubelet ignores a check that does not run, so it does not restart the container, but the container does not get ready, and its liveness and readiness probes do not start",
			c.Name, action, cause),
		[]evidence.Citation{
			at(e.Message, "events", k, "message"),
			at(itoa(e.Count), "events", k, "count"),
			at(action, "pod", "containers", i, "probes", j, "action"),
			at("false", "pod", "containers", i, "ready"),
		}, r.probeNotRunSteps())
}

// LivenessNotRun tells why the liveness probe of a running container does not start, for each
// container of the pod with one, as when the image does not have its program. The kubelet
// throws the result away: the container looks healthy, and is never restarted for the probe.
// That explains no failure, so it is a fact, and not a hypothesis.
func LivenessNotRun(p *evidence.Package, msg i18n.Printer) (containers, causes []string) {
	if p.Pod == nil || p.Pod.DeletionTimestamp != nil {
		return nil, nil
	}
	r := &rules{p: p, pod: p.Pod, msg: msg}
	for _, c := range p.Pod.Containers {
		j := slices.IndexFunc(c.Probes, func(p evidence.Probe) bool { return p.Type == "liveness" })
		k := r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
			return r.checkOf(e, c, "liveness", "") && !beforeRun(e, c)
		})
		if j < 0 || k < 0 || c.State.Type != "running" {
			continue
		}
		cause, f := r.probeNotRun(p.Events[k]), probeStartFailure(p.Events[k])
		program := strings.Trim(f.notFound+f.missing+f.refused, "\"`")
		// An event that combines others does not tell its container: the program has to be of this probe.
		if cause == "" || p.Events[k].Container == "" && !strings.Contains(c.Probes[j].Action, program) {
			continue
		}
		containers, causes = append(containers, c.Name), append(causes, cause)
	}
	return containers, causes
}

func (r *rules) probeNotRunSteps() []string {
	return []string{
		r.msg.Tf("see the whole message and the probe settings: %s", r.kubectl("describe pod %s", r.pod.Name)),
		r.msg.T("use a program that the image has, or a probe that needs none (httpGet, tcpSocket or grpc)"),
	}
}

// beforeRun tells whether the event is from before the current run of the container. The times
// have seconds only, and no check runs in the first moment of a run: with the same second, it
// is from before.
func beforeRun(e evidence.Event, c evidence.Container) bool {
	return !e.At().IsZero() && c.State.StartedAt != nil && !e.At().After(*c.State.StartedAt)
}

func (r *rules) readinessProbeFailing() {
	// A pod being deleted leaves its Services whatever the probe says, and an app that is
	// shutting down fails it on purpose.
	if r.pod.DeletionTimestamp != nil {
		return
	}
	for i, c := range r.pod.Containers {
		// Only a running container is held back by its readiness probe; one that is
		// waiting or has exited is not ready for another reason.
		j, k := r.failingProbe(c, "readiness")
		// A check of the run before says nothing about this one, whose probe may not have
		// started yet: it waits for the startup probe and for initialDelaySeconds.
		if k < 0 || c.Ready || c.State.Type != "running" || beforeRun(r.p.Events[k], c) {
			continue
		}
		e, action := r.p.Events[k], c.Probes[j].Action
		ev := []evidence.Citation{
			at(e.Message, "events", k, "message"),
			at(itoa(e.Count), "events", k, "count"),
			at(action, "pod", "containers", i, "probes", j, "action"),
		}
		for n, cond := range r.pod.Conditions {
			if cond.Type == "Ready" && cond.Status == "False" {
				ev = append(ev, at(cond.Status, "pod", "conditions", n, "status"))
			}
		}
		ev = append(ev, at("false", "pod", "containers", i, "ready"))
		if cause := r.probeNotRun(e); cause != "" {
			r.add(evidence.FindingReadinessProbeFailing, c.Name,
				r.msg.Tf("container %s is not ready because its readiness probe (%s) does not run: %s; so the Services that select the pod send it no traffic, unless they set publishNotReadyAddresses", c.Name, action, cause),
				ev, r.probeNotRunSteps())
			continue
		}
		text := r.msg.Tf("container %s is not ready because its readiness probe fails (%s), so the Services that select the pod send it no traffic, unless they set publishNotReadyAddresses", c.Name, r.probeMessage(e, "readiness"))
		if program := probeLacks(e, "readiness", action); program != "" {
			r.add(evidence.FindingReadinessProbeFailing, c.Name, text+r.lacks(program, action), ev, r.probeNotRunSteps())
			continue
		}
		text += r.msg.Tf(": the probe (%s) likely checks a state the app has not reached, or the wrong port or path", action)
		r.add(evidence.FindingReadinessProbeFailing, c.Name, text, ev, []string{
			r.msg.Tf("see the probe settings and the recent events: %s", r.kubectl("describe pod %s", r.pod.Name)),
			r.msg.Tf("see what the container is logging: %s", r.kubectl("logs %s -c %s", r.pod.Name, c.Name)),
			r.msg.Tf("check that the pod is out of its Services' endpoints: %s", r.kubectl("get endpointslices -o wide")),
		})
	}
}

// readinessGate finds the conditions that the kubelet says that are missing, or that are not
// True, in the message of the condition Ready.
var readinessGate = regexp.MustCompile(`readiness gate ("(?:[^"\\]|\\.)+")`)

// readinessGateNotMet: the containers are ready, and a condition of spec.readinessGates, which
// another controller sets, is not True. The pod is then not Ready, and no container tells why.
func (r *rules) readinessGateNotMet() {
	if r.pod.DeletionTimestamp != nil || r.podEnded() || r.p.Node.LostContact() {
		return
	}
	for i, ready := range r.pod.Conditions {
		if ready.Type != "Ready" || ready.Status != "False" || ready.Reason != "ReadinessGatesNotReady" {
			continue
		}
		ev := []evidence.Citation{at(ready.Reason, "pod", "conditions", i, "reason")}
		if ready.Message != "" {
			ev = append(ev, at(ready.Message, "pod", "conditions", i, "message"))
		}
		var names, said []string
		for _, m := range readinessGate.FindAllStringSubmatch(ready.Message, -1) {
			name, err := strconv.Unquote(m[1])
			if err != nil || slices.Contains(names, name) {
				continue
			}
			names = append(names, name)
			for k, cond := range r.pod.Conditions {
				if cond.Type != name {
					continue
				}
				ev = append(ev, at(cond.Status, "pod", "conditions", k, "status"))
				if cond.Reason != "" {
					ev = append(ev, at(cond.Reason, "pod", "conditions", k, "reason"))
				}
				if cond.Message != "" {
					ev = append(ev, at(cond.Message, "pod", "conditions", k, "message"))
				}
				if why := strings.Trim(cond.Reason+": "+clip(cond.Message), ": "); why != "" {
					said = append(said, r.msg.Tf("%s is %s (%s)", name, cond.Status, why))
				}
			}
		}
		text := r.msg.T("the containers are ready, but the pod is not: a condition of its readinessGates, which another controller sets, is not True")
		if len(names) > 0 {
			text = r.msg.Tf("the containers are ready, but the pod is not: it lacks the condition %s of its readinessGates, which another controller has to set to True", strings.Join(names, ", "))
		}
		for k, cond := range r.pod.Conditions {
			if cond.Type == "ContainersReady" && cond.Status == "True" && cond.LastTransition != nil {
				ev = append(ev, at(cond.LastTransition.Format(time.RFC3339Nano), "pod", "conditions", k, "lastTransition"))
				text += r.msg.Tf("; the containers have been ready for %s", minutes(r.p.CollectedAt.Sub(*cond.LastTransition)))
			}
		}
		if len(said) > 0 {
			text += "; " + strings.Join(said, "; ")
		}
		text += r.msg.T("; until then, the Services that select the pod send it no traffic, unless they set publishNotReadyAddresses, and a rollout waits for it")
		r.add(evidence.FindingReadinessGateNotMet, "", text, ev, []string{
			r.msg.Tf("see the readinessGates and the conditions of the pod: %s", r.kubectl("get pod %s -o jsonpath='{.spec.readinessGates}{\"\\n\"}{.status.conditions}'", r.pod.Name)),
			r.msg.T("find the controller that sets the condition, which the prefix of its name usually tells, and check that it is running and what it logs about this pod"),
		})
	}
}

// --- RemovalHeldByFinalizer ------------------------------------------------

// builtInFinalizers are the ones that the kube-controller-manager puts and takes out.
var builtInFinalizers = map[string]bool{
	"batch.kubernetes.io/job-tracking": true, // Job controller
	"foregroundDeletion":               true, // garbage collector, as the next one
	"orphan":                           true,
}

// removalHeldByFinalizer: a pod being deleted has nothing left to stop, and the API server
// keeps it only because of its finalizers. While its containers may still be running, the
// grace period or the node explains the wait.
func (r *rules) removalHeldByFinalizer() {
	d := r.pod.DeletionTimestamp
	if d == nil || d.After(r.p.CollectedAt) || len(r.pod.Finalizers) == 0 || !r.podEnded() && r.pod.NodeName != "" {
		return
	}
	ev := []evidence.Citation{at(d.Format(time.RFC3339Nano), "pod", "deletionTimestamp"), at(r.pod.Phase, "pod", "phase")}
	var own []string
	for i, f := range r.pod.Finalizers {
		ev = append(ev, at(f, "pod", "finalizers", i))
		if builtInFinalizers[f] {
			own = append(own, f)
		}
	}
	waited := r.p.CollectedAt.Sub(*d)
	text := r.msg.Tf("the pod is being deleted and has no container left to stop, but the API server keeps it while it has finalizers (%s): each one is taken out by the controller that put it, after its own cleanup, and that has not happened for %s", strings.Join(r.pod.Finalizers, ", "), minutes(waited))
	if waited < time.Minute {
		text += r.msg.T("; the controller may still be doing it")
	}
	if len(own) > 0 {
		text += r.msg.Tf("; %s belongs to the kube-controller-manager of the cluster", strings.Join(own, ", "))
	}
	next := []string{r.msg.Tf("see the finalizers that are left: %s", r.kubectl("get pod %s -o jsonpath='{.metadata.finalizers}'", r.pod.Name))}
	if len(own) < len(r.pod.Finalizers) {
		next = append(next, r.msg.T("find the controller of the finalizer, which the prefix of its name usually tells, and check that it is running and what it logs about this pod"))
	}
	next = append(next, r.msg.T("take the finalizer out by hand only if its controller no longer exists: that changes the pod, and the cleanup that it waits for is not done"))
	r.add(evidence.FindingRemovalHeldByFinalizer, "", text, ev, next)
}

// --- ContainerNotStarting --------------------------------------------------

// What runc and crun say when they cannot start the process of a container.
var (
	programMissing  = regexp.MustCompile(`^exec: ("(?:[^"\\]|\\.)+"): stat .*: no such file or directory`)
	programNotFound = regexp.MustCompile(`^exec: ("(?:[^"\\]|\\.)+"): executable file not found in \$PATH`)
	programRefused  = regexp.MustCompile(`^exec: ("(?:[^"\\]|\\.)+"): (?:permission denied|is a directory)`)
	mountRefused    = regexp.MustCompile(`^error mounting "([^"]+)" to rootfs at "([^"]+)": .*not a directory`)
	subPathVolume   = regexp.MustCompile(`/volume-subpaths/([^/]+)/`)

	crunNotFound     = regexp.MustCompile("(?:^|: )executable file `([^`]+)` not found")
	crunRefused      = regexp.MustCompile("(?:^|: )the path `([^`]+)` (?:exists but it is not executable|is not a regular file)")
	crunMountRefused = regexp.MustCompile("(?:^|: )mount `([^`]+)` to `/?([^`]+)`: Not a directory")

	// CRI-O gives the line of the log of runc, and what crun says as it is.
	crioRuncLine = regexp.MustCompile(`^time="[^"]*" level=error msg=("(?:[^"\\]|\\.)*")`)
)

// crioFailed starts the message of CRI-O when runc or crun fails.
const crioFailed = "container create failed: "

// startFailure is what the message of the runtime tells of the cause: one of the four
// names, or none for any other cause, with detail, the message without what wraps it.
type startFailure struct {
	missing, notFound, refused string // the program, in quotes
	mountSource, mountTarget   string
	detail                     string
}

func readStartFailure(message string) startFailure {
	message = strings.TrimSpace(strings.TrimPrefix(message, crioFailed))
	if m := crioRuncLine.FindStringSubmatch(message); m != nil {
		if line, err := strconv.Unquote(m[1]); err == nil {
			message = line
		}
	}
	if _, detail, ok := strings.Cut(message, "unable to start container process: "); ok {
		message = strings.TrimPrefix(detail, "error during container init: ")
	}
	f := startFailure{detail: message}
	if m := programMissing.FindStringSubmatch(message); m != nil {
		f.missing = m[1]
	} else if m := programNotFound.FindStringSubmatch(message); m != nil {
		f.notFound = m[1]
	} else if m := programRefused.FindStringSubmatch(message); m != nil {
		f.refused = m[1]
	} else if m := mountRefused.FindStringSubmatch(message); m != nil && !strings.Contains(message, ": create mountpoint for ") {
		f.mountSource, f.mountTarget = m[1], m[2]
	} else if m := crunNotFound.FindStringSubmatch(message); m != nil {
		// crun may name the PATH for a program with a path too.
		if f.notFound = strconv.Quote(m[1]); strings.Contains(m[1], "/") {
			f.missing, f.notFound = f.notFound, ""
		}
	} else if m := crunRefused.FindStringSubmatch(message); m != nil {
		f.refused = strconv.Quote(m[1])
	} else if m := crunMountRefused.FindStringSubmatch(message); m != nil {
		f.mountSource, f.mountTarget = m[1], "/"+m[2]
	}
	return f
}

// containerNotStarting: the runtime could not start the process, so the container has no
// log, and the message of the runtime is all there is. The kubelet shows it as
// RunContainerError and then, in the end of a run that did not happen, as StartError 128.
// CRI-O finds the same problems before, when it creates the container, and the kubelet
// shows CreateContainerError, which has other causes too: only the message tells.
// An OOMKilled run before it is another problem, and has its own hypothesis.
func (r *rules) containerNotStarting() {
	for i, c := range r.pod.Containers {
		run := lastRun(c)
		failed := run != nil && run.Reason == "StartError"
		waiting := c.State.Type == "waiting"
		if !(waiting && c.State.Reason == "RunContainerError") &&
			!(waiting && c.State.Reason == "CreateContainerError" && strings.HasPrefix(c.State.Message, crioFailed)) &&
			!(failed && (c.State.Type == "terminated" || waiting && c.State.Reason == "CrashLoopBackOff")) {
			continue
		}
		var ev []evidence.Citation
		where := []any{"pod", "containers", i, "lastTermination"}
		if waiting {
			ev = append(ev, at(c.State.Reason, "pod", "containers", i, "state", "reason"))
		} else {
			where = []any{"pod", "containers", i, "state", "termination"}
		}
		message := c.State.Message
		failed = failed && c.State.Reason != "CreateContainerError"
		if failed {
			message = run.Message
			ev = append(ev, at(run.Reason, append(where, "reason")...), at(itoa(run.ExitCode), append(where, "exitCode")...))
		} else {
			where = []any{"pod", "containers", i, "state"}
		}
		if message != "" {
			ev = append(ev, at(message, append(where, "message")...))
		}
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))

		why := readStartFailure(message)
		var cause string
		next := []string{r.msg.Tf("see the command, arguments and recent events: %s", r.kubectl("describe pod %s", r.pod.Name))}
		checkPath := r.msg.T("check the path in the image, for example in its Dockerfile; a line of a shell, with cd or &&, needs sh -c before it")
		setPermission := r.msg.T("if the file has no execute permission, set it in the image (chmod +x in the Dockerfile) or, when it comes from a ConfigMap, in the defaultMode of the volume")
		switch {
		case why.missing != "":
			cause = r.msg.Tf("the program %s is not in the container: the image does not have it, or a volume mounted over its directory hides it", why.missing)
			next = append(next, checkPath)
		case why.notFound != "":
			// The runtime skips a file of the PATH that it cannot execute, and says the same.
			cause = r.msg.Tf("there is no executable file named %s in the PATH of the container: it may be missing, be in another directory or have no execute permission", why.notFound)
			next = append(next, checkPath, setPermission)
		case why.refused != "":
			cause = r.msg.Tf("%s cannot be executed: the file has no execute permission for the user of the container, or it is a directory", why.refused)
			next = append(next, setPermission)
		case why.mountTarget != "":
			volume := r.msg.T("a volume")
			if v := subPathVolume.FindStringSubmatch(why.mountSource); v != nil {
				volume = r.msg.Tf("volume %s", v[1])
			}
			cause = r.msg.Tf("%s cannot be mounted at %s: one of the two is a file and the other a directory", volume, why.mountTarget)
			list := "containers"
			if c.Init {
				list = "initContainers"
			}
			next = []string{
				r.msg.Tf("see where the container mounts its volumes: %s", r.kubectl("get pod %s -o jsonpath='{.spec.%s[?(@.name==\"%s\")].volumeMounts}'", r.pod.Name, list, c.Name)),
				r.msg.T("to mount a single file, use a subPath with the name of a file of the volume: for a name that is not there, the kubelet creates a directory"),
			}
		default:
			cause = orDash(clipStart(why.detail))
		}
		if dep := r.owner("Deployment"); dep != "" {
			next = append(next, r.msg.Tf("compare with the image of the previous revisions: %s", r.kubectl("rollout history deployment/%s", dep)))
		}
		r.explained[c.Name] = true
		r.add(evidence.FindingContainerNotStarting, c.Name, r.msg.Tf("container %s does not start: %s", c.Name, cause), ev, next)
	}
}

// --- ContainerCrashing -----------------------------------------------------

// recentLoop: a container in a loop that is up at the moment of the collection. Between two
// ends it is running, and a collection made then saw nothing. The loop takes two restarts, a
// last run that was short and an end that is recent: one restart long ago is not a loop.
const recentLoop = time.Hour

func (r *rules) upBetweenEnds(c evidence.Container) bool {
	t := c.LastTermination
	if c.State.Type != "running" || c.RestartCount < 2 || t == nil || t.FinishedAt == nil || r.pod.DeletionTimestamp != nil || r.podEnded() {
		return false
	}
	// The clock of the node may be ahead of the one that set the time of the collection.
	ago := r.p.CollectedAt.Sub(*t.FinishedAt)
	return ago > -clockSkew && ago < recentLoop && (t.StartedAt == nil || t.FinishedAt.Sub(*t.StartedAt) < recentLoop)
}

const clockSkew = 5 * time.Minute

// recoveredAfter is the longest wait of CrashLoopBackOff. A container that is Ready for longer
// than that, and for more than twice what its last run took, is likely not between two ends of a
// loop: the runs of a loop take about the same time, but not exactly.
const recoveredAfter = 5 * time.Minute

// recovered tells whether a container that ended a few times, as when it started before its
// database, seems to be over it, and for how long it runs.
func (r *rules) recovered(c evidence.Container) (time.Duration, bool) {
	if !c.Ready || c.State.Type != "running" || c.State.StartedAt == nil {
		return 0, false
	}
	up := r.p.CollectedAt.Sub(*c.State.StartedAt)
	if t := c.LastTermination; t != nil && t.StartedAt != nil && t.FinishedAt != nil && up <= 2*t.FinishedAt.Sub(*t.StartedAt) {
		return 0, false
	}
	return up, up > recoveredAfter
}

// upNow completes the text of a loop with what the state of the container shows.
func (r *rules) upNow(c evidence.Container) string {
	if d, ok := r.recovered(c); ok {
		return r.msg.Tf("; it has been running and Ready for %s, so this may be over", minutes(d))
	}
	ago := max(0, r.p.CollectedAt.Sub(*c.LastTermination.FinishedAt))
	when := minutes(ago)
	if ago < time.Minute {
		when = strconv.Itoa(int(ago/time.Second)) + " s"
	}
	return r.msg.Tf("; it is running now, after %d restarts, and its last end was %s before the collection", c.RestartCount, when)
}

func (r *rules) containerCrashing() {
	r.hookOfFirstRun()
	for i, c := range r.pod.Containers {
		t := c.LastTermination
		hook, hookEnded := r.hookFailure(c, lastRun(c))
		if r.explained[c.Name] || t == nil || t.ExitCode == 0 && !hookEnded || t.Reason == "OOMKilled" {
			continue
		}
		mayBeHook := r.maybeHookOf(c, hook)
		var ev []evidence.Citation
		run := t // the run that ended last
		ended, up := r.endedAgain(c), r.upBetweenEnds(c)
		_, over := r.recovered(c)
		over = over && up
		switch {
		case inLoop(c):
			ev = append(ev, at(c.State.Reason, "pod", "containers", i, "state", "reason"))
		case ended:
			run = c.State.Termination
			ev = append(ev, at(itoa(run.ExitCode), "pod", "containers", i, "state", "termination", "exitCode"))
		case up:
			ev = append(ev, at(c.State.Type, "pod", "containers", i, "state", "type"))
		default:
			continue
		}
		ev = append(ev, at(itoa(t.ExitCode), "pod", "containers", i, "lastTermination", "exitCode"))
		if t.Reason != "" {
			ev = append(ev, at(t.Reason, "pod", "containers", i, "lastTermination", "reason"))
		}
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))

		// While the state is still terminated, the current log is the one of the
		// run that just ended. Either log may be missing: the node removes old containers.
		current, previous := "logs/"+c.Name+".log", "logs/"+c.Name+".previous.log"
		first, second := previous, current
		if ended {
			first, second = current, previous
		} else if up { // the current log is the one of a run that did not end
			second = previous
		}
		file := first
		line, n := r.lastErrorLine(file)
		if l, m := r.lastErrorLine(second); n == 0 && m > 0 {
			file, line, n = second, l, m
		}
		program := ""
		for _, name := range []string{second, first} {
			if p, l, m := r.programNotRun(name, run); p != "" {
				program, file, line, n = p, name, l, m
			}
		}
		said := ""
		if n > 0 {
			var more []evidence.Citation
			said, more = r.quoteError(file, line, n)
			ev = append(append(ev, inLog(file, line, n)), more...)
		}
		if codeLost(run) {
			fromLog := ""
			switch {
			case n > 0 && file == current:
				fromLog = r.msg.Tf("; the last error line of the last run is: %s", said)
			case n > 0:
				fromLog = r.msg.Tf("; the last error line of the previous run is: %s", said)
			}
			r.endWithoutCode(i, c, run, up, fromLog, ev)
			continue
		}
		text := r.msg.Tf("container %s exits with code %d and is restarted in a loop", c.Name, t.ExitCode)
		if over {
			text = r.msg.Tf("container %s ended with code %d and was restarted %s", c.Name, t.ExitCode, r.times(c.RestartCount))
		}
		switch {
		case hookEnded && over:
			text += r.msg.T(": its postStart hook failed, and the kubelet stops a container whose hook fails")
		case hookEnded:
			text = r.msg.Tf("container %s is stopped by the kubelet (code %d) and is restarted in a loop, it does not exit on its own: its postStart hook failed, and the kubelet stops a container whose hook fails", c.Name, run.ExitCode)
		case program != "":
			text += r.noInterpreter(program)
		case t.ExitCode == 126 && t.Reason == runtimeRefused:
			text += r.msg.T(": its command is not executable")
		case t.ExitCode == 127 && t.Reason == runtimeRefused:
			text += r.msg.T(": its command was not found in the image")
		case t.ExitCode == 126, t.ExitCode == 127:
			what, cited := r.shellFailed(t.ExitCode, first, second)
			line = citedLine(cited)
			text += what + r.otherArch(line)
			ev = appendNew(ev, cited...)
		case t.ExitCode == 137:
			cause, cited := r.killed(i, c, run, r.killingProbe(c, run) >= 0, hook >= 0)
			if over {
				text += r.msg.T(": it was killed with SIGKILL, it did not exit on its own") + "; " + cause
			} else {
				text = r.msg.Tf("container %s is killed with SIGKILL (code %d) and is restarted in a loop, it does not exit on its own: %s", c.Name, run.ExitCode, cause)
			}
			ev = append(ev, cited...)
		case t.ExitCode == 143:
			cause, cited := r.stopped(i, c, r.killingProbe(c, run), hook >= 0)
			if over {
				text += r.msg.T(": it was stopped by SIGTERM, it did not exit on its own") + "; " + cause
			} else {
				text = r.msg.Tf("container %s is stopped by SIGTERM (code %d) and is restarted in a loop, it does not exit on its own: %s", c.Name, run.ExitCode, cause)
			}
			ev = append(ev, cited...)
		default:
			signal := r.endedBySignal(t.ExitCode)
			switch {
			case over || signal != "":
				text += signal
			default:
				text = r.msg.Tf("container %s exits on its own with code %d and is restarted in a loop", c.Name, t.ExitCode)
			}
			switch {
			case n > 0 && file == current:
				text += r.msg.Tf("; the last error line of the last run is: %s", said)
			case n > 0:
				text += r.msg.Tf("; the last error line of the previous run is: %s", said)
			default:
				what, cited, from := r.noErrorLine(first, second)
				text += what
				ev = append(ev, cited...)
				if from != "" {
					file = from
				}
			}
			text += r.otherArch(line)
		}
		for _, probeType := range []string{"liveness", "startup"} {
			if r.endedWithCheck(c, probeType, run) {
				text += r.msg.Tf("; or the kubelet stopped it for the failing %s probe: a check failed when this run ended, and the package has no event that tells which", probeType)
			}
		}
		if up {
			text += r.upNow(c)
		}
		var hookSteps []string
		if hook >= 0 {
			ev = append(ev, at(r.p.Events[hook].Message, "events", hook, "message"))
		}
		if mayBeHook || hookEnded {
			if inHookError(c) && c.State.Message != "" {
				ev = append(ev, at(c.State.Message, "pod", "containers", i, "state", "message"))
			}
			hookSteps = append(hookSteps, r.seeHook(c))
			if !hookEnded {
				text += r.maybeHook()
			}
		}
		next := []string{r.msg.Tf("read the whole log of the previous run: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name))}
		if file == current {
			next[0] = r.msg.Tf("read the whole log of the last run: %s", r.kubectl("logs %s -c %s", r.pod.Name, c.Name))
		}
		if hookEnded {
			r.explained[c.Name] = true
			r.add(evidence.FindingContainerCrashing, c.Name, text, ev, append(hookSteps,
				r.msg.T("check that what the hook runs or calls works when the container has just started: the output of the hook is not in the log of the container"),
				next[0]))
			continue
		}
		if t.ExitCode == 137 {
			r.add(evidence.FindingContainerCrashing, c.Name, text, ev, append(hookSteps, r.killedSteps(c, next[0])...))
			continue
		}
		if t.ExitCode == 143 {
			r.add(evidence.FindingContainerCrashing, c.Name, text, ev, append(hookSteps, r.stoppedSteps(c, run, next[0])...))
			continue
		}
		if r.otherArch(line) != "" {
			next = append(next, r.archStep())
		}
		if program != "" {
			next = append(next, r.interpreterSteps()...)
		} else if len(c.Env) > 0 {
			next = append(next, r.msg.Tf("check the configuration the app expects: the pod's evidence.json lists %d environment variable(s) of the container (names and sources, values redacted) under %s",
				len(c.Env), "`"+pointer("pod", "containers", i, "env")+"`"))
		}
		next = append(next, r.msg.Tf("see the command, arguments and recent events: %s", r.kubectl("describe pod %s", r.pod.Name)))
		r.add(evidence.FindingContainerCrashing, c.Name, text, ev, append(next, hookSteps...))
	}
}

// runtimeRefused is the reason that the Docker runtime gives when it cannot run the command of
// the container. With containerd and CRI-O, that is a StartError.
const runtimeRefused = "ContainerCannotRun"

// What a shell, or the loader of a program that it ran, writes last when it cannot run it.
var (
	shellNotFound = regexp.MustCompile(`(?i)(?:: not found|command not found(?:: \S+)?|no such file or directory|required file not found)$`)
	shellRefused  = regexp.MustCompile(`(?i)(?:permission denied|is a directory|exec format error|cannot execute[^:]*)$`)
	noLibrary     = regexp.MustCompile(`(?i)error while loading shared libraries: |^Error (?:loading shared library|relocating) `)
)

// shellLines is how far from the end of the log the line of the shell may be: a script goes on
// after a command that fails, and the order of stdout and stderr changes.
const shellLines = 20

// shellLine starts a line that a shell writes: "sh: psqlx: not found", "/bin/sh: 1: psqlx: not
// found", "/entry.sh: line 3: psqlx: command not found"; and env, of a first line (#!).
var shellLine = regexp.MustCompile(`^(?:(?:\S*/)?(?:sh|bash|dash|ash|ksh|zsh): |\S+: (?:line )?\d+: |(?:\S*/)?env: )`)

// shellFailed words the codes that a shell ends with when it cannot run a command: 126, it
// is not executable, and 127, it was not found. The command of the container itself never
// gets this far, as the runtime fails before the process exists (ContainerNotStarting).
// The shell names the command in the log: "sh: psqlx: not found". Without a line like that,
// in the first of the files that has lines, the code is only a sign: an app can end with it too.
func (r *rules) shellFailed(code int32, files ...string) (string, []evidence.Citation) {
	says, text := shellNotFound, r.msg.T(": a command that it ran was not found")
	if code == 126 {
		says, text = shellRefused, r.msg.T(": a command that it ran is not executable")
	}
	for _, file := range files {
		last, n := r.lastLine(file)
		if n == 0 {
			continue
		}
		lines := r.rawLines(file)
		// The line of a shell first: a script that keeps the code of the command goes on, and
		// other commands, or the app, may write the same words after it.
		for _, ofShell := range []bool{true, false} {
			for i := n; i > max(0, n-shellLines); i-- {
				line := strings.TrimSpace(plain(lines[i-1]))
				library := code == 127 && noLibrary.MatchString(line)
				if !library && (!says.MatchString(line) || ofShell && !shellLine.MatchString(line) || lowLevel.MatchString(line)) {
					continue
				}
				if library {
					text = r.msg.T(": a library of a program that it ran is missing, or is of another version")
				}
				return text + r.msg.Tf("; its log says: %s", clip(line)), []evidence.Citation{inLog(file, lines[i-1], i)}
			}
		}
		text = r.usualCode(code)
		if line, m := r.lastErrorLine(file); m > 0 {
			said, more := r.quoteError(file, line, m)
			return text + r.msg.Tf("; the last error line of its log is: %s", said), append([]evidence.Citation{inLog(file, line, m)}, more...)
		}
		return text + r.msg.Tf("; the last line of its log is: %s", quote(last)), []evidence.Citation{inLog(file, last, n)}
	}
	return r.usualCode(code), nil
}

// citedLine is the line of the first citation, or empty.
func citedLine(ev []evidence.Citation) string {
	if len(ev) == 0 {
		return ""
	}
	return ev[0].Value
}

func (r *rules) usualCode(code int32) string {
	if code == 126 {
		return r.msg.T("; code 126 usually means that a command that it ran is not executable")
	}
	return r.msg.T("; code 127 usually means that a command that it ran was not found")
}

// inLog cites a line of a raw text file of the package.
func inLog(file, line string, n int) evidence.Citation {
	return evidence.Citation{File: evidence.RawDir + "/" + file, Path: "L" + strconv.Itoa(n), Value: clip(line)}
}

// appendNew leaves out the citations, or the steps, that are already there.
func appendNew[T comparable](list []T, more ...T) []T {
	for _, v := range more {
		if !slices.Contains(list, v) {
			list = append(list, v)
		}
	}
	return list
}

// noErrorLine words a log without a line of error. Its last line may still tell the cause, in
// words that the patterns do not have. It is another thing when no log could be read.
func (r *rules) noErrorLine(files ...string) (text string, ev []evidence.Citation, file string) {
	for _, file := range files {
		if line, n := r.lastLine(file); n > 0 {
			return r.msg.Tf("; none of the collected lines of its log was recognized as an error, and the last one is: %s", quote(line)),
				[]evidence.Citation{inLog(file, line, n)}, file
		}
	}
	return r.msg.T("; the package has no log line from it, so look at its configuration and dependencies"), nil, ""
}

var execFormat = regexp.MustCompile(`(?i)exec format error"?$`)

func (r *rules) otherArch(line string) string {
	if !execFormat.MatchString(strings.TrimSpace(plain(line))) {
		return ""
	}
	return r.msg.T("; that usually means a program built for another architecture than the one of the node, or a script without its first line (#!)")
}

func (r *rules) archStep() string {
	return r.msg.Tf("see the architecture of the nodes, and compare it with the ones of the image: %s", "`kubectl get nodes -L kubernetes.io/arch`")
}

// codeLost: the container was gone when the kubelet or the runtime looked for how it ended, and
// the code (255 or 137) only fills the field.
func codeLost(run *evidence.Termination) bool {
	return run != nil && (run.Reason == "Unknown" || run.Reason == "ContainerStatusUnknown")
}

// endWithoutCode: the ends that a restart of the node, or of its container runtime, leaves. It
// tells of the last end only: an app that was already in a loop has its cause in the log, which
// fromLog cites.
func (r *rules) endWithoutCode(i int, c evidence.Container, run *evidence.Termination, up bool, fromLog string, ev []evidence.Citation) {
	text := r.msg.Tf("container %s was restarted %s, and how its last run ended is not known (reason %s, and code %d only fills the field): this is what a restart of the node, or of its container runtime, leaves",
		c.Name, r.times(c.RestartCount), run.Reason, run.ExitCode)
	if c.RestartCount > 1 {
		text += r.msg.T("; it does not tell why the earlier restarts happened")
	} else {
		text += r.msg.T(", and it does not point to the app")
	}
	text += fromLog
	var next []string
	if node := r.pod.NodeName; node != "" {
		if k := r.latestOf("Node/"+node, func(e evidence.Event) bool { return e.Reason == "Rebooted" }); k >= 0 {
			if when := r.p.Events[k].At(); when.IsZero() {
				text += r.msg.Tf("; node %s has an event of a reboot", node)
			} else {
				text += r.msg.Tf("; node %s has an event of a reboot, %s ago", node, minutes(r.p.CollectedAt.Sub(when)))
			}
			ev = append(ev, at(r.p.Events[k].Message, "events", k, "message"))
		}
		next = append(next, r.msg.Tf("look for a reboot in the events of the node, and for when its conditions changed: %s", "`kubectl describe node "+node+"`"))
	}
	if up {
		text += r.upNow(c)
	}
	r.add(evidence.FindingContainerCrashing, c.Name, text, ev, append(next,
		r.msg.Tf("read the whole log of the previous run: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name))))
}

// What runc (code 255) and crun (code 1) write in the log of the container when the kernel
// refuses to run a program that is there: the file that is missing is the one that runs it.
// crun writes a JSON of a few lines under containerd, and a line of text under CRI-O.
var (
	runcNotRun = regexp.MustCompile(`^exec (\S.*): no such file or directory$`)
	crunNotRun = regexp.MustCompile("^(?:\"msg\": \")?exec container process (?:\\(missing dynamic library\\?\\) )?`([^`]+)`: No such file or directory(?:\",?)?$")
)

// programNotRun is the program of a run that ended before the program started, because its
// interpreter is missing, with the line of the log that tells it; "" when it is not so. A
// program that is missing itself does not get this far: that is ContainerNotStarting.
func (r *rules) programNotRun(file string, run *evidence.Termination) (program, line string, n int) {
	if run == nil || run.ExitCode != 255 && run.ExitCode != 1 {
		return "", "", 0
	}
	text := func(line string) string { return strings.TrimSpace(plain(line)) }
	says := crunNotRun
	if run.ExitCode == 255 {
		says = runcNotRun
		line, n = r.lastLine(file)
	} else {
		line, n = r.lastLineWhere(file, func(s string) bool { return says.MatchString(text(s)) })
	}
	m := says.FindStringSubmatch(text(line))
	if m == nil {
		return "", "", 0
	}
	return m[1], line, n
}

func (r *rules) noInterpreter(program string) string {
	return r.msg.Tf(": %s is in the container, but what runs it is not: the interpreter in the first line of the script (#!), or the library loader of a binary made for another image", clip(program))
}

func (r *rules) interpreterSteps() []string {
	return []string{
		r.msg.T("for a script, check that the image has the interpreter of its first line, such as /bin/bash, which alpine and busybox do not have, and that the line does not end with a Windows line break (CRLF)"),
		r.msg.T("for a binary, build it in the same base image that runs it, or without shared libraries: one made with glibc does not run on alpine"),
	}
}

// hookOfFirstRun: a postStart hook that fails in the first run of a container, which is not a
// loop yet. The kubelet sends the event, stops the container, which may take the whole grace
// period, and only then reports the end of the run, with the reason PostStartHookError. A
// container that ends on its own while the hook runs has the same reason.
func (r *rules) hookOfFirstRun() {
	if r.podEnded() {
		return
	}
	for i, c := range r.pod.Containers {
		run := lastRun(c)
		if r.explained[c.Name] || c.RestartCount > 0 || run != nil && run.Reason == "OOMKilled" {
			continue
		}
		hook, ended := r.hookFailure(c, run)
		refused := inHookError(c)
		if hook < 0 && !refused {
			continue
		}
		var ev []evidence.Citation
		if refused {
			ev = append(ev, at(c.State.Reason, "pod", "containers", i, "state", "reason"))
			if c.State.Message != "" {
				ev = append(ev, at(c.State.Message, "pod", "containers", i, "state", "message"))
			}
		}
		if hook >= 0 {
			ev = append(ev, at(r.p.Events[hook].Message, "events", hook, "message"))
		}
		text := r.msg.Tf("the postStart hook of container %s failed in its first run, and the kubelet stops a container whose hook fails", c.Name)
		if run != nil {
			where := []any{"pod", "containers", i, "lastTermination", "exitCode"}
			if c.State.Type == "terminated" {
				where = []any{"pod", "containers", i, "state", "termination", "exitCode"}
			}
			ev = append(ev, at(itoa(run.ExitCode), where...))
			if !ended {
				text += r.msg.Tf("; or the container ended first, on its own, with code %d, which makes the hook fail too", run.ExitCode)
			}
		}
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))
		r.explained[c.Name] = true
		r.add(evidence.FindingContainerCrashing, c.Name, text, ev, []string{
			r.seeHook(c),
			r.msg.T("check that what the hook runs or calls works when the container has just started: the output of the hook is not in the log of the container"),
			r.msg.Tf("read the whole log of the last run: %s", r.kubectl("logs %s -c %s", r.pod.Name, c.Name)),
		})
	}
}

// inHookError tells whether the kubelet reports that the postStart hook of the last run
// failed. It does so until the back-off of the restart begins.
func inHookError(c evidence.Container) bool {
	return c.State.Type == "waiting" && c.State.Reason == "PostStartHookError"
}

// inLoop tells whether the container waits for a restart after one before.
func inLoop(c evidence.Container) bool {
	return c.State.Type == "waiting" && c.State.Reason == "CrashLoopBackOff" || inHookError(c) && c.RestartCount > 0
}

// hookFailure is the index of the latest event of a postStart hook of the container that
// failed, or -1, and whether it ended the run. The kubelet sends the event and then stops
// the container, which may answer with any exit code. A container that ends on its own
// while the hook runs makes the hook fail too: the event comes after the end, or in the
// same second, as the times have no fraction. The code 143 then tells that it was a stop.
// An event of a run before may only mean that the later ones are missing: the kubelet does
// not send all the events of a long loop. While the state of the container says that the
// hook failed, it was in the last run, and a signal tells that it was the stop, even
// without the event of that run.
//
// An event after the end is of the run that goes on now: while the kubelet stops it, which
// may take the whole grace period, the state is still the one of the run before. The event
// also has the count and the time of the first one, which tell about the runs before: with
// one for each run, the hook failed in the last one too.
func (r *rules) hookFailure(c evidence.Container, run *evidence.Termination) (event int, ended bool) {
	signal := run != nil && (run.ExitCode == 137 || run.ExitCode == 143)
	stopped := signal && inHookError(c)
	event = r.hookEvent(c)
	if event < 0 {
		return -1, stopped
	}
	e := r.p.Events[event]
	sent := e.At()
	switch {
	case !timed(run) || sent.IsZero():
		return event, stopped
	case sent.After(*run.FinishedAt) && e.FirstSeen != nil && !e.FirstSeen.After(*run.FinishedAt):
		// The runs are the first, one for each restart, and the one that goes on now.
		return event, stopped || signal && e.Count >= c.RestartCount+2
	case sent.After(*run.FinishedAt) || sent.Before(*run.StartedAt) && r.notKilled(c, run):
		return -1, false
	}
	return event, stopped || during(run, sent) && (sent.Before(*run.FinishedAt) || run.ExitCode == 143)
}

// hookEvent is the index of the latest event of a postStart hook of the container that
// failed, in any run, or -1.
func (r *rules) hookEvent(c evidence.Container) int {
	return r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
		return (e.Reason == "FailedPostStartHook" || e.Reason == "Killing" && eventMessage(e) == "FailedPostStartHook") &&
			(e.Container == c.Name || e.Container == "" && r.onlyWithHooks(c))
	})
}

// maybeHookOf tells whether the hook of the container may have ended its last run: hook is
// the event of hookFailure. Without any event, the state of the container may tell it.
func (r *rules) maybeHookOf(c evidence.Container, hook int) bool {
	return hook >= 0 || inHookError(c) && r.hookEvent(c) < 0
}

// onlyWithHooks tells whether no other container of the pod can have a postStart hook: a
// regular init container has none.
func (r *rules) onlyWithHooks(c evidence.Container) bool {
	return !slices.ContainsFunc(r.pod.Containers, func(o evidence.Container) bool {
		return o.Name != c.Name && (!o.Init || o.Sidecar)
	})
}

func (r *rules) maybeHook() string {
	return r.msg.T("; or the kubelet stopped it because its postStart hook failed: the package shows that the hook failed, but not whether that is how the last run ended")
}

func (r *rules) seeHook(c evidence.Container) string {
	list := "containers"
	if c.Init {
		list = "initContainers"
	}
	return r.msg.Tf("see the postStart hook of the container: %s",
		r.kubectl("get pod %s -o jsonpath='{.spec.%s[?(@.name==\"%s\")].lifecycle.postStart}'", r.pod.Name, list, c.Name))
}

// killed words the causes of a container that ends with code 137 (128 + 9): the
// process got a SIGKILL. The code does not tell who sent it: the kernel for lack
// of memory, the kubelet after the grace period of a probe kill whose events
// expired, or a process of the container. The runtime sometimes reports an OOM
// kill as "Error", but MemoryLimitExceeded is only for a reported OOMKilled, so
// memory is given here as a likely cause. With doubt, as when a hook may have ended the
// run, no cause is the most likely one: the package has an event of the hook, and none of
// memory. probe tells whether a probe kill is one of the causes.
func (r *rules) killed(i int, c evidence.Container, run *evidence.Termination, probe, doubt bool) (string, []evidence.Citation) {
	own, pod, system := c.Limits["memory"], r.pod.Limits["memory"], r.systemOOM(run)
	var ev []evidence.Citation
	if own != "" {
		ev = append(ev, at(own, "pod", "containers", i, "limits", "memory"))
	}
	if pod != "" {
		ev = append(ev, at(pod, "pod", "limits", "memory"))
	}
	limit := ""
	switch {
	case own != "" && pod != "":
		limit = r.msg.Tf("its limit (%s) or than the one of the pod (%s)", own, pod)
	case own != "":
		limit = r.msg.Tf("its limit (%s)", own)
	case pod != "":
		limit = r.msg.Tf("the limit of the pod (%s)", pod)
	case r.pod.NodeName != "":
		ev = append(ev, at(r.pod.NodeName, "pod", "nodeName"))
	}
	var text string
	switch {
	case probe && limit != "":
		text = r.msg.Tf("the kubelet may have killed it for a failing liveness or startup probe, or it may have used more memory than %s, although Kubernetes did not report OOMKilled", limit)
	case probe:
		text = r.msg.T("the kubelet may have killed it for a failing liveness or startup probe, or the node may have run out of memory")
	case limit != "" && (doubt || system >= 0):
		text = r.msg.Tf("it may have used more memory than %s, although Kubernetes did not report OOMKilled", limit)
	case limit != "":
		text = r.msg.Tf("the most likely cause is using more memory than %s, although Kubernetes did not report OOMKilled", limit)
	default:
		text = r.msg.T("it has no memory limit, so the node may have run out of memory")
	}
	if system >= 0 {
		ev = append(ev, at(r.p.Events[system].Message, "events", system, "message"))
		if limit != "" {
			text += r.msg.T("; or ") + r.msg.T("the node ran out of memory, which reported SystemOOM at that time")
		} else {
			text += r.msg.T("; the node reported SystemOOM at that time")
		}
	}
	return text, ev
}

// killedSteps are the next steps of a SIGKILL: who sent it, then the log. The
// environment does not help here.
func (r *rules) killedSteps(c evidence.Container, readLog string) []string {
	next := append(r.usageSteps(c), r.msg.Tf("look for a Killing event, which tells that the kubelet killed it for a probe: %s", r.kubectl("describe pod %s", r.pod.Name)))
	if r.pod.NodeName != "" {
		next = append(next, r.msg.Tf("check memory pressure and allocation on the node: %s", "`kubectl describe node "+r.pod.NodeName+"`"))
	}
	return append(next, readLog)
}

// stopped words the causes of a container that ends with code 143 (128 + 15): the
// process got a SIGTERM, a request to stop. The kernel does not send it for lack
// of memory. The kubelet sends it before a probe kill, whose events may have
// expired; without such a probe, it comes from the container itself. probe is the index of
// that probe, or -1, and doubt is as in killed.
func (r *rules) stopped(i int, c evidence.Container, probe int, doubt bool) (string, []evidence.Citation) {
	if probe >= 0 {
		ev := []evidence.Citation{at(c.Probes[probe].Action, "pod", "containers", i, "probes", probe, "action")}
		if doubt {
			return r.msg.Tf("the kubelet may have stopped it for a failing %s probe (%s), although the package has no event of that", c.Probes[probe].Type, c.Probes[probe].Action), ev
		}
		return r.msg.Tf("the most likely cause is the kubelet stopping it for a failing %s probe (%s), although the package has no event of that", c.Probes[probe].Type, c.Probes[probe].Action), ev
	}
	if doubt {
		return r.msg.T("the signal may come from the container itself (a script, a supervisor or a timeout command)"), nil
	}
	return r.msg.T("no liveness or startup probe explains it, so the signal likely comes from the container itself (a script, a supervisor or a timeout command)"), nil
}

func (r *rules) stoppedSteps(c evidence.Container, run *evidence.Termination, readLog string) []string {
	describe := r.kubectl("describe pod %s", r.pod.Name)
	if r.killingProbe(c, run) >= 0 {
		return []string{
			r.msg.Tf("look for a Killing event, which tells that the kubelet killed it for a probe: %s", describe),
			readLog,
			r.msg.T("check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time"),
		}
	}
	return []string{r.msg.Tf("look for what sends the signal in the command and arguments of the container: %s", describe), readLog}
}

// --- ContainerCompletesInLoop ----------------------------------------------

// containerCompletesInLoop: the pods of Deployments, StatefulSets, DaemonSets
// and ReplicaSets always have restartPolicy Always, so the kubelet restarts a
// container even when it ends with code 0, and the back-off grows into
// CrashLoopBackOff. Usually a task that ends (batch, migration, script) runs
// under a controller made for services, or a server's main process goes to the
// background and PID 1 returns. A regular init container ends with 0 by design.
//
// A liveness or startup kill of an app that handles SIGTERM also ends with 0.
// Those rules mark the container as explained; once their events expire, a run
// long enough for such a kill raises nothing, as the cause is not clear, unless the
// time of a failed check tells that the probe was not failing at the end.
func (r *rules) containerCompletesInLoop() {
	for i, c := range r.pod.Containers {
		t := c.LastTermination
		if r.explained[c.Name] || (c.Init && !c.Sidecar) || t == nil || t.ExitCode != 0 || t.Reason == "OOMKilled" {
			continue
		}
		var ev []evidence.Citation
		run := t // the run that ended last
		ended, up := r.endedAgain(c), r.upBetweenEnds(c)
		switch {
		case inLoop(c):
			ev = append(ev, at(c.State.Reason, "pod", "containers", i, "state", "reason"))
		case ended:
			run = c.State.Termination
			ev = append(ev, at(itoa(run.ExitCode), "pod", "containers", i, "state", "termination", "exitCode"))
		case up:
			ev = append(ev, at(c.State.Type, "pod", "containers", i, "state", "type"))
		default:
			continue
		}
		if r.killingProbe(c, run) >= 0 {
			continue
		}
		ev = append(ev, at(itoa(t.ExitCode), "pod", "containers", i, "lastTermination", "exitCode"))
		if t.Reason != "" {
			ev = append(ev, at(t.Reason, "pod", "containers", i, "lastTermination", "reason"))
		}
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))
		if k := r.latestOf("Pod/"+r.pod.Name, func(e evidence.Event) bool {
			return e.Type == "Warning" && e.Reason == "BackOff" && strings.Contains(e.Message, " container "+c.Name+" in pod ")
		}); k >= 0 {
			ev = append(ev, at(r.p.Events[k].Message, "events", k, "message"), at(itoa(r.p.Events[k].Count), "events", k, "count"))
		}

		// The same choice of log as ContainerCrashing: while the state is still
		// terminated, the current log is the one of the run that just ended.
		current, previous := "logs/"+c.Name+".log", "logs/"+c.Name+".previous.log"
		first, second := previous, current
		if ended {
			first, second = current, previous
		} else if up { // the current log is the one of a run that did not end
			second = previous
		}
		file := first
		line, n := r.lastLine(file)
		if l, m := r.lastLine(second); n == 0 && m > 0 {
			file, line, n = second, l, m
		}
		_, over := r.recovered(c)
		over = over && up
		var text string
		switch {
		case over:
			text = r.msg.Tf("container %s ended with code %d and was restarted %s", c.Name, t.ExitCode, r.times(c.RestartCount))
			if n > 0 {
				text += r.msg.Tf("; the last line of its log is: %s", quote(line))
			}
		case n > 0 && file == current:
			text = r.msg.Tf("container %s ends with code 0 (%s) and is restarted in a loop (%d restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the last line of the last run is: %s",
				c.Name, orDash(t.Reason), c.RestartCount, quote(line))
		case n > 0:
			text = r.msg.Tf("container %s ends with code 0 (%s) and is restarted in a loop (%d restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the last line of the previous run is: %s",
				c.Name, orDash(t.Reason), c.RestartCount, quote(line))
		default:
			text = r.msg.Tf("container %s ends with code 0 (%s) and is restarted in a loop (%d restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the package has no log line from it",
				c.Name, orDash(t.Reason), c.RestartCount)
		}
		if n > 0 {
			ev = append(ev, evidence.Citation{File: evidence.RawDir + "/" + file, Path: "L" + strconv.Itoa(n), Value: clip(line)})
		}
		hook, _ := r.hookFailure(c, run)
		mayBeHook := r.maybeHookOf(c, hook)
		if hook >= 0 {
			ev = append(ev, at(r.p.Events[hook].Message, "events", hook, "message"))
		}
		if mayBeHook {
			text += r.maybeHook()
		}
		if up {
			text += r.upNow(c)
		}

		next := []string{r.msg.Tf("read the whole log of the previous run: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name))}
		if file == current {
			next[0] = r.msg.Tf("read the whole log of the last run: %s", r.kubectl("logs %s -c %s", r.pod.Name, c.Name))
		}
		next = append(next, r.msg.Tf("see the command, arguments and recent events: %s", r.kubectl("describe pod %s", r.pod.Name)))
		if over { // the steps about a task that ends do not fit a container that keeps running
			if mayBeHook {
				next = append(next, r.seeHook(c))
			}
			r.add(evidence.FindingContainerCompletesInLoop, c.Name, text, ev, next)
			continue
		}
		switch {
		case c.Sidecar:
			next = append(next, r.msg.T("a native sidecar (an init container with restartPolicy Always) is restarted whenever it ends; if its work is done once, make it a regular init container, without restartPolicy"))
		case len(r.pod.Owners) == 0:
			next = append(next, r.msg.T("a pod without restartPolicy uses Always; for a task that ends, use restartPolicy OnFailure or Never, or a Job"))
		default:
			kind := r.pod.Owners[len(r.pod.Owners)-1].Kind // the farthest owner, e.g. the Deployment
			next = append(next, r.msg.Tf("if it is a task that ends (batch, migration, script), run it as a Job or CronJob: the pods of a %s restart their containers even when they end with code 0", kind))
		}
		next = append(next, r.msg.T("if it is a server, check that its command keeps it in the foreground: a process that goes to the background (daemon mode) or an entrypoint script that returns ends the container with code 0"))
		if mayBeHook {
			next = append(next, r.seeHook(c))
		}
		r.add(evidence.FindingContainerCompletesInLoop, c.Name, text, ev, next)
	}
}

// --- ContainerExitedWithError ----------------------------------------------

// containerExitedWithError: with restartPolicy Never, as in most Jobs, a container that
// fails is not restarted, and the pod ends as Failed. The kubelet gives the pod a reason
// when it ended it (Evicted, DeadlineExceeded, a node that shuts down), and a pod being
// deleted had its containers stopped, as the ones of a Job past activeDeadlineSeconds: in
// both, the exit code is the one of the stop. OOMKilled, StartError and a container that
// restarted before belong to the other rules. A native sidecar is stopped at the end, and
// its code does not count for the phase. The text only says that a pod of the Job failed,
// as the Job may create another.
func (r *rules) containerExitedWithError() {
	if r.pod.Phase != "Failed" || r.pod.Reason != "" || r.pod.DeletionTimestamp != nil {
		return
	}
	for i, c := range r.pod.Containers {
		run := c.State.Termination
		if c.Sidecar || c.LastTermination != nil || run == nil || run.Reason != "Error" || run.ExitCode == 0 {
			continue
		}
		ev := []evidence.Citation{
			at(r.pod.Phase, "pod", "phase"),
			at(itoa(run.ExitCode), "pod", "containers", i, "state", "termination", "exitCode"),
			at(run.Reason, "pod", "containers", i, "state", "termination", "reason"),
		}
		text := r.msg.Tf("container %s ended with code %d and was not restarted, so the pod ended as Failed", c.Name, run.ExitCode)
		job := slices.IndexFunc(r.pod.Owners, func(o evidence.Owner) bool { return o.Kind == "Job" })
		if job >= 0 {
			text = r.msg.Tf("container %s of a pod of Job %s ended with code %d and was not restarted, so the pod ended as Failed", c.Name, r.pod.Owners[job].Name, run.ExitCode)
			ev = append(ev, at(r.pod.Owners[job].Name, "pod", "owners", job, "name"))
		}
		file := "logs/" + c.Name + ".log"
		line, n := r.lastErrorLine(file)
		program, last, m := r.programNotRun(file, run)
		if program != "" {
			line, n = last, m
		}
		fromLog, lastCited, _ := r.noErrorLine(file)
		if n > 0 {
			said, more := r.quoteError(file, line, n)
			ev = append(append(ev, inLog(file, line, n)), more...)
			fromLog, lastCited = r.msg.Tf("; the last error line of its log is: %s", said)+r.otherArch(line), nil
		}
		if program != "" {
			fromLog = r.noInterpreter(program)
		}
		cause, cited, next := r.exitCause(i, c, run, fromLog, lastCited)
		if r.otherArch(line) != "" {
			next = appendNew(next, r.archStep())
		}
		if program != "" {
			next = append(next, r.interpreterSteps()...)
		}
		if job >= 0 {
			next = append(next, r.msg.Tf("the Job creates another pod after a failure, up to its backoffLimit; see whether it still tries: %s", r.kubectl("describe job %s", r.pod.Owners[job].Name)))
		}
		r.add(evidence.FindingContainerExitedWithError, c.Name, text+cause, appendNew(ev, cited...), next)
	}
}

// endedBySignal words the exit codes of a program that a signal of its own fault ended, which
// is 128 and the number of the signal, or is empty.
func (r *rules) endedBySignal(code int32) string {
	switch code {
	case 139:
		return r.msg.T(": it made an invalid memory access (SIGSEGV), an error of the program or of a native library that it uses")
	case 134:
		return r.msg.T(": it aborted (SIGABRT), which a program or its runtime does on an error that it cannot go on from")
	}
	return ""
}

// exitCause words what the exit code and the events tell of the end of a container that
// was not restarted, with the steps, or fromLog, which cites lastLine, when only the log can tell.
func (r *rules) exitCause(i int, c evidence.Container, run *evidence.Termination, fromLog string, lastLine []evidence.Citation) (text string, ev []evidence.Citation, next []string) {
	readLog := r.msg.Tf("read the whole log of the last run: %s", r.kubectl("logs %s -c %s", r.pod.Name, c.Name))
	describe := r.kubectl("describe pod %s", r.pod.Name)
	hook, hookEnded := r.hookFailure(c, run)
	if hookEnded {
		return r.msg.T(": its postStart hook failed, and the kubelet stops a container whose hook fails"),
			[]evidence.Citation{at(r.p.Events[hook].Message, "events", hook, "message")},
			[]string{r.seeHook(c), r.msg.T("check that what the hook runs or calls works when the container has just started: the output of the hook is not in the log of the container"), readLog}
	}
	checkProbe := r.msg.T("check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time")
	for _, probeType := range []string{"liveness", "startup"} {
		k, cited := r.probeKill(c, probeType), []evidence.Citation(nil)
		if k < 0 {
			var check int
			if k, check = r.stopAfterCheck(c, probeType); k >= 0 {
				cited = append(cited, at(r.p.Events[check].Message, "events", check, "message"))
			}
		}
		if k >= 0 && during(run, r.p.Events[k].At()) {
			return r.msg.Tf(": the kubelet stopped it for its failing %s probe, it did not exit on its own", probeType),
				append([]evidence.Citation{at(r.p.Events[k].Message, "events", k, "message")}, cited...),
				[]string{r.msg.Tf("see the probe settings and the recent events: %s", describe), readLog, checkProbe}
		}
	}
	// The failed check when the run ended, and the probe.
	check, checked := -1, ""
	for _, probeType := range []string{"liveness", "startup"} {
		if r.endedWithCheck(c, probeType, run) {
			_, check = r.failingProbe(c, probeType)
			checked = probeType
		}
	}
	if check >= 0 {
		ev = append(ev, at(r.p.Events[check].Message, "events", check, "message"))
	}
	if hook >= 0 {
		ev = append(ev, at(r.p.Events[hook].Message, "events", hook, "message"))
	}

	if run.ExitCode == 137 || run.ExitCode == 143 {
		var causes []string
		if hook >= 0 {
			causes = append(causes, r.msg.T("the kubelet may have stopped it because its postStart hook failed: the package has an event of that, but it does not tell whether that is how the last run ended"))
			next = append(next, r.seeHook(c))
		}
		probe := r.killingProbe(c, run)
		if check >= 0 {
			causes = append(causes, r.msg.Tf("the kubelet may have stopped it for the failing %s probe: a check failed when this run ended", checked))
			probe = -1
		}
		var cause string
		var cited []evidence.Citation
		if run.ExitCode == 137 {
			text = r.msg.T(": it was killed with SIGKILL, it did not exit on its own")
			cause, cited = r.killed(i, c, run, probe >= 0, true)
			if check >= 0 || probe >= 0 {
				next = append(next, r.msg.Tf("look for a Killing event, which tells that the kubelet killed it for a probe: %s", describe))
			}
			own, pod := c.Limits["memory"] != "", r.pod.Limits["memory"] != ""
			if r.pod.NodeName != "" && (!own && !pod || r.systemOOM(run) >= 0) {
				next = append(next, r.msg.Tf("check memory pressure and allocation on the node: %s", "`kubectl describe node "+r.pod.NodeName+"`"))
			}
			next = append(next, readLog)
			if own {
				next = append(next, r.msg.T("then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)"))
			}
			if pod {
				next = append(next, r.msg.T("then raise the limit of the pod (spec.resources), or find which container grows"))
			}
		} else {
			text = r.msg.T(": it was stopped by SIGTERM, it did not exit on its own")
			cause, cited = r.stopped(i, c, probe, probe >= 0 || len(causes) > 0)
			next = append(next, r.stoppedSteps(c, run, readLog)...)
		}
		// The causes with an event come first.
		text += "; " + strings.Join(append(causes, cause), r.msg.T("; or "))
		return text, append(ev, cited...), next
	}

	switch run.ExitCode {
	case 126, 127:
		what, cited := r.shellFailed(run.ExitCode, "logs/"+c.Name+".log")
		text = what + r.otherArch(citedLine(cited))
		if r.otherArch(citedLine(cited)) != "" {
			next = append(next, r.archStep())
		}
		ev = append(ev, cited...)
	default:
		text = r.endedBySignal(run.ExitCode) + fromLog
		ev = append(ev, lastLine...)
	}
	if check >= 0 {
		text += r.msg.Tf("; or the kubelet stopped it for the failing %s probe: a check failed when this run ended, and the package has no event that tells which", checked)
	}
	next = append(next, readLog)
	if len(c.Env) > 0 {
		next = append(next, r.msg.Tf("check the configuration the app expects: the pod's evidence.json lists %d environment variable(s) of the container (names and sources, values redacted) under %s",
			len(c.Env), "`"+pointer("pod", "containers", i, "env")+"`"))
	}
	next = append(next, r.msg.Tf("see the command, arguments and recent events: %s", describe))
	if hook >= 0 {
		text += r.maybeHook()
		next = append(next, r.seeHook(c))
	}
	return text, ev, next
}

// killingProbe is the index of the first liveness or startup probe that could have ended
// the run, or -1: the run lasted long enough for a kill, or its duration is unknown, and
// no event tells that the probe was not failing then. A process killed or stopped by a
// signal may have had long to stop; code 0 is more often the end of the work of the
// process, but only a check that failed during the run tells that it is not a kill.
func (r *rules) killingProbe(c evidence.Container, run *evidence.Termination) int {
	clean, stop := run != nil && run.ExitCode == 0, longStop
	if clean {
		stop = defaultStop
	}
	return slices.IndexFunc(c.Probes, func(p evidence.Probe) bool {
		if p.Type != "liveness" && p.Type != "startup" || !couldKill(p, run, stop) || r.otherProbe(c, p.Type, run) || r.notKilled(c, run) {
			return false
		}
		return !r.quiet(c, p, run, stop) || clean && !during(run, r.failedCheck(c, p.Type))
	})
}

// How long a container may take to stop, after the kubelet kills it for a probe. It is the
// terminationGracePeriodSeconds of the probe or of the pod, which evidence.json does not
// have: 30 s by default, and a few more for the kubelet and the runtime. With a sign of
// the kill, the run may have lasted longer.
const (
	defaultStop = 35 * time.Second
	longStop    = 10 * time.Minute
)

// couldKill tells whether the run ended at a time when the kubelet can kill for the
// probe, if the container takes up to stop to end. It also could when the duration is
// unknown.
func couldKill(p evidence.Probe, run *evidence.Termination, stop time.Duration) bool {
	if run == nil || run.StartedAt == nil || run.FinishedAt == nil {
		return true
	}
	d := run.FinishedAt.Sub(*run.StartedAt)
	return d >= probeKillAfter(p) && (p.Type != "startup" || d <= startKillBy(p)+stop)
}

// startKillBy is the latest that the kubelet kills for checks that fail since the start of
// the run. A startup probe has no later kill: it has succeeded and does not run any more.
// A check can take timeoutSeconds, and one more covers the wait for the first.
func startKillBy(p evidence.Probe) time.Duration {
	return seconds(p.InitialDelay, int64(p.FailureThreshold)+1, max(p.Period, p.Timeout))
}

// probeKillAfter is the shortest run after which the kubelet can kill a container
// for a probe: the first check runs after initialDelaySeconds, and the kill comes
// with the failureThreshold-th failure in a row, periodSeconds apart.
func probeKillAfter(p evidence.Probe) time.Duration {
	return seconds(p.InitialDelay, int64(p.FailureThreshold)-1, p.Period)
}

// seconds is delay + times × each. A probe with failureThreshold at its maximum, which
// turns it off in practice, goes past what time.Duration holds, about 292 years.
func seconds(delay int32, times int64, each int32) time.Duration {
	return time.Duration(min(int64(delay)+max(times, 0)*int64(each), 1<<33)) * time.Second
}

// endedAgain reports whether the container just ended with the same error as the
// time before. The kubelet may take about a minute to change the state from
// terminated to CrashLoopBackOff, so this is the same loop seen earlier. The same
// exit code is required because a pod being deleted also ends its containers, with
// another code (143 or 137); a pod that finished is not restarted any more.
func (r *rules) endedAgain(c evidence.Container) bool {
	now, before := c.State.Termination, c.LastTermination
	return c.State.Type == "terminated" && now != nil && before != nil &&
		now.ExitCode == before.ExitCode && now.Reason != "OOMKilled" && !r.podEnded()
}
