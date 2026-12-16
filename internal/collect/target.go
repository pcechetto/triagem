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

	"github.com/pcechetto/triagem/internal/evidence"
)

const (
	KindAuto   = "auto"
	KindPod    = "pod"
	KindDeploy = "deploy"
)

// Request descreve o alvo como chega da trigger: "ns/pod", "pod", "ns/deployment" ou "deployment".
type Request struct {
	Input     string
	Namespace string // opcional; prevalece sobre o namespace do contexto e a busca em todos
	// ContextNamespace é o namespace gravado no contexto do kubeconfig, se houver.
	// Usado quando o alvo vem sem namespace; se o alvo não estiver lá, busca em todos.
	ContextNamespace string
	Kind             string // auto, pod ou deploy
	MaxPods          int
}

// Pod de Deployment: <deployment>-<pod-template-hash>-<sufixo de 5>. O hash
// identifica o ReplicaSet, por isso muda a cada rollout.
var deploymentPodPattern = regexp.MustCompile(`^(.+)-[a-z0-9]{6,10}-[a-z0-9]{5}$`)

// DeploymentFromPod deriva o nome do Deployment a partir do nome de um pod, se casar com o padrão.
func DeploymentFromPod(name string) (string, bool) {
	m := deploymentPodPattern.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// Collect resolve o alvo e coleta. Namespace, em ordem: o do alvo (ns/nome), o de
// --namespace, o do contexto e, por fim, a busca em todos os namespaces. Com o
// namespace do contexto, um alvo que não esteja lá também é procurado em todos.
// Em cada namespace, a ordem é: pod existente, deployment existente, deployment
// derivado do nome de um pod que já não existe.
func (c *Collector) Collect(ctx context.Context, req Request) (*evidence.Package, error) {
	if req.Kind == "" {
		req.Kind = KindAuto
	}
	if req.Kind != KindAuto && req.Kind != KindPod && req.Kind != KindDeploy {
		return nil, fmt.Errorf(c.Msg.T("invalid type %q (use auto, pod or deploy)"), req.Kind)
	}
	ns, name := strings.TrimSpace(req.Namespace), strings.TrimSpace(req.Input)
	if a, b, ok := strings.Cut(name, "/"); ok {
		if ns != "" && ns != a {
			return nil, fmt.Errorf(c.Msg.T("conflicting namespace: %q in the target and %q in --namespace"), a, ns)
		}
		ns, name = a, b
	}
	if name == "" {
		return nil, errors.New(c.Msg.T("empty target"))
	}

	res := &evidence.Resolution{Input: req.Input}
	step := func(text string) { res.Steps = append(res.Steps, text) }
	contextNS := strings.TrimSpace(req.ContextNamespace)

	searchAll := func() (*evidence.Package, error) {
		found, err := c.findNamespace(ctx, name, req.Kind)
		if err != nil {
			if contextNS != "" {
				return nil, fmt.Errorf(c.Msg.T("%w; the context points to namespace %s"), err, contextNS)
			}
			return nil, err
		}
		step(c.Msg.Tf("namespace %s found by searching for %q in all namespaces", found, name))
		p, ok, err := c.resolveNode(ctx, found, name, req, res, step)
		if err == nil && !ok {
			err = fmt.Errorf(c.Msg.T("target %q not found in namespace %s (%s)"), req.Input, found, strings.Join(res.Steps, "; "))
		}
		return p, err
	}

	switch {
	case ns != "":
		p, ok, err := c.resolveNode(ctx, ns, name, req, res, step)
		if err == nil && !ok {
			err = fmt.Errorf(c.Msg.T("target %q not found in namespace %s (%s)"), req.Input, ns, strings.Join(res.Steps, "; "))
		}
		return p, err
	case contextNS != "":
		step(c.Msg.Tf("namespace %s from the context", contextNS))
		p, ok, err := c.resolveNode(ctx, contextNS, name, req, res, step)
		if err != nil || ok {
			return p, err
		}
		step(c.Msg.Tf("not found in namespace %s from the context; searching all namespaces", contextNS))
		return searchAll()
	default:
		return searchAll()
	}
}

// resolveNode tenta o alvo num namespace. Devolve found=false, sem erro, quando
// nenhum dos candidatos existe ali.
func (c *Collector) resolveNode(ctx context.Context, ns, name string, req Request, res *evidence.Resolution,
	step func(string)) (*evidence.Package, bool, error) {
	finish := func(p *evidence.Package, err error, resolved string) (*evidence.Package, bool, error) {
		if err != nil {
			return nil, true, err
		}
		res.Resolved = resolved
		p.Resolution = res
		return p, true, nil
	}

	if req.Kind != KindDeploy {
		_, err := c.CS.CoreV1().Pods(ns).Get(ctx, name, metav1.GetOptions{})
		switch {
		case err == nil:
			step(c.Msg.Tf("Pod %s/%s exists", ns, name))
			p, err := c.CollectPod(ctx, ns, name)
			return finish(p, err, "Pod "+ns+"/"+name)
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf(c.Msg.T("reading pod %s/%s: %w"), ns, name, err)
		}
		step(c.Msg.Tf("Pod %s/%s does not exist", ns, name))
	}

	if req.Kind != KindPod {
		_, err := c.CS.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
		switch {
		case err == nil:
			step(c.Msg.Tf("Deployment %s/%s exists", ns, name))
			p, err := c.CollectDeployment(ctx, ns, name, req.MaxPods)
			return finish(p, err, "Deployment "+ns+"/"+name)
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf(c.Msg.T("reading deployment %s/%s: %w"), ns, name, err)
		}
		step(c.Msg.Tf("Deployment %s/%s does not exist", ns, name))
	}

	if dep, ok := DeploymentFromPod(name); ok && req.Kind != KindDeploy {
		_, err := c.CS.AppsV1().Deployments(ns).Get(ctx, dep, metav1.GetOptions{})
		switch {
		case err == nil:
			step(c.Msg.Tf("name matches <deployment>-<hash>-<suffix>; derived Deployment %s/%s exists", ns, dep))
			p, err := c.collectDeployment(ctx, ns, dep, req.MaxPods, name)
			if err == nil {
				p.Gap(evidence.GapPodGone, c.Msg.Tf("pod %s/%s no longer exists in the cluster; collected Deployment %s, derived from the name", ns, name, dep))
				p.Gap(evidence.GapLogsLostWithPod, c.Msg.Tf("logs of pod %s were lost when the pod was removed", name))
			}
			return finish(p, err, c.Msg.Tf("Deployment %s/%s (derived from pod %s)", ns, dep, name))
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf(c.Msg.T("reading deployment %s/%s: %w"), ns, dep, err)
		}
		step(c.Msg.Tf("derived Deployment %s/%s does not exist", ns, dep))
	}
	return nil, false, nil
}

// findNamespace procura o nome em todos os namespaces (pods, deployments e,
// para nome de pod substituído, o deployment derivado). Ambiguidade é erro.
func (c *Collector) findNamespace(ctx context.Context, name, kind string) (string, error) {
	candidates := map[string][]string{} // namespace -> descrições
	byName := func(n string) metav1.ListOptions {
		return metav1.ListOptions{FieldSelector: fields.OneTermEqualSelector("metadata.name", n).String()}
	}
	findDeploy := func(n, label string) error {
		list, err := c.CS.AppsV1().Deployments(metav1.NamespaceAll).List(ctx, byName(n))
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
	if len(candidates) == 0 && kind != KindDeploy {
		if dep, ok := DeploymentFromPod(name); ok {
			if err := findDeploy(dep, c.Msg.T("derived Deployment")); err != nil {
				return "", err
			}
		}
	}

	switch len(candidates) {
	case 0:
		return "", fmt.Errorf(c.Msg.T("%q not found as a pod or deployment in any namespace (check the context)"), name)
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
	return "", fmt.Errorf(c.Msg.T("%q exists in more than one namespace; use <namespace>/%s or --namespace. Candidates: %s"),
		name, name, strings.Join(all, ", "))
}
