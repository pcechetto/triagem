package diagnose

import (
	"strings"
	"testing"

	"github.com/pcechetto/triagem/internal/evidence"
)

func TestIsErrorLine(t *testing.T) {
	for line, want := range map[string]bool{
		"error: DB_URL variable is missing":                             true,
		"2026-12-16T11:59:00Z erro ao abrir a conexão":                  true,
		"\x1b[31mERROR\x1b[0m cannot open the file":                     true, // next to the letter that ends the color
		"2026-12-16T11:59:00.123-03:00 \x1b[1;31mFATAL\x1b[0m":          true,
		"java.lang.NullPointerException: x":                             true,
		"KeyError: 'DB_URL'":                                            true,
		"ModuleNotFoundError: No module named 'flask'":                  true,
		"Caused by: java.net.ConnectException":                          true,
		"2026/12/16 11:59:00 [emerg] 1#1: host not found in upstream":   true,
		"/app/run.sh: line 3: psqlx: command not found":                 true,
		"bind: address already in use":                                  true,
		"sh: can't open 'x': No such file or directory":                 true,
		"E1216 11:59:00.000000       1 main.go:10] cannot start":        true,
		"F1216 11:59:00.000000       1 main.go:10] bye":                 true,
		`{"level":"error","msg":"cannot start"}`:                        true,
		`{"severity": "CRITICAL", "message": "x"}`:                      true,
		`{"level":50,"msg":"cannot start"}`:                             true, // pino
		"time=2026-12-16T11:59:00Z level=fatal msg=\"cannot start\"":    true,
		`{"level":"warn","msg":"retry","error":"connection refused"}`:   true, // the level does not decide
		`{"message":"cannot start","level":400,"level_name":"ERROR"}`:   true, // Monolog
		`{"message":"cannot start","level":550}`:                        true,
		`{"message":"error page","level":300,"level_name":"WARNING"}`:   true, // the level does not decide
		`{"message":"error page","level":200,"level_name":"INFO"}`:      false,
		`{"message":"error page","level":250}`:                          false,
		"Picked up JAVA_TOOL_OPTIONS: -XX:+HeapDumpOnOutOfMemoryError":  false,
		"Picked up _JAVA_OPTIONS: -XX:OnError=/bin/dump":                false,
		"NOTE: Picked up JDK_JAVA_OPTIONS: -XX:+ExitOnOutOfMemoryError": false,
		"java.lang.OutOfMemoryError: Java heap space":                   true,
		`{"msg":"x","error":"timeout"}`:                                 true,
		"I1216 11:59:00.000000       1 main.go:10] no error here":       false,
		`{"level":"info","msg":"the error page is on"}`:                 false,
		`{"level":30,"msg":"error handler registered"}`:                 false,
		`level=info msg="error budget" value=1`:                         false,
		`{"msg":"done","error":null}`:                                   false,
		`{"msg":"done","error":""}`:                                     false,
		"done in 3 s, 0 errors":                                         false,
		"finished without error":                                        false,
		"err=nil status=200":                                            false,
		"    at com.acme.ErrorHandler.run(ErrorHandler.java:10)":        false,
		"listening on :8080":                                            false,
		"":                                                              false,
		"compiled with 0 errors, but error: the port is taken":          true, // only the denied part is left out
	} {
		if got := IsErrorLine(line); got != want {
			t.Errorf("IsErrorLine(%q) = %v", line, got)
		}
	}
}

func TestLastErrorLine(t *testing.T) {
	for name, tt := range map[string]struct {
		log  string
		line string
		n    int
	}{
		"the last one": {"error: a\nok\nerror: b\nbye\n", "error: b", 3},
		"none":         {"starting\nbye\n", "", 0},
		"the exception that ends a traceback": {
			"start\nTraceback (most recent call last):\n  File \"/app/main.py\", line 3, in <module>\n    raise Quit(\"no\")\n__main__.Quit: no\n",
			"__main__.Quit: no", 5},
		"a traceback with the time of the kubelet": {
			"2026-12-16T11:59:00Z Traceback (most recent call last):\n2026-12-16T11:59:00Z   File \"/app/main.py\", line 3\n2026-12-16T11:59:00Z app.Stop: bye\n",
			"2026-12-16T11:59:00Z app.Stop: bye", 3},
		"a traceback that was cut":          {"Traceback (most recent call last):\n  File \"/app/main.py\", line 3\n", "Traceback (most recent call last):", 1},
		"the cause, and not what npm says":  {"Error: Cannot find module 'express'\nnpm ERR! code ELIFECYCLE\nnpm ERR! errno 1\n", "Error: Cannot find module 'express'", 1},
		"npm alone":                         {"> app@1.0.0 start\nnpm ERR! Missing script: \"start\"\nnpm ERR! A complete log of this run can be found in:\nnpm ERR!     /root/.npm/_logs/x.log\n", "npm ERR! Missing script: \"start\"", 2},
		"the cause, and not what make says": {"cc: fatal error: no input files\nmake: *** [Makefile:2: all] Error 1\n", "cc: fatal error: no input files", 1},
	} {
		p := pod()
		p.AddFile("logs/app.log", []byte(tt.log))
		r := &rules{p: p, pod: p.Pod, msg: en}
		if line, n := r.lastErrorLine("logs/app.log"); line != tt.line || n != tt.n {
			t.Errorf("%s: %q, line %d; want %q, line %d", name, line, n, tt.line, tt.n)
		}
	}
}

// The text leaves the colors out, and the citation keeps the line as it is in the file.
func TestColorsInTheLastErrorLine(t *testing.T) {
	const raw = "2026-12-16T11:59:00Z \x1b[31merror\x1b[0m: no database"
	p := crashed(1, 1, "Running", "logs/app.log")
	p.Files = nil
	p.AddFile("logs/app.log", []byte(raw+"\n"))
	f := only(t, p, evidence.FindingContainerCrashing)
	if !strings.HasSuffix(f.Text, "is: error: no database") || !hasCitation(f, "raw/logs/app.log", raw) {
		t.Errorf("%q\n%+v", f.Text, f.Evidence)
	}
}
