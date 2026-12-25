package doctor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/version"
	fakediscovery "k8s.io/client-go/discovery/fake"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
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
	"get apps replicasets", "list apps replicasets", "get apps deployments", "list apps deployments",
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
		"aws sso login":    errors.New(`getting credentials: exec: executable aws failed with exit code 255`),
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

// Rancher checks each call before it passes it to the cluster, and answers with its own
// text. These are the answers of Rancher v2.16.0 in the lab (hack/rancher-lab.sh) on
// 2026-12-22; %s is the user in the message.
const rancherNoCluster = `{"Code":{"Code":"Forbidden","Status":403},"Message":"clusters.management.cattle.io \"c-m-q272qgsl\" is forbidden: User \"%s\" cannot get resource \"clusters\" in API group \"management.cattle.io\" at the cluster scope","Cause":null,"FieldName":""}`

// rancherNoImpersonate are the refusals of --impersonate, in the order in which they
// appear as the admin gives the identity what the previous one asked for.
var rancherNoImpersonate = []struct {
	name   string
	status int
	body   string
}{
	{"user", http.StatusForbidden, "not allowed to impersonate user"},
	{"group", http.StatusForbidden, "not allowed to impersonate group"},
	{"cluster", http.StatusForbidden, fmt.Sprintf(rancherNoCluster, "triagem")},
	{"no such user in Rancher", http.StatusInternalServerError, `unable to create impersonator account: error getting service account token: error setting up impersonation for user triagem: users.management.cattle.io "triagem" not found`},
	{"group unknown to Rancher", http.StatusForbidden, `{"kind":"Status","apiVersion":"v1","metadata":{},"status":"Failure","message":"pods \"oomkill\" is forbidden: User \"system:serviceaccount:cattle-impersonation-system:cattle-impersonation-triagem\" cannot impersonate-on:user-info:get resource \"pods\" in API group \"\" in the namespace \"triagem-lab\"","reason":"Forbidden","details":{"name":"oomkill","kind":"pods"},"code":403}`},
}

// rancher answers like the address of Rancher: the calls of the user reach the cluster,
// where they can impersonate, and the impersonated ones get the refusal.
func rancher(t *testing.T, status int, body string) (own, effective kubernetes.Interface) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reply := func(v any) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(v)
		}
		switch path := strings.TrimPrefix(r.URL.Path, "/k8s/clusters/c-m-q272qgsl"); {
		case r.Header.Get("Impersonate-User") != "":
			if strings.HasPrefix(body, `{"kind"`) { // the API server of the cluster, not Rancher
				w.Header().Set("Content-Type", "application/json")
			}
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		case path == "/version":
			reply(version.Info{GitVersion: "v1.37.2+k3s1"})
		case strings.HasSuffix(path, "/selfsubjectaccessreviews"):
			reply(authv1.SelfSubjectAccessReview{Status: authv1.SubjectAccessReviewStatus{Allowed: true}})
		default:
			reply(metav1.APIGroupList{})
		}
	}))
	t.Cleanup(srv.Close)
	cfg := &rest.Config{Host: srv.URL + "/k8s/clusters/c-m-q272qgsl", QPS: -1}
	imp := rest.CopyConfig(cfg)
	imp.Impersonate = rest.ImpersonationConfig{UserName: kube.ReadUser, Groups: []string{kube.ReadGroup}}
	return kubernetes.NewForConfigOrDie(cfg), kubernetes.NewForConfigOrDie(imp)
}

// Through the address of Rancher, the cluster says that the user can impersonate and
// Rancher refuses every call: one failure with the way out, not one for each permission.
func TestDoctorRancherRefusesImpersonate(t *testing.T) {
	for _, c := range rancherNoImpersonate {
		t.Run(c.name, func(t *testing.T) {
			own, effective := rancher(t, c.status, c.body)
			items := Run(context.Background(), Input{Context: "downstream", Own: own, Effective: effective, Impersonate: true})
			if len(items) != 2 || items[0].Status != OK || items[1].Status != Fail {
				t.Fatalf("expected the API ok and one failure, got %+v", items)
			}
			if !strings.Contains(items[1].Hint, "Authorized Cluster Endpoint") || !strings.Contains(items[1].Hint, "without --impersonate") {
				t.Errorf("hint without the way out: %q", items[1].Hint)
			}
			// The same user, without --impersonate, goes through.
			if f := failures(Run(context.Background(), Input{Context: "downstream", Own: own, Effective: own})); len(f) > 0 {
				t.Errorf("without --impersonate there should be no failure: %v", f)
			}
		})
	}
}

