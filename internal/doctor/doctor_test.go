package doctor

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	authv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/version"
	fakediscovery "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/i18n"
)

// testClient returns a fake whose SelfSubjectAccessReview allows what is in
// allowed, keyed as "verb group resource/sub name", plus " @namespace" for a
// review in one namespace.
func testClient(allowed ...string) *fake.Clientset {
	cs := fake.NewClientset()
	cs.Discovery().(*fakediscovery.FakeDiscovery).FakedServerVersion = &version.Info{GitVersion: "v1.37.0"}
	ok := map[string]bool{}
	for _, p := range allowed {
		ok[p] = true
	}
	cs.PrependReactor("create", "selfsubjectaccessreviews", func(a k8stesting.Action) (bool, runtime.Object, error) {
		r := a.(k8stesting.CreateAction).GetObject().(*authv1.SelfSubjectAccessReview)
		at := r.Spec.ResourceAttributes
		rec := at.Resource
		if at.Subresource != "" {
			rec += "/" + at.Subresource
		}
		key := strings.TrimSpace(at.Verb + " " + at.Group + " " + rec + " " + at.Name)
		key = strings.Join(strings.Fields(key), " ")
		if at.Namespace != "" {
			key += " @" + at.Namespace
		}
		r.Status.Allowed = ok[key]
		return true, r, nil
	})
	return cs
}

var readPerms = []string{
	"list pods", "get pods/log", "list events", "list nodes", "get persistentvolumeclaims",
	"get apps replicasets", "get apps deployments",
}

func failures(items []Item) []string {
	var r []string
	for _, it := range items {
		if it.Status == Fail {
			r = append(r, it.Text)
		}
	}
	return r
}

func TestDoctorAllGood(t *testing.T) {
	own := testClient("impersonate users triagem", "impersonate groups triagem:read")
	effective := testClient(readPerms...)
	items := Run(context.Background(), Input{Context: "kind", Own: own, Effective: effective, Impersonate: true})
	if f := failures(items); len(f) > 0 {
		t.Fatalf("there should be no failure: %v", f)
	}
	var b bytes.Buffer
	if !Print(&b, items, i18n.Printer{}) || !strings.Contains(b.String(), "cannot get secrets") || !strings.Contains(b.String(), "v1.37.0") {
		t.Errorf("unexpected output:\n%s", b.String())
	}
}

func TestDoctorNoImpersonateNoRead(t *testing.T) {
	items := Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(), Impersonate: true})
	f := strings.Join(failures(items), "\n")
	if len(failures(items)) != 3 {
		t.Errorf("without impersonation: 2 impersonate failures and 1 summary, got %v", failures(items))
	}
	for _, want := range []string{"cannot impersonate users/triagem", "cannot impersonate groups/triagem:read", "not checked"} {
		if !strings.Contains(f, want) {
			t.Errorf("missing failure %q in:\n%s", want, f)
		}
	}
	var b bytes.Buffer
	if Print(&b, items, i18n.Printer{}) || !strings.Contains(b.String(), "rbac-impersonate.yaml") {
		t.Errorf("should point to the RBAC file:\n%s", b.String())
	}
}

func TestDoctorTooMuchPermission(t *testing.T) {
	own := testClient("impersonate users triagem", "impersonate groups triagem:read")
	effective := testClient(append(readPerms, "get secrets")...)
	f := failures(Run(context.Background(), Input{Own: own, Effective: effective, Impersonate: true}))
	if len(f) != 1 || !strings.Contains(f[0], "can get secrets") {
		t.Errorf("read identity with secrets should fail: %v", f)
	}
}

func TestDoctorBroadPersonalCredential(t *testing.T) {
	personal := testClient(append(readPerms, "get secrets", "delete pods")...)
	items := Run(context.Background(), Input{Own: personal, Effective: personal})
	if f := failures(items); len(f) > 0 {
		t.Fatalf("broad personal permission is not a failure, the client-side guard covers it: %v", f)
	}
	var b bytes.Buffer
	Print(&b, items, i18n.Printer{})
	for _, want := range []string{"read-only guard", "can get secrets, but the client-side guard blocks it", "can delete pods, but the client-side guard"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in:\n%s", want, b.String())
		}
	}
	if strings.Contains(b.String(), "impersonate") {
		t.Errorf("without --impersonate it should not check impersonation:\n%s", b.String())
	}
}

