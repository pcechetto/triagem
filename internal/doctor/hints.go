package doctor

import (
	"regexp"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
)

// missingPlugin, brokenPlugin and failedPlugin take the exec plugin out of the client-go
// error. A plugin that the system cannot run from its path has the error of the system,
// which on Windows may be in the language of the person. client-go does not say why a
// plugin failed: the plugin writes it on the terminal.
var (
	missingPlugin = regexp.MustCompile(`executable (.+?) not found`)
	brokenPlugin  = regexp.MustCompile(`exec: fork/exec (.+?): `)
	failedPlugin  = regexp.MustCompile(`executable (?:.*[/\\])?(.+?)(?:\.exe)? failed with exit code`)
)

// rancherRefusesImpersonate says whether the answer to an impersonated call came from
// Rancher, which only passes on the users and groups it knows. Checked with the source
// and with Rancher v2.16.0. The name of the read identity tells these from the same
// messages about a person, which have other causes.
func rancherRefusesImpersonate(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ReplaceAll(err.Error(), `\"`, `"`) // some answers are JSON inside a text
	return strings.Contains(text, "not allowed to impersonate ") ||
		strings.Contains(text, kube.RancherClusterObject) && strings.Contains(text, `User "`+kube.ReadUser+`"`) ||
		strings.Contains(text, "setting up impersonation for user "+kube.ReadUser+":") ||
		strings.Contains(text, "cattle-impersonation-system:cattle-impersonation-"+kube.ReadUser+`"`)
}

// AuthHint turns common corporate workstation errors into a next step.
func AuthHint(err error, msg i18n.Printer) string {
	if err == nil {
		return ""
	}
	text := err.Error()
	missing, broken := missingPlugin.FindStringSubmatch(text), brokenPlugin.FindStringSubmatch(text)
	if broken == nil && missing != nil && strings.ContainsAny(missing[1], `/\`) {
		broken = missing
	}
	if broken != nil {
		return msg.Tf("the login command of the kubeconfig does not run from %s: install it there, or correct the path in the kubeconfig (EKS: run aws eks update-kubeconfig again)", broken[1])
	}
	if missing != nil {
		switch strings.TrimSuffix(missing[1], ".exe") {
		case "aws":
			return msg.T("the kubeconfig uses an exec plugin that is not in PATH (EKS: install the AWS CLI)")
		case "rancher":
			return msg.T("the kubeconfig has no token and asks the rancher command for one, which is not in PATH: install the Rancher CLI")
		}
		return msg.T("the kubeconfig uses an exec plugin that is not in PATH: install it and try again")
	}
	if m := failedPlugin.FindStringSubmatch(text); m != nil {
		if m[1] == "aws" {
			return msg.T("the AWS CLI gave no credential, and its message above says why: if the session expired, run aws sso login (or renew your credentials) and try again")
		}
		return msg.T("the command that the kubeconfig uses to log in failed, and its message above says why: log in again with it and try again")
	}
	switch {
	case rancherRefusesImpersonate(err):
		return msg.T("Rancher does not pass --impersonate on to the cluster: use the context of the direct access (Authorized Cluster Endpoint, on RKE2 and K3s), or collect without --impersonate")
	case strings.Contains(text, kube.RancherClusterObject) && !strings.Contains(text, "system:unauthenticated"):
		return msg.T("your user has no access to this cluster in Rancher: check the context, or ask to be added to the cluster or to a project of it")
	case apierrors.IsUnauthorized(err) || strings.Contains(text, kube.RancherClusterObject): // Rancher answers 403 to an expired token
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
