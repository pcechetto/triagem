package collect

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/types"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
)

const (
	KindAuto   = "auto"
	KindPod    = "pod"
	KindDeploy = "deploy"
	// KindNode only comes from kubectl's node/<name> form: a Request takes auto,
	// pod or deploy.
	KindNode = "node"
)

// kubectlTypes are the names kubectl accepts in its <type>/<name> form for the
// objects triagem collects.
var kubectlTypes = map[string]string{
	"po": KindPod, "pod": KindPod, "pods": KindPod,
	"deploy": KindDeploy, "deployment": KindDeploy, "deployments": KindDeploy,
	"deployment.apps": KindDeploy, "deployments.apps": KindDeploy,
	"no": KindNode, "node": KindNode, "nodes": KindNode,
}

// typeNames name the kinds in messages.
var typeNames = map[string]string{KindPod: "pod", KindDeploy: "deployment", KindNode: "node"}

// otherTypes are kubectl names of workloads triagem does not collect. Only used
// to explain a target such as statefulset/db, read as namespace statefulset,
// when it is not found.
var otherTypes = map[string]string{}

func init() {
	for kind, names := range map[string][]string{
		"StatefulSet": {"sts", "statefulset", "statefulsets", "statefulset.apps", "statefulsets.apps"},
		"DaemonSet":   {"ds", "daemonset", "daemonsets", "daemonset.apps", "daemonsets.apps"},
		"ReplicaSet":  {"rs", "replicaset", "replicasets", "replicaset.apps", "replicasets.apps"},
		"Job":         {"job", "jobs", "job.batch", "jobs.batch"},
		"CronJob":     {"cj", "cronjob", "cronjobs", "cronjob.batch", "cronjobs.batch"},
	} {
		for _, n := range names {
			otherTypes[n] = kind
		}
	}
}

// KubectlType reads kubectl's <type>/<name> form: pod/api-7c9f8d6b5-x2k4q,
// deploy/api, deployment.apps/api, node/worker-1. ok is false when the part
// before the slash is not one of these types: as in an alert, it is then the
// namespace. A namespace with one of these names is reached with -n.
func KubectlType(target string) (kind, name string, ok bool) {
	t, n, found := strings.Cut(strings.TrimSpace(target), "/")
	kind, ok = kubectlTypes[strings.ToLower(t)]
	if !found || !ok || n == "" {
		return "", "", false
	}
	return kind, n, true
}

// TargetError is a target that was not found, whose namespace conflicts with -n, or
// that needs a namespace. Prefix is the part before the slash, when the target had one.
type TargetError struct {
	msg, Input, Prefix string
	NotFound           bool
	Empty              bool     // no name, such as shop/
	SearchDenied       bool     // no namespace given, and the credential cannot search all of them
	Deployments        []string // the Deployments whose pods may have this name, which Kubernetes cut
	Candidates         []string // the objects with this name, when more than one namespace has it
	Found              []Found  // what the cluster has with this name, of another type or in another namespace
}

// Found is an object that the person may have meant.
type Found struct {
	Kind, Namespace, Name string // Kind: KindPod or KindDeploy
	Derived               bool   // a Deployment that may have created the pod or the ReplicaSet of the target
}

func (f Found) text(msg i18n.Printer) string {
	label := "Pod"
	if f.Kind == KindDeploy {
		label = "Deployment"
		if f.Derived {
			label = msg.T("derived Deployment")
		}
	}
	return label + " " + f.Namespace + "/" + f.Name
}

func (e *TargetError) Error() string { return e.msg }

// TargetHint is the next step after a TargetError ("" for other errors): a
// StatefulSet, DaemonSet or Job is reached through one of its pods.
func TargetHint(err error, msg i18n.Printer) string {
	var te *TargetError
	if !errors.As(err, &te) {
		return ""
	}
	if kind, ok := otherTypes[strings.ToLower(te.Prefix)]; ok {
		return msg.Tf("%q was read as <namespace>/<name>; triagem collects pods, Deployments and nodes, not a %s: pass the name of one of its pods", te.Input, kind)
	}
	if len(te.Found) > 0 {
		var all []string
		for _, f := range te.Found {
			all = append(all, f.text(msg))
		}
		return msg.Tf("not collected, but the cluster has: %s", strings.Join(all, ", "))
	}
	if te.NotFound {
		return msg.T("triagem collects pods, Deployments and nodes; for a StatefulSet, DaemonSet, Job or CronJob, pass the name of one of its pods")
	}
	return ""
}

