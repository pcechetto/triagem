package doctor

import (
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// DicaAutenticacao traduz erros comuns de estação corporativa em próximo passo.
func DicaAutenticacao(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "executable") && strings.Contains(msg, "not found"):
		return "o kubeconfig usa um exec plugin que não está no PATH (EKS: instale a AWS CLI)"
	case strings.Contains(msg, "aws") && (strings.Contains(msg, "expired") || strings.Contains(msg, "SSO") || strings.Contains(msg, "sso")):
		return "sessão da AWS expirada: rode aws sso login (ou renove suas credenciais) e tente de novo"
	case apierrors.IsUnauthorized(err):
		return "credencial recusada: no EKS renove a sessão da AWS; no Rancher baixe de novo o kubeconfig (o token pode ter expirado)"
	case apierrors.IsForbidden(err) && strings.Contains(msg, "impersonate"):
		return "seu usuário não pode impersonar a identidade de leitura: rode triagem doctor --impersonate, ou colete sem --impersonate"
	case apierrors.IsForbidden(err):
		return "acesso negado: rode triagem doctor para ver qual permissão falta"
	case strings.Contains(msg, "no such host") || strings.Contains(msg, "i/o timeout") || strings.Contains(msg, "connection refused"):
		return "API do cluster inalcançável: confira VPN, proxy (HTTPS_PROXY/NO_PROXY) e o contexto escolhido"
	case strings.Contains(msg, "x509"):
		return "certificado do servidor não reconhecido: confira se o kubeconfig é do cluster certo e se há proxy corporativo inspecionando TLS"
	}
	return ""
}
