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

// cliente devolve um fake cujo SelfSubjectAccessReview permite o que estiver em
// permitidos, na chave "verbo grupo recurso/sub nome".
func cliente(permitidos ...string) *fake.Clientset {
	cs := fake.NewClientset()
	cs.Discovery().(*fakediscovery.FakeDiscovery).FakedServerVersion = &version.Info{GitVersion: "v1.37.0"}
	ok := map[string]bool{}
	for _, p := range permitidos {
		ok[p] = true
	}
	cs.PrependReactor("create", "selfsubjectaccessreviews", func(a k8stesting.Action) (bool, runtime.Object, error) {
		r := a.(k8stesting.CreateAction).GetObject().(*authv1.SelfSubjectAccessReview)
		at := r.Spec.ResourceAttributes
		rec := at.Resource
		if at.Subresource != "" {
			rec += "/" + at.Subresource
		}
		chave := strings.TrimSpace(at.Verb + " " + at.Group + " " + rec + " " + at.Name)
		chave = strings.Join(strings.Fields(chave), " ")
		r.Status.Allowed = ok[chave]
		return true, r, nil
	})
	return cs
}

var leitura = []string{
	"list pods", "get pods/log", "list events", "list nodes",
	"get apps replicasets", "get apps deployments",
}

func falhas(itens []Item) []string {
	var r []string
	for _, it := range itens {
		if it.Status == Falha {
			r = append(r, it.Texto)
		}
	}
	return r
}

func TestDoctorTudoCerto(t *testing.T) {
	proprio := cliente("impersonate users triagem", "impersonate groups triagem:leitura")
	efetivo := cliente(leitura...)
	itens := Rodar(context.Background(), Entrada{Contexto: "kind", Proprio: proprio, Efetivo: efetivo, Impersonar: true})
	if f := falhas(itens); len(f) > 0 {
		t.Fatalf("não deveria haver falha: %v", f)
	}
	var b bytes.Buffer
	if !Imprimir(&b, itens) || !strings.Contains(b.String(), "não pode get secrets") || !strings.Contains(b.String(), "v1.37.0") {
		t.Errorf("saída inesperada:\n%s", b.String())
	}
}

func TestDoctorSemImpersonateESemLeitura(t *testing.T) {
	itens := Rodar(context.Background(), Entrada{Contexto: "kind", Proprio: cliente(), Efetivo: cliente(), Impersonar: true})
	f := strings.Join(falhas(itens), "\n")
	if len(falhas(itens)) != 3 {
		t.Errorf("sem impersonation: 2 falhas de impersonate e 1 resumo, veio %v", falhas(itens))
	}
	for _, esperado := range []string{"não pode impersonar users/triagem", "não pode impersonar groups/triagem:leitura", "não verificadas"} {
		if !strings.Contains(f, esperado) {
			t.Errorf("falta a falha %q em:\n%s", esperado, f)
		}
	}
	var b bytes.Buffer
	if Imprimir(&b, itens) || !strings.Contains(b.String(), "rbac-impersonar.yaml") {
		t.Errorf("deveria apontar o arquivo de RBAC:\n%s", b.String())
	}
}

func TestDoctorPermissaoDemais(t *testing.T) {
	proprio := cliente("impersonate users triagem", "impersonate groups triagem:leitura")
	efetivo := cliente(append(leitura, "get secrets")...)
	f := falhas(Rodar(context.Background(), Entrada{Proprio: proprio, Efetivo: efetivo, Impersonar: true}))
	if len(f) != 1 || !strings.Contains(f[0], "pode get secrets") {
		t.Errorf("identidade de leitura com secrets deveria falhar: %v", f)
	}
}

func TestDoctorCredencialPessoalAmpla(t *testing.T) {
	pessoal := cliente(append(leitura, "get secrets", "delete pods")...)
	itens := Rodar(context.Background(), Entrada{Proprio: pessoal, Efetivo: pessoal})
	if f := falhas(itens); len(f) > 0 {
		t.Fatalf("permissão pessoal ampla não é falha, a trava do cliente cobre: %v", f)
	}
	var b bytes.Buffer
	Imprimir(&b, itens)
	for _, esperado := range []string{"trava de somente leitura", "pode get secrets, mas a trava do cliente bloqueia", "pode delete pods, mas a trava"} {
		if !strings.Contains(b.String(), esperado) {
			t.Errorf("falta %q em:\n%s", esperado, b.String())
		}
	}
	if strings.Contains(b.String(), "impersonar") {
		t.Errorf("sem --impersonate não deveria checar impersonation:\n%s", b.String())
	}
}

func TestDoctorCredencialPessoalLimitada(t *testing.T) {
	soPods := cliente("list pods")
	itens := Rodar(context.Background(), Entrada{Proprio: soPods, Efetivo: soPods})
	if f := falhas(itens); len(f) > 0 {
		t.Fatalf("sem logs ou eventos a coleta ainda funciona; deveria ser aviso: %v", f)
	}
	nada := cliente()
	f := falhas(Rodar(context.Background(), Entrada{Proprio: nada, Efetivo: nada}))
	if len(f) != 1 || !strings.Contains(f[0], "list pods") {
		t.Errorf("sem list pods a coleta não funciona: %v", f)
	}
}

func TestDicaAutenticacao(t *testing.T) {
	gr := schema.GroupResource{Resource: "users"}
	casos := map[string]error{
		"aws sso login":   errors.New(`getting credentials: exec: executable aws failed with exit code 255: Error when retrieving token from sso: Token has expired`),
		"AWS CLI":         errors.New(`exec: executable aws not found`),
		"baixe de novo":   apierrors.NewUnauthorized("Unauthorized"),
		"impersonar":      apierrors.NewForbidden(gr, "triagem", errors.New(`User "ana" cannot impersonate resource "users"`)),
		"VPN":             errors.New(`dial tcp: lookup rancher.empresa.local: no such host`),
		"proxy corporati": errors.New(`tls: failed to verify certificate: x509: certificate signed by unknown authority`),
	}
	for esperado, err := range casos {
		if d := DicaAutenticacao(err); !strings.Contains(d, esperado) {
			t.Errorf("erro %q: dica %q não contém %q", err, d, esperado)
		}
	}
}
