// Package diagnose raises hypotheses from an evidence package with fixed rules,
// documented in docs/evidence.md. It reads only the package, never the cluster.
// Each hypothesis cites the values it rests on (file, JSON pointer or log line,
// and the value), so a person can check it; none is a confirmed root cause.
package diagnose

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// Run applies the rules to a pod package. Packages without a pod (node,
// deployment) get no hypotheses of their own: a deployment lifts its pods' ones.
func Run(p *evidence.Package, msg i18n.Printer) []evidence.Finding {
	if p.Pod == nil {
		return []evidence.Finding{}
	}
	r := &rules{p: p, pod: p.Pod, msg: msg, out: []evidence.Finding{}, explained: map[string]bool{}}
	r.podUnschedulable()
	r.imagePullFailing()
	r.memoryLimitExceeded()
	r.livenessProbeFailing()
	r.readinessProbeFailing()
	// Last: OOM and liveness already explain the restarts of their containers.
	r.containerCrashing()
	return r.out
}

// errorLine is the textual error pattern of the logs, shared with the collection
// (errorLines in internal/collect).
var errorLine = regexp.MustCompile(`(?i)\b(error|erro|fatal|panic|exception|caused by|traceback)\b`)

// IsErrorLine reports whether a log line has an error pattern.
func IsErrorLine(s string) bool { return errorLine.MatchString(s) }

type rules struct {
	p         *evidence.Package
	pod       *evidence.Pod
	msg       i18n.Printer
	out       []evidence.Finding
	explained map[string]bool // containers whose restarts a rule already explains
}

func (r *rules) add(code, container, text string, ev []evidence.Citation, next []string) {
	if next == nil {
		next = []string{}
	}
	r.out = append(r.out, evidence.Finding{
		Code: code, Object: "Pod/" + r.pod.Name, Container: container,
		Text: text, Evidence: ev, NextSteps: next,
	})
}

// kubectl formats a read-only command in the pod's namespace, as inline code.
func (r *rules) kubectl(format string, args ...any) string {
	return "`kubectl -n " + r.pod.Namespace + " " + fmt.Sprintf(format, args...) + "`"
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
)

