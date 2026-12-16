package collect

import "regexp"

const Masked = "[MASKED]"

// Credential patterns masked in logs (raw file, excerpt and error lines).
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

// keyValue masks key=value, key: value and "key": "value" for names that
// indicate a secret. It runs after credentialPatterns, so the value may already
// be a marker (token=<jwt> became "token=[MASKED: jwt]"): the marker
// alternative comes first in group 3, and maskKeyValue keeps it as it is.
var keyValue = regexp.MustCompile(`(?i)\b([\w.-]*(?:password|passwd|senha|secret|token|api[_-]?key|access[_-]?key|private[_-]?key)[\w.-]*)("?\s*[=:]\s*"?)(\[MASKED(?:: [a-z ]+)?\]|[^\s"',;&}]+)`)

// marker matches exactly one marker written by credentialPatterns.
var marker = regexp.MustCompile(`^\[MASKED(?:: [a-z ]+)?\]$`)

// MaskCredentials replaces known credentials with markers.
func MaskCredentials(b []byte) []byte {
	for _, p := range credentialPatterns {
		b = p.re.ReplaceAll(b, []byte(p.repl))
	}
	return keyValue.ReplaceAllFunc(b, maskKeyValue)
}

// maskKeyValue replaces the value of one keyValue match, unless it is a marker.
func maskKeyValue(m []byte) []byte {
	idx := keyValue.FindSubmatchIndex(m)
	if marker.Match(m[idx[6]:idx[7]]) {
		return m
	}
	return keyValue.Expand(nil, []byte("$1$2"+Masked), m, idx)
}

var sensitiveAnnotationKey = regexp.MustCompile(`(?i)(password|passwd|senha|secret|token|api[_-]?key|credential)`)
