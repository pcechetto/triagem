package collect

import (
	"context"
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
		return nil, fmt.Errorf("tipo inválido %q (use auto, pod ou deploy)", req.Kind)
	}
	ns, name := strings.TrimSpace(req.Namespace), strings.TrimSpace(req.Input)
	if a, b, ok := strings.Cut(name, "/"); ok {
		if ns != "" && ns != a {
			return nil, fmt.Errorf("namespace em conflito: %q no alvo e %q em --namespace", a, ns)
		}
		ns, name = a, b
	}
	if name == "" {
		return nil, fmt.Errorf("alvo vazio")
	}

	res := &evidence.Resolution{Input: req.Input}
	step := func(format string, args ...any) { res.Steps = append(res.Steps, fmt.Sprintf(format, args...)) }
	contextNS := strings.TrimSpace(req.ContextNamespace)

	searchAll := func() (*evidence.Package, error) {
		found, err := c.findNamespace(ctx, name, req.Kind)
		if err != nil {
			if contextNS != "" {
				return nil, fmt.Errorf("%w; o contexto aponta para o namespace %s", err, contextNS)
			}
			return nil, err
		}
		step("namespace %s encontrado buscando %q em todos os namespaces", found, name)
		p, ok, err := c.resolveNode(ctx, found, name, req, res, step)
		if err == nil && !ok {
			err = fmt.Errorf("alvo %q não encontrado no namespace %s (%s)", req.Input, found, strings.Join(res.Steps, "; "))
		}
		return p, err
	}

	switch {
	case ns != "":
		p, ok, err := c.resolveNode(ctx, ns, name, req, res, step)
		if err == nil && !ok {
			err = fmt.Errorf("alvo %q não encontrado no namespace %s (%s)", req.Input, ns, strings.Join(res.Steps, "; "))
		}
		return p, err
	case contextNS != "":
		step("namespace %s do contexto", contextNS)
		p, ok, err := c.resolveNode(ctx, contextNS, name, req, res, step)
		if err != nil || ok {
			return p, err
		}
		step("não encontrado no namespace %s do contexto; buscando em todos os namespaces", contextNS)
		return searchAll()
	default:
		return searchAll()
	}
}

// resolveNode tenta o alvo num namespace. Devolve found=false, sem erro, quando
// nenhum dos candidatos existe ali.
func (c *Collector) resolveNode(ctx context.Context, ns, name string, req Request, res *evidence.Resolution,
	step func(string, ...any)) (*evidence.Package, bool, error) {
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
			step("Pod %s/%s existe", ns, name)
			p, err := c.CollectPod(ctx, ns, name)
			return finish(p, err, "Pod "+ns+"/"+name)
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf("lendo pod %s/%s: %w", ns, name, err)
		}
		step("Pod %s/%s não existe", ns, name)
	}

	if req.Kind != KindPod {
		_, err := c.CS.AppsV1().Deployments(ns).Get(ctx, name, metav1.GetOptions{})
		switch {
		case err == nil:
			step("Deployment %s/%s existe", ns, name)
			p, err := c.CollectDeployment(ctx, ns, name, req.MaxPods)
			return finish(p, err, "Deployment "+ns+"/"+name)
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf("lendo deployment %s/%s: %w", ns, name, err)
		}
		step("Deployment %s/%s não existe", ns, name)
	}

	if dep, ok := DeploymentFromPod(name); ok && req.Kind != KindDeploy {
		_, err := c.CS.AppsV1().Deployments(ns).Get(ctx, dep, metav1.GetOptions{})
		switch {
		case err == nil:
			step("nome casa com <deployment>-<hash>-<sufixo>; Deployment %s/%s derivado existe", ns, dep)
			p, err := c.collectDeployment(ctx, ns, dep, req.MaxPods, name)
			if err == nil {
				p.Gap(evidence.GapPodGone, "pod %s/%s não existe mais no cluster; coletado o Deployment %s derivado do nome", ns, name, dep)
				p.Gap(evidence.GapLogsLostWithPod, "logs do pod %s se perderam com a remoção do pod", name)
			}
			return finish(p, err, "Deployment "+ns+"/"+dep+" (derivado do pod "+name+")")
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf("lendo deployment %s/%s: %w", ns, dep, err)
		}
		step("Deployment derivado %s/%s não existe", ns, dep)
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
			return fmt.Errorf("listando deployments: %w", err)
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
			return "", fmt.Errorf("listando pods: %w", err)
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
			if err := findDeploy(dep, "Deployment derivado"); err != nil {
				return "", err
			}
		}
	}

	switch len(candidates) {
	case 0:
		return "", fmt.Errorf("%q não encontrado como pod nem deployment em nenhum namespace (confira o contexto)", name)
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
	return "", fmt.Errorf("%q existe em mais de um namespace; use <namespace>/%s ou --namespace. Candidatos: %s",
		name, name, strings.Join(all, ", "))
}