type schedItem struct {
	nodes    int
	text     string
	class    string
	resource string // for schedResource: memory, cpu, pods, ...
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
	rest = strings.TrimSuffix(strings.TrimSpace(rest), ".")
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
		case strings.Contains(text, "PersistentVolumeClaim") || strings.Contains(text, "volume node affinity conflict"):
			it.class = schedVolume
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

func (r *rules) podUnschedulable() {
	if r.pod.NodeName != "" {
		return
	}
	var ev []evidence.Citation
	var schedMsg string
	for k, c := range r.pod.Conditions {
		if c.Type == "PodScheduled" && c.Status == "False" && c.Reason == "Unschedulable" {
			ev = append(ev, at(c.Reason, "pod", "conditions", k, "reason"))
			if c.Message != "" {
				ev = append(ev, at(c.Message, "pod", "conditions", k, "message"))
				schedMsg = c.Message
			}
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
			next = append(next,
				r.msg.Tf("compare the requests with what each node already has allocated: %s", "`kubectl describe nodes`"),
				r.msg.T("then lower the requests, or add capacity to the cluster"))
		case schedTaint:
			details = append(details, r.msg.T("some nodes have taints the pod does not tolerate (expected on control plane nodes)"))
			next = append(next, r.msg.Tf("list the taints of each node: %s", "`kubectl get nodes -o custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key`"))
		case schedNodeAff:
			details = append(details, r.msg.T("some nodes do not match the pod's nodeSelector or node affinity"))
			next = append(next, r.msg.Tf("compare the node labels with the pod's nodeSelector and affinity: %s", "`kubectl get nodes --show-labels`"))
		case schedPodAff:
			details = append(details, r.msg.T("the pod's affinity or anti-affinity with other pods rules out some nodes"))
			next = append(next, r.msg.Tf("see where the pods it refers to run: %s", r.kubectl("get pods -o wide")))
		case schedVolume:
			details = append(details, r.msg.T("a PersistentVolumeClaim of the pod is not bound, or its volume is tied to other nodes"))
			next = append(next, r.msg.Tf("see the claims and their status: %s", r.kubectl("get pvc")))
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

// latestEvent returns the index of the latest Warning event of the pod with the
// reason and, when prefixes are given, a message starting with one of them; -1 if none.
func (r *rules) latestEvent(reason string, prefixes ...string) int {
	best := -1
	for k, e := range r.p.Events {
		if e.Type != "Warning" || e.Reason != reason || e.Object != "Pod/"+r.pod.Name {
			continue
		}
		match := len(prefixes) == 0
		for _, pfx := range prefixes {
			if strings.HasPrefix(e.Message, pfx) {
				match = true
			}
		}
		if match && (best < 0 || !e.At().Before(r.p.Events[best].At())) {
			best = k
		}
	}
	return best
}

// --- ImagePullFailing ------------------------------------------------------

var pullReasons = map[string]bool{"ImagePullBackOff": true, "ErrImagePull": true, "InvalidImageName": true, "ErrImageNeverPull": true}

func (r *rules) imagePullFailing() {
	for i, c := range r.pod.Containers {
		if c.State.Type != "waiting" || !pullReasons[c.State.Reason] {
			continue
		}
		ev := []evidence.Citation{
			at(c.State.Reason, "pod", "containers", i, "state", "reason"),
			at(c.Image, "pod", "containers", i, "image"),
		}
		detail := c.State.Message
		if c.State.Message != "" {
			ev = append(ev, at(c.State.Message, "pod", "containers", i, "state", "message"))
		}
		if k := r.latestEvent("Failed", "Failed to pull image \""+c.Image+"\""); k >= 0 {
			detail += " " + r.p.Events[k].Message
			ev = append(ev, at(r.p.Events[k].Message, "events", k, "message"))
		}
		d := strings.ToLower(detail)
		var text string
		var next []string
		switch {
		case c.State.Reason == "InvalidImageName":
			text = r.msg.Tf("the image name %s of container %s is invalid", c.Image, c.Name)
			next = append(next, r.msg.T("fix the image reference in the workload spec (registry/name:tag or @sha256 digest)"))
		case strings.Contains(d, "not found") || strings.Contains(d, "manifest unknown"):
			text = r.msg.Tf("the registry does not have the image %s of container %s: the tag or the name is likely wrong", c.Image, c.Name)
			next = append(next, r.msg.Tf("check that the tag exists in the registry, e.g. %s", "`docker manifest inspect "+c.Image+"`"))
		case strings.Contains(d, "unauthorized") || strings.Contains(d, "denied") || strings.Contains(d, "authentication required") || strings.Contains(d, "403"):
			text = r.msg.Tf("the registry refused to serve the image %s of container %s: the pull credentials (imagePullSecrets) are likely missing or invalid", c.Image, c.Name)
			next = append(next,
				r.msg.Tf("see which pull secrets the pod uses (names only): %s", r.kubectl("get pod %s -o jsonpath='{.spec.imagePullSecrets}'", r.pod.Name)),
				r.msg.T("confirm that the secret holds valid credentials for that registry (triagem does not read secrets)"))
		case strings.Contains(d, "no such host") || strings.Contains(d, "i/o timeout") || strings.Contains(d, "connection refused") || strings.Contains(d, "tls:") || strings.Contains(d, "dial tcp"):
			text = r.msg.Tf("the node could not reach the registry of the image %s of container %s: likely DNS, proxy or firewall between the nodes and the registry", c.Image, c.Name)
			next = append(next, r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)))
		default:
			text = r.msg.Tf("the image %s of container %s cannot be pulled (%s)", c.Image, c.Name, c.State.Reason)
			next = append(next, r.msg.Tf("see the full pull error: %s", r.kubectl("describe pod %s", r.pod.Name)))
		}
		if dep := r.owner("Deployment"); dep != "" {
			next = append(next, r.msg.Tf("compare with the image of the previous revisions: %s", r.kubectl("rollout history deployment/%s", dep)))
		}
		r.add(evidence.FindingImagePullFailing, c.Name, text, ev, next)
	}
}

func (r *rules) owner(kind string) string {
	for _, o := range r.pod.Owners {
		if o.Kind == kind {
			return o.Name
		}
	}
	return ""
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
		var text string
		var next []string
		if lim := c.Limits["memory"]; lim != "" {
			ev = append(ev, at(lim, "pod", "containers", i, "limits", "memory"))
			text = r.msg.Tf("container %s was killed for using more memory than its limit (%s): the process likely needs more memory than that, or it leaks", c.Name, lim)
			next = append(next,
				r.msg.Tf("compare the current usage with the limit: %s", r.kubectl("top pod %s --containers", r.pod.Name)),
				r.msg.Tf("see what the container did before it was killed: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name)),
				r.msg.T("then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)"))
		} else {
			text = r.msg.Tf("container %s was killed for lack of memory and has no memory limit: the node likely ran out of memory", c.Name)
			if r.pod.NodeName != "" {
				ev = append(ev, at(r.pod.NodeName, "pod", "nodeName"))
				next = append(next, r.msg.Tf("check memory pressure and allocation on the node: %s", "`kubectl describe node "+r.pod.NodeName+"`"))
			}
			next = append(next, r.msg.Tf("see which pods use the most memory: %s", "`kubectl top pods -A --sort-by=memory`"))
		}
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))
		r.explained[c.Name] = true
		r.add(evidence.FindingMemoryLimitExceeded, c.Name, text, ev, next)
	}
}

