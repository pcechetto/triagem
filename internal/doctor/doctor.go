// Package doctor verifica, sem alterar nada, se a estação está pronta para
// coletar: alcance da API, autenticação, impersonation e permissões efetivas.
package doctor

import (
	"context"
	"fmt"
	"io"

	authv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/kube"
)

type Status string

const (
	OK   Status = "ok"
	Fail Status = "falha"
	Warn Status = "aviso"
)

type Item struct {
	Status Status
	Text   string
	Hint   string
}

// Input: Proprio usa só o kubeconfig do analista; Efetivo é o cliente que a
// coleta usa (o mesmo, salvo com --impersonate).
type Input struct {
	Context     string
	Own         kubernetes.Interface
	Effective   kubernetes.Interface
	Impersonate bool
}

type permission struct {
	verb, group, resource, sub string
	want                       bool
	missingEffect              string // efeito na coleta quando falta; vazio: a coleta não funciona
}

// Permissões que a coleta usa, e as que a identidade de leitura NÃO pode ter.
var permissions = []permission{
	{"list", "", "pods", "", true, ""},
	{"get", "", "pods", "log", true, "o pacote sai sem logs"},
	{"list", "", "events", "", true, "o pacote sai sem eventos"},
	{"list", "", "nodes", "", true, "o pacote sai sem dados do nó"},
	{"get", "apps", "replicasets", "", true, "o pacote sai sem a cadeia de owners"},
	{"get", "apps", "deployments", "", true, "alvos de deployment não funcionam"},
	{"get", "", "secrets", "", false, ""},
	{"get", "", "configmaps", "", false, ""},
	{"create", "", "pods", "exec", false, ""},
	{"delete", "", "pods", "", false, ""},
}

// Run executa as verificações. As revisões de acesso (SelfSubjectAccessReview)
// usam o verbo create numa API que não persiste nada, como o kubectl auth can-i.
func Run(ctx context.Context, e Input) []Item {
	var items []Item
	add := func(s Status, hint, format string, args ...any) {
		items = append(items, Item{Status: s, Text: fmt.Sprintf(format, args...), Hint: hint})
	}

	v, err := e.Own.Discovery().ServerVersion()
	if err != nil {
		add(Fail, AuthHint(err), "contexto %s: API inacessível ou credencial inválida (%v)", e.Context, err)
		return items
	}
	add(OK, "", "contexto %s: API respondeu, Kubernetes %s", e.Context, v.GitVersion)

	if !e.Impersonate {
		add(OK, "", "credencial pessoal, com trava de somente leitura no cliente: só GET; sem secrets, configmaps, exec, attach, portforward e proxy")
	} else {
		impOK := true
		for _, target := range []struct{ recurso, nome string }{{"users", kube.ReadUser}, {"groups", kube.ReadGroup}} {
			ok, err := allowed(ctx, e.Own, authv1.ResourceAttributes{Verb: "impersonate", Resource: target.recurso, Name: target.nome})
			impOK = impOK && err == nil && ok
			switch {
			case err != nil:
				add(Fail, "", "impersonate %s/%s: verificação falhou (%v)", target.recurso, target.nome, err)
			case ok:
				add(OK, "", "seu usuário pode impersonar %s/%s", target.recurso, target.nome)
			default:
				add(Fail, "peça ao admin do cluster para aplicar deploy/rbac-impersonar.yaml com o grupo da sua equipe (ver docs/instalacao.md)",
					"seu usuário não pode impersonar %s/%s", target.recurso, target.nome)
			}
		}
		if !impOK {
			// Sem impersonation toda chamada da coleta é negada; checar cada
			// permissão só repetiria a mesma falha.
			add(Fail, "", "permissões da identidade de leitura não verificadas: sem impersonation a coleta não funciona")
			return items
		}
	}

	who := "seu usuário"
	if e.Impersonate {
		who = fmt.Sprintf("%s (grupo %s)", kube.ReadUser, kube.ReadGroup)
	}
	for _, p := range permissions {
		ok, err := allowed(ctx, e.Effective, authv1.ResourceAttributes{Verb: p.verb, Group: p.group, Resource: p.resource, Subresource: p.sub})
		name := p.resource
		if p.sub != "" {
			name += "/" + p.sub
		}
		switch {
		case err != nil:
			add(Fail, AuthHint(err), "%s %s: verificação falhou (%v)", p.verb, name, err)
		case ok == p.want && p.want:
			add(OK, "", "%s pode %s %s", who, p.verb, name)
		case ok == p.want:
			add(OK, "", "%s não pode %s %s", who, p.verb, name)
		case p.want && e.Impersonate:
			add(Fail, "peça ao admin do cluster para aplicar deploy/rbac-leitura.yaml", "%s não pode %s %s, que a coleta usa", who, p.verb, name)
		case p.want && p.missingEffect == "":
			add(Fail, "peça acesso de leitura a esse cluster", "%s não pode %s %s: a coleta não funciona", who, p.verb, name)
		case p.want:
			add(Warn, "", "%s não pode %s %s: %s", who, p.verb, name, p.missingEffect)
		case !e.Impersonate:
			add(OK, "", "%s pode %s %s, mas a trava do cliente bloqueia", who, p.verb, name)
		default:
			add(Fail, "a identidade de leitura tem permissão demais; revise os bindings do grupo "+kube.ReadGroup,
				"%s pode %s %s", who, p.verb, name)
		}
	}

	groups, err := e.Own.Discovery().ServerGroups()
	metrics := false
	if err == nil {
		for _, g := range groups.Groups {
			metrics = metrics || g.Name == "metrics.k8s.io"
		}
	}
	if metrics {
		ok, _ := allowed(ctx, e.Effective, authv1.ResourceAttributes{Verb: "list", Group: "metrics.k8s.io", Resource: "pods"})
		if ok {
			add(OK, "", "metrics.k8s.io disponível e permitido: o pacote terá uso real de CPU e memória")
		} else {
			add(Warn, "opcional: deploy/rbac-metricas.yaml", "metrics.k8s.io disponível, mas sem permissão: o pacote terá só requests e limits")
		}
	} else {
		add(Warn, "", "metrics.k8s.io ausente no cluster: o pacote terá só requests e limits")
	}
	return items
}

func allowed(ctx context.Context, cs kubernetes.Interface, attr authv1.ResourceAttributes) (bool, error) {
	r, err := cs.AuthorizationV1().SelfSubjectAccessReviews().Create(ctx,
		&authv1.SelfSubjectAccessReview{Spec: authv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &attr}},
		metav1.CreateOptions{})
	if err != nil {
		return false, err
	}
	return r.Status.Allowed, nil
}

// Print escreve os itens e devolve true se não houve falha.
func Print(w io.Writer, items []Item) bool {
	without := true
	for _, it := range items {
		fmt.Fprintf(w, "[%-5s] %s\n", it.Status, it.Text)
		if it.Hint != "" {
			fmt.Fprintf(w, "        -> %s\n", it.Hint)
		}
		without = without && it.Status != Fail
	}
	return without
}
