// Package kube monta o cliente do Kubernetes.
package kube

import (
	"fmt"
	"net/http"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/pcechetto/triagem/internal/i18n"
)

// Identidade impersonada com --impersonate (ver deploy/rbac-leitura.yaml e
// deploy/rbac-impersonar.yaml). O kube-apiserver autoriza como ela, não como
// o dono do kubeconfig: a leitura passa a ser garantida também pelo RBAC.
const (
	ReadUser  = "triagem"
	ReadGroup = "triagem:leitura"
)

type Options struct {
	Kubeconfig  string // vazio: regras padrão (KUBECONFIG, ~/.kube/config)
	Context     string // vazio: current-context
	UserAgent   string
	Impersonate bool         // impersona triagem/triagem:leitura em vez de usar a credencial pessoal
	Msg         i18n.Printer // idioma das mensagens de erro; o valor zero é inglês
}

// NewClient usa as regras padrão do kubeconfig, inclusive exec plugins (EKS:
// aws eks get-token) e tokens do Rancher. Sem kubeconfig, cai para a
// configuração in-cluster (fase 3). Devolve também o nome do contexto efetivo.
func NewClient(o Options) (kubernetes.Interface, string, error) {
	cfg, kubeContext, err := Config(o)
	if err != nil {
		return nil, "", err
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, "", fmt.Errorf(o.Msg.T("creating client: %w"), err)
	}
	return cs, kubeContext, nil
}

// Config monta o rest.Config; exposto para o doctor, que precisa de um cliente
// com e outro sem impersonation.
func Config(o Options) (*rest.Config, string, error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if o.Kubeconfig != "" {
		rules.ExplicitPath = o.Kubeconfig
	}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: o.Context}
	cc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides)

	cfg, err := cc.ClientConfig()
	if err != nil {
		return nil, "", fmt.Errorf(o.Msg.T("loading cluster configuration: %w"), err)
	}
	// O padrão do client-go (5 req/s, rajada 10) atrasa a coleta de um deployment
	// com vários pods. 20/40 continua modesto para o kube-apiserver.
	cfg.QPS, cfg.Burst = 20, 40
	if o.UserAgent != "" {
		cfg.UserAgent = o.UserAgent
	}
	applyReadOnlyGuard(cfg, o.Msg)
	if o.Impersonate {
		cfg.Impersonate = rest.ImpersonationConfig{UserName: ReadUser, Groups: []string{ReadGroup}}
	}

	kubeContext := o.Context
	if kubeContext == "" {
		if raw, err := cc.RawConfig(); err == nil {
			kubeContext = raw.CurrentContext
		}
	}
	if kubeContext == "" {
		kubeContext = "in-cluster"
	}
	return cfg, kubeContext, nil
}

// ContextNamespace devolve o namespace gravado no contexto efetivo (o que o
// kubens ou o "kubectl config set-context --current --namespace" definem), ou ""
// se o contexto não define nenhum. Não usa ClientConfig.Namespace(), que devolve
// "default" nesse caso e confundiria "não definido" com "default".
func ContextNamespace(o Options) string {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if o.Kubeconfig != "" {
		rules.ExplicitPath = o.Kubeconfig
	}
	raw, err := rules.Load()
	if err != nil {
		return ""
	}
	name := o.Context
	if name == "" {
		name = raw.CurrentContext
	}
	if ctx, ok := raw.Contexts[name]; ok {
		return ctx.Namespace
	}
	return ""
}

// applyReadOnlyGuard põe a trava de somente leitura (readonly.go) em todo
// pedido do cliente, com ou sem impersonation.
func applyReadOnlyGuard(cfg *rest.Config, msg i18n.Printer) {
	cfg.Wrap(func(rt http.RoundTripper) http.RoundTripper { return readOnlyGuard{next: rt, msg: msg} })
}