// --- probes --------------------------------------------------------------

// probeFailing finds the containers with a failing probe of the type (liveness
// or readiness) and the Unhealthy event that shows it. keep filters the candidates.
func (r *rules) probeFailing(probeType, eventPrefix string, keep func(evidence.Container) bool) (k int, cands []int, ev []evidence.Citation) {
	k = r.latestEvent("Unhealthy", eventPrefix+" probe failed", eventPrefix+" probe errored")
	if k < 0 {
		return -1, nil, nil
	}
	e := r.p.Events[k]
	ev = []evidence.Citation{at(e.Message, "events", k, "message"), at(itoa(e.Count), "events", k, "count")}
	for i, c := range r.pod.Containers {
		for j, p := range c.Probes {
			if p.Type == probeType && keep(c) {
				cands = append(cands, i)
				ev = append(ev, at(p.Action, "pod", "containers", i, "probes", j, "action"))
			}
		}
	}
	return k, cands, ev
}

// probeSummary joins the names and probe actions of the candidates.
func (r *rules) probeSummary(cands []int, probeType string) (names, actions string, first string) {
	var ns, as []string
	for _, i := range cands {
		c := r.pod.Containers[i]
		ns = append(ns, c.Name)
		for _, p := range c.Probes {
			if p.Type == probeType {
				as = append(as, p.Action)
			}
		}
	}
	return strings.Join(ns, ", "), strings.Join(as, "; "), ns[0]
}

func probeMessage(m, prefix string) string {
	m = strings.TrimPrefix(m, prefix+" probe failed: ")
	m = strings.TrimPrefix(m, prefix+" probe errored: ")
	return clip(m)
}

func (r *rules) livenessProbeFailing() {
	k, cands, ev := r.probeFailing("liveness", "Liveness", func(c evidence.Container) bool { return c.RestartCount > 0 })
	if len(cands) == 0 {
		return
	}
	for _, i := range cands {
		c := r.pod.Containers[i]
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))
		r.explained[c.Name] = true
	}
	names, actions, first := r.probeSummary(cands, "liveness")
	container := ""
	if len(cands) == 1 {
		container = first
	}
	text := r.msg.Tf("the kubelet restarts container %s because its liveness probe fails (%s): the probe (%s) likely does not match what the app serves, or the app does not answer in time",
		names, probeMessage(r.p.Events[k].Message, "Liveness"), actions)
	r.add(evidence.FindingLivenessProbeFailing, container, text, ev, []string{
		r.msg.Tf("see the probe settings and the recent events: %s", r.kubectl("describe pod %s", r.pod.Name)),
		r.msg.Tf("see what the app logged before the restart: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, first)),
		r.msg.T("check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time"),
	})
}

