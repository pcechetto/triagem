package kube

import (
	"net/http"
	"net/http/httptest"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func TestVerificarLeitura(t *testing.T) {
	permitidos := [][2]string{
		{"GET", "/api/v1/namespaces/mp-sc/pods/api-1"},
		{"GET", "/api/v1/namespaces/mp-sc/pods/api-1/log"},
		{"GET", "/api/v1/namespaces/mp-sc/pods/secrets"}, // pod chamado "secrets"
		{"GET", "/api/v1/pods"},
		{"GET", "/api/v1/nodes/worker-1"},
		{"GET", "/apis/apps/v1/namespaces/mp-sc/deployments/api"},
		{"GET", "/apis/events.k8s.io/v1/events"},
		{"GET", "/apis/metrics.k8s.io/v1beta1/nodes"},
		{"GET", "/version"},
		{"GET", "/apis"},
		{"POST", "/apis/authorization.k8s.io/v1/selfsubjectaccessreviews"},
	}
	for _, p := range permitidos {
		if err := VerificarLeitura(p[0], p[1]); err != nil {
			t.Errorf("%s %s deveria passar: %v", p[0], p[1], err)
		}
	}
	bloqueados := [][2]string{
		{"DELETE", "/api/v1/namespaces/mp-sc/pods/api-1"},
		{"PATCH", "/apis/apps/v1/namespaces/mp-sc/deployments/api"},
		{"PUT", "/api/v1/nodes/worker-1"},
		{"POST", "/api/v1/namespaces/mp-sc/pods"},
		{"POST", "/api/v1/namespaces/mp-sc/pods/api-1/exec"},
		{"POST", "/apis/authorization.k8s.io/v1/subjectaccessreviews"},
		{"GET", "/api/v1/namespaces/mp-sc/secrets/db"},
		{"GET", "/api/v1/secrets"},
		{"GET", "/api/v1/namespaces/mp-sc/configmaps"},
		{"GET", "/api/v1/namespaces/mp-sc/pods/api-1/exec"}, // exec por websocket usa GET
		{"GET", "/api/v1/namespaces/mp-sc/pods/api-1/attach"},
		{"GET", "/api/v1/namespaces/mp-sc/pods/api-1/portforward"},
		{"GET", "/api/v1/nodes/worker-1/proxy"},
		{"GET", "/api/v1/namespaces/mp-sc/services/api/proxy"},
	}
	for _, p := range bloqueados {
		if VerificarLeitura(p[0], p[1]) == nil {
			t.Errorf("%s %s deveria ser bloqueado", p[0], p[1])
		}
	}
}

// A trava precisa estar no cliente que Config monta, não só existir.
func TestConfigAplicaTrava(t *testing.T) {
	chegou := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chegou++
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"kind":"Status","apiVersion":"v1","status":"Success"}`))
	}))
	defer srv.Close()

	cfg := &rest.Config{Host: srv.URL}
	aplicarTrava(cfg)
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	err = cs.CoreV1().Pods("mp-sc").Delete(t.Context(), "api-1", metav1.DeleteOptions{})
	if err == nil || chegou != 0 {
		t.Fatalf("delete deveria ser barrado antes de sair da máquina (erro %v, pedidos no servidor %d)", err, chegou)
	}
	_, _ = cs.CoreV1().Secrets("mp-sc").Get(t.Context(), "db", metav1.GetOptions{})
	if chegou != 0 {
		t.Fatalf("get de secret chegou ao servidor")
	}
}
