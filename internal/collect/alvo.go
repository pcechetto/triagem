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

	"github.com/pcechetto/triagem/internal/evidencia"
)

const (
	TipoAuto   = "auto"
	TipoPod    = "pod"
	TipoDeploy = "deploy"
)

// Pedido descreve o alvo como chega da trigger: "ns/pod", "pod", "ns/deployment" ou "deployment".
type Pedido struct {
	Entrada   string
	Namespace string // opcional; prevalece sobre a busca em todos os namespaces
	Tipo      string // auto, pod ou deploy
	MaxPods   int
}

// Pod de Deployment: <deployment>-<pod-template-hash>-<sufixo de 5>. O hash
// identifica o ReplicaSet, por isso muda a cada rollout.
var padraoPodDeDeployment = regexp.MustCompile(`^(.+)-[a-z0-9]{6,10}-[a-z0-9]{5}$`)

// DeploymentDoPod deriva o nome do Deployment a partir do nome de um pod, se casar com o padrão.
func DeploymentDoPod(nome string) (string, bool) {
	m := padraoPodDeDeployment.FindStringSubmatch(nome)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// Coletar resolve o alvo e coleta. Ordem: pod existente, deployment existente,
// deployment derivado do nome de um pod que já não existe.
func (c *Coletor) Coletar(ctx context.Context, ped Pedido) (*evidencia.Pacote, error) {
	if ped.Tipo == "" {
		ped.Tipo = TipoAuto
	}
	if ped.Tipo != TipoAuto && ped.Tipo != TipoPod && ped.Tipo != TipoDeploy {
		return nil, fmt.Errorf("tipo inválido %q (use auto, pod ou deploy)", ped.Tipo)
	}
	ns, nome := strings.TrimSpace(ped.Namespace), strings.TrimSpace(ped.Entrada)
	if a, b, ok := strings.Cut(nome, "/"); ok {
		if ns != "" && ns != a {
			return nil, fmt.Errorf("namespace em conflito: %q no alvo e %q em --namespace", a, ns)
		}
		ns, nome = a, b
	}
	if nome == "" {
		return nil, fmt.Errorf("alvo vazio")
	}

	res := &evidencia.Resolucao{Entrada: ped.Entrada}
	passo := func(formato string, args ...any) { res.Caminho = append(res.Caminho, fmt.Sprintf(formato, args...)) }

	if ns == "" {
		var err error
		if ns, err = c.descobrirNamespace(ctx, nome, ped.Tipo); err != nil {
			return nil, err
		}
		passo("namespace %s encontrado buscando %q em todos os namespaces", ns, nome)
	}

	concluir := func(p *evidencia.Pacote, err error, resolvido string) (*evidencia.Pacote, error) {
		if err != nil {
			return nil, err
		}
		res.Resolvido = resolvido
		p.Resolucao = res
		return p, nil
	}

	if ped.Tipo != TipoDeploy {
		_, err := c.CS.CoreV1().Pods(ns).Get(ctx, nome, metav1.GetOptions{})
		switch {
		case err == nil:
			passo("Pod %s/%s existe", ns, nome)
			p, err := c.ColetarPod(ctx, ns, nome)
			return concluir(p, err, "Pod "+ns+"/"+nome)
		case !apierrors.IsNotFound(err):
			return nil, fmt.Errorf("lendo pod %s/%s: %w", ns, nome, err)
		}
		passo("Pod %s/%s não existe", ns, nome)
	}

	if ped.Tipo != TipoPod {
		_, err := c.CS.AppsV1().Deployments(ns).Get(ctx, nome, metav1.GetOptions{})
		switch {
		case err == nil:
			passo("Deployment %s/%s existe", ns, nome)
			p, err := c.ColetarDeployment(ctx, ns, nome, ped.MaxPods)
			return concluir(p, err, "Deployment "+ns+"/"+nome)
		case !apierrors.IsNotFound(err):
			return nil, fmt.Errorf("lendo deployment %s/%s: %w", ns, nome, err)
		}
		passo("Deployment %s/%s não existe", ns, nome)
	}

	if dep, ok := DeploymentDoPod(nome); ok && ped.Tipo != TipoDeploy {
		_, err := c.CS.AppsV1().Deployments(ns).Get(ctx, dep, metav1.GetOptions{})
		switch {
		case err == nil:
			passo("nome casa com <deployment>-<hash>-<sufixo>; Deployment %s/%s derivado existe", ns, dep)
			p, err := c.coletarDeployment(ctx, ns, dep, ped.MaxPods, nome)
			if err == nil {
				p.Lacuna("pod %s/%s não existe mais no cluster; coletado o Deployment %s derivado do nome", ns, nome, dep)
				p.Lacuna("logs do pod %s se perderam com a remoção do pod", nome)
			}
			return concluir(p, err, "Deployment "+ns+"/"+dep+" (derivado do pod "+nome+")")
		case !apierrors.IsNotFound(err):
			return nil, fmt.Errorf("lendo deployment %s/%s: %w", ns, dep, err)
		}
		passo("Deployment derivado %s/%s não existe", ns, dep)
	}

	return nil, fmt.Errorf("alvo %q não encontrado no namespace %s (%s)", ped.Entrada, ns, strings.Join(res.Caminho, "; "))
}

// descobrirNamespace procura o nome em todos os namespaces (pods, deployments e,
// para nome de pod substituído, o deployment derivado). Ambiguidade é erro.
func (c *Coletor) descobrirNamespace(ctx context.Context, nome, tipo string) (string, error) {
	candidatos := map[string][]string{} // namespace -> descrições
	porNome := func(n string) metav1.ListOptions {
		return metav1.ListOptions{FieldSelector: fields.OneTermEqualSelector("metadata.name", n).String()}
	}
	buscarDeploy := func(n, rotulo string) error {
		lista, err := c.CS.AppsV1().Deployments(metav1.NamespaceAll).List(ctx, porNome(n))
		if err != nil {
			return fmt.Errorf("listando deployments: %w", err)
		}
		for _, d := range lista.Items {
			if d.Name == n {
				candidatos[d.Namespace] = append(candidatos[d.Namespace], rotulo+" "+d.Namespace+"/"+d.Name)
			}
		}
		return nil
	}

	if tipo != TipoDeploy {
		lista, err := c.CS.CoreV1().Pods(metav1.NamespaceAll).List(ctx, porNome(nome))
		if err != nil {
			return "", fmt.Errorf("listando pods: %w", err)
		}
		for _, pod := range lista.Items {
			if pod.Name == nome {
				candidatos[pod.Namespace] = append(candidatos[pod.Namespace], "Pod "+pod.Namespace+"/"+pod.Name)
			}
		}
	}
	if tipo != TipoPod {
		if err := buscarDeploy(nome, "Deployment"); err != nil {
			return "", err
		}
	}
	if len(candidatos) == 0 && tipo != TipoDeploy {
		if dep, ok := DeploymentDoPod(nome); ok {
			if err := buscarDeploy(dep, "Deployment derivado"); err != nil {
				return "", err
			}
		}
	}

	switch len(candidatos) {
	case 0:
		return "", fmt.Errorf("%q não encontrado como pod nem deployment em nenhum namespace (confira o contexto)", nome)
	case 1:
		for ns := range candidatos {
			return ns, nil
		}
	}
	var todos []string
	for _, ds := range candidatos {
		todos = append(todos, ds...)
	}
	sort.Strings(todos)
	return "", fmt.Errorf("%q existe em mais de um namespace; use <namespace>/%s ou --namespace. Candidatos: %s",
		nome, nome, strings.Join(todos, ", "))
}