func (r *rules) readinessProbeFailing() {
	k, cands, ev := r.probeFailing("readiness", "Readiness", func(c evidence.Container) bool { return !c.Ready })
	if len(cands) == 0 {
		return
	}
	for i, c := range r.pod.Conditions {
		if c.Type == "Ready" && c.Status == "False" {
			ev = append(ev, at(c.Status, "pod", "conditions", i, "status"))
		}
	}
	for _, i := range cands {
		ev = append(ev, at("false", "pod", "containers", i, "ready"))
	}
	names, actions, first := r.probeSummary(cands, "readiness")
	container := ""
	if len(cands) == 1 {
		container = first
	}
	text := r.msg.Tf("container %s is not ready because its readiness probe fails (%s), so the pod gets no traffic from its Services: the probe (%s) likely checks a state the app has not reached, or the wrong port or path",
		names, probeMessage(r.p.Events[k].Message, "Readiness"), actions)
	r.add(evidence.FindingReadinessProbeFailing, container, text, ev, []string{
		r.msg.Tf("see the probe settings and the recent events: %s", r.kubectl("describe pod %s", r.pod.Name)),
		r.msg.Tf("see what the container is logging: %s", r.kubectl("logs %s -c %s", r.pod.Name, first)),
		r.msg.Tf("check that the pod is out of its Services' endpoints: %s", r.kubectl("get endpointslices -o wide")),
	})
}

// --- ContainerCrashing -----------------------------------------------------

var kubeletTimestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T[\d:.]+Z `)

func (r *rules) containerCrashing() {
	for i, c := range r.pod.Containers {
		t := c.LastTermination
		if r.explained[c.Name] || t == nil || t.ExitCode == 0 || t.Reason == "OOMKilled" ||
			c.State.Type != "waiting" || c.State.Reason != "CrashLoopBackOff" {
			continue
		}
		ev := []evidence.Citation{
			at(c.State.Reason, "pod", "containers", i, "state", "reason"),
			at(itoa(t.ExitCode), "pod", "containers", i, "lastTermination", "exitCode"),
		}
		if t.Reason != "" {
			ev = append(ev, at(t.Reason, "pod", "containers", i, "lastTermination", "reason"))
		}
		ev = append(ev, at(itoa(c.RestartCount), "pod", "containers", i, "restartCount"))

		file := "logs/" + c.Name + ".previous.log"
		line, n := r.lastErrorLine(file)
		if n > 0 {
			ev = append(ev, evidence.Citation{File: evidence.RawDir + "/" + file, Path: "L" + strconv.Itoa(n), Value: clip(line)})
		}
		var text string
		switch {
		case t.ExitCode == 126:
			text = r.msg.Tf("container %s exits with code %d and is restarted in a loop: its command is not executable", c.Name, t.ExitCode)
		case t.ExitCode == 127:
			text = r.msg.Tf("container %s exits with code %d and is restarted in a loop: its command was not found in the image", c.Name, t.ExitCode)
		case n > 0:
			text = r.msg.Tf("container %s exits on its own with code %d and is restarted in a loop; the last error line of the previous run is: %s",
				c.Name, t.ExitCode, clip(kubeletTimestamp.ReplaceAllString(line, "")))
		default:
			text = r.msg.Tf("container %s exits on its own with code %d and is restarted in a loop; the previous run logged no error line, so look at its configuration and dependencies", c.Name, t.ExitCode)
		}
		next := []string{r.msg.Tf("read the whole log of the previous run: %s", r.kubectl("logs %s -c %s --previous", r.pod.Name, c.Name))}
		if len(c.Env) > 0 {
			next = append(next, r.msg.Tf("check the configuration the app expects: the pod's evidence.json lists %d environment variable(s) of the container (names and sources, values redacted) under %s",
				len(c.Env), "`"+pointer("pod", "containers", i, "env")+"`"))
		}
		next = append(next, r.msg.Tf("see the command, arguments and recent events: %s", r.kubectl("describe pod %s", r.pod.Name)))
		r.add(evidence.FindingContainerCrashing, c.Name, text, ev, next)
	}
}

// lastErrorLine returns the last line with an error pattern in a raw text file
// of the package and its line number (1-based); 0 if there is none.
func (r *rules) lastErrorLine(name string) (string, int) {
	for _, f := range r.p.Files {
		if f.Name != name {
			continue
		}
		lines := strings.Split(strings.TrimRight(string(f.Content), "\n"), "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			if IsErrorLine(lines[i]) {
				return lines[i], i + 1
			}
		}
	}
	return "", 0
}
