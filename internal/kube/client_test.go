package kube

import (
	"os"
	"path/filepath"
	"testing"
)

const kubeconfigTeste = `apiVersion: v1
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

func TestNamespaceDoContexto(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(caminho, []byte(kubeconfigTeste), 0o600); err != nil {
		t.Fatal(err)
	}
	casos := map[string]string{
		"":            "loja", // current-context
		"com-ns":      "loja",
		"sem-ns":      "",
		"inexistente": "",
	}
	for contexto, esperado := range casos {
		if obtido := NamespaceDoContexto(Opcoes{Kubeconfig: caminho, Contexto: contexto}); obtido != esperado {
			t.Errorf("contexto %q: obtido %q, esperado %q", contexto, obtido, esperado)
		}
	}
}
