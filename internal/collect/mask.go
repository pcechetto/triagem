package collect

import (
	"regexp"

	corev1 "k8s.io/api/core/v1"
)

const Masked = "[MASKED]"

// Credential patterns masked in logs (raw file, excerpt and error lines) and in the
// messages of events and statuses.
// The package may go to an AI or to another team: a credential is never needed
// for the analysis. Personal data is out of scope (logs without PII, decided in 2026-12).
var credentialPatterns = []struct {
	re   *regexp.Regexp
	repl string
}{
	// Whole private key block.
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`), "[MASKED: private key]"},
	// JWT (header.payload.signature in base64url).
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}`), "[MASKED: jwt]"},
	// Authorization: Bearer/Basic <value>.
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`), "$1 " + Masked},
	// User and password embedded in a URL: scheme://user:password@host.
	{regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://[^/\s:@]+):[^@\s/]+@`), "$1:" + Masked + "@"},
	// AWS access key.
	{regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`), "[MASKED: aws key]"},
}

// secretName is a name that indicates a secret.
const secretName = `(?i)\b([\w.-]*(?:password|passwd|senha|secret|token|api[_-]?key|access[_-]?key|private[_-]?key)[\w.-]*)`

// keyValue masks key=value, key: value and "key": "value" for names that
// indicate a secret. It runs after credentialPatterns, so the value may already
// be a marker (token=<jwt> became "token=[MASKED: jwt]"): the marker
// alternative comes first in group 3, and maskKeyValue keeps it as it is.
var keyValue = regexp.MustCompile(secretName + `("?\s*[=:]\s*"?)(\[MASKED(?:: [a-z ]+)?\]|[^\s"',;&}]+)`)

// keyValueInMessage is keyValue without "key: value", which in a sentence of
// Kubernetes is punctuation, not a credential: `for volume "app-secret" : secret
// "tls" not found`, "failed to fetch oauth token: unauthorized".
var keyValueInMessage = regexp.MustCompile(secretName + `("?\s*=\s*"?|:|":\s*")(\[MASKED(?:: [a-z ]+)?\]|[^\s"',;&}]+)`)

// marker matches exactly one marker written by credentialPatterns.
var marker = regexp.MustCompile(`^\[MASKED(?:: [a-z ]+)?\]$`)

// MaskCredentials replaces known credentials with markers.
func MaskCredentials(b []byte) []byte { return mask(b, keyValue) }

func mask(b []byte, pairs *regexp.Regexp) []byte {
	for _, p := range credentialPatterns {
		b = p.re.ReplaceAll(b, []byte(p.repl))
	}
	return pairs.ReplaceAllFunc(b, func(m []byte) []byte {
		idx := pairs.FindSubmatchIndex(m)
		if marker.Match(m[idx[6]:idx[7]]) {
			return m
		}
		return pairs.Expand(nil, []byte("$1$2"+Masked), m, idx)
	})
}

// maskOutput masks a text that comes from a program, as in its logs.
func maskOutput(s string) string { return string(MaskCredentials([]byte(s))) }

// maskMessage masks a text written by Kubernetes, and keeps the words the rules read.
func maskMessage(s string) string { return string(mask([]byte(s), keyValueInMessage)) }

// programOutput: reasons of events and of containers in waiting whose message
// carries what a probe or a hook printed or answered.
var programOutput = map[string]bool{"Unhealthy": true, "ProbeWarning": true, "FailedPostStartHook": true, "FailedPreStopHook": true, "PostStartHookError": true}

func maskReason(reason, message string) string {
	if programOutput[reason] {
		return maskOutput(message)
	}
	return maskMessage(message)
}

// maskPodStatus masks the messages of a pod's status in place. The one of a
// termination may be the end of the log (terminationMessagePolicy).
func maskPodStatus(s *corev1.PodStatus) {
	s.Message = maskMessage(s.Message)
	for i := range s.Conditions {
		s.Conditions[i].Message = maskMessage(s.Conditions[i].Message)
	}
	for _, list := range [][]corev1.ContainerStatus{s.InitContainerStatuses, s.ContainerStatuses, s.EphemeralContainerStatuses} {
		for i := range list {
			for _, st := range []*corev1.ContainerState{&list[i].State, &list[i].LastTerminationState} {
				if st.Waiting != nil {
					st.Waiting.Message = maskReason(st.Waiting.Reason, st.Waiting.Message)
				}
				if st.Terminated != nil {
					st.Terminated.Message = maskOutput(st.Terminated.Message)
				}
			}
		}
	}
}

var sensitiveAnnotationKey = regexp.MustCompile(`(?i)(password|passwd|senha|secret|token|api[_-]?key|credential)`)
