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
	OK    Status = "ok"
	Falha Status = "falha"
	Aviso Status = "aviso"
)

type Item struct {
	Status Status
	Texto  string
	Dica   string
}

// Entrada: Proprio usa só o kubeconfig do analista; Efetivo é o cliente que a
// coleta usa (o mesmo, salvo com --impersonate).
type Entrada struct {
	Contexto   string
	Proprio    kubernetes.Interface
	Efetivo    kubernetes.Interface
	Impersonar bool
}

type permissao struct {
	verbo, grupo, recurso, sub string
	deve                       bool
	falta                      string // efeito na coleta quando falta; vazio: a coleta não funciona
}

// Permissões que a coleta usa, e as que a identidade de leitura NÃO pode ter.
var permissoes = []permissao{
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

// Rodar executa as verificações. As revisões de acesso (SelfSubjectAccessReview)
// usam o verbo create numa API que não persiste nada, como o kubectl auth can-i.
func Rodar(ctx context.Context, e Entrada) []Item {
	var itens []Item
	add := func(s Status, dica, formato string, args ...any) {
		itens = append(itens, Item{Status: s, Texto: fmt.Sprintf(formato, args...), Dica: dica})
	}

	v, err := e.Proprio.Discovery().ServerVersion()
	if err != nil {
		add(Falha, DicaAutenticacao(err), "contexto %s: API inacessível ou credencial inválida (%v)", e.Contexto, err)
		return itens
	}
	add(OK, "", "contexto %s: API respondeu, Kubernetes %s", e.Contexto, v.GitVersion)

	if !e.Impersonar {
		add(OK, "", "credencial pessoal, com trava de somente leitura no cliente: só GET; sem secrets, configmaps, exec, attach, portforward e proxy")
	} else {
		impOK := true
		for _, alvo := range []struct{ recurso, nome string }{{"users", kube.UsuarioLeitura}, {"groups", kube.GrupoLeitura}} {
			ok, err := permitido(ctx, e.Proprio, authv1.ResourceAttributes{Verb: "impersonate", Resource: alvo.recurso, Name: alvo.nome})
			impOK = impOK && err == nil && ok
			switch {
			case err != nil:
				add(Falha, "", "impersonate %s/%s: verificação falhou (%v)", alvo.recurso, alvo.nome, err)
			case ok:
				add(OK, "", "seu usuário pode impersonar %s/%s", alvo.recurso, alvo.nome)
			default:
				add(Falha, "peça ao admin do cluster para aplicar deploy/rbac-impersonar.yaml com o grupo da sua equipe (ver docs/instalacao.md)",
					"seu usuário não pode impersonar %s/%s", alvo.recurso, alvo.nome)
			}
		}
		if !impOK {
			// Sem impersonation toda chamada da coleta é negada; checar cada
			// permissão só repetiria a mesma falha.
			add(Falha, "", "permissões da identidade de leitura não verificadas: sem impersonation a coleta não funciona")
			return itens
		}
	}

	quem := "seu usuário"
	if e.Impersonar {
		quem = fmt.Sprintf("%s (grupo %s)", kube.UsuarioLeitura, kube.GrupoLeitura)
	}
	for _, p := range permissoes {
		ok, err := permitido(ctx, e.Efetivo, authv1.ResourceAttributes{Verb: p.verbo, Group: p.grupo, Resource: p.recurso, Subresource: p.sub})
		nome := p.recurso
		if p.sub != "" {
			nome += "/" + p.sub
		}
		switch {
		case err != nil:
			add(Falha, DicaAutenticacao(err), "%s %s: verificação falhou (%v)", p.verbo, nome, err)
		case ok == p.deve && p.deve:
			add(OK, "", "%s pode %s %s", quem, p.verbo, nome)
		case ok == p.deve:
			add(OK, "", "%s não pode %s %s", quem, p.verbo, nome)
		case p.deve && e.Impersonar:
			add(Falha, "peça ao admin do cluster para aplicar deploy/rbac-leitura.yaml", "%s não pode %s %s, que a coleta usa", quem, p.verbo, nome)
		case p.deve && p.falta == "":
			add(Falha, "peça acesso de leitura a esse cluster", "%s não pode %s %s: a coleta não funciona", quem, p.verbo, nome)
		case p.deve:
			add(Aviso, "", "%s não pode %s %s: %s", quem, p.verbo, nome, p.falta)
		case !e.Impersonar:
			add(OK, "", "%s pode %s %s, mas a trava do cliente bloqueia", quem, p.verbo, nome)
		default:
			add(Falha, "a identidade de leitura tem permissão demais; revise os bindings do grupo "+kube.GrupoLeitura,
				"%s pode %s %s", quem, p.verbo, nome)
		}
	}

	grupos, err := e.Proprio.Discovery().ServerGroups()
	metrics := false
	if err == nil {
		for _, g := range grupos.Groups {
			metrics = metrics || g.Name == "metrics.k8s.io"
		}
	}
	if metrics {
		ok, _ := permitido(ctx, e.Efetivo, authv1.ResourceAttributes{Verb: "list", Group: "metrics.k8s.io", Resource: "pods"})
		if ok {
			add(OK, "", "metrics.k8s.io disponível e permitido: o pacote terá uso real de CPU e memória")
		} else {
			add(Aviso, "opcional: deploy/rbac-metricas.yaml", "metrics.k8s.io disponível, mas sem permissão: o pacote terá só requests e limits")
		}
	} else {
		add(Aviso, "", "metrics.k8s.io ausente no cluster: o pacote terá só requests e limits")
	}
	return itens
}

func permitido(ctx context.Context, cs kubernetes.Interface, attr authv1.ResourceAttributes) (bool, error) {
	r, err := cs.AuthorizationV1().SelfSubjectAccessReviews().Create(ctx,
		&authv1.SelfSubjectAccessReview{Spec: authv1.SelfSubjectAccessReviewSpec{ResourceAttributes: &attr}},
		metav1.CreateOptions{})
	if err != nil {
		return false, err
	}
	return r.Status.Allowed, nil
}

// Imprimir escreve os itens e devolve true se não houve falha.
func Imprimir(w io.Writer, itens []Item) bool {
	sem := true
	for _, it := range itens {
		fmt.Fprintf(w, "[%-5s] %s\n", it.Status, it.Texto)
		if it.Dica != "" {
			fmt.Fprintf(w, "        -> %s\n", it.Dica)
		}
		sem = sem && it.Status != Falha
	}
	return sem
}
