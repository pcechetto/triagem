package kube

import (
	"errors"
	"net/http"
	"path"
	"regexp"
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
	base string // the path of the cluster address, as /k8s/clusters/<id> in Rancher
}

func (t readOnlyGuard) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := CheckReadOnly(t.msg, r.Method, afterBase(t.base, r.URL.Path)); err != nil {
		return nil, err
	}
	return t.next.RoundTrip(r)
}

// afterBase takes the path of the cluster address out of the path of a request, as
// client-go put it there. That path can look like one of the API: behind a gateway in
// https://<host>/api/v1/clusters/<id>, every request would be a read of "clusters". A
// path that is not under the address, as after a redirect, is checked whole. So is one
// that is only blocked when read whole: with an address that ends in /api/v1/namespaces,
// the rest of a path to a secret of the namespace "api" looks like a path of client-go.
// The address may be the proxy of a service, .../services/<name>/proxy.
func afterBase(base, p string) string {
	base = strings.TrimSuffix(path.Join("/", base), "/")
	after, ok := strings.CutPrefix(p, base)
	_, resource, sub := resourceFromPath(p)
	_, _, baseSub := resourceFromPath(base)
	blocked := blockedResources[resource] || blockedSubresources[sub] && sub != baseSub
	if !ok || blocked || after != "" && !apiRoot.MatchString(after) {
		return p
	}
	return after
}

// apiRoot is how a path of client-go starts, after the address. With the address
// https://<host>/api, a redirect to /api/v1/secrets is not one, and is checked whole.
var apiRoot = regexp.MustCompile(`^/(?:apis?(?:/|$)|version/?$)`)

// CheckReadOnly returns an error if the request is not an allowed read. The path is the
// one of the API, without the path of the cluster address (afterBase).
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
// a prefix before /api, for a path that afterBase leaves whole. Discovery paths
// (/api, /apis, /version) return empty.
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
