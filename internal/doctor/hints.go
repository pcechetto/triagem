package doctor

import (
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/pcechetto/triagem/internal/i18n"
)

// AuthHint traduz erros comuns de estação corporativa em próximo passo.
func AuthHint(err error, msg i18n.Printer) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	switch {
	case strings.Contains(text, "executable") && strings.Contains(text, "not found"):
		return msg.T("the kubeconfig uses an exec plugin that is not in PATH (EKS: install the AWS CLI)")
	case strings.Contains(text, "aws") && (strings.Contains(text, "expired") || strings.Contains(text, "SSO") || strings.Contains(text, "sso")):
		return msg.T("AWS session expired: run aws sso login (or renew your credentials) and try again")
	case apierrors.IsUnauthorized(err):
		return msg.T("credential rejected: on EKS renew the AWS session; on Rancher download the kubeconfig again (the token may have expired)")
	case apierrors.IsForbidden(err) && strings.Contains(text, "impersonate"):
		return msg.T("your user cannot impersonate the read identity: run triagem doctor --impersonate, or collect without --impersonate")
	case apierrors.IsForbidden(err):
		return msg.T("access denied: run triagem doctor to see which permission is missing")
	case strings.Contains(text, "no such host") || strings.Contains(text, "i/o timeout") || strings.Contains(text, "connection refused"):
		return msg.T("cluster API unreachable: check VPN, proxy (HTTPS_PROXY/NO_PROXY) and the chosen context")
	case strings.Contains(text, "x509"):
		return msg.T("server certificate not recognized: check that the kubeconfig is for the right cluster and whether a corporate proxy is inspecting TLS")
	}
	return ""
}
