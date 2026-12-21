// Package kube builds the Kubernetes client.
package kube

import (
	"errors"
	"fmt"
	"net/http"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/pcechetto/triagem/internal/i18n"
)

// Identity impersonated with --impersonate (see deploy/rbac-read.yaml and
// deploy/rbac-impersonate.yaml). The kube-apiserver authorizes as that identity,
// not as the kubeconfig owner: reading is then also enforced by RBAC.
const (
	ReadUser  = "triagem"
	ReadGroup = "triagem:read"
)

type Options struct {
	Kubeconfig  string // empty: default rules (KUBECONFIG, ~/.kube/config)
	Context     string // empty: current-context
	UserAgent   string
	Impersonate bool         // impersonate triagem/triagem:read instead of using the personal credential
	Msg         i18n.Printer // language of error messages; the zero value is English
}

// NewClient uses the default kubeconfig rules, including exec plugins (EKS:
// aws eks get-token) and Rancher tokens. Without a kubeconfig, it falls back to
// the in-cluster configuration (triagem serve). It also returns the effective context name.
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

// Config builds the rest.Config; exported for doctor, which needs one client
// with and one without impersonation.
func Config(o Options) (*rest.Config, string, error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if o.Kubeconfig != "" {
		rules.ExplicitPath = o.Kubeconfig
	}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: o.Context}
	cc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides)

	cfg, err := cc.ClientConfig()
	if clientcmd.IsEmptyConfig(err) {
		// client-go's own text points to KUBERNETES_MASTER, which no one uses.
		return nil, "", errors.New(o.Msg.T("no kubeconfig found: pass --kubeconfig, set KUBECONFIG or create ~/.kube/config (EKS: aws eks update-kubeconfig; Rancher: download the cluster's kubeconfig)"))
	}
	if err != nil {
		return nil, "", fmt.Errorf(o.Msg.T("loading cluster configuration: %w"), err)
	}
	// The client-go default (5 req/s, burst 10) slows down collecting a deployment
	// with several pods. 20/40 is still modest for the kube-apiserver.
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

// ContextNamespace returns the namespace stored in the effective context (what
// kubens or "kubectl config set-context --current --namespace" set), or "" if
// the context sets none. It does not use ClientConfig.Namespace(), which returns
// "default" in that case and would confuse "not set" with "default".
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

// applyReadOnlyGuard puts the read-only guard (readonly.go) on every client
// request, with or without impersonation.
func applyReadOnlyGuard(cfg *rest.Config, msg i18n.Printer) {
	cfg.Wrap(func(rt http.RoundTripper) http.RoundTripper { return readOnlyGuard{next: rt, msg: msg} })
}
