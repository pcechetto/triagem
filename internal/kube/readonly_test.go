package kube

import (
	"net/http"
	"net/http/httptest"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/pcechetto/triagem/internal/i18n"
)

func TestCheckReadOnly(t *testing.T) {
	allowed := [][2]string{
		{"GET", "/api/v1/namespaces/loja/pods/api-1"},
		{"GET", "/api/v1/namespaces/loja/pods/api-1/log"},
		{"GET", "/api/v1/namespaces/loja/pods/secrets"}, // pod named "secrets"
		{"GET", "/api/v1/pods"},
		{"GET", "/api/v1/nodes/worker-1"},
		{"GET", "/apis/apps/v1/namespaces/loja/deployments/api"},
		{"GET", "/apis/events.k8s.io/v1/events"},
		{"GET", "/apis/metrics.k8s.io/v1beta1/nodes"},
		{"GET", "/version"},
		{"GET", "/apis"},
		{"GET", "/api/v1/watch/namespaces/loja/events"},
		{"GET", "/api"},
		{"GET", "/api/v1"},
		{"GET", "/apis/apps"},
		{"GET", "/apis/apps/v1"},
		{"HEAD", "/api/v1/pods"},
		{"POST", "/apis/authorization.k8s.io/v1/selfsubjectaccessreviews"},
	}
	// The Rancher kubeconfig points to https://<rancher>/k8s/clusters/<id>:
	// the same cases must hold with that prefix.
	const rancher = "/k8s/clusters/c-m-abc12"
	for _, p := range allowed {
		for _, prefix := range []string{"", rancher} {
			if err := CheckReadOnly(i18n.Printer{}, p[0], prefix+p[1]); err != nil {
				t.Errorf("%s %s should pass: %v", p[0], prefix+p[1], err)
			}
		}
	}
	blocked := [][2]string{
		{"DELETE", "/api/v1/namespaces/loja/pods/api-1"},
		{"PATCH", "/apis/apps/v1/namespaces/loja/deployments/api"},
		{"PUT", "/api/v1/nodes/worker-1"},
		{"POST", "/api/v1/namespaces/loja/pods"},
		{"POST", "/api/v1/namespaces/loja/pods/api-1/exec"},
		{"POST", "/apis/authorization.k8s.io/v1/subjectaccessreviews"},
		{"POST", "/apis/example.com/v1/selfsubjectaccessreviews"}, // the same name in another group
		{"POST", "/api/v1/selfsubjectaccessreviews"},
		{"HEAD", "/api/v1/namespaces/loja/secrets/db"},
		{"GET", "/api/v1/watch/secrets"},
		{"GET", "/api/v1/watch/namespaces/loja/secrets"},
		{"GET", "/api/v1/watch/namespaces/loja/secrets/db"},
		{"GET", "/api/v1/watch/namespaces/loja/configmaps"},
		{"GET", "/api/v9/secrets"},
		{"GET", "/api/v0/secrets"},
		{"GET", "/api/v1/namespaces/loja/secrets/db"},
		{"GET", "/api/v1/secrets"},
		{"GET", "/api/v1/namespaces/loja/configmaps"},
		{"GET", "/api/v1/namespaces/loja/pods/api-1/exec"}, // exec over websocket uses GET
		{"GET", "/api/v1/namespaces/loja/pods/api-1/attach"},
		{"GET", "/api/v1/namespaces/loja/pods/api-1/portforward"},
		{"GET", "/api/v1/nodes/worker-1/proxy"},
		{"GET", "/api/v1/namespaces/loja/services/api/proxy"},
	}
	for _, p := range blocked {
		for _, prefix := range []string{"", rancher} {
			if CheckReadOnly(i18n.Printer{}, p[0], prefix+p[1]) == nil {
				t.Errorf("%s %s should be blocked", p[0], prefix+p[1])
			}
		}
	}
	// A prefix containing "api" not followed by a version does not fool the parser.
	for _, prefix := range []string{"/api/gateway", "/api/version", "/api/v", "/api/v-1", "/api/x1", "/apis/x/version", "/apis"} {
		if CheckReadOnly(i18n.Printer{}, "GET", prefix+"/api/v1/namespaces/loja/secrets/db") == nil {
			t.Errorf("secret behind the prefix %s should be blocked", prefix)
		}
	}
}

