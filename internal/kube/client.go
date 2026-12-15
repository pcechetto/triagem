// Package kube monta o cliente do Kubernetes.
package kube

import (
	"fmt"
	"net/http"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Identidade impersonada com --impersonate (ver deploy/rbac-leitura.yaml e
// deploy/rbac-impersonar.yaml). O kube-apiserver autoriza como ela, não como
// o dono do kubeconfig: a leitura passa a ser garantida também pelo RBAC.
const (
	UsuarioLeitura = "triagem"
	GrupoLeitura   = "triagem:leitura"
)

type Opcoes struct {
	Kubeconfig string // vazio: regras padrão (KUBECONFIG, ~/.kube/config)
	Contexto   string // vazio: current-context
	UserAgent  string
	Impersonar bool // impersona triagem/triagem:leitura em vez de usar a credencial pessoal
}

// NovoCliente usa as regras padrão do kubeconfig, inclusive exec plugins (EKS:
// aws eks get-token) e tokens do Rancher. Sem kubeconfig, cai para a
// configuração in-cluster (fase 3). Devolve também o nome do contexto efetivo.
func NovoCliente(o Opcoes) (kubernetes.Interface, string, error) {
	cfg, contexto, err := Config(o)
	if err != nil {
		return nil, "", err
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, "", fmt.Errorf("criando cliente: %w", err)
	}
	return cs, contexto, nil
}

// Config monta o rest.Config; exposto para o doctor, que precisa de um cliente
// com e outro sem impersonation.
func Config(o Opcoes) (*rest.Config, string, error) {
	regras := clientcmd.NewDefaultClientConfigLoadingRules()
	if o.Kubeconfig != "" {
		regras.ExplicitPath = o.Kubeconfig
	}
	sobrescritas := &clientcmd.ConfigOverrides{CurrentContext: o.Contexto}
	cc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(regras, sobrescritas)

	cfg, err := cc.ClientConfig()
	if err != nil {
		return nil, "", fmt.Errorf("carregando configuração do cluster: %w", err)
	}
	// O padrão do client-go (5 req/s, rajada 10) atrasa a coleta de um deployment
	// com vários pods. 20/40 continua modesto para o kube-apiserver.
	cfg.QPS, cfg.Burst = 20, 40
	if o.UserAgent != "" {
		cfg.UserAgent = o.UserAgent
	}
	aplicarTrava(cfg)
	if o.Impersonar {
		cfg.Impersonate = rest.ImpersonationConfig{UserName: UsuarioLeitura, Groups: []string{GrupoLeitura}}
	}

	contexto := o.Contexto
	if contexto == "" {
		if raw, err := cc.RawConfig(); err == nil {
			contexto = raw.CurrentContext
		}
	}
	if contexto == "" {
		contexto = "in-cluster"
	}
	return cfg, contexto, nil
}

// NamespaceDoContexto devolve o namespace gravado no contexto efetivo (o que o
// kubens ou o "kubectl config set-context --current --namespace" definem), ou ""
// se o contexto não define nenhum. Não usa ClientConfig.Namespace(), que devolve
// "default" nesse caso e confundiria "não definido" com "default".
func NamespaceDoContexto(o Opcoes) string {
	regras := clientcmd.NewDefaultClientConfigLoadingRules()
	if o.Kubeconfig != "" {
		regras.ExplicitPath = o.Kubeconfig
	}
	raw, err := regras.Load()
	if err != nil {
		return ""
	}
	nome := o.Contexto
	if nome == "" {
		nome = raw.CurrentContext
	}
	if ctx, ok := raw.Contexts[nome]; ok {
		return ctx.Namespace
	}
	return ""
}

// aplicarTrava põe a trava de somente leitura (somenteleitura.go) em todo
// pedido do cliente, com ou sem impersonation.
func aplicarTrava(cfg *rest.Config) {
	cfg.Wrap(func(rt http.RoundTripper) http.RoundTripper { return travaLeitura{prox: rt} })
}