func TestDoctorLimitedPersonalCredential(t *testing.T) {
	podsOnly := testClient("list pods")
	items := Run(context.Background(), Input{Own: podsOnly, Effective: podsOnly})
	if f := failures(items); len(f) > 0 {
		t.Fatalf("without logs or events the collection still works; it should be a warning: %v", f)
	}
	nothing := testClient()
	f := failures(Run(context.Background(), Input{Own: nothing, Effective: nothing}))
	if len(f) != 1 || !strings.Contains(f[0], "list pods") {
		t.Errorf("without list pods the collection does not work: %v", f)
	}
}

func TestAuthHint(t *testing.T) {
	gr := schema.GroupResource{Resource: "users"}
	cases := map[string]error{
		"aws sso login":    errors.New(`getting credentials: exec: executable aws failed with exit code 255: Error when retrieving token from sso: Token has expired`),
		"AWS CLI":          errors.New(`exec: executable aws not found`),
		"kubeconfig again": apierrors.NewUnauthorized("Unauthorized"),
		"read identity":    apierrors.NewForbidden(gr, "triagem", errors.New(`User "ana" cannot impersonate resource "users"`)),
		"VPN":              errors.New(`dial tcp: lookup rancher.empresa.local: no such host`),
		"corporate proxy":  errors.New(`tls: failed to verify certificate: x509: certificate signed by unknown authority`),
	}
	for want, err := range cases {
		if d := AuthHint(err, i18n.Printer{}); !strings.Contains(d, want) {
			t.Errorf("error %q: hint %q does not contain %q", err, d, want)
		}
	}
}

// The pt-BR report translates texts and labels; Status stays the code.
func TestDoctorPortuguese(t *testing.T) {
	pt := i18n.New(i18n.Portuguese)
	items := Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(), Impersonate: true, Msg: pt})
	var b bytes.Buffer
	Print(&b, items, pt)
	for _, want := range []string{"[falha] seu usuário não pode impersonar users/triagem", "rbac-impersonate.yaml com o grupo da sua equipe"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in:\n%s", want, b.String())
		}
	}
	if items[0].Status != OK {
		t.Errorf("Status should be the code %q, got %q", OK, items[0].Status)
	}
	if d := AuthHint(apierrors.NewUnauthorized("x"), pt); !strings.Contains(d, "baixe de novo") {
		t.Errorf("pt-BR hint: %q", d)
	}
}

// Access to one namespace only (exploratory lab of 2026-12-20, situation C1):
// with -n or the context's namespace the doctor checks there, passes, and
// warns that targets need their namespace.
func TestDoctorNamespaceOnly(t *testing.T) {
	var inShop []string
	for _, p := range readPerms {
		if p != "list nodes" {
			inShop = append(inShop, p+" @shop")
		}
	}
	items := Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(inShop...), Namespace: "shop"})
	if f := failures(items); len(f) > 0 {
		t.Fatalf("collecting in shop works, no failure expected: %v", f)
	}
	var b bytes.Buffer
	Print(&b, items, i18n.Printer{})
	for _, want := range []string{
		"[ok   ] your user can list pods in namespace shop",
		"[ok   ] your user can get pods/log in namespace shop",
		"[ok   ] your user cannot get secrets in namespace shop",
		"[warn ] your user cannot list nodes: the package will have no node data",
		"[warn ] your user cannot list pods in all namespaces: give each target its namespace",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q in:\n%s", want, b.String())
		}
	}

	// The same access without a namespace: the search in all namespaces fails,
	// and the hint points to -n.
	items = Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(inShop...)})
	b.Reset()
	Print(&b, items, i18n.Printer{})
	if !strings.Contains(b.String(), "[fail ] your user cannot list pods: the collection does not work") ||
		!strings.Contains(b.String(), "run triagem doctor -n <namespace>") {
		t.Errorf("without a namespace:\n%s", b.String())
	}

	// In a namespace the user cannot read.
	items = Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(inShop...), Namespace: "bank"})
	b.Reset()
	Print(&b, items, i18n.Printer{})
	if !strings.Contains(b.String(), "cannot list pods in namespace bank: the collection does not work") ||
		!strings.Contains(b.String(), "ask for read access to namespace bank") {
		t.Errorf("namespace bank:\n%s", b.String())
	}

	// Cluster-wide access with a namespace: the search line is ok.
	all := append(append([]string{}, inShop...), "list pods", "list nodes")
	items = Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(all...), Namespace: "shop"})
	b.Reset()
	Print(&b, items, i18n.Printer{})
	if !strings.Contains(b.String(), "[ok   ] your user can list pods in all namespaces") || len(failures(items)) > 0 {
		t.Errorf("cluster-wide access:\n%s", b.String())
	}
}
