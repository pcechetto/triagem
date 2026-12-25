package kube

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The test binary is also the credential plugin of the kubeconfigs below, as
// "aws eks get-token" is in EKS.
func TestMain(m *testing.M) {
	if os.Getenv("TRIAGEM_TEST_PLUGIN") != "" {
		fmt.Print(`{"kind":"ExecCredential","apiVersion":"client.authentication.k8s.io/v1","status":{"token":"from-the-plugin"}}`)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// apiServer is an HTTPS server with its own CA that keeps the last request.
type apiServer struct {
	*httptest.Server
	last *http.Request
}

func newAPIServer(t *testing.T) *apiServer {
	t.Helper()
	s := &apiServer{}
	s.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.last = r
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1","metadata":{"name":"api-1","namespace":"loja"}}`)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *apiServer) ca() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw})
}

// kubeconfig writes a kubeconfig with one context, "ctx", for the server and the user.
func kubeconfig(t *testing.T, server string, ca []byte, user string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	config := fmt.Sprintf(`apiVersion: v1
kind: Config
clusters: [{name: c, cluster: {server: %q, certificate-authority-data: %s}}]
users: [{name: u, user: %s}]
contexts: [{name: ctx, context: {cluster: c, user: u}}]
current-context: ctx
`, server, base64.StdEncoding.EncodeToString(ca), user)
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// What reaches the API server with each kind of kubeconfig: the credential, the
// identity to impersonate, the address with the prefix of Rancher and the user agent.
func TestClientRequest(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	plugin := fmt.Sprintf(`{exec: {apiVersion: client.authentication.k8s.io/v1, command: %q, interactiveMode: Never, env: [{name: TRIAGEM_TEST_PLUGIN, value: "1"}]}}`, exe)
	for _, c := range []struct {
		name, user, prefix string
		impersonate        bool
		token              string
	}{
		{"token", "{token: from-the-file}", "", false, "from-the-file"},
		{"token, through Rancher", "{token: from-the-file}", "/k8s/clusters/c-m-abc12", false, "from-the-file"},
		{"credential plugin", plugin, "", false, "from-the-plugin"},
		{"credential plugin, impersonating", plugin, "", true, "from-the-plugin"},
	} {
		t.Run(c.name, func(t *testing.T) {
			api := newAPIServer(t)
			cs, kubeContext, err := NewClient(Options{Kubeconfig: kubeconfig(t, api.URL+c.prefix, api.ca(), c.user), UserAgent: "triagem/test", Impersonate: c.impersonate})
			if err != nil {
				t.Fatal(err)
			}
			if kubeContext != "ctx" {
				t.Errorf("context = %q", kubeContext)
			}
			pod, err := cs.CoreV1().Pods("loja").Get(t.Context(), "api-1", metav1.GetOptions{})
			if err != nil || pod.Name != "api-1" {
				t.Fatalf("pod %+v, error %v", pod, err)
			}
			r := api.last
			if got := r.Header.Get("Authorization"); got != "Bearer "+c.token {
				t.Errorf("Authorization = %q", got)
			}
			if want := c.prefix + "/api/v1/namespaces/loja/pods/api-1"; r.URL.Path != want {
				t.Errorf("path = %s, want %s", r.URL.Path, want)
			}
			if got := r.UserAgent(); got != "triagem/test" {
				t.Errorf("user agent = %q", got)
			}
			var user string
			var groups []string
			if c.impersonate {
				user, groups = ReadUser, []string{ReadGroup}
			}
			if r.Header.Get("Impersonate-User") != user || !slices.Equal(r.Header.Values("Impersonate-Group"), groups) {
				t.Errorf("impersonates %q %q, want %q %q", r.Header.Get("Impersonate-User"), r.Header.Values("Impersonate-Group"), user, groups)
			}
		})
	}
}

// A server that the CA of the kubeconfig did not sign gets no request, and so no token.
func TestClientRefusesUnknownCA(t *testing.T) {
	api := newAPIServer(t)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), IsCA: true, BasicConstraintsValid: true,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	cs, _, err := NewClient(Options{Kubeconfig: kubeconfig(t, api.URL, ca, "{token: secret}")})
	if err != nil {
		t.Fatal(err)
	}
	_, err = cs.CoreV1().Pods("loja").Get(t.Context(), "api-1", metav1.GetOptions{})
	if err == nil || !strings.Contains(err.Error(), "x509") || api.last != nil {
		t.Errorf("error %v, request %v", err, api.last)
	}
}

func TestSomeContexts(t *testing.T) {
	if got := someContexts([]string{"dev", "eks-shop-prod", "hml"}, "shop"); got != "eks-shop-prod, dev, hml" {
		t.Errorf("got %q", got)
	}
	if got := someContexts(strings.Split("a b c d e f g h i j k prod", " "), "PROD"); got != "prod, a, b, c, d, e, f, g, h, i, ... (12)" {
		t.Errorf("got %q", got)
	}
}

func TestConfigErrors(t *testing.T) {
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "missing"))
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	if _, _, err := NewClient(Options{}); err == nil || !strings.Contains(err.Error(), "no kubeconfig found") {
		t.Errorf("without a kubeconfig: %v", err)
	}
	api := newAPIServer(t)
	path := kubeconfig(t, api.URL, api.ca(), "{token: x}")
	if _, _, err := NewClient(Options{Kubeconfig: path, Context: "other"}); err == nil || !strings.Contains(err.Error(), `"other"`) || !strings.Contains(err.Error(), "contexts of the kubeconfig: ") {
		t.Errorf("a context that does not exist: %v", err)
	}
}
