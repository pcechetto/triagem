// Package kube builds the Kubernetes client.
package kube

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/http"
	"slices"
	"strings"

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

// RancherClusterObject is in the refusals of Rancher itself. Before it passes a call to
// the cluster, it checks that the user can read this object, which is not in the cluster.
const RancherClusterObject = "clusters.management.cattle.io"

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

// ForHost builds a client for an address, without a kubeconfig. Who authenticates is the
// transport: in the browser, the cookie of the Rancher session. The read-only guard is
// the same as in Config.
func ForHost(host string, msg i18n.Printer) (kubernetes.Interface, error) {
	cfg := &rest.Config{Host: host, QPS: clientQPS, Burst: clientBurst}
	applyReadOnlyGuard(cfg, msg)
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		return nil, fmt.Errorf(msg.T("creating client: %w"), err)
	}
	return cs, nil
}

// The client-go default (5 req/s, burst 10) slows down collecting a deployment
// with several pods. 20/40 is still modest for the kube-apiserver.
const (
	clientQPS   = 20
	clientBurst = 40
)

// Config builds the rest.Config; exported for doctor, which needs one client
// with and one without impersonation.
func Config(o Options) (*rest.Config, string, error) {
	rules := loadingRules(o)
	overrides := &clientcmd.ConfigOverrides{CurrentContext: o.Context}
	cc := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, overrides)

	cfg, err := cc.ClientConfig()
	if clientcmd.IsEmptyConfig(err) {
		// client-go's own text points to KUBERNETES_MASTER, which no one uses.
		return nil, "", errors.New(o.Msg.T("no kubeconfig found: pass --kubeconfig, set KUBECONFIG or create ~/.kube/config (EKS: aws eks update-kubeconfig; Rancher: download the cluster's kubeconfig)"))
	}
	if err != nil {
		missing := o.Kubeconfig != "" && errors.Is(err, fs.ErrNotExist)
		err = fmt.Errorf(o.Msg.T("loading cluster configuration: %w"), err)
		if missing {
			return nil, "", fmt.Errorf("%w\n  -> %s", err, o.Msg.T("check the path in --kubeconfig, or leave the flag out to use KUBECONFIG or ~/.kube/config"))
		}
		if raw, rawErr := cc.RawConfig(); rawErr == nil && o.Context != "" && raw.Contexts[o.Context] == nil && len(raw.Contexts) > 0 {
			err = fmt.Errorf("%w\n  -> %s", err, o.Msg.Tf("contexts of the kubeconfig: %s", someContexts(slices.Sorted(maps.Keys(raw.Contexts)), o.Context)))
		}
		return nil, "", err
	}
	cfg.QPS, cfg.Burst = clientQPS, clientBurst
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

// someContexts lists the contexts, the ones that have what was asked first. Who has access
// to many clusters has dozens of them.
func someContexts(names []string, asked string) string {
	const most = 10
	like := func(name string) bool {
		a, b := strings.ToLower(name), strings.ToLower(asked)
		return strings.Contains(a, b) || len(a) > 2 && strings.Contains(b, a)
	}
	slices.SortStableFunc(names, func(a, b string) int {
		switch {
		case like(a) == like(b):
			return 0
		case like(a):
			return -1
		}
		return 1
	})
	if len(names) > most {
		return strings.Join(names[:most], ", ") + fmt.Sprintf(", ... (%d)", len(names))
	}
	return strings.Join(names, ", ")
}

// ContextNamespace returns the namespace stored in the effective context (what
// kubens or "kubectl config set-context --current --namespace" set), or "" if
// the context sets none. It does not use ClientConfig.Namespace(), which returns
// "default" in that case and would confuse "not set" with "default".
func ContextNamespace(o Options) string {
	raw, err := loadingRules(o).Load()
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

// Contexts returns the names of the contexts of the kubeconfig, sorted, for shell completion.
// It only reads the file. A kubeconfig that cannot be read has none.
func Contexts(o Options) []string {
	raw, err := loadingRules(o).Load()
	if err != nil {
		return nil
	}
	return slices.Sorted(maps.Keys(raw.Contexts))
}

// loadingRules tells where the kubeconfig is: --kubeconfig, KUBECONFIG or ~/.kube/config.
func loadingRules(o Options) *clientcmd.ClientConfigLoadingRules {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if o.Kubeconfig != "" {
		rules.ExplicitPath = o.Kubeconfig
	}
	return rules
}

// applyReadOnlyGuard puts the read-only guard (readonly.go) on every client
// request, with or without impersonation.
func applyReadOnlyGuard(cfg *rest.Config, msg i18n.Printer) {
	base := ""
	if u, _, err := rest.DefaultServerUrlFor(cfg); err == nil { // with an error, there is no client
		base = u.Path
	}
	cfg.Wrap(func(rt http.RoundTripper) http.RoundTripper { return readOnlyGuard{next: rt, msg: msg, base: base} })
}
