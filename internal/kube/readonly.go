package kube

import (
	"errors"
	"net/http"
	"strings"

	"github.com/pcechetto/triagem/internal/i18n"
)

// Read-only guard: every request to the kube-apiserver goes through here before
// leaving the machine. It is the central guarantee when the collection uses the
// analyst's personal credential, which can usually do much more than the
// collection needs.
//
// Allowed: GET and HEAD, except on sensitive resources and on subresources that
// execute something or open a tunnel; and POST only on SelfSubjectAccessReview,
// the API behind "kubectl auth can-i", which persists nothing (used by doctor).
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

// CheckReadOnly returns an error if the request is not an allowed read.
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

// resourceFromPath extracts group, resource and subresource from .../api/v1/...
// or .../apis/<group>/<version>/..., with or without namespaces/<ns>/. It accepts
// a prefix before /api: the Rancher kubeconfig points to
// https://<rancher>/k8s/clusters/<id>, and client-go appends the API path after
// that prefix. Discovery paths (/api, /apis, /version) return empty.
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
	if len(s) > 1 && s[0] == "watch" { // the old form of a watch, which API servers still answer
		s = s[1:]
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

// isAPIVersion recognizes v1, v1beta1, v2alpha1 etc.
func isAPIVersion(s string) bool {
	return len(s) >= 2 && s[0] == 'v' && s[1] >= '0' && s[1] <= '9'
}
