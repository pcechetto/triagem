// Package doctor checks, without changing anything, whether the workstation is
// ready to collect: API reachability, authentication, impersonation and effective
// permissions.
package doctor

import (
	"context"
	"fmt"
	"io"
	"strings"

	authv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
)

type Status string

const (
	OK   Status = "ok"
	Fail Status = "fail"
	Warn Status = "warn"
)

type Item struct {
	Status Status
	Text   string
	Hint   string
}

// Input: Own uses only the analyst's kubeconfig; Effective is the client the
// collection uses (the same one, except with --impersonate).
type Input struct {
	Context     string
	Own         kubernetes.Interface
	Effective   kubernetes.Interface
	Impersonate bool
	// Namespace where the namespaced permissions are checked: -n or the
	// context's. Empty: all namespaces, which a target without one needs.
	Namespace string
	Msg       i18n.Printer // report language; the zero value is English
}

type permission struct {
	verb, group, resource, sub string
	want                       bool
	missingEffect              string // effect on the collection when missing; empty: the collection does not work
	cluster                    bool   // cluster-scoped resource: checked without the namespace
}

// Permissions the collection uses, and those the read identity must NOT have.
var permissions = []permission{
	{"list", "", "pods", "", true, "", false},
	{"get", "", "pods", "log", true, i18n.N("the package will have no logs"), false},
	{"list", "", "events", "", true, i18n.N("the package will have no events"), false},
	{"list", "", "nodes", "", true, i18n.N("the package will have no node data"), true},
	{"get", "", "persistentvolumeclaims", "", true, i18n.N("the package will have no PersistentVolumeClaim data"), false},
	{"get", "apps", "replicasets", "", true, i18n.N("the package will have no owner chain"), false},
	{"list", "apps", "replicasets", "", true, i18n.N("the package of a deployment will have no ReplicaSets, and may miss pods"), false},
	{"get", "apps", "deployments", "", true, i18n.N("deployment targets do not work"), false},
	{"get", "", "secrets", "", false, "", false},
	{"get", "", "configmaps", "", false, "", false},
	{"create", "", "pods", "exec", false, "", false},
	{"delete", "", "pods", "", false, "", false},
}

