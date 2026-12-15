package kube

import (
	"fmt"
	"net/http"
	"strings"
)

// Trava de somente leitura: todo pedido ao kube-apiserver passa por aqui antes
// de sair da máquina. É a garantia central quando a coleta usa a credencial
// pessoal do analista, que costuma poder muito mais do que a coleta precisa.
//
// Permitido: GET e HEAD, exceto em recursos sensíveis e em subrecursos que
// executam algo ou abrem túnel; e POST só em SelfSubjectAccessReview, a API de
// "kubectl auth can-i", que não persiste nada (usada pelo doctor).
var (
	recursosBloqueados    = map[string]bool{"secrets": true, "configmaps": true}
	subrecursosBloqueados = map[string]bool{"exec": true, "attach": true, "portforward": true, "proxy": true}
)

type travaLeitura struct{ prox http.RoundTripper }

func (t travaLeitura) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := VerificarLeitura(r.Method, r.URL.Path); err != nil {
		return nil, err
	}
	return t.prox.RoundTrip(r)
}

// VerificarLeitura devolve erro se o pedido não for uma leitura permitida.
func VerificarLeitura(metodo, caminho string) error {
	grupo, recurso, sub := recursoDoCaminho(caminho)
	switch {
	case metodo == http.MethodPost && grupo == "authorization.k8s.io" && recurso == "selfsubjectaccessreviews":
		return nil
	case metodo != http.MethodGet && metodo != http.MethodHead:
		return fmt.Errorf("triagem é somente leitura: %s %s bloqueado no cliente", metodo, caminho)
	case recursosBloqueados[recurso]:
		return fmt.Errorf("triagem não lê %s: %s bloqueado no cliente", recurso, caminho)
	case subrecursosBloqueados[sub]:
		return fmt.Errorf("triagem não usa %s: %s bloqueado no cliente", sub, caminho)
	}
	return nil
}

// recursoDoCaminho extrai grupo, recurso e subrecurso de .../api/v1/... ou
// .../apis/<grupo>/<versão>/..., com ou sem namespaces/<ns>/. Aceita prefixo
// antes de /api: o kubeconfig do Rancher aponta para
// https://<rancher>/k8s/clusters/<id>, e o client-go acrescenta o caminho da
// API depois desse prefixo. Caminhos de discovery (/api, /apis, /version)
// devolvem vazio.
func recursoDoCaminho(caminho string) (grupo, recurso, sub string) {
	s := strings.Split(strings.Trim(caminho, "/"), "/")
	ok := false
	for i := range s {
		if s[i] == "api" && len(s) > i+1 && versaoAPI(s[i+1]) {
			s, ok = s[i+2:], true
			break
		}
		if s[i] == "apis" && len(s) > i+2 && versaoAPI(s[i+2]) {
			grupo, s, ok = s[i+1], s[i+3:], true
			break
		}
	}
	if !ok {
		return "", "", ""
	}
	if len(s) >= 3 && s[0] == "namespaces" {
		s = s[2:]
	}
	if len(s) > 0 {
		recurso = s[0]
	}
	if len(s) > 2 {
		sub = s[2]
	}
	return grupo, recurso, sub
}

// versaoAPI reconhece v1, v1beta1, v2alpha1 etc.
func versaoAPI(s string) bool {
	return len(s) >= 2 && s[0] == 'v' && s[1] >= '0' && s[1] <= '9'
}
