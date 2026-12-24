package collect

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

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
	if te.NotFound {
		return msg.T("triagem collects pods, Deployments and nodes; for a StatefulSet, DaemonSet, Job or CronJob, pass the name of one of its pods")
	}
	return ""
}

// NodeHint is the command that collects a node, for a name that is no pod and no
// Deployment ("" for other errors): an alert about a node only has its name. It is
// apart from TargetHint because the Rancher extension, which uses that one, has no
// terminal and tries the node by itself.
func NodeHint(err error, msg i18n.Printer) string {
	var te *TargetError
	if !errors.As(err, &te) || !te.NotFound || te.Prefix != "" || strings.Contains(te.Input, "/") {
		return ""
	}
	return msg.Tf("for a node, use: triagem node %s", strings.TrimSpace(te.Input))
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
	ns, name := strings.TrimSpace(req.Namespace), strings.TrimSpace(req.Input)
	res := &evidence.Resolution{Input: req.Input}
	step := func(text string) { res.Steps = append(res.Steps, text) }
	prefix := "" // the namespace written in the target, for the not-found hint
	if kind, n, ok := KubectlType(name); ok {
		if req.Kind != KindAuto && req.Kind != kind {
			return nil, fmt.Errorf(c.Msg.T("conflicting type: the target %q is not a %s"), name, typeNames[req.Kind])
		}
		step(c.Msg.Tf("%q read as kubectl's <type>/<name>", name))
		if kind == KindNode {
			p, err := c.CollectNode(ctx, n)
			if err != nil {
				return nil, err
			}
			res.Resolved = "Node " + n
			p.Resolution = res
			return p, nil
		}
		req.Kind, name = kind, n
	} else if a, b, ok := strings.Cut(name, "/"); ok {
		if ns != "" && ns != a {
			return nil, &TargetError{Input: req.Input, Prefix: a,
				msg: fmt.Sprintf(c.Msg.T("conflicting namespace: %q in the target and %q in --namespace"), a, ns)}
		}
		ns, name, prefix = a, b, a
	}
	if name == "" {
		return nil, &TargetError{Input: req.Input, Empty: true, msg: c.Msg.T("empty target")}
	}
	notFound := func(ns string) error {
		return &TargetError{Input: req.Input, Prefix: prefix, NotFound: true,
			msg: fmt.Sprintf(c.Msg.T("target %q not found in namespace %s (%s)"), req.Input, ns, strings.Join(res.Steps, "; "))}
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
		p, ok, err := c.resolveIn(ctx, found, name, req, res, step)
		if err == nil && !ok {
			err = notFound(found)
		}
		return p, err
	}

	switch {
	case ns != "":
		p, ok, err := c.resolveIn(ctx, ns, name, req, res, step)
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
// an error, when none of the candidates exists there.
func (c *Collector) resolveIn(ctx context.Context, ns, name string, req Request, res *evidence.Resolution,
	step func(string)) (*evidence.Package, bool, error) {
	p, ok, err := c.resolveExact(ctx, ns, name, req, res, step)
	if err != nil || ok || req.Kind == KindDeploy {
		return p, ok, err
	}
	return c.resolveDerived(ctx, ns, name, nil, req, res, step)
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
		switch {
		case err != nil:
		case unsearched != nil:
			p.Gap(evidence.GapPodGone, c.Msg.Tf("pod %s is not in namespace %s, from the context, and may exist in another namespace: they could not be searched (%v); collected Deployment %s, derived from the name", name, ns, unsearched, dep))
		default:
			p.Gap(evidence.GapPodGone, c.Msg.Tf("pod %s/%s no longer exists in the cluster; collected Deployment %s, derived from the name", ns, name, dep))
			p.Gap(evidence.GapLogsLostWithPod, c.Msg.Tf("logs of pod %s were lost when the pod was removed", name))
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

// findNamespace searches all namespaces for the name (pods, deployments and,
// for a replaced pod name, the derived deployment). Ambiguity is an error.
func (c *Collector) findNamespace(ctx context.Context, name, kind string) (string, error) {
	candidates := map[string][]string{} // namespace -> descriptions
	byName := func(n string) metav1.ListOptions {
		return metav1.ListOptions{FieldSelector: fields.OneTermEqualSelector("metadata.name", n).String()}
	}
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
	if len(candidates) == 0 { // only derived ones from here on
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

	switch len(candidates) {
	case 0:
		return "", &TargetError{Input: name, NotFound: true, msg: fmt.Sprintf(c.Msg.T("%q not found as a pod or deployment in any namespace (check the context)"), name)}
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
