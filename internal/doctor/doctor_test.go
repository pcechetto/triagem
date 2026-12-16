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
)

// testClient devolve um fake cujo SelfSubjectAccessReview permite o que estiver em
// permitidos, na chave "verbo grupo recurso/sub nome".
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
		r.Status.Allowed = ok[key]
		return true, r, nil
	})
	return cs
}

var readPerms = []string{
	"list pods", "get pods/log", "list events", "list nodes",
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
	own := testClient("impersonate users triagem", "impersonate groups triagem:leitura")
	effective := testClient(readPerms...)
	items := Run(context.Background(), Input{Context: "kind", Own: own, Effective: effective, Impersonate: true})
	if f := failures(items); len(f) > 0 {
		t.Fatalf("não deveria haver falha: %v", f)
	}
	var b bytes.Buffer
	if !Print(&b, items) || !strings.Contains(b.String(), "não pode get secrets") || !strings.Contains(b.String(), "v1.37.0") {
		t.Errorf("saída inesperada:\n%s", b.String())
	}
}

func TestDoctorNoImpersonateNoRead(t *testing.T) {
	items := Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(), Impersonate: true})
	f := strings.Join(failures(items), "\n")
	if len(failures(items)) != 3 {
		t.Errorf("sem impersonation: 2 falhas de impersonate e 1 resumo, veio %v", failures(items))
	}
	for _, want := range []string{"não pode impersonar users/triagem", "não pode impersonar groups/triagem:leitura", "não verificadas"} {
		if !strings.Contains(f, want) {
			t.Errorf("falta a falha %q em:\n%s", want, f)
		}
	}
	var b bytes.Buffer
	if Print(&b, items) || !strings.Contains(b.String(), "rbac-impersonar.yaml") {
		t.Errorf("deveria apontar o arquivo de RBAC:\n%s", b.String())
	}
}

func TestDoctorTooMuchPermission(t *testing.T) {
	own := testClient("impersonate users triagem", "impersonate groups triagem:leitura")
	effective := testClient(append(readPerms, "get secrets")...)
	f := failures(Run(context.Background(), Input{Own: own, Effective: effective, Impersonate: true}))
	if len(f) != 1 || !strings.Contains(f[0], "pode get secrets") {
		t.Errorf("identidade de leitura com secrets deveria falhar: %v", f)
	}
}

func TestDoctorBroadPersonalCredential(t *testing.T) {
	personal := testClient(append(readPerms, "get secrets", "delete pods")...)
	items := Run(context.Background(), Input{Own: personal, Effective: personal})
	if f := failures(items); len(f) > 0 {
		t.Fatalf("permissão pessoal ampla não é falha, a trava do cliente cobre: %v", f)
	}
	var b bytes.Buffer
	Print(&b, items)
	for _, want := range []string{"trava de somente leitura", "pode get secrets, mas a trava do cliente bloqueia", "pode delete pods, mas a trava"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("falta %q em:\n%s", want, b.String())
		}
	}
	if strings.Contains(b.String(), "impersonar") {
		t.Errorf("sem --impersonate não deveria checar impersonation:\n%s", b.String())
	}
}

func TestDoctorLimitedPersonalCredential(t *testing.T) {
	podsOnly := testClient("list pods")
	items := Run(context.Background(), Input{Own: podsOnly, Effective: podsOnly})
	if f := failures(items); len(f) > 0 {
		t.Fatalf("sem logs ou eventos a coleta ainda funciona; deveria ser aviso: %v", f)
	}
	nothing := testClient()
	f := failures(Run(context.Background(), Input{Own: nothing, Effective: nothing}))
	if len(f) != 1 || !strings.Contains(f[0], "list pods") {
		t.Errorf("sem list pods a coleta não funciona: %v", f)
	}
}

func TestAuthHint(t *testing.T) {
	gr := schema.GroupResource{Resource: "users"}
	cases := map[string]error{
		"aws sso login":   errors.New(`getting credentials: exec: executable aws failed with exit code 255: Error when retrieving token from sso: Token has expired`),
		"AWS CLI":         errors.New(`exec: executable aws not found`),
		"baixe de novo":   apierrors.NewUnauthorized("Unauthorized"),
		"impersonar":      apierrors.NewForbidden(gr, "triagem", errors.New(`User "ana" cannot impersonate resource "users"`)),
		"VPN":             errors.New(`dial tcp: lookup rancher.empresa.local: no such host`),
		"proxy corporati": errors.New(`tls: failed to verify certificate: x509: certificate signed by unknown authority`),
	}
	for want, err := range cases {
		if d := AuthHint(err); !strings.Contains(d, want) {
			t.Errorf("erro %q: dica %q não contém %q", err, d, want)
		}
	}
}
