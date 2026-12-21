package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pcechetto/triagem/internal/i18n"
)

// TestCollectDefaultOutputDir runs collect as most people do, without
// --output-dir, against a fake API that only knows one pod. v0.6.0 and v0.6.1
// failed here: the writer refused every file under the default ./triagem-out.
func TestCollectDefaultOutputDir(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/version":
			fmt.Fprint(w, `{"major":"1","minor":"37","gitVersion":"v1.37.0"}`)
		case "/api/v1/namespaces/lab/pods/app":
			fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1",
				"metadata":{"name":"app","namespace":"lab","uid":"u1","creationTimestamp":"2026-12-20T00:00:00Z"},
				"spec":{"containers":[{"name":"app","image":"busybox:1.36"}]},
				"status":{"phase":"Pending"}}`)
		default: // anything else becomes a gap in the package, not a failure
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"NotFound","code":404}`)
		}
	}))
	defer api.Close()

	kubeconfig := filepath.Join(t.TempDir(), "config")
	config := fmt.Sprintf(`apiVersion: v1
kind: Config
clusters: [{name: fake, cluster: {server: %s}}]
users: [{name: fake, user: {token: fake}}]
contexts: [{name: fake, context: {cluster: fake, user: fake}}]
current-context: fake
`, api.URL)
	if err := os.WriteFile(kubeconfig, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	work := t.TempDir()
	t.Chdir(work)
	var stdout, stderr bytes.Buffer
	root := newRoot(i18n.Printer{})
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs([]string{"collect", "lab/app", "--kubeconfig", kubeconfig, "--timezone", "UTC"})
	if err := root.ExecuteContext(t.Context()); err != nil {
		t.Fatalf("collect without --output-dir: %v\n%s", err, stderr.String())
	}

	written, _ := filepath.Glob(filepath.Join(work, "triagem-out", "*_pod_lab_app"))
	if len(written) != 1 {
		t.Fatalf("expected one package in ./triagem-out, found %v\nstdout: %s", written, stdout.String())
	}
	for _, f := range []string{"summary.md", "evidence.json", "raw/pod.yaml"} {
		if _, err := os.Stat(filepath.Join(written[0], f)); err != nil {
			t.Errorf("file %s missing: %v", f, err)
		}
	}
	if !strings.Contains(stdout.String(), "package written: ") {
		t.Errorf("stdout without the package path: %q", stdout.String())
	}
}
