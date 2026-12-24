package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	authv1 "k8s.io/api/authorization/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/scheme"

	"github.com/pcechetto/triagem/internal/kube"
)

// userConfig writes a kubeconfig with one context, "lab", for the server and the user.
func userConfig(t *testing.T, server, user string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config")
	config := fmt.Sprintf(`apiVersion: v1
kind: Config
clusters: [{name: c, cluster: {server: %q}}]
users: [{name: u, user: %s}]
contexts: [{name: lab, context: {cluster: c, user: u}}]
current-context: lab
`, server, user)
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// authorizer answers the access reviews like a cluster with deploy/rbac-read.yaml and
// deploy/rbac-impersonate.yaml: the user can only impersonate the read identity, and this
// one can only read. With secrets, somebody gave the read identity more than that.
func authorizer(t *testing.T, secrets bool) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/version":
			fmt.Fprint(w, `{"major":"1","minor":"37","gitVersion":"v1.37.0"}`)
		case strings.HasSuffix(r.URL.Path, "/selfsubjectaccessreviews"):
			var review authv1.SelfSubjectAccessReview
			body, _ := io.ReadAll(r.Body) // in protobuf
			if err := runtime.DecodeInto(scheme.Codecs.UniversalDeserializer(), body, &review); err != nil {
				t.Errorf("access review: %v", err)
				return
			}
			a := review.Spec.ResourceAttributes
			if r.Header.Get("Impersonate-User") == kube.ReadUser && slices.Contains(r.Header.Values("Impersonate-Group"), kube.ReadGroup) {
				read := (a.Verb == "get" || a.Verb == "list") && a.Subresource != "exec"
				review.Status.Allowed = read && a.Resource != "configmaps" && (a.Resource != "secrets" || secrets)
			} else {
				review.Status.Allowed = a.Verb == "impersonate"
			}
			review.APIVersion, review.Kind = "authorization.k8s.io/v1", "SelfSubjectAccessReview"
			_ = json.NewEncoder(w).Encode(review)
		default:
			fmt.Fprint(w, `{"kind":"APIGroupList","apiVersion":"v1","groups":[]}`)
		}
	}))
	t.Cleanup(srv.Close)
	return userConfig(t, srv.URL, "{token: x}")
}

func TestDoctorCommand(t *testing.T) {
	for _, c := range []struct {
		name    string
		secrets bool
		args    []string
		out     string
		err     string
	}{
		{"the read identity has what it needs", false, []string{"--impersonate"}, "ready to collect in this context", ""},
		{"the read identity can read secrets", true, []string{"--impersonate"}, "too many permissions", "some checks failed"},
		{"the user alone cannot read", false, nil, "ask for read access to this cluster", "some checks failed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, _, err := triagem(t, append([]string{"doctor", "--kubeconfig", authorizer(t, c.secrets)}, c.args...)...)
			if !strings.Contains(out, "context lab: API responded, Kubernetes v1.37.0") || !strings.Contains(out, c.out) {
				t.Errorf("output:\n%s", out)
			}
			if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
				t.Errorf("error: %v", err)
			}
			if strings.Contains(out, "ready to collect") != (c.err == "") {
				t.Errorf("says that it is ready:\n%s", out)
			}
		})
	}
}

// The webhook does not start when the read identity is missing or can do too much.
func TestServeClient(t *testing.T) {
	var logged strings.Builder
	log := slog.New(slog.NewTextHandler(&logged, nil))
	cs, kubeContext, err := serveClient(t.Context(), &options{kubeconfig: authorizer(t, false)}, log)
	if err != nil || cs == nil || kubeContext != "lab" {
		t.Errorf("client %v, context %q, error %v\n%s", cs, kubeContext, err, logged.String())
	}
	logged.Reset()
	cs, _, err = serveClient(t.Context(), &options{kubeconfig: authorizer(t, true)}, log)
	if err == nil || cs != nil || !strings.Contains(logged.String(), "can get secrets") {
		t.Errorf("client %v, error %v\n%s", cs, err, logged.String())
	}
}

