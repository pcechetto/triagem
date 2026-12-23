package doctor

import (
	"errors"
	"strings"
	"testing"

	authv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/i18n"
)

func texts(items []Item, st Status) string {
	var out []string
	for _, it := range items {
		if it.Status == st {
			out = append(out, it.Text)
		}
	}
	return strings.Join(out, "\n")
}

// Both impersonations are needed: the collection does not work with only one of them, or
// when one could not be checked.
func TestDoctorHalfImpersonation(t *testing.T) {
	const users, groups = "impersonate users triagem", "impersonate groups triagem:read"
	broken := func(resource string) *fake.Clientset {
		cs := testClient(users, groups)
		cs.PrependReactor("create", "selfsubjectaccessreviews", func(a k8stesting.Action) (bool, runtime.Object, error) {
			at := a.(k8stesting.CreateAction).GetObject().(*authv1.SelfSubjectAccessReview).Spec.ResourceAttributes
			return at.Resource == resource, nil, errors.New("timeout")
		})
		return cs
	}
	for name, own := range map[string]*fake.Clientset{
		"only the user": testClient(users), "only the group": testClient(groups),
		"the user not checked": broken("users"), "the group not checked": broken("groups"),
	} {
		items := Run(t.Context(), Input{Own: own, Effective: testClient(readPerms...), Impersonate: true})
		if f := failures(items); len(f) != 2 || !strings.Contains(f[1], "read identity permissions not checked") {
			t.Errorf("%s: %q", name, f)
		}
	}
}

func TestDoctorMetrics(t *testing.T) {
	client := func(groups []string, allowed ...string) *fake.Clientset {
		cs := testClient(append(allowed, readPerms...)...)
		for _, g := range groups {
			cs.Resources = append(cs.Resources, &metav1.APIResourceList{GroupVersion: g})
		}
		return cs
	}
	served := []string{"apps/v1", "metrics.k8s.io/v1beta1", "policy/v1"}
	expired := apierrors.NewUnauthorized("refused")
	refused := client(served, "list metrics.k8s.io pods")
	refused.PrependReactor("get", "group", func(k8stesting.Action) (bool, runtime.Object, error) { return true, nil, expired })
	unknown := client(served, "list metrics.k8s.io pods")
	unknown.PrependReactor("create", "selfsubjectaccessreviews", func(a k8stesting.Action) (bool, runtime.Object, error) {
		at := a.(k8stesting.CreateAction).GetObject().(*authv1.SelfSubjectAccessReview).Spec.ResourceAttributes
		return at.Group == "metrics.k8s.io", nil, errors.New("timeout")
	})
	for name, c := range map[string]struct {
		cs     *fake.Clientset
		status Status
		want   string
	}{
		"served and allowed": {client(served, "list metrics.k8s.io pods"), OK, "metrics.k8s.io available and allowed"},
		"served":             {client(served), Warn, "metrics.k8s.io available, but no permission"},
		"missing":            {client([]string{"apps/v1", "policy/v1"}, "list metrics.k8s.io pods"), Warn, "metrics.k8s.io missing in the cluster"},
		"groups not read":    {refused, Warn, "metrics.k8s.io: check failed (refused)"},
		"access not checked": {unknown, Warn, "metrics.k8s.io: check failed (timeout)"},
	} {
		got := Run(t.Context(), Input{Own: c.cs, Effective: c.cs})
		if !strings.Contains(texts(got, c.status), c.want) || strings.Count(texts(got, OK)+texts(got, Warn), "metrics.k8s.io") != 1 {
			t.Errorf("%s: without %q in %+v", name, c.want, got)
		}
	}
	// A check that failed says what to do about it, like the other ones.
	last := func(items []Item) Item { return items[len(items)-1] }
	if it, want := last(Run(t.Context(), Input{Own: refused, Effective: refused})), AuthHint(expired, i18n.Printer{}); want == "" || it.Hint != want {
		t.Errorf("hint %q, want %q", it.Hint, want)
	}
}
