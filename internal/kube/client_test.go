package kube

import (
	"os"
	"path/filepath"
	"testing"
)

const testKubeconfig = `apiVersion: v1
kind: Config
current-context: com-ns
clusters:
- name: c
  cluster:
    server: https://127.0.0.1:6443
users:
- name: u
  user:
    token: falso
contexts:
- name: com-ns
  context:
    cluster: c
    user: u
    namespace: loja
- name: sem-ns
  context:
    cluster: c
    user: u
`

func TestContextNamespace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(path, []byte(testKubeconfig), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"":            "loja", // current-context
		"com-ns":      "loja",
		"sem-ns":      "",
		"inexistente": "",
	}
	for kubeContext, want := range cases {
		if got := ContextNamespace(Options{Kubeconfig: path, Context: kubeContext}); got != want {
			t.Errorf("contexto %q: obtido %q, esperado %q", kubeContext, got, want)
		}
	}
}