// The next step after a connection that fails, with the errors that client-go really gives.
func TestConnectionHints(t *testing.T) {
	answer := func(status int, reason string) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":%q,"message":"no","code":%d}`, reason, status)
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	otherCA := httptest.NewUnstartedServer(http.NotFoundHandler())
	otherCA.Config.ErrorLog = slog.NewLogLogger(slog.NewTextHandler(io.Discard, nil), slog.LevelError)
	otherCA.StartTLS()
	defer otherCA.Close()
	closed := httptest.NewTLSServer(http.NotFoundHandler()) // client-go only asks the plugin for HTTPS
	closed.Close()
	plugin := func(command string) string {
		return fmt.Sprintf(`{exec: {apiVersion: client.authentication.k8s.io/v1, command: %q, interactiveMode: Never}}`, command)
	}
	bin := t.TempDir() // the only folder in PATH, without any plugin
	t.Setenv("PATH", bin)
	failing := t.TempDir() // plugins that end like the AWS CLI with an expired session
	for _, name := range []string{"aws", "kubelogin"} {
		if err := os.WriteFile(filepath.Join(failing, name), []byte("#!/bin/sh\nexit 255\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(failing, "text"), []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		name, server, user, want string
	}{
		{"expired token", answer(http.StatusUnauthorized, "Unauthorized"), "{token: x}", "download the kubeconfig again"},
		{"no permission", answer(http.StatusForbidden, "Forbidden"), "{token: x}", "run triagem doctor"},
		{"unknown CA", otherCA.URL, "{token: x}", "server certificate not recognized"},
		{"nobody answers", closed.URL, "{token: x}", "check VPN"},
		{"no AWS CLI", closed.URL, plugin("aws"), "install the AWS CLI"},
		{"no Rancher CLI", closed.URL, plugin("rancher"), "install the Rancher CLI"},
		{"no other plugin", closed.URL, plugin("kubelogin"), "not in PATH: install it"},
		{"an old path of the AWS CLI", closed.URL, plugin(filepath.Join(bin, "gone", "aws")), "does not run from " + filepath.Join(bin, "gone", "aws") + ": install it there, or correct the path"},
		{"a plugin that is not executable", closed.URL, plugin(filepath.Join(failing, "text")), "does not run from " + filepath.Join(failing, "text")},
		{"expired AWS session", closed.URL, plugin(filepath.Join(failing, "aws")), "run aws sso login"},
		{"another plugin fails", closed.URL, plugin(filepath.Join(failing, "kubelogin")), "log in again with it"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := triagem(t, "collect", "lab/app", "--kubeconfig", userConfig(t, c.server, c.user), "--output-dir", t.TempDir(), "--timeout", (10 * time.Second).String())
			if err == nil || !strings.Contains(err.Error(), "\n  -> ") || !strings.Contains(err.Error(), c.want) {
				t.Errorf("want the hint %q, got: %v", c.want, err)
			}
		})
	}
}

// Rancher answers 403, not 401, to a token that expired, also when the target has no
// namespace and is searched in all of them.
func TestRancherHintWithoutNamespace(t *testing.T) {
	const refusal = `clusters.management.cattle.io "c-m-abc12" is forbidden: User %q cannot get resource "clusters" in API group "management.cattle.io" at the cluster scope`
	for user, want := range map[string]string{
		"system:unauthenticated": "download the kubeconfig again",
		"u-abc12":                "your user has no access to this cluster in Rancher",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprintf(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"Forbidden","message":%q,"code":403}`, fmt.Sprintf(refusal, user))
		}))
		_, _, err := triagem(t, "collect", "app", "--kubeconfig", userConfig(t, srv.URL, "{token: x}"), "--output-dir", t.TempDir())
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "-n <namespace>") {
			t.Errorf("%s: want the hint %q, got: %v", user, want, err)
		}
	}
}

func TestNodeAndDeployCommands(t *testing.T) {
	kubeconfig := fakeCluster(t)
	for _, c := range []struct {
		args    []string
		written string // end of the package folder
		err     string
	}{
		{[]string{"node", "n1"}, "_node_n1", ""},
		{[]string{"node", "node/n1"}, "_node_n1", ""},
		{[]string{"node", "none"}, "", "node none not found"},
		{[]string{"node", "deploy/web"}, "", `the target "deploy/web" is not a node`},
		{[]string{"deploy", "lab/web"}, "_deploy_lab_web", ""},
		{[]string{"deploy", "lab/none"}, "", "not found"},
	} {
		out := t.TempDir()
		stdout, _, err := triagem(t, append(c.args, "--kubeconfig", kubeconfig, "--output-dir", out)...)
		if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) {
			t.Errorf("%v: error %v", c.args, err)
		}
		written, _ := filepath.Glob(filepath.Join(out, "*"))
		if c.written == "" && len(written) != 0 || c.written != "" && (len(written) != 1 || !strings.HasSuffix(written[0], c.written) || !strings.Contains(stdout, written[0])) {
			t.Errorf("%v wrote %v\nstdout: %s", c.args, written, stdout)
		}
	}
}