// The guard must be on the client that Config builds, not just exist; with and
// without a path prefix in Host (Rancher). The prefix can look like a path of the API:
// a gateway, or a cluster behind the proxy of a service of another cluster.
func TestConfigAppliesGuard(t *testing.T) {
	for _, prefix := range []string{
		"", "/", "/k8s/clusters/c-m-abc12", "/k8s/clusters/c-m-abc12/",
		"/api/v1/clusters/c1", "//api//v1/clusters/c1/", "/apis/gw.example.com/v1/clusters/c1", "/api/v1", "/clusters/a%20b/api/v1/x",
		"/api/v1/namespaces/vc/services/https:vc:443/proxy", "/apis/authorization.k8s.io/v1/selfsubjectaccessreviews",
	} {
		t.Run("prefix="+prefix, func(t *testing.T) {
			testGuard(t, prefix, func(host string) (kubernetes.Interface, error) {
				cfg := &rest.Config{Host: host}
				applyReadOnlyGuard(cfg, i18n.Printer{})
				return kubernetes.NewForConfig(cfg)
			})
		})
		t.Run("ForHost prefix="+prefix, func(t *testing.T) {
			testGuard(t, prefix, func(host string) (kubernetes.Interface, error) { return ForHost(host, i18n.Printer{}) })
		})
	}
}

func testGuard(t *testing.T, prefix string, client func(host string) (kubernetes.Interface, error)) {
	got := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got++
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"kind":"Status","apiVersion":"v1","status":"Success"}`))
	}))
	defer srv.Close()

	cs, err := client(srv.URL + prefix)
	if err != nil {
		t.Fatal(err)
	}
	err = cs.CoreV1().Pods("loja").Delete(t.Context(), "api-1", metav1.DeleteOptions{})
	if err == nil || got != 0 {
		t.Fatalf("delete should be stopped before leaving the machine (error %v, requests on the server %d)", err, got)
	}
	_, _ = cs.CoreV1().Secrets("loja").Get(t.Context(), "db", metav1.GetOptions{})
	if got != 0 {
		t.Fatalf("get of a secret reached the server")
	}
	_, _ = cs.CoreV1().ConfigMaps("loja").List(t.Context(), metav1.ListOptions{})
	_ = cs.CoreV1().RESTClient().Get().Namespace("loja").Resource("pods").Name("api-1").SubResource("exec").Do(t.Context())
	if got != 0 {
		t.Fatalf("list of configmaps or exec reached the server")
	}
	if _, err := cs.AppsV1().Deployments("loja").Create(t.Context(), &appsv1.Deployment{}, metav1.CreateOptions{}); err == nil || got != 0 {
		t.Fatalf("create should be stopped before leaving the machine (error %v, requests on the server %d)", err, got)
	}
	if _, err := cs.CoreV1().Pods("loja").Get(t.Context(), "api-1", metav1.GetOptions{}); got != 1 {
		t.Fatalf("get of a pod should reach the server (requests %d, error %v)", got, err)
	}
	if _, err := cs.AuthorizationV1().SelfSubjectAccessReviews().Create(t.Context(), &authorizationv1.SelfSubjectAccessReview{}, metav1.CreateOptions{}); got != 2 {
		t.Fatalf("the question about a permission should reach the server (requests %d, error %v)", got, err)
	}
}

// Only the address itself is taken out. What is not under it is checked whole.
func TestAfterBase(t *testing.T) {
	for _, c := range [][3]string{
		{"", "/api/v1/pods", "/api/v1/pods"},
		{"/", "/api/v1/pods", "/api/v1/pods"},
		{"/api/v1/clusters/c1", "/api/v1/clusters/c1/api/v1/secrets", "/api/v1/secrets"},
		{"/api/v1/clusters/c1/", "/api/v1/clusters/c1", ""},
		{"/api/v1/clusters/c1", "/api/v1/clusters/c10/api/v1/secrets", "/api/v1/clusters/c10/api/v1/secrets"},
		{"/api/v1/clusters/c1", "/api/v1/secrets", "/api/v1/secrets"},
		{"/api/v1/clusters/c1", "/api/v1/clusters/c1/version", "/version"},
		// An address that ends inside a path of the API, and a redirect to a secret.
		{"/api", "/api/v1/namespaces/loja/secrets/db", "/api/v1/namespaces/loja/secrets/db"},
		{"/apis", "/apis/x.io/v1/secrets", "/apis/x.io/v1/secrets"},
		{"/api/v1/namespaces/loja", "/api/v1/namespaces/loja/secrets/db", "/api/v1/namespaces/loja/secrets/db"},
		{"/api", "/api/api/v1/pods", "/api/v1/pods"},
		// The same, with a name that looks like the start of a path of client-go.
		{"/api/v1/namespaces", "/api/v1/namespaces/api/secrets/db", "/api/v1/namespaces/api/secrets/db"},
		{"/api/v1/namespaces/loja/configmaps", "/api/v1/namespaces/loja/configmaps/version", "/api/v1/namespaces/loja/configmaps/version"},
		{"/api/v1/namespaces", "/api/v1/namespaces/api/pods/x/proxy", "/api/v1/namespaces/api/pods/x/proxy"},
		// An address that is the proxy of a service.
		{"/api/v1/namespaces/gw/services/k8s/proxy", "/api/v1/namespaces/gw/services/k8s/proxy/api/v1/pods", "/api/v1/pods"},
	} {
		if got := afterBase(c[0], c[1]); got != c[2] {
			t.Errorf("afterBase(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
