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
	recurso, sub := recursoDoCaminho(caminho)
	switch {
	case metodo == http.MethodPost && recurso == "selfsubjectaccessreviews" && strings.HasPrefix(caminho, "/apis/authorization.k8s.io/"):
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

// recursoDoCaminho extrai recurso e subrecurso de /api/v1/... ou
// /apis/<grupo>/<versão>/..., com ou sem namespaces/<ns>/. Caminhos de
// discovery (/api, /apis, /version) devolvem vazio.
func recursoDoCaminho(caminho string) (recurso, sub string) {
	s := strings.Split(strings.Trim(caminho, "/"), "/")
	switch {
	case len(s) >= 2 && s[0] == "api":
		s = s[2:]
	case len(s) >= 3 && s[0] == "apis":
		s = s[3:]
	default:
		return "", ""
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
	return recurso, sub
}
