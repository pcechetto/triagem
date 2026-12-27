package collect

import (
	"bytes"
	"regexp"
	"slices"

	corev1 "k8s.io/api/core/v1"
)

const Masked = "[MASKED]"

// Credential patterns masked in logs (raw file, excerpt and error lines) and in the
// messages of events and statuses.
// The package may go to an AI or to another team: a credential is never needed
// for the analysis. Personal data is out of scope (logs without PII, decided in 2026-12).
// None crosses a line, except the space after bearer, which textSize knows.
var credentialPatterns = []pattern{
	// JWT (header.payload.signature in base64url).
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}`), "[MASKED: jwt]", hasJWT},
	// Authorization: Bearer/Basic <value>.
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9._~+/=-]{8,}`), "$1 " + Masked, hasScheme},
	// Token as the user of a URL: https://<token>@host, and with an empty password. A
	// short one is the name of a user, or the organization in Azure DevOps.
	{regexp.MustCompile(`(?i)(https?://)[^/\s:@?#"'<>]{16,}(:(?:x-oauth-basic)?)?@`), "$1" + Masked + "$2@", hasURL | hasAt},
	// Password embedded in a URL: scheme://user:password@host. Redis has no user, and an
	// @ of the password should be %40, but the clients that accept it also write it.
	{regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://[^/\s:@]*):[^@\s/]+(?:@[^@\s/?#"'<>,]+)*@`), "$1:" + Masked + "@", hasURL | hasAt},
	// Password in the address of Oracle: jdbc:oracle:thin:user/password@host.
	{regexp.MustCompile(`(jdbc:oracle:[a-z0-9]+:[^/\s:@"']+/)(?:\\*"[^"\n]*"|[^@\s"']+(?:@[^@\s/?#"'<>(),:]+)*)@`), "$1" + Masked + "@", hasOracle | hasAt},
	// AWS access key.
	{regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`), "[MASKED: aws key]", hasAWS},
	// Tokens that their prefix gives away, anywhere in a text. An installation token of GitHub
	// may have a JWT inside, with its dots.
	{regexp.MustCompile(`\b(?:gh[oprsu]_[\w-]{20,}(?:\.[\w-]+)*|github_pat_\w{20,})`), "[MASKED: github token]", hasGitHub},
	{regexp.MustCompile(`\bgl(?:pat|oas|dt|rtr?|cbt|ptt|ft|imt|agent|soat|ffct)-[\w-]{20,}(?:\.[\w-]+)*`), "[MASKED: gitlab token]", hasGitLab},
	{regexp.MustCompile(`\b(?:xox[a-z](?:\.xox[a-z])?|xapp)-[\w-]{10,}`), "[MASKED: slack token]", hasSlack},
	{regexp.MustCompile(`\b(?:AIza[\w-]{35}|ya29\.[\w-]{20,}|GOCSPX-[\w-]{20,})`), "[MASKED: google key]", hasGoogle},
	// npm, Hugging Face and the live keys of Stripe. npm_config_registry is a variable.
	{regexp.MustCompile(`\b(?:npm_[A-Za-z0-9]{36,}|hf_[A-Za-z0-9]{30,}|[sr]k_live_[A-Za-z0-9]{16,})`), Masked, hasPrefix},
	// The path of a Slack webhook is its credential. PHP writes / as \/ in JSON.
	{regexp.MustCompile(`(?i)(hooks\.slack\.com\\*/(?:services|workflows|triggers)\\*/)\w+(?:\\*/\w+)*`), "$1" + Masked, hasSlackHook},
	// The signature of an Azure SAS. The rest of it, as the expiry, tells the cause of a 403.
	// In JSON, & may be \u0026, and in XML &amp;.
	{regexp.MustCompile(`(?i)((?:[?&;]|\\u0026|SharedAccessSignature[ =])sig=)[\w%+/-]{20,}=*`), "$1" + Masked, hasSignature},
}

// privateKey is a whole block, the only pattern of many lines.
var privateKey = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`)

// pattern runs only on a text that has the words it needs. The regular expressions are slow,
// more so in the page of the Rancher extension, and most lines of a log have none of them.
type pattern struct {
	re    *regexp.Regexp
	repl  string
	needs words
}

// words tells which words a text has, one bit for each group of them.
type words uint32

const (
	hasName words = 1 << iota // in every secretName
	hasJWT
	hasScheme
	hasURL
	hasAt
	hasOracle
	hasAWS
	hasCookie
	hasAuthorization // or a marker, which may be in its place
	hasGitHub
	hasGitLab
	hasSlack
	hasGoogle
	hasSession
	hasPrefix
	hasSlackHook
	hasSignature
)

type word struct {
	text string // in lower case
	is   words
}

// wordSet finds many words in one pass over a text, ignoring the case.
type wordSet struct {
	from [256][]word // by the first byte, in both cases
	// first and second have a bit for each word, by its first two bytes: most of the places of
	// a text have no bit in common, and need no other look.
	first, second [256]uint64
}

func newWordSet(all map[words][]string) *wordSet {
	s, n := &wordSet{}, 0
	for is, texts := range all {
		for _, text := range texts {
			bit := uint64(1) << (n % 64)
			n++
			for _, c := range bothCases(text[0]) {
				s.from[c] = append(s.from[c], word{text, is})
				s.first[c] |= bit
			}
			if len(text) == 1 {
				for c := range s.second {
					s.second[c] |= bit
				}
				continue
			}
			for _, c := range bothCases(text[1]) {
				s.second[c] |= bit
			}
		}
	}
	return s
}

func bothCases(c byte) []byte {
	if 'a' <= c && c <= 'z' {
		return []byte{c, c - 'a' + 'A'}
	}
	return []byte{c}
}

func (s *wordSet) in(b []byte) (found words) {
	for i, c := range b {
		first := s.first[c]
		if first == 0 || i+1 < len(b) && first&s.second[b[i+1]] == 0 {
			continue
		}
		for _, w := range s.from[c] {
			if found&w.is != w.is && startsWith(b[i:], w.text) {
				found |= w.is
			}
		}
	}
	return found
}

var credentialWords = newWordSet(map[words][]string{
	hasName:          {"pass", "pwd", "senha", "secret", "token", "key", "credential"},
	hasJWT:           {"eyj"},
	hasScheme:        {"bearer", "basic"},
	hasURL:           {"://"},
	hasAt:            {"@"},
	hasOracle:        {"jdbc:oracle:"},
	hasAWS:           {"akia", "asia"},
	hasCookie:        {"cookie"},
	hasAuthorization: {"authorization", "[masked"},
	hasGitHub:        {"gho_", "ghp_", "ghr_", "ghs_", "ghu_", "github_pat_"},
	hasGitLab:        {"glpat-", "gloas-", "gldt-", "glrt-", "glrtr-", "glcbt-", "glptt-", "glft-", "glimt-", "glagent-", "glsoat-", "glffct-"},
	hasSlack:         {"xox", "xapp-"},
	hasGoogle:        {"aiza", "ya29.", "gocspx-"},
	hasSession:       {"session", "phpsessid"},
	hasPrefix:        {"pm_", "f_", "k_live_"},
	hasSlackHook:     {"ks.slack.com"},
	hasSignature:     {"sig="},
	// For (?i), these are also an s and a k: any word may be there.
	^words(0): {"\u017f", "\u212a"},
})

func wordsIn(b []byte) words { return credentialWords.in(b) }

// startsWith ignores the case of b.
func startsWith(b []byte, lower string) bool {
	if len(b) < len(lower) {
		return false
	}
	for i := range len(lower) {
		c := b[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lower[i] {
			return false
		}
	}
	return true
}

// secretName is a name that indicates a secret. Some words do it anywhere in the name;
// pass, pwd and credential only at its end, as in DB_PASS, dbPass and DBPASS, or
// pass_rate and NoCredentialProviders would be names too. bypass and compass are in
// otherPass. An annotation has only passName, where pass is a word: its whole value goes.
const (
	secretWord     = `[\w.-]*(?:password|passwd|pass[_-]?phrase|senha|secret|token|(?:api|access|account|private|encryption)[_-]?key)[\w.-]*`
	passName       = `(?:(?:[\w.-]*[_.-])?(?:pass|pwd)|[\w.-]*(?-i:[a-z0-9](?:Pass|Pwd)))`
	credentialName = `(?:(?:[\w.-]*[_.-])?credentials?|[\w.-]*(?-i:[a-z0-9]Credentials?))`
	joinedPass     = `[\w.-]*(?:pass|pwd)`
	secretName     = `(?:` + secretWord + `|` + joinedPass + `|` + credentialName + `)`
)

const (
	// quote opens or closes a value. Inside another text in quotes, as JSON in a log
	// line, it has backslashes.
	quote  = `\\*["']`
	quoted = `(?:` + quote + `)?`
	equals = `[ \t]*(?:=>|:=|=+)[ \t]*`
	colon  = `[ \t]*:[ \t]*`
	// list opens a list of values in quotes: "password":["x","y"].
	list = `\[[ \t]*` + quote
	// inOutput is what comes between a name and its value.
	inOutput = quoted + `(?:` + equals + `|` + colon + `)(?:` + list + `|` + quoted + `)`
	// header is what comes between the name of an HTTP header and its value, also as Go
	// prints it: Authorization:[Token x].
	header = quoted + `(?:` + equals + `|` + colon + `)\[?` + quoted
	// inSentence is inOutput without "key: value", which in a sentence is punctuation, not a
	// credential: `for volume "app-secret" : secret "tls" not found`, "failed to fetch oauth
	// token: unauthorized".
	inSentence  = `(?:` + quoted + equals + `(?:` + list + `|` + quoted + `)|:(?:` + list + `|` + quoted + `)|` + quote + colon + `(?:` + list + `|` + quote + `))`
	anyMarker   = `\[MASKED(?:: [a-z ]+)?\]`
	inQuotes    = `=(?:\\*"[^]"\n]*")?`
	cookieText  = `(?:` + anyMarker + `|\\+u00[0-9a-f]{2}|[^\s;"'\\])*`
	cookieValue = `(?:\\*"(?:` + anyMarker + `|[^\s;"\\,]+)\\*"|` + cookieText + `)`
	// variable is an environment variable: {"name":"DB_PASSWORD","value":"x"}, or as Go
	// prints it, {Name:DB_PASSWORD Value:x}.
	variable = `(?:name|key)` + inOutput + secretName + quoted + `[ \t]*,?[ \t]*` + quoted + `value` + inOutput
)

// Each of these ends where the value starts, after its quote. They run after
// credentialPatterns, so the value may already be a marker, which stays as it is:
// token=<jwt> is "token=[MASKED: jwt]".
var (
	// keyValue is key=value, key: value and "key": "value". Programs also write "credentials:"
	// in sentences: failed to load credentials: open /x: no such file.
	keyValue = regexp.MustCompile(`(?i)\b(?:(?:` + secretWord + `|` + joinedPass + `)` + inOutput + `|` + credentialName + inSentence + `|` + variable + `)`)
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
	otherPass = regexp.MustCompile(`(?i:^\W*(?:[\w.-]*[^a-z])?(?:by[_-]?pass|(?:(?:en)?com|over|under|sur|tres|low|high|band|all|multi|sub)(?-i:pass|PASS)))\W*$|^X?PASS:[ \t]+$`)
	// sshpass: command not found; ssh_askpass: exec(/usr/bin/ssh-askpass): No such file
	program   = regexp.MustCompile(`^\W*ssh_?(?:ask)?pass\W*$`)
	noProgram = regexp.MustCompile(`^(?:not|command|executable|exec\(.*)$`)
	pathName  = regexp.MustCompile(`(?i)^\W*(?:old)?pwd\W*$|credentials?\W*$`)
	path      = regexp.MustCompile(`^(?:~?/|\.{1,2}(?:/|$)|\$(?:[({]|[A-Z_]+$)|[A-Za-z]:[\\/])`)
)

// ordinary tells whether the value of a short name is not a credential.
func ordinary(name, value []byte) bool {
	return otherPass.Match(name) || notPwd.Match(name) && result.Match(value) || pathName.Match(name) && path.Match(value) ||
		program.Match(name) && noProgram.Match(value)
}

// The error of a file, a program or a URL comes after its name, which may look like the one
// of a credential: open /run/secrets/token: permission denied. Only a whole phrase counts, or
// the call with what it was called on: anything else in that place may be the credential.
var (
	afterColon  = regexp.MustCompile(`:[ \t]+$`)
	systemError = regexp.MustCompile(`(?i)^(?:(?:no such file or directory|not a directory|is a directory|directory not empty|file exists|file does not exist|permission denied|operation not permitted|read-only file system|no space left on device|input/output error|too many open files|text file busy|exec format error|executable file not found in \$PATH|context deadline exceeded|(?:unexpected )?EOF)(?:[\s"'\\,;:.)\]}]|$)` +
		`|(?:open|stat|lstat|read|write|mkdir|chmod|chown|unlink|remove|exec|fork/exec|mount) ` + quoted + `(?:\.{0,2}/|[A-Za-z]:\\)|mount src=|(?:dial|read|write) (?:tcp|udp)[ :])`)
)

// What ends a value without quotes, in a pair and in an option of a command.
const (
	pairEnd   = " \t\r\f\"',;&}"
	optionEnd = " \t\r\f\"';&|)"
)

var (
	openingQuote = regexp.MustCompile(quote + `$`)
	openingList  = regexp.MustCompile(list + `$`)
	itemEnd      = regexp.MustCompile(`^` + quote + `[ \t]*(?:,?[ \t]*` + quote + `|\])`)
	// nextItem goes from the end of an item of a list to the start of the next one. The list
	// that Go prints with %q has no comma.
	nextItem = regexp.MustCompile(`^` + quote + `[ \t]*,?[ \t]*` + quote)
	marker   = regexp.MustCompile(`^` + anyMarker)
	// notValue: the quote before it closed a text, as in {"error":"no password=","code":5}
	// and msg="no token:" code=5, or an object starts there.
	notValue = regexp.MustCompile(`^(?:[][{}(),;:\s]*|[\s,;&]+[\w.-]+=.*)$`)
	// notOptionValue: another option, an operator, or a sentence about the option.
	notOptionValue = regexp.MustCompile(`(?i)^(?:[-=:<>|&;\\].*|(?:an?|and|are|as|at|but|can|cannot|does|flag|for|from|given|has|have|if|in|instead|is|may|must|needs|not|of|on|option|or|requires|set|should|to|was|when|will|with|without)[.,:]?)$`)
)

// headers are Cookie and Set-Cookie, with all the pairs and all the items of a list, and
// Authorization. They run after the names, which are more exact.
var headers = []pattern{
	{regexp.MustCompile(`(?i)(cookies?` + quoted + `(?:` + equals + `|` + colon + `)\[[ \t]*\\*["'])[\w.!#$%&*+^|~-][^][=\n]*=(?:` + anyMarker + `|[^][\n])*?(\\*["'][ \t]*\])`), "$1" + Masked + "$2", hasCookie},
	{regexp.MustCompile(`(?i)(cookies?` + quoted + `(?:` + equals + `|` + colon + `)\[)[^]{}["'=\n]*` + inQuotes + `(?:` + inQuotes + `|` + anyMarker + `|[^][{}"'\n])*?(\])`), "$1" + Masked + "$2", hasCookie},
	// The other schemes of Authorization, only in the header: "token" is also a word of a
	// sentence. In authorization: token expired, the value has no digit and is short. In
	// Authorization: Token api_key1=x, api_key1 is a name, and the value is already a marker.
	{regexp.MustCompile(`(?i)((?:authorization` + header + `|` + anyMarker + `[ \t]+)(?:token|api-?key|splunk|geniekey|negotiate|ntlm)[ \t]+)(?:[\w.~+/:-]*[0-9][\w.~+/:-]*|[\w.~+/:-]{16,})=*()`), "$1" + Masked + "$2", hasAuthorization},
	{regexp.MustCompile(`(?i)(cookies?` + header + `)[\w.!#$%&*+^|~-]+=` + cookieValue + `(?:;[ \t]*(?:[\w.!#$%&*+^|~-]+=` + cookieValue + `|` + cookieText + `))*()`), "$1" + Masked + "$2", hasCookie},
}

// MaskCredentials replaces known credentials with markers.
func MaskCredentials(b []byte) []byte { return mask(b, keyValue) }

func mask(b []byte, pairs *regexp.Regexp) []byte {
	b = privateKey.ReplaceAll(b, []byte("[MASKED: private key]"))
	b = maskClients(b)
	out := make([]byte, 0, len(b))
	for len(b) > 0 {
		size := textSize(b)
		out = append(out, maskText(b[:size], pairs)...)
		b = b[size:]
	}
	return out
}

const space = " \t\r\n\f"

// textSize returns the size of the first line of b, with the next ones when it ends in
// bearer or basic: the credential may be there.
func textSize(b []byte) int {
	size := 0
	for {
		end := bytes.IndexByte(b[size:], '\n')
		if end < 0 {
			return len(b)
		}
		size += end + 1
		if !endsInScheme(bytes.TrimRight(b[:size], space)) {
			return size
		}
		size = len(b) - len(bytes.TrimLeft(b[size:], space))
	}
}

func endsInScheme(b []byte) bool {
	for _, scheme := range []string{"bearer", "basic", "ba\u017fic"} {
		if len(b) >= len(scheme) && bytes.EqualFold(b[len(b)-len(scheme):], []byte(scheme)) {
			return true
		}
	}
	return false
}

func maskText(b []byte, pairs *regexp.Regexp) []byte {
	found := wordsIn(b)
	replace := func(patterns []pattern) {
		for _, p := range patterns {
			if found&p.needs == p.needs {
				b = p.re.ReplaceAll(b, []byte(p.repl))
				found = wordsIn(b) // a marker is one of the words
			}
		}
	}
	replace(credentialPatterns)
	if found&hasName != 0 {
		b = maskElements(b)
		b = maskValues(b, optionEnd, notOptionValue, option, pairs)
		b = maskValues(b, pairEnd, notValue, pairs)
		found = wordsIn(b)
	}
	replace(headers)
	if found&hasSession != 0 {
		b = maskSessions(b)
	}
	if found&hasName != 0 {
		b = maskSentences(b)
	}
	return b
}

// hasPassWord is a quick check, as most of the texts have none of the words of sentences.
func hasPassWord(b []byte) bool {
	for i := 0; i+5 <= len(b); i++ {
		if c := b[i] | 0x20; c == 'p' && (bytes.EqualFold(b[i:i+5], []byte("passw")) || bytes.EqualFold(b[i:i+3], []byte("pwd"))) ||
			c == 's' && bytes.EqualFold(b[i:i+5], []byte("senha")) {
			return true
		}
	}
	return false
}

func containsAny(b []byte, texts [][]byte) bool {
	return slices.ContainsFunc(texts, func(t []byte) bool { return bytes.Contains(b, t) })
}

// replaceGroup masks one group of each match that is a credential and not yet a marker. The
// value of a match that is not a credential may start another one: password password x.
func replaceGroup(re *regexp.Regexp, b []byte, group int, credential func([][]byte) bool) []byte {
	var out []byte
	last, from := 0, 0
	for {
		at := re.FindSubmatchIndex(b[from:])
		if at == nil {
			break
		}
		m := make([][]byte, len(at)/2)
		for i := range m {
			if at[2*i] >= 0 {
				m[i] = b[from+at[2*i] : from+at[2*i+1]]
			}
		}
		start, end := from+at[2*group], from+at[2*group+1]
		from = start
		if len(marker.Find(m[group])) == len(m[group]) || !credential(m) {
			continue
		}
		out = append(append(out, b[last:start]...), Masked...)
		last, from = end, end
	}
	if out == nil {
		return b
	}
	return append(out, b[last:]...)
}

// XML also comes escaped, in the XML of another message or in the JSON of a log line.
const (
	tagStart = `(?:<|&lt;|\\+u003[cC])`
	tagEnd   = `(?:>|&gt;|\\+u003[eE])`
)

var (
	// element is <password>value</password>, with a prefix or attributes, in one line. The
	// closing tag, which a log may cut, tells it from the text of a help: app <password> </dev/null.
	element = regexp.MustCompile(`(?i)(` + tagStart + `(?:[\w.-]+:)?(` + secretName + `)(?:[ \t][^<>\n]*?)?` + tagEnd + `)(<!\[CDATA\[[^\n]*?\]\]>|[^<\n]+?)` + tagStart + `/(?:[\w.-]+:)?([\w.-]*)`)
	closing = [][]byte{[]byte("</"), []byte("&lt;/"), []byte("u003c/"), []byte("u003C/")}
)

// maskElements masks the values of XML elements.
func maskElements(b []byte) []byte {
	if !containsAny(b, closing) {
		return b
	}
	return replaceGroup(element, b, 3, func(m [][]byte) bool { return bytes.HasPrefix(m[2], m[4]) && !ordinary(m[2], m[3]) })
}

const (
	// spoken is a value in a sentence, without the punctuation after it.
	spoken       = quoted + `([^\s"'\\<>,;&]*[^\s"'\\<>,;&.:)\]}])`
	passwordWord = `(?:passw(?:or)?d|senha|pwd)`
)

// sentences are a password in a text for people: "with password x", "the password is x",
// "senha do usuario app = x". Between the name and = or : there are at least two words,
// as password for user=bob is about the user. The first form goes first, or the second one
// would jump over its value in "password x db_pass = y".
var (
	sentences = []*regexp.Regexp{
		regexp.MustCompile(`(?i)` + passwordWord + `(?:[ \t]+(?:is|was|é))?[ \t]+` + spoken),
		regexp.MustCompile(`(?i)` + passwordWord + `(?:[ \t]+[\w.-]+){2,4}(?:[ \t]+=|[ \t]*:)[ \t]+` + spoken),
	}
	letter = regexp.MustCompile(`[A-Za-z]`)
	digit  = regexp.MustCompile(`[0-9]`)
	// notPassword has letters and digits too: a time, a path or an address, the user of
	// user=app1, the code of an error (ORA-01017, SQLSTATE[28000]) and an algorithm.
	notPassword = regexp.MustCompile(`^(?:\d{4}-\d\d-\d\d.*|\.{0,2}/.*|.*://.*|[\w.-]+=[^=].*|[A-Z]+(?:-[A-Z]+)*-\d+|[A-Z]+\[.*|(?i:(?:scram-)?sha-?\d.*|pbkdf2.*|\d+(?:ms|s|m|h|days?|hours?|minutes?|seconds?)))$`)
)

// maskSentences masks only what looks like a password, with letters and digits and at least
// 8 characters: after the word there is almost always another one, which is the evidence.
func maskSentences(b []byte) []byte {
	if !hasPassWord(b) {
		return b
	}
	for _, re := range sentences {
		b = replaceGroup(re, b, 1, func(m [][]byte) bool {
			v := m[1]
			return len(v) >= 8 && letter.Match(v) && digit.Match(v) && !notPassword.Match(v)
		})
	}
	return b
}

// session is the id of a session, which is as good as the password while it lasts:
// JSESSIONID=x, also in the path of a URL, and "session_id":"x".
var session = regexp.MustCompile(`(?i)(?:session[_-]?id|phpsessid)` + inOutput + `([\w.~+/%!:-]+=*)`)

// maskSessions leaves the short numbers, which are the sessions of a database: they are not a
// credential, and they are what tells the lines of one from the others.
func maskSessions(b []byte) []byte {
	return replaceGroup(session, b, 1, func(m [][]byte) bool {
		v := m[1]
		return digit.Match(v) && (len(v) >= 16 || len(v) >= 8 && letter.Match(v))
	})
}

// maskValues masks the value that follows each match of names[0]. Neither crosses a line.
func maskValues(b []byte, end string, keep *regexp.Regexp, names ...*regexp.Regexp) []byte {
	out := make([]byte, 0, len(b))
	for line := range bytes.Lines(b) {
		name, after, inList := names[0].FindIndex(line), false, false
		for name != nil {
			out = append(out, line[:name[1]]...)
			key := line[name[0]:name[1]]
			quote := openingQuote.Find(key)
			inList = inList || openingList.Match(key)
			line = line[name[1]:]
			size := valueSize(line, quote, end)
			value := line[:size]
			opens := false
			if name = nil; !inList || !itemEnd.Match(line[size:]) {
				name = nameAcross(line, size, names)
				opens = name != nil && openingList.Match(line[name[0]:name[1]])
			}
			switch {
			case len(marker.Find(value)) == size: // nothing, or only a marker
				out, line = append(out, value...), line[size:]
				name = nil
			case len(quote) == 0 && !inList && afterColon.Match(key) && systemError.Match(line):
				name = nil // the rest of the line may have a credential
			case !after && (keep.Match(value) || ordinary(key, value)), len(quote) > 0 && name != nil && name[0] > 0 && keep.Match(value[:name[0]]):
				name = nil // not a value, but the credential of another name may be there
			default:
				out, line = append(out, Masked...), line[size:]
				if name != nil {
					name, inList = []int{0, name[1] - size}, opens
				}
			}
			if name == nil && inList {
				name = nextItem.FindIndex(line)
				inList = name != nil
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

var sensitiveAnnotationKey = regexp.MustCompile(`(?i)(password|passwd|pass[_-]?phrase|senha|secret|token|api[_-]?key|credential)|(?:^|/)` + passName + `$`)
