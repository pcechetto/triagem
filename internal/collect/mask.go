package collect

import (
	"bytes"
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
	// Password embedded in a URL: scheme://user:password@host. Redis has no user, and an
	// @ of the password should be %40, but the clients that accept it also write it.
	{regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://[^/\s:@]*):[^@\s/]+(?:@[^@\s/?#"'<>,]+)*@`), "$1:" + Masked + "@"},
	// AWS access key.
	{regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`), "[MASKED: aws key]"},
}

// secretName is a name that indicates a secret. Some words do it anywhere in the name;
// pass, pwd and credential only at its end, as in DB_PASS and dbPass, or bypass and
// NoCredentialProviders would be names too.
const (
	secretWord     = `[\w.-]*(?:password|passwd|senha|secret|token|api[_-]?key|access[_-]?key|private[_-]?key)[\w.-]*`
	passName       = `(?:(?:[\w.-]*[_.-])?(?:pass|pwd)|[\w.-]*(?-i:[a-z0-9](?:Pass|Pwd)))`
	credentialName = `(?:(?:[\w.-]*[_.-])?credentials?|[\w.-]*(?-i:[a-z0-9]Credentials?))`
	secretName     = `(?:` + secretWord + `|` + passName + `|` + credentialName + `)`
)

const (
	// quote opens or closes a value. Inside another text in quotes, as JSON in a log
	// line, it has backslashes.
	quote  = `\\*["']`
	quoted = `(?:` + quote + `)?`
	equals = `[ \t]*(?:=>|:=|=+)[ \t]*`
	colon  = `[ \t]*:[ \t]*`
	// inOutput is what comes between a name and its value.
	inOutput = quoted + `(?:` + equals + `|` + colon + `)` + quoted
	// inSentence is inOutput without "key: value", which in a sentence is punctuation, not a
	// credential: `for volume "app-secret" : secret "tls" not found`, "failed to fetch oauth
	// token: unauthorized".
	inSentence = `(?:` + quoted + equals + quoted + `|:` + quoted + `|` + quote + colon + quote + `)`
	// variable is an environment variable: {"name":"DB_PASSWORD","value":"x"}, or as Go
	// prints it, {Name:DB_PASSWORD Value:x}.
	variable = `(?:name|key)` + inOutput + secretName + quoted + `[ \t]*,?[ \t]*` + quoted + `value` + inOutput
)

// Each of these ends where the value starts, after its quote. They run after
// credentialPatterns, so the value may already be a marker, which stays as it is:
// token=<jwt> is "token=[MASKED: jwt]".
var (
	// anyName is in every secretName. Most lines of a log have none, and this is a quick check.
	anyName = regexp.MustCompile(`(?i)pass|pwd|senha|secret|token|key|credential`)
	// keyValue is key=value, key: value and "key": "value". Programs also write "credentials:"
	// in sentences: failed to load credentials: open /x: no such file.
	keyValue = regexp.MustCompile(`(?i)\b(?:(?:` + secretWord + `|` + passName + `)` + inOutput + `|` + credentialName + inSentence + `|` + variable + `)`)
	// keyValueInMessage is keyValue for the sentences of Kubernetes.
	keyValueInMessage = regexp.MustCompile(`(?i)\b(?:` + secretName + inSentence + `|` + variable + `)`)
	// option is --key value, also as items of a list: ["--key", "value"].
	option = regexp.MustCompile(`(?i)(?:^|[^\w.-])--?` + secretName + `(?:[ \t]+` + quoted + `|` + quote + `[ \t]*,?[ \t]*` + quote + `)`)
	// optionName is an option alone, whose value is the next item of the command.
	optionName = regexp.MustCompile(`(?i)^--?` + secretName + `$`)
)

// The short names have other uses, which the value tells: pass=5 fail=0 is the result of a
// test, "Access-Control-Allow-Credentials":"true" is a header, and pwd=/app is a folder.
var (
	notPwd    = regexp.MustCompile(`(?i)(?:pass|credentials?)\W*$`)
	result    = regexp.MustCompile(`(?i)^(?:\d{1,3}(?:[/%].*)?|true|false|yes|no|ok|null|none|[a-z][a-z0-9+.-]*://.*)$`)
	otherPass = regexp.MustCompile(`(?i:^\W*(?:[\w.-]*[^a-z])?by[_-]?pass\W*$)|^PASS:[ \t]+$`)
	pathName  = regexp.MustCompile(`(?i)^\W*pwd\W*$|credentials?\W*$`)
	path      = regexp.MustCompile(`^(?:~?/|\.{1,2}(?:/|$)|\$(?:[({]|[A-Z_]+$)|[A-Za-z]:[\\/])`)
)

// ordinary tells whether the value of a short name is not a credential.
func ordinary(name, value []byte) bool {
	return otherPass.Match(name) || notPwd.Match(name) && result.Match(value) || pathName.Match(name) && path.Match(value)
}

// What ends a value without quotes, in a pair and in an option of a command.
const (
	pairEnd   = " \t\r\f\"',;&}"
	optionEnd = " \t\r\f\"';&|)"
)

var (
	openingQuote = regexp.MustCompile(quote + `$`)
	marker       = regexp.MustCompile(`^\[MASKED(?:: [a-z ]+)?\]`)
	// notValue: the quote before it closed a text, as in {"error":"no password=","code":5}
	// and msg="no token:" code=5, or an object starts there.
	notValue = regexp.MustCompile(`^(?:[][{}(),;:\s]*|[\s,;&]+[\w.-]+=.*)$`)
	// notOptionValue: another option, an operator, or a sentence about the option.
	notOptionValue = regexp.MustCompile(`(?i)^(?:[-=:<>|&;\\].*|(?:an?|and|are|as|at|but|can|cannot|does|flag|for|from|given|has|have|if|in|instead|is|may|must|needs|not|of|on|option|or|requires|set|should|to|was|when|will|with|without)[.,:]?)$`)
)

// MaskCredentials replaces known credentials with markers.
func MaskCredentials(b []byte) []byte { return mask(b, keyValue) }

func mask(b []byte, pairs *regexp.Regexp) []byte {
	for _, p := range credentialPatterns {
		b = p.re.ReplaceAll(b, []byte(p.repl))
	}
	b = maskValues(b, optionEnd, notOptionValue, option, pairs)
	return maskValues(b, pairEnd, notValue, pairs)
}

// maskValues masks the value that follows each match of names[0]. Neither crosses a line.
func maskValues(b []byte, end string, keep *regexp.Regexp, names ...*regexp.Regexp) []byte {
	out := make([]byte, 0, len(b))
	for line := range bytes.Lines(b) {
		if !anyName.Match(line) {
			out = append(out, line...)
			continue
		}
		name, after := names[0].FindIndex(line), false
		for name != nil {
			out = append(out, line[:name[1]]...)
			key := line[name[0]:name[1]]
			quote := openingQuote.Find(key)
			line = line[name[1]:]
			size := valueSize(line, quote, end)
			value := line[:size]
			name = nameAcross(line, size, names)
			switch {
			case len(marker.Find(value)) == size: // nothing, or only a marker
				out, line = append(out, value...), line[size:]
				name = nil
			case !after && (keep.Match(value) || ordinary(key, value)), len(quote) > 0 && name != nil && name[0] > 0 && keep.Match(value[:name[0]]):
				name = nil // not a value, but the credential of another name may be there
			default:
				out, line = append(out, Masked...), line[size:]
				if name != nil {
					name = []int{0, name[1] - size}
				}
			}
			if after = name != nil; !after {
				name = names[0].FindIndex(line)
			}
		}
		out = append(out, line...)
	}
	return out
}

// nameAcross finds a name that starts in the value and ends after it, so what follows is a
// value too: bad token: password="x", and msg="no token=" for x password="y", where the
// first quote closed a text.
func nameAcross(line []byte, size int, names []*regexp.Regexp) []int {
	for _, name := range names {
		for _, m := range name.FindAllIndex(line[:min(size+32, len(line))], -1) {
			if m[0] < size && m[1] > size {
				return m
			}
		}
	}
	return nil
}

// valueSize returns the size of the value at the start of a line. A value cut before its
// closing quote goes to the end of the line.
func valueSize(line, quote []byte, end string) int {
	b := bytes.TrimSuffix(line, []byte("\n"))
	if len(quote) == 0 {
		start := len(marker.Find(b)) // it may have a space
		i := bytes.IndexAny(b[start:], end)
		if i < 0 {
			return len(b)
		}
		i += start
		if b[i] == '"' || b[i] == '\'' { // the backslashes belong to the quote
			return len(bytes.TrimRight(b[:i], `\`))
		}
		return i
	}
	// Each text in quotes inside another doubles the backslashes and adds one: ", \" and
	// \\\". More of them before a quote mean a quote, or a backslash, of the value itself.
	slashes := len(quote) - 1
	run := 0
	for i := 0; i < len(b); i++ {
		if b[i] == '\\' {
			run++
			continue
		}
		if b[i] == quote[slashes] && run%(2*(slashes+1)) == slashes {
			if !bytes.HasPrefix(b[i+1:], quote) || i == slashes {
				return i - slashes
			}
			i += len(quote) // twice is a quote of the value: 'it''s'
		}
		run = 0
	}
	return len(b)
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

var sensitiveAnnotationKey = regexp.MustCompile(`(?i)(password|passwd|senha|secret|token|api[_-]?key|credential)|(?:^|/)` + passName + `$`)