func TestAuthHintRancher(t *testing.T) {
	answer := func(status int, text string) error {
		return apierrors.NewGenericServerResponse(status, "get", schema.GroupResource{Resource: "pods"}, "oomkill", text, 0, true)
	}
	missing := "getting credentials: exec: executable %s not found\n\nIt looks like you are trying to use a client-go credential plugin that is not installed."
	for _, c := range []struct {
		name string
		err  error
		want string
		not  string
	}{
		// An expired, deleted or wrong token is a 403 about an object of Rancher, not a 401.
		{"expired token", answer(403, fmt.Sprintf(rancherNoCluster, "system:unauthenticated")), "download the kubeconfig again", "doctor"},
		{"not a member of the cluster", answer(403, fmt.Sprintf(rancherNoCluster, "u-w7tjx")), "no access to this cluster in Rancher", "impersonate"},
		{"rancher CLI", fmt.Errorf(missing, "rancher"), "install the Rancher CLI", "AWS"},
		{"rancher CLI of Windows", fmt.Errorf(missing, "rancher.exe"), "install the Rancher CLI", "AWS"},
		// By its path, the command may be installed somewhere else.
		{"path of Windows without .exe", fmt.Errorf(missing, `C:\tools\rancher`), `does not run from C:\tools\rancher: install it there`, "PATH"},
		{"path of Windows", errors.New(`getting credentials: exec: fork/exec C:\Program Files\Amazon\AWSCLIV2\aws.exe: The system cannot find the file specified.`), `does not run from C:\Program Files\Amazon\AWSCLIV2\aws.exe: install`, "PATH"},
		{"path of Windows in Portuguese", errors.New(`getting credentials: exec: fork/exec C:\AWS\aws.exe: O sistema não pode encontrar o caminho especificado.`), `does not run from C:\AWS\aws.exe: install`, "PATH"},
		{"path of Linux", errors.New(`getting credentials: exec: fork/exec /opt/aws: no such file or directory`), "does not run from /opt/aws: install", "PATH"},
		{"failed on Windows", errors.New(`getting credentials: exec: executable C:\AWS\aws.exe failed with exit code 255`), "aws sso login", "does not run"},
		{"another plugin", fmt.Errorf(missing, "kubelogin"), "not in PATH", "AWS"},
		// The service account that Rancher uses for a person is not the one of --impersonate.
		{"account of a person", answer(403, `pods "x" is forbidden: User "system:serviceaccount:cattle-impersonation-system:cattle-impersonation-u-zrmt2" cannot get resource "pods"`), "access denied", "Authorized"},
	} {
		d := AuthHint(c.err, i18n.Printer{})
		if !strings.Contains(d, c.want) || strings.Contains(d, c.not) {
			t.Errorf("%s: hint %q should contain %q and not %q", c.name, d, c.want, c.not)
		}
	}
	for _, c := range rancherNoImpersonate {
		if d := AuthHint(answer(c.status, c.body), i18n.Printer{}); !strings.Contains(d, "Authorized Cluster Endpoint") {
			t.Errorf("%s: hint %q does not name the direct endpoint", c.name, d)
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

// The search of a target without a namespace lists the deployments too.
func TestDoctorSearch(t *testing.T) {
	without := func(perm string) []string {
		var out []string
		for _, p := range readPerms {
			if p != perm {
				out = append(out, p)
			}
			out = append(out, p+" @shop")
		}
		return out
	}
	for _, c := range []struct{ missing, ns, want string }{
		{"list apps deployments", "", "[warn ] your user cannot list deployments in all namespaces: give each target its namespace"},
		{"list apps deployments", "shop", "[warn ] your user cannot list deployments in all namespaces: give each target its namespace"},
		{"list pods", "shop", "[warn ] your user cannot list pods in all namespaces: give each target its namespace"},
		{"list apps replicasets", "", "[warn ] your user cannot list replicasets: the package of a deployment will have no ReplicaSets"},
		{"", "", "[ok   ] your user can list deployments in all namespaces: a target without a namespace is searched"},
		{"", "shop", "[ok   ] your user can list pods, deployments in all namespaces: a target without a namespace is searched"},
	} {
		items := Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(without(c.missing)...), Namespace: c.ns})
		var b bytes.Buffer
		Print(&b, items, i18n.Printer{})
		if !strings.Contains(b.String(), c.want) || c.missing == "list apps deployments" && strings.Contains(b.String(), "is searched in all of them") {
			t.Errorf("without %q, namespace %q:\n%s", c.missing, c.ns, b.String())
		}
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
		"[warn ] your user cannot list pods, deployments in all namespaces: give each target its namespace",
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
	all := append(append([]string{}, inShop...), "list pods", "list nodes", "list apps deployments")
	items = Run(context.Background(), Input{Context: "kind", Own: testClient(), Effective: testClient(all...), Namespace: "shop"})
	b.Reset()
	Print(&b, items, i18n.Printer{})
	if !strings.Contains(b.String(), "[ok   ] your user can list pods, deployments in all namespaces") || len(failures(items)) > 0 {
		t.Errorf("cluster-wide access:\n%s", b.String())
	}
}