// NodeHint is the command that collects a node, for a name that is no pod and no
// Deployment ("" for other errors): an alert about a node only has its name. It is
// apart from TargetHint because the Rancher extension, which uses that one, has no
// terminal and tries the node by itself. flags: the ones that choose the cluster, to
// repeat in the command; without them it would run in the current context.
func NodeHint(err error, flags string, msg i18n.Printer) string {
	var te *TargetError
	if !errors.As(err, &te) || !te.NotFound || te.Prefix != "" || len(te.Found) > 0 || strings.ContainsAny(te.Input, "/:_") {
		return ""
	}
	return msg.Tf("for a node, use: triagem node %s", CleanName(te.Input)+flags)
}

// FoundHint has the commands that collect what the cluster has with the name of the
// target ("" for other errors). Like NodeHint, only for the terminal.
func FoundHint(err error, flags string, msg i18n.Printer) string {
	var te *TargetError
	if !errors.As(err, &te) || len(te.Found) == 0 {
		return ""
	}
	var cmds []string
	for _, f := range te.Found[:min(len(te.Found), 3)] {
		cmds = append(cmds, "triagem "+f.Kind+" "+f.Namespace+"/"+f.Name+flags)
	}
	return msg.Tf("to collect it, use: %s", strings.Join(cmds, msg.T(" or ")))
}

// CleanName takes out of a name what comes with it when it is copied from an alert, a
// log or a sentence. No name in Kubernetes has a quote, an upper case letter or ends in
// punctuation.
func CleanName(s string) string {
	clean := strings.ToLower(strings.Trim(s, " \t\r\n\"'`“”‘’,;:.()[]<>"))
	if clean == "" { // only punctuation: a name that was not found, and not a missing one
		return strings.TrimSpace(s)
	}
	return clean
}

// How the kubelet writes a pod in its messages: <pod>_<namespace>(<uid>).
var kubeletPod = regexp.MustCompile(`^([a-z0-9.-]+)_([a-z0-9-]+)(?:\([0-9a-f-]*)?$`)

// target is what the person wrote, in parts; kind and ns may be empty.
type target struct{ kind, ns, name string }

// parseTarget reads <name>, <namespace>/<name>, <type>/<name>, the two together, in any
// order of the first two parts, <namespace>:<name> and the form of the kubelet. ok is
// false when it is none of them.
func parseTarget(input string) (t target, ok bool) {
	trimmed := strings.TrimSpace(input)
	if strings.HasSuffix(trimmed, "/") { // shop/: the name is missing, and shop is not it
		return target{ns: CleanName(strings.TrimSuffix(trimmed, "/"))}, strings.Count(trimmed, "/") == 1
	}
	s := CleanName(input)
	if m := kubeletPod.FindStringSubmatch(s); m != nil {
		return target{kind: KindPod, ns: m[2], name: m[1]}, true
	}
	if !strings.Contains(s, "/") {
		s = strings.ReplaceAll(s, ":", "/")
	}
	parts := strings.Split(s, "/")
	switch len(parts) {
	case 1:
		return target{name: s}, true
	case 2:
		if kind, name, ok := KubectlType(s); ok {
			return target{kind: kind, name: name}, true
		}
		return target{ns: parts[0], name: parts[1]}, true
	case 3:
		if kind := kubectlTypes[parts[0]]; kind != "" && parts[1] != "" {
			return target{kind: kind, ns: parts[1], name: parts[2]}, true
		}
		if kind := kubectlTypes[parts[1]]; kind != "" && parts[0] != "" {
			return target{kind: kind, ns: parts[0], name: parts[2]}, true
		}
	}
	return target{}, false
}

// Request describes the target as it comes from the alert: "ns/pod", "pod", "ns/deployment" or "deployment".
type Request struct {
	Input     string
	Namespace string // optional; takes precedence over the context namespace and the search across all
	// ContextNamespace is the namespace stored in the kubeconfig context, if any.
	// Used when the target comes without a namespace; if the target is not there, all are searched.
	ContextNamespace string
	Kind             string // auto, pod or deploy
	MaxPods          int
}

