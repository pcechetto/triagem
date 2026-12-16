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
	Namespace string // opcional; prevalece sobre o namespace do contexto e a busca em todos
	// NamespaceContexto é o namespace gravado no contexto do kubeconfig, se houver.
	// Usado quando o alvo vem sem namespace; se o alvo não estiver lá, busca em todos.
	NamespaceContexto string
	Tipo              string // auto, pod ou deploy
	MaxPods           int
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

// Coletar resolve o alvo e coleta. Namespace, em ordem: o do alvo (ns/nome), o de
// --namespace, o do contexto e, por fim, a busca em todos os namespaces. Com o
// namespace do contexto, um alvo que não esteja lá também é procurado em todos.
// Em cada namespace, a ordem é: pod existente, deployment existente, deployment
// derivado do nome de um pod que já não existe.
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
	nsContexto := strings.TrimSpace(ped.NamespaceContexto)

	buscarEmTodos := func() (*evidencia.Pacote, error) {
		achado, err := c.descobrirNamespace(ctx, nome, ped.Tipo)
		if err != nil {
			if nsContexto != "" {
				return nil, fmt.Errorf("%w; o contexto aponta para o namespace %s", err, nsContexto)
			}
			return nil, err
		}
		passo("namespace %s encontrado buscando %q em todos os namespaces", achado, nome)
		p, ok, err := c.resolverNo(ctx, achado, nome, ped, res, passo)
		if err == nil && !ok {
			err = fmt.Errorf("alvo %q não encontrado no namespace %s (%s)", ped.Entrada, achado, strings.Join(res.Caminho, "; "))
		}
		return p, err
	}

	switch {
	case ns != "":
		p, ok, err := c.resolverNo(ctx, ns, nome, ped, res, passo)
		if err == nil && !ok {
			err = fmt.Errorf("alvo %q não encontrado no namespace %s (%s)", ped.Entrada, ns, strings.Join(res.Caminho, "; "))
		}
		return p, err
	case nsContexto != "":
		passo("namespace %s do contexto", nsContexto)
		p, ok, err := c.resolverNo(ctx, nsContexto, nome, ped, res, passo)
		if err != nil || ok {
			return p, err
		}
		passo("não encontrado no namespace %s do contexto; buscando em todos os namespaces", nsContexto)
		return buscarEmTodos()
	default:
		return buscarEmTodos()
	}
}

// resolverNo tenta o alvo num namespace. Devolve achou=false, sem erro, quando
// nenhum dos candidatos existe ali.
func (c *Coletor) resolverNo(ctx context.Context, ns, nome string, ped Pedido, res *evidencia.Resolucao,
	passo func(string, ...any)) (*evidencia.Pacote, bool, error) {
	concluir := func(p *evidencia.Pacote, err error, resolvido string) (*evidencia.Pacote, bool, error) {
		if err != nil {
			return nil, true, err
		}
		res.Resolvido = resolvido
		p.Resolucao = res
		return p, true, nil
	}

	if ped.Tipo != TipoDeploy {
		_, err := c.CS.CoreV1().Pods(ns).Get(ctx, nome, metav1.GetOptions{})
		switch {
		case err == nil:
			passo("Pod %s/%s existe", ns, nome)
			p, err := c.ColetarPod(ctx, ns, nome)
			return concluir(p, err, "Pod "+ns+"/"+nome)
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf("lendo pod %s/%s: %w", ns, nome, err)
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
			return nil, false, fmt.Errorf("lendo deployment %s/%s: %w", ns, nome, err)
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
				p.Lacuna(evidencia.LacunaPodGone, "pod %s/%s não existe mais no cluster; coletado o Deployment %s derivado do nome", ns, nome, dep)
				p.Lacuna(evidencia.LacunaLogsLostWithPod, "logs do pod %s se perderam com a remoção do pod", nome)
			}
			return concluir(p, err, "Deployment "+ns+"/"+dep+" (derivado do pod "+nome+")")
		case !apierrors.IsNotFound(err):
			return nil, false, fmt.Errorf("lendo deployment %s/%s: %w", ns, dep, err)
		}
		passo("Deployment derivado %s/%s não existe", ns, dep)
	}
	return nil, false, nil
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
