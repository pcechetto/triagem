package kube

import (
	"errors"
	"net/http"
	"strings"

	"github.com/pcechetto/triagem/internal/i18n"
)

// Trava de somente leitura: todo pedido ao kube-apiserver passa por aqui antes
// de sair da máquina. É a garantia central quando a coleta usa a credencial
// pessoal do analista, que costuma poder muito mais do que a coleta precisa.
//
// Permitido: GET e HEAD, exceto em recursos sensíveis e em subrecursos que
// executam algo ou abrem túnel; e POST só em SelfSubjectAccessReview, a API de
// "kubectl auth can-i", que não persiste nada (usada pelo doctor).
var (
	blockedResources    = map[string]bool{"secrets": true, "configmaps": true}
	blockedSubresources = map[string]bool{"exec": true, "attach": true, "portforward": true, "proxy": true}
)

type readOnlyGuard struct {
	next http.RoundTripper
	msg  i18n.Printer
}

func (t readOnlyGuard) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := CheckReadOnly(t.msg, r.Method, r.URL.Path); err != nil {
		return nil, err
	}
	return t.next.RoundTrip(r)
}

// CheckReadOnly devolve erro se o pedido não for uma leitura permitida.
func CheckReadOnly(msg i18n.Printer, method, path string) error {
	group, resource, sub := resourceFromPath(path)
	switch {
	case method == http.MethodPost && group == "authorization.k8s.io" && resource == "selfsubjectaccessreviews":
		return nil
	case method != http.MethodGet && method != http.MethodHead:
		return errors.New(msg.Tf("triagem is read-only: %s %s blocked on the client", method, path))
	case blockedResources[resource]:
		return errors.New(msg.Tf("triagem does not read %s: %s blocked on the client", resource, path))
	case blockedSubresources[sub]:
		return errors.New(msg.Tf("triagem does not use %s: %s blocked on the client", sub, path))
	}
	return nil
}

// resourceFromPath extrai grupo, recurso e subrecurso de .../api/v1/... ou
// .../apis/<grupo>/<versão>/..., com ou sem namespaces/<ns>/. Aceita prefixo
// antes de /api: o kubeconfig do Rancher aponta para
// https://<rancher>/k8s/clusters/<id>, e o client-go acrescenta o caminho da
// API depois desse prefixo. Caminhos de discovery (/api, /apis, /version)
// devolvem vazio.
func resourceFromPath(path string) (group, resource, sub string) {
	s := strings.Split(strings.Trim(path, "/"), "/")
	ok := false
	for i := range s {
		if s[i] == "api" && len(s) > i+1 && isAPIVersion(s[i+1]) {
			s, ok = s[i+2:], true
			break
		}
		if s[i] == "apis" && len(s) > i+2 && isAPIVersion(s[i+2]) {
			group, s, ok = s[i+1], s[i+3:], true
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
		resource = s[0]
	}
	if len(s) > 2 {
		sub = s[2]
	}
	return group, resource, sub
}

// isAPIVersion reconhece v1, v1beta1, v2alpha1 etc.
func isAPIVersion(s string) bool {
	return len(s) >= 2 && s[0] == 'v' && s[1] >= '0' && s[1] <= '9'
}