// Deployment pod: <deployment>-<pod-template-hash>-<5-char suffix>. The hash
// identifies the ReplicaSet, so it changes on every rollout. Both only have the
// characters Kubernetes draws from (k8s.io/apimachinery/pkg/util/rand: no vowels,
// 0, 1 or 3); accepting any letter would take backup-postgres-x2k4q, a pod of the
// Job backup-postgres, for a pod of a Deployment called backup.
var deploymentPodPattern = regexp.MustCompile(`^(.+)-[bcdfghjklmnpqrstvwxz2456789]{6,10}-[bcdfghjklmnpqrstvwxz2456789]{5}$`)

// The hash of deploymentPodPattern, with only digits.
var digitsPodPattern = regexp.MustCompile(`^.+-[2456789]{6,10}-[bcdfghjklmnpqrstvwxz2456789]{5}$`)

// DeploymentFromPod derives the Deployment name from a pod name, if it matches the pattern.
func DeploymentFromPod(name string) (string, bool) {
	m := deploymentPodPattern.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// DigitsOwner returns the name without the random suffix of a pod whose hash has only
// digits. It is the ReplicaSet of a Deployment or, much more often, the Job of a CronJob:
// the name of that Job ends in the minutes since the epoch, whose digits may all be ones
// that a hash has.
func DigitsOwner(name string) (string, bool) {
	if !digitsPodPattern.MatchString(name) {
		return "", false
	}
	return name[:strings.LastIndex(name, "-")], true
}

// The API server keeps at most 58 characters of a generateName and adds 5
// random ones (k8s.io/apiserver/pkg/storage/names). The pods of a ReplicaSet
// whose name has 58 characters or more get exactly 63, and lose the
// -<hash>- separator: the pattern above no longer finds the Deployment.
const generatedNameBase = 58

var (
	generatedSuffix = regexp.MustCompile(`^[bcdfghjklmnpqrstvwxz2456789]{5}$`)
	partialHash     = regexp.MustCompile(`^[bcdfghjklmnpqrstvwxz2456789]{0,10}$`)
)

// TruncatedPodBase returns the 58 characters a pod name kept from the name of
// its ReplicaSet, when the API server cut it: a 63-character name that ends
// in the 5 random characters. The pods of one ReplicaSet share it.
func TruncatedPodBase(name string) (string, bool) {
	if len(name) != generatedNameBase+5 || !generatedSuffix.MatchString(name[generatedNameBase:]) {
		return "", false
	}
	return name[:generatedNameBase], true
}

// ownsTruncated tells whether the pods of Deployment dep get names that start
// with base: its ReplicaSet, <dep>-<hash>, cut to 58 characters.
func ownsTruncated(dep, base string) bool {
	if len(dep) >= len(base) {
		return strings.HasPrefix(dep, base)
	}
	hash, ok := strings.CutPrefix(base, dep+"-")
	return ok && partialHash.MatchString(hash)
}

// deploymentsOwning lists the Deployments in ns (all, if empty) whose pods get
// names that start with base, sorted.
func (c *Collector) deploymentsOwning(ctx context.Context, ns, base string) ([]types.NamespacedName, error) {
	var out []types.NamespacedName
	opts := metav1.ListOptions{Limit: 500}
	for {
		list, err := c.CS.AppsV1().Deployments(ns).List(ctx, opts)
		if err != nil {
			return nil, fmt.Errorf(c.Msg.T("listing deployments: %w"), err)
		}
		for _, d := range list.Items {
			if ownsTruncated(d.Name, base) {
				out = append(out, types.NamespacedName{Namespace: d.Namespace, Name: d.Name})
			}
		}
		if list.Continue == "" {
			break
		}
		opts.Continue = list.Continue
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out, nil
}

// Collect resolves the target and collects. Namespace, in order: the target's
// (ns/name), the one from --namespace, the context's and, finally, a search across
// all namespaces. With the context namespace, a target that is not there is also
// searched in all. In each namespace, the order is: existing pod, existing
// deployment, deployment derived from the name of a pod that no longer exists. The
// derived one is a guess, and nobody wrote the namespace of the context for this
// target: there, it is only used if the search in all namespaces fails.
func (c *Collector) Collect(ctx context.Context, req Request) (*evidence.Package, error) {
	if req.Kind == "" {
		req.Kind = KindAuto
	}
	if req.Kind != KindAuto && req.Kind != KindPod && req.Kind != KindDeploy {
		return nil, fmt.Errorf(c.Msg.T("invalid type %q (use auto, pod or deploy)"), req.Kind)
	}
	ns := strings.TrimSpace(req.Namespace)
	res := &evidence.Resolution{Input: req.Input}
	step := func(text string) { res.Steps = append(res.Steps, text) }
	t, ok := parseTarget(req.Input)
	if parts := strings.Split(CleanName(req.Input), "/"); !ok && len(parts) == 3 {
		for _, typ := range parts[:2] { // <namespace>/statefulset/<name>, or the type first
			if kind := otherTypes[typ]; kind != "" {
				return nil, &TargetError{Input: req.Input,
					msg: c.Msg.Tf("cannot collect %q: triagem collects pods, Deployments and nodes, not a %s; pass the name of one of its pods", req.Input, kind)}
			}
		}
	}
	if !ok {
		return nil, &TargetError{Input: req.Input,
			msg: c.Msg.Tf("cannot read the target %q: write it as <namespace>/<name>, or as pod/<name>, deploy/<name> or node/<name>, with the namespace in -n", req.Input)}
	}
	name, prefix := t.name, t.ns // prefix: the namespace written in the target, for the not-found hint
	if t.kind != "" {
		if req.Kind != KindAuto && req.Kind != t.kind {
			return nil, fmt.Errorf(c.Msg.T("conflicting type: the target %q is not a %s"), req.Input, typeNames[req.Kind])
		}
		if kind, _, ok := KubectlType(strings.TrimSpace(req.Input)); ok && kind == t.kind && t.ns == "" {
			step(c.Msg.Tf("%q read as kubectl's <type>/<name>", strings.TrimSpace(req.Input)))
		} else {
			step(c.Msg.Tf("%q read as %s", req.Input, strings.TrimSpace(typeNames[t.kind]+" "+strings.TrimPrefix(t.ns+"/"+name, "/"))))
		}
		if t.kind == KindNode {
			p, err := c.CollectNode(ctx, name)
			if err != nil {
				return nil, err
			}
			res.Resolved = "Node " + name
			p.Resolution = res
			return p, nil
		}
		req.Kind = t.kind
	} else if plain := strings.TrimPrefix(t.ns+"/"+name, "/"); name != "" && plain != strings.TrimSpace(req.Input) {
		step(c.Msg.Tf("%q read as %s", req.Input, plain))
	}
	if t.ns != "" {
		if ns != "" && ns != t.ns {
			return nil, &TargetError{Input: req.Input, Prefix: prefix,
				msg: fmt.Sprintf(c.Msg.T("conflicting namespace: %q in the target and %q in --namespace"), t.ns, ns)}
		}
		ns = t.ns
	}
	if name == "" {
		return nil, &TargetError{Input: req.Input, Empty: true, msg: c.Msg.T("empty target")}
	}
	notFound := func(ns string) error {
		te := &TargetError{Input: req.Input, Prefix: prefix, NotFound: true, Found: c.namesakes(ctx, ns, name)}
		if _, err := c.CS.CoreV1().Namespaces().Get(ctx, ns, metav1.GetOptions{}); len(te.Found) == 0 && apierrors.IsNotFound(err) {
			step(c.Msg.Tf("the cluster has no namespace %s", ns))
		}
		te.msg = fmt.Sprintf(c.Msg.T("target %q not found in namespace %s (%s)"), req.Input, ns, strings.Join(res.Steps, "; "))
		return te
	}
	contextNS := strings.TrimSpace(req.ContextNamespace)

	searchAll := func() (*evidence.Package, error) {
		found, err := c.findNamespace(ctx, name, req.Kind)
		if err != nil {
			if contextNS != "" {
				// Only when the search itself failed: a name that was not found, or that
				// more than one namespace has, is an answer.
				if te := (*TargetError)(nil); req.Kind != KindDeploy && (!errors.As(err, &te) || te.SearchDenied) {
					p, ok, derr := c.resolveDerived(ctx, contextNS, name, err, req, res, step)
					if derr != nil || ok {
						return p, derr
					}
				}
				return nil, fmt.Errorf(c.Msg.T("%w; the context points to namespace %s"), err, contextNS)
			}
			return nil, err
		}
		step(c.Msg.Tf("namespace %s found by searching for %q in all namespaces", found, name))
		p, ok, err := c.resolveIn(ctx, found, name, true, req, res, step)
		if err == nil && !ok {
			err = notFound(found)
		}
		return p, err
	}

	switch {
	case ns != "":
		p, ok, err := c.resolveIn(ctx, ns, name, false, req, res, step)
		if err == nil && !ok {
			err = notFound(ns)
		}
		return p, err
	case contextNS != "":
		step(c.Msg.Tf("namespace %s from the context", contextNS))
		p, ok, err := c.resolveExact(ctx, contextNS, name, req, res, step)
		if err != nil || ok {
			return p, err
		}
		step(c.Msg.Tf("not found in namespace %s from the context; searching all namespaces", contextNS))
		return searchAll()
	default:
		return searchAll()
	}
}

// resolved completes a package with how its target was found.
func resolved(p *evidence.Package, err error, res *evidence.Resolution, as string) (*evidence.Package, bool, error) {
	if err != nil {
		return nil, true, err
	}
	res.Resolved = as
	p.Resolution = res
	return p, true, nil
}

// resolveIn tries the target in one namespace. It returns found=false, without
// an error, when none of the candidates exists there. searched: the name was already
// searched in all namespaces. When it was not, the namespace came written, and may be
// the wrong one: a pod that is alive in another is not one that was removed.
func (c *Collector) resolveIn(ctx context.Context, ns, name string, searched bool, req Request, res *evidence.Resolution,
	step func(string)) (*evidence.Package, bool, error) {
	p, ok, err := c.resolveExact(ctx, ns, name, req, res, step)
	if err != nil || ok || req.Kind == KindDeploy {
		return p, ok, err
	}
	var unsearched error
	if _, derivable := podOwner(name); derivable && !searched {
		list, err := c.CS.CoreV1().Pods(metav1.NamespaceAll).List(ctx, byName(name))
		switch {
		case apierrors.IsForbidden(err) && !refusedByRancher(err):
			unsearched = errors.New(c.Msg.T("no permission to list pods at the cluster scope"))
		case err != nil:
			unsearched = err
		default:
			for _, pod := range list.Items {
				if pod.Name == name && pod.Namespace != ns {
					step(c.Msg.Tf("Pod %s/%s exists", pod.Namespace, name))
					return nil, false, nil
				}
			}
		}
	}
	return c.resolveDerived(ctx, ns, name, unsearched, req, res, step)
}

func byName(n string) metav1.ListOptions {
	return metav1.ListOptions{FieldSelector: fields.OneTermEqualSelector("metadata.name", n).String()}
}

// podOwner is the name of the ReplicaSet in the name of a pod of a Deployment, or the
// part of it that Kubernetes kept (TruncatedPodBase).
func podOwner(name string) (string, bool) {
	if base, ok := TruncatedPodBase(name); ok {
		return base, true
	}
	if _, ok := DeploymentFromPod(name); !ok {
		return "", false
	}
	return name[:strings.LastIndex(name, "-")], true
}

// The name of a ReplicaSet of a Deployment: <deployment>-<pod-template-hash>.
var replicaSetPattern = regexp.MustCompile(`^(.+)-([bcdfghjklmnpqrstvwxz2456789]{6,10})$`)

// namesakes is what the cluster has with the name of a target that was not found: a pod
// or a Deployment, of the type that was not asked for or in another namespace, and, with
// neither, the Deployments that may have created it. It only helps the message, so what
// cannot be read is left out; without access to all namespaces, it looks in ns.
func (c *Collector) namesakes(ctx context.Context, ns, name string) []Found {
	var out []Found
	pods, err := c.CS.CoreV1().Pods(metav1.NamespaceAll).List(ctx, byName(name))
	if err != nil && ns != "" {
		pods, err = c.CS.CoreV1().Pods(ns).List(ctx, byName(name))
	}
	if err == nil {
		for _, p := range pods.Items {
			if p.Name == name {
				out = append(out, Found{Kind: KindPod, Namespace: p.Namespace, Name: name})
			}
		}
	}
	deployments := func(name string, derived bool) {
		list, err := c.CS.AppsV1().Deployments(metav1.NamespaceAll).List(ctx, byName(name))
		if err != nil && ns != "" {
			list, err = c.CS.AppsV1().Deployments(ns).List(ctx, byName(name))
		}
		if err != nil {
			return
		}
		for _, d := range list.Items {
			if d.Name == name {
				out = append(out, Found{Kind: KindDeploy, Namespace: d.Namespace, Name: name, Derived: derived})
			}
		}
	}
	deployments(name, false)
	if len(out) > 0 {
		return out
	}
	// A hash of only digits is, much more often, the one of a Job (DigitsOwner).
	if dep, ok := DeploymentFromPod(name); ok {
		if _, digits := DigitsOwner(name); !digits {
			deployments(dep, true)
		}
	} else if m := replicaSetPattern.FindStringSubmatch(name); m != nil && strings.Trim(m[2], "0123456789") != "" {
		deployments(m[1], true)
	}
	return out
}

// resolveExact tries the pod and the Deployment with this name.
func (c *Collector) resolveExact(ctx context.Context, ns, name string, req Request, res *evidence.Resolution,
	step func(string)) (*evidence.Package, bool, error) {
	rd := reads{} // of the Deployment; the pod is read again, as it may be gone by then
	if req.Kind != KindDeploy {
		_, err := c.CS.CoreV1().Pods(ns).Get(ctx, name, metav1.GetOptions{})
		switch {
		case err == nil:
			step(c.Msg.Tf("Pod %s/%s exists", ns, name))
			if req.Kind == KindAuto { // a Deployment with the same name would be left out unseen
				if _, err := c.CS.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{}); err == nil {
					res.NotCollected = append(res.NotCollected, "Deployment "+ns+"/"+name)
					step(c.Msg.Tf("Deployment %s/%s also exists and was not collected: the pod comes first; for the Deployment, use deploy/%s or --type deploy", ns, name, name))
				}
			}
			p, err := c.CollectPod(ctx, ns, name)
			if te := (*TargetError)(nil); !errors.As(err, &te) || !te.NotFound {
				return resolved(p, err, res, "Pod "+ns+"/"+name)
			}
			step(c.Msg.Tf("Pod %s/%s was removed before it was collected", ns, name))
			res.NotCollected = nil // the Deployment with the same name is next
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf(c.Msg.T("reading pod %s/%s: %w"), ns, name, err)
		default:
			step(c.Msg.Tf("Pod %s/%s does not exist", ns, name))
		}
	}

	if req.Kind != KindPod {
		_, err := c.readDeployment(ctx, rd, ns, name)
		switch {
		case err == nil:
			step(c.Msg.Tf("Deployment %s/%s exists", ns, name))
			p, err := c.collectDeployment(ctx, ns, name, req.MaxPods, "", rd)
			return resolved(p, err, res, "Deployment "+ns+"/"+name)
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf(c.Msg.T("reading deployment %s/%s: %w"), ns, name, err)
		}
		step(c.Msg.Tf("Deployment %s/%s does not exist", ns, name))
	}

	return nil, false, nil
}

// resolveDerived tries the Deployment derived from the name of a pod that is not in ns.
// unsearched: why the other namespaces, where the pod may be, were not searched.
func (c *Collector) resolveDerived(ctx context.Context, ns, name string, unsearched error, req Request, res *evidence.Resolution,
	step func(string)) (*evidence.Package, bool, error) {
	rd := reads{}
	derived := func(dep string) (*evidence.Package, bool, error) {
		p, err := c.collectDeployment(ctx, ns, dep, req.MaxPods, name, rd)
		if err != nil {
			return nil, true, err
		}
		// The ReplicaSet in the name of the pod is the proof that it was of this Deployment.
		// The hash comes from the template of the pod, so the same app has another one in
		// another cluster. Its absence is a sign and not a proof: old ReplicaSets are removed.
		owned, rsErr := c.replicaSetOf(ctx, ns, name)
		switch {
		case owned:
			p.Gap(evidence.GapPodGone, c.Msg.Tf("pod %s/%s no longer exists in the cluster; collected Deployment %s, derived from the name", ns, name, dep))
			p.Gap(evidence.GapLogsLostWithPod, c.Msg.Tf("logs of pod %s were lost when the pod was removed", name))
		case unsearched != nil:
			p.Gap(evidence.GapPodGone, c.Msg.Tf("pod %s is not in namespace %s and may exist in another namespace: they could not be searched (%v); collected Deployment %s, derived from the name", name, ns, unsearched, dep))
		case rsErr != nil:
			p.Gap(evidence.GapPodGone, c.Msg.Tf("pod %s is not in this cluster, and it is not known whether it was of namespace %s, as its ReplicaSet could not be read (%v); collected Deployment %s, derived from the name", name, ns, rsErr, dep))
		default:
			p.Gap(evidence.GapPodGone, c.Msg.Tf("pod %s is not in this cluster, and no ReplicaSet of namespace %s has the hash in its name: the pod may be of another cluster or namespace, or of an old revision whose ReplicaSet was removed (revisionHistoryLimit); check the context; collected Deployment %s, derived from the name", name, ns, dep))
		}
		return resolved(p, err, res, c.Msg.Tf("Deployment %s/%s (derived from pod %s)", ns, dep, name))
	}
	if rs, ok := DigitsOwner(name); ok {
		_, err := c.CS.AppsV1().ReplicaSets(ns).Get(ctx, rs, metav1.GetOptions{})
		switch {
		case apierrors.IsNotFound(err):
			step(c.Msg.Tf("ReplicaSet %s/%s does not exist, so the name may be the one of a pod of a CronJob", ns, rs))
			return nil, false, nil
		case err != nil:
			return nil, false, fmt.Errorf(c.Msg.T("reading ReplicaSet %s/%s: %w"), ns, rs, err)
		}
	}
	if dep, ok := DeploymentFromPod(name); ok {
		_, err := c.readDeployment(ctx, rd, ns, dep)
		switch {
		case err == nil:
			step(c.Msg.Tf("name matches <deployment>-<hash>-<suffix>; derived Deployment %s/%s exists", ns, dep))
			return derived(dep)
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf(c.Msg.T("reading deployment %s/%s: %w"), ns, dep, err)
		}
		step(c.Msg.Tf("derived Deployment %s/%s does not exist", ns, dep))
	}
	if base, ok := TruncatedPodBase(name); ok {
		deps, err := c.deploymentsOwning(ctx, ns, base)
		if err != nil {
			return nil, false, err
		}
		switch len(deps) {
		case 0:
			step(c.Msg.Tf("the name has 63 characters, where Kubernetes cuts the ReplicaSet name; no Deployment in %s matches the part kept", ns))
		case 1:
			step(c.Msg.Tf("the name has 63 characters, where Kubernetes cuts the ReplicaSet name; Deployment %s/%s matches the part kept", ns, deps[0].Name))
			return derived(deps[0].Name)
		default:
			var names []string
			for _, d := range deps {
				names = append(names, d.Name)
			}
			return nil, false, &TargetError{Input: req.Input, Deployments: names,
				msg: c.Msg.Tf("pod %q has a name cut by Kubernetes that matches more than one Deployment in %s (%s); pass the Deployment",
					name, ns, strings.Join(names, ", "))}
		}
	}
	return nil, false, nil
}

// replicaSetOf tells whether ns has the ReplicaSet that is in the name of a pod.
func (c *Collector) replicaSetOf(ctx context.Context, ns, pod string) (bool, error) {
	owner, ok := podOwner(pod)
	if !ok {
		return false, nil
	}
	if _, cut := TruncatedPodBase(pod); !cut {
		_, err := c.CS.AppsV1().ReplicaSets(ns).Get(ctx, owner, metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		return err == nil, err
	}
	list, err := c.CS.AppsV1().ReplicaSets(ns).List(ctx, metav1.ListOptions{})
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(list.Items, func(rs appsv1.ReplicaSet) bool { return strings.HasPrefix(rs.Name, owner) }), nil
}

// findNamespace searches all namespaces for the name (pods, deployments and,
// for a replaced pod name, the derived deployment). Ambiguity is an error.
func (c *Collector) findNamespace(ctx context.Context, name, kind string) (string, error) {
	candidates := map[string][]string{} // namespace -> descriptions
	findDeploy := func(n, label string) error {
		list, err := c.CS.AppsV1().Deployments(metav1.NamespaceAll).List(ctx, byName(n))
		if apierrors.IsForbidden(err) && !refusedByRancher(err) {
			return c.searchDenied(name, "deployments")
		}
		if err != nil {
			return fmt.Errorf(c.Msg.T("listing deployments: %w"), err)
		}
		for _, d := range list.Items {
			if d.Name == n {
				candidates[d.Namespace] = append(candidates[d.Namespace], label+" "+d.Namespace+"/"+d.Name)
			}
		}
		return nil
	}

	if kind != KindDeploy {
		list, err := c.CS.CoreV1().Pods(metav1.NamespaceAll).List(ctx, byName(name))
		if apierrors.IsForbidden(err) && !refusedByRancher(err) {
			return "", c.searchDenied(name, "pods")
		}
		if err != nil {
			return "", fmt.Errorf(c.Msg.T("listing pods: %w"), err)
		}
		for _, pod := range list.Items {
			if pod.Name == name {
				candidates[pod.Namespace] = append(candidates[pod.Namespace], "Pod "+pod.Namespace+"/"+pod.Name)
			}
		}
	}
	if kind != KindPod {
		if err := findDeploy(name, "Deployment"); err != nil {
			return "", err
		}
	}
	text := c.Msg.T("%q exists in more than one namespace; use <namespace>/%s or --namespace. Candidates: %s")
	derivedOnly := len(candidates) == 0
	if derivedOnly { // only derived ones from here on
		text = c.Msg.T("%q was not found, and more than one namespace has a Deployment that may have created it; use <namespace>/%s or --namespace. Candidates: %s")
	}
	if len(candidates) == 0 && kind != KindDeploy {
		if dep, ok := DeploymentFromPod(name); ok {
			if err := findDeploy(dep, c.Msg.T("derived Deployment")); err != nil {
				return "", err
			}
		}
	}
	if base, ok := TruncatedPodBase(name); ok && len(candidates) == 0 && kind != KindDeploy {
		deps, err := c.deploymentsOwning(ctx, metav1.NamespaceAll, base)
		if err != nil {
			return "", err
		}
		for _, d := range deps {
			candidates[d.Namespace] = append(candidates[d.Namespace], c.Msg.T("derived Deployment")+" "+d.String())
		}
	}

	// More than one namespace has the Deployment: the ReplicaSet in the name of the pod tells
	// which one had it, unless two have the same hash or one of them cannot be read.
	if derivedOnly && len(candidates) > 1 {
		var owners []string
		for ns := range candidates {
			owned, err := c.replicaSetOf(ctx, ns, name)
			if err != nil {
				owners = nil
				break
			}
			if owned {
				owners = append(owners, ns)
			}
		}
		if len(owners) == 1 {
			return owners[0], nil
		}
	}

	switch len(candidates) {
	case 0:
		text := c.Msg.T("%q not found as a pod or deployment in any namespace (check the context)")
		switch kind {
		case KindPod:
			text = c.Msg.T("%q not found as a pod in any namespace (check the context)")
		case KindDeploy:
			text = c.Msg.T("%q not found as a deployment in any namespace (check the context)")
		}
		return "", &TargetError{Input: name, NotFound: true, Found: c.namesakes(ctx, "", name), msg: fmt.Sprintf(text, name)}
	case 1:
		for ns := range candidates {
			return ns, nil
		}
	}
	var all []string
	for _, ds := range candidates {
		all = append(all, ds...)
	}
	sort.Strings(all)
	return "", &TargetError{Input: name, Candidates: all,
		msg: fmt.Sprintf(text, name, name, strings.Join(all, ", "))}
}

// searchDenied explains a target without a namespace when the credential reads
// only some namespaces: the search needs to list in all of them. The API error
// is left out, so the generic "run triagem doctor" hint is not added.
func (c *Collector) searchDenied(name, resource string) error {
	return &TargetError{Input: name, SearchDenied: true,
		msg: fmt.Sprintf(c.Msg.T("cannot search all namespaces for %q: no permission to list %s at the cluster scope; pass <namespace>/%s or -n <namespace>"), name, resource, name)}
}

// refusedByRancher: Rancher itself refuses every request of a session that ended, or of a
// user that is not a member of the cluster. A namespace would not help, and the hint for the
// credential needs its answer.
func refusedByRancher(err error) bool {
	return strings.Contains(err.Error(), kube.RancherClusterObject)
}