// Run performs the checks. The access reviews (SelfSubjectAccessReview) use
// the create verb on an API that persists nothing, like kubectl auth can-i.
func Run(ctx context.Context, e Input) []Item {
	var items []Item
	msg := e.Msg
	add := func(s Status, hint, text string) {
		items = append(items, Item{Status: s, Text: text, Hint: hint})
	}

	v, err := e.Own.Discovery().ServerVersionWithContext(ctx)
	if err != nil {
		add(Fail, AuthHint(err, msg), msg.Tf("context %s: API unreachable or invalid credential (%v)", e.Context, err))
		return items
	}
	add(OK, "", msg.Tf("context %s: API responded, Kubernetes %s", e.Context, v.GitVersion))

	if e.Impersonate {
		// The checks below ask the cluster, but through the address of Rancher it is
		// Rancher that refuses the impersonated calls, whatever the RBAC of the cluster.
		if _, err := allowed(ctx, e.Effective, authv1.ResourceAttributes{Verb: "list", Resource: "pods"}); rancherRefusesImpersonate(err) {
			add(Fail, AuthHint(err, msg), msg.Tf("the address of context %s does not accept --impersonate (%v)", e.Context, err))
			return items
		}
	}

	if !e.Impersonate {
		add(OK, "", msg.T("personal credential, with a client-side read-only guard: GET and HEAD only; no secrets, configmaps, exec, attach, portforward or proxy"))
	} else {
		impOK := true
		for _, target := range []struct{ resource, name string }{{"users", kube.ReadUser}, {"groups", kube.ReadGroup}} {
			ok, err := allowed(ctx, e.Own, authv1.ResourceAttributes{Verb: "impersonate", Resource: target.resource, Name: target.name})
			impOK = impOK && err == nil && ok
			switch {
			case err != nil:
				add(Fail, "", msg.Tf("impersonate %s/%s: check failed (%v)", target.resource, target.name, err))
			case ok:
				add(OK, "", msg.Tf("your user can impersonate %s/%s", target.resource, target.name))
			default:
				add(Fail, msg.T("ask the cluster admin to apply deploy/rbac-impersonate.yaml with your team's group (see docs/install.md)"),
					msg.Tf("your user cannot impersonate %s/%s", target.resource, target.name))
			}
		}
		if !impOK {
			// Without impersonation every collection call is denied; checking each
			// permission would only repeat the same failure.
			add(Fail, "", msg.T("read identity permissions not checked: without impersonation the collection does not work"))
			return items
		}
	}

	who := msg.T("your user")
	if e.Impersonate {
		who = msg.Tf("%s (group %s)", kube.ReadUser, kube.ReadGroup)
	}
	for _, p := range permissions {
		attr := authv1.ResourceAttributes{Verb: p.verb, Group: p.group, Resource: p.resource, Subresource: p.sub}
		name := p.resource
		if p.sub != "" {
			name += "/" + p.sub
		}
		if !p.cluster && e.Namespace != "" {
			attr.Namespace = e.Namespace
			name = msg.Tf("%s in namespace %s", name, e.Namespace)
		}
		ok, err := allowed(ctx, e.Effective, attr)
		switch {
		case err != nil:
			add(Fail, AuthHint(err, msg), msg.Tf("%s %s: check failed (%v)", p.verb, name, err))
		case ok == p.want && p.want:
			add(OK, "", msg.Tf("%s can %s %s", who, p.verb, name))
		case ok == p.want:
			add(OK, "", msg.Tf("%s cannot %s %s", who, p.verb, name))
		case p.want && e.Impersonate:
			add(Fail, msg.T("ask the cluster admin to apply deploy/rbac-read.yaml"), msg.Tf("%s cannot %s %s, which the collection uses", who, p.verb, name))
		case p.want && p.missingEffect == "" && e.Namespace != "":
			add(Fail, msg.Tf("ask for read access to namespace %s, or run triagem doctor -n with a namespace you can read", e.Namespace),
				msg.Tf("%s cannot %s %s: the collection does not work", who, p.verb, name))
		case p.want && p.missingEffect == "":
			add(Fail, msg.T("ask for read access to this cluster; if your access is limited to some namespaces, run triagem doctor -n <namespace>"),
				msg.Tf("%s cannot %s %s: the collection does not work", who, p.verb, name))
		case p.want:
			add(Warn, "", msg.Tf("%s cannot %s %s: %s", who, p.verb, name, msg.T(p.missingEffect)))
		case !e.Impersonate:
			add(OK, "", msg.Tf("%s can %s %s, but the client-side guard blocks it", who, p.verb, name))
		default:
			add(Fail, msg.Tf("the read identity has too many permissions; review the bindings of group %s", kube.ReadGroup),
				msg.Tf("%s can %s %s", who, p.verb, name))
		}
	}

	// A target without a namespace is searched in all of them, among the pods and among the
	// deployments: without one of the two, the search does not work. Without a namespace, the
	// permission for the pods was already checked above.
	search := []authv1.ResourceAttributes{{Verb: "list", Resource: "pods"}, {Verb: "list", Group: "apps", Resource: "deployments"}}
	if e.Namespace == "" {
		search = search[1:]
	}
	var can, cannot []string
	for _, attr := range search {
		ok, err := allowed(ctx, e.Effective, attr)
		switch {
		case err != nil:
			add(Fail, AuthHint(err, msg), msg.Tf("%s %s: check failed (%v)", "list", msg.Tf("%s in all namespaces", attr.Resource), err))
		case ok:
			can = append(can, attr.Resource)
		default:
			cannot = append(cannot, attr.Resource)
		}
	}
	switch {
	case len(cannot) > 0:
		add(Warn, "", msg.Tf("%s cannot list %s in all namespaces: give each target its namespace (<namespace>/<name> or -n)", who, strings.Join(cannot, ", ")))
	case len(can) == len(search):
		add(OK, "", msg.Tf("%s can list %s in all namespaces: a target without a namespace is searched in all of them", who, strings.Join(can, ", ")))
	}

	groups, err := e.Own.Discovery().ServerGroupsWithContext(ctx)
	metrics := false
	if err == nil {
		for _, g := range groups.Groups {
			metrics = metrics || g.Name == "metrics.k8s.io"
		}
	}
	ok := false
	if metrics {
		ok, err = allowed(ctx, e.Effective, authv1.ResourceAttributes{Verb: "list", Group: "metrics.k8s.io", Resource: "pods", Namespace: e.Namespace})
	}
	switch {
	case err != nil:
		add(Warn, AuthHint(err, msg), msg.Tf("metrics.k8s.io: check failed (%v); without it, the package will have only requests and limits", err))
	case ok:
		add(OK, "", msg.T("metrics.k8s.io available and allowed: the package will have real CPU and memory usage"))
	case metrics:
		add(Warn, msg.T("optional: deploy/rbac-metrics.yaml"), msg.T("metrics.k8s.io available, but no permission: the package will have only requests and limits"))
	default:
		add(Warn, "", msg.T("metrics.k8s.io missing in the cluster: the package will have only requests and limits"))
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

// statusLabel is the output label of each Status, translated in Print.
var statusLabel = map[Status]string{OK: i18n.N("ok"), Fail: i18n.N("fail"), Warn: i18n.N("warn")}

// Print writes the items and returns true if there was no failure.
func Print(w io.Writer, items []Item, msg i18n.Printer) bool {
	without := true
	for _, it := range items {
		fmt.Fprintf(w, "[%-5s] %s\n", msg.T(statusLabel[it.Status]), it.Text)
		if it.Hint != "" {
			fmt.Fprintf(w, "        -> %s\n", it.Hint)
		}
		without = without && it.Status != Fail
	}
	return without
}
