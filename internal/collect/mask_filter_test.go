package collect

import (
	"bytes"
	"math/rand/v2"
	"strings"
	"testing"
)

// maskWithoutFilter runs every pattern on the whole text.
func maskWithoutFilter(s string) string {
	b := privateKey.ReplaceAll([]byte(s), []byte("[MASKED: private key]"))
	b = maskClients(b)
	for _, p := range credentialPatterns {
		b = p.re.ReplaceAll(b, []byte(p.repl))
	}
	b = maskElements(b)
	b = maskValues(b, optionEnd, notOptionValue, option, keyValue)
	b = maskValues(b, pairEnd, notValue, keyValue)
	for _, p := range headers {
		b = p.re.ReplaceAll(b, []byte(p.repl))
	}
	return string(maskSentences(maskSessions(b)))
}

// The filter only saves time: a word that it does not know would leave a credential in the
// package. The seed is fixed.
func TestMaskFilterChangesNothing(t *testing.T) {
	pieces := []string{
		"password=", "db_pass: ", "PWD=", "Senha=", `"secret":"`, "--token ", "api_key=", "access-key=", "privateKey: ", "credentials=", "dbCredential=", `{"name":"DB_PASS","value":"`,
		"pa\u017fsword=", "to\u212aen=", "coo\u212aie: a=", "ba\u017fic ",
		"bearer ", "Bearer", "BASIC\n", "basic\t", "bearer\r\n\n ", "Authorization: ", "authorization:[", "Token ", "ApiKey ", "Splunk ", "NTLM ", "negotiate ", "GenieKey ",
		"Cookie: a=", "Set-Cookie: [", `cookies=["a=`, "; b=", "]", `"]`,
		"https://", "HTTP://", "redis://:", "postgres://app:", "@", "@db/x", ":@", ":x-oauth-basic@",
		"<password>", "</password>", "&lt;db_pass&gt;", "&lt;/db_pass&gt;", "jdbc:oracle:thin:", "app/", "password is ", "with password ", "senha do usuario app = ", "AccountKey=",
		"eyJhbGciOi.eyJzdWIiOi.abcdefghi", "AKIAABCDEFGHIJKLMNOP", "ASIAABCDEFGHIJKLMNOP", "[MASKED]", "[MASKED: jwt]", "[masked] ",
		"ghp" + "_abcdefghij0123456789", "github" + "_pat_abcdefghij0123456789", "GHP_", "glpat" + "-abcdefghij0123456789", "glagent" + "-abcdefghij0123456789", "xoxb" + "-0123456789a", "xapp" + "-0123456789a",
		"AIza" + "abcdefghijklmnopqrstuvwxyz012345678", "ya29" + ".abcdefghij0123456789", "GOCSPX" + "-abcdefghij0123456789",
		"session_id=", "JSESSIONID: ", "PHPSESSID=", "\u017fessionid=", "passphrase=", "npm" + "_abcdefghijklmnopqrstuvwxyz0123456789", "hf" + "_abcdefghijklmnopqrstuvwxyz0123456789", "sk" + "_live_abcdefghij0123456789",
		"https://hooks.slack.com/services/T0/", "HOOKS.\u017flack.com/services/", "&sig=", "&\u017fig=", "?SIG=", "SharedAccessSignature ", "encryption_key=", "pwd ", "redis-cli ", "-a ", "ldapsearch ", "-w ", "sshpass ", "curl ", "-u ", "-u app:", "mysql ", "-p", "\\\n",
		"-----BEGIN RSA PRIVATE KEY-----", "-----END RSA PRIVATE KEY-----",
		"leak12345", "abcdefghijklmnop0123", "true", "/etc/x", "\xff", "é", "\n", "\n", "\n\n", " ", " ", ",", ";", `"`, "'", `\"`,
	}
	same := func(text string) {
		t.Helper()
		if got, want := maskOutput(text), maskWithoutFilter(text); got != want {
			t.Fatalf("%q\n got %q\nwant %q", text, got, want)
		}
	}
	// The marker of the first is what makes the second one a credential.
	for _, first := range []string{"eyJhbGciOi.eyJzdWIiOi.abcdefghi", "AKIAABCDEFGHIJKLMNOP"} {
		text := first + " NTLM abcdefghijklmnop0123"
		if same(text); strings.Contains(maskOutput(text), "0123") {
			t.Errorf("%q: %q", text, maskOutput(text))
		}
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 30000 {
		text := ""
		for range 1 + r.IntN(8) {
			text += pieces[r.IntN(len(pieces))]
		}
		same(text)
	}
}

// An ordinary line runs no pattern, which is what makes the mask fast: a pattern that runs
// returns a copy, even with nothing to replace.
func TestMaskSkipsOrdinaryLines(t *testing.T) {
	for _, line := range []string{
		"2026-12-24T10:00:00.000000000Z GET /healthz 200 in 3 ms",
		`{"level":"info","msg":"order 42 created","customer":"c-17","total":99.5}`,
		"    at com.example.Orders.create(Orders.java:42)",
	} {
		b := []byte(line)
		if got := maskText(b, keyValue); &got[0] != &b[0] {
			t.Errorf("%q went through the patterns: words %08b", line, wordsIn(b))
		}
	}
}

// Many lines that end in bearer, or many empty ones after it, are read only once.
func TestTextSize(t *testing.T) {
	for in, want := range map[string]string{
		"a\nb\n":                    "a\n",
		"a":                         "a",
		"x bearer\n\n \r\n v\nnext": "x bearer\n\n \r\n v\n",
		"basic\nBearer\nv\nnext":    "basic\nBearer\nv\n",
		"BA\u017fIC\nv\nnext":       "BA\u017fIC\nv\n",
		"bearer\n":                  "bearer\n",
		"\n\nbearer\nv":             "\n",
	} {
		if got := in[:textSize([]byte(in))]; got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
	long := []byte("bearer" + strings.Repeat("\n", 1<<20))
	if textSize(long) != len(long) || !bytes.Equal(MaskCredentials(long), long) {
		t.Error("the empty lines after bearer were lost")
	}
}
