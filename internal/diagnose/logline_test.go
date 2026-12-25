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

// The ends of real logs of the second sweep, where the last line with an error pattern closes
// what the program says, or is the frame of a stack.
func TestErrorLineAboveTheEnd(t *testing.T) {
	for name, tt := range map[string]struct{ log, line string }{
		"SQLAlchemy": {"sqlalchemy.exc.OperationalError: (psycopg2.OperationalError) connection to server at \"db\", port 5432 failed: Connection refused\n\tIs the server running on that host and accepting TCP/IP connections?\n\n(Background on this error at: https://sqlalche.me/e/21/e3q8)\n",
			`sqlalchemy.exc.OperationalError: (psycopg2.OperationalError) connection to server at "db", port 5432 failed: Connection refused`},
		"Node": {"Error: connect ECONNREFUSED 127.0.0.1:5432\n    at TCPConnectWrap.afterConnect [as oncomplete] (node:net:1638:16)\nEmitted 'error' event on Socket instance at:\n    at emitErrorNT (node:internal/streams/destroy:170:8)\n",
			"Error: connect ECONNREFUSED 127.0.0.1:5432"},
		"gunicorn": {"ModuleNotFoundError: No module named 'loja'\nNo module named 'loja'\n[2026-12-25 03:18:00 +0000] [19] [INFO] Worker exiting (pid: 19)\n[2026-12-25 03:18:00 +0000] [1] [ERROR] Worker (pid:19) exited with code 3.\n[2026-12-25 03:18:00 +0000] [1] [ERROR] Shutting down: Master\n[2026-12-25 03:18:00 +0000] [1] [ERROR] Reason: Worker failed to boot.\n",
			"ModuleNotFoundError: No module named 'loja'"},
		"gunicorn without memory": {"[2026-12-25 03:18:00 +0000] [1] [ERROR] Worker (pid:19) was sent SIGKILL! Perhaps out of memory?\n[2026-12-25 03:18:00 +0000] [1] [ERROR] Shutting down: Master\n",
			"[2026-12-25 03:18:00 +0000] [1] [ERROR] Worker (pid:19) was sent SIGKILL! Perhaps out of memory?"},
		"npm": {"npm error code ENOENT\nnpm error errno -2\nnpm error enoent Could not read package.json: Error: ENOENT: no such file or directory, open '/package.json'\nnpm error enoent This is related to npm not being able to find a file.\nnpm error enoent\nnpm error A complete log of this run can be found in: /root/.npm/_logs/x.log\n",
			"npm error enoent Could not read package.json: Error: ENOENT: no such file or directory, open '/package.json'"},
		"haproxy": {"[ALERT]    (1) : config : Proxy 'web': unable to find required default_backend: 'app'.\n[WARNING]  (1) : config : missing timeouts for frontend 'web'.\n[ALERT]    (1) : config : Fatal errors found in configuration.\n",
			"[ALERT]    (1) : config : Proxy 'web': unable to find required default_backend: 'app'."},
		"Go, a panic that was raised again": {"panic: DB_URL missing [recovered]\n\tpanic: handler: DB_URL missing\n\ngoroutine 1 [running]:\nmain.handle.func1()\n\t/src/internal/error/main.go:3 +0x60\npanic({0x104b3b298?, 0x63c704f16050?})\n\t/usr/local/go/src/runtime/panic.go:859 +0x120\n",
			"\tpanic: handler: DB_URL missing"},
		".NET, the inner exception": {"Unhandled exception. System.InvalidOperationException: cannot start\n ---> System.Net.Sockets.SocketException (111): Connection refused\n   at Loja.Db.Open() in /src/Db.cs:line 5\n   --- End of inner exception stack trace ---\n   at Loja.Program.Main()\n",
			" ---> System.Net.Sockets.SocketException (111): Connection refused"},
		"dotnet without the file": {"The command could not be loaded, possibly because:\n  * You intended to execute a .NET application:\n      The application '/app/Loja.dll' does not exist.\n\nhttps://aka.ms/dotnet/sdk-not-found\n",
			"      The application '/app/Loja.dll' does not exist."},
		"only the end": {"[ALERT]    (1) : config : Fatal errors found in configuration.\n", "[ALERT]    (1) : config : Fatal errors found in configuration."},
		"an error of the app that names a Go file": {"error: main.go:12: no rows\nbye\n", "error: main.go:12: no rows"},
	} {
		if line, _ := errorLineOf(tt.log); line != tt.line {
			t.Errorf("%s: %q; want %q", name, line, tt.line)
		}
	}
}

// A line that declares a level of information is an error line only when there is no other.
func TestLevelOfInformationInPlainText(t *testing.T) {
	for _, info := range []string{
		"INFO  Unregistering error page /error",
		"INFO:root:error handler removed",
		"2026-12-25 03:18:41,123 INFO error page removed",
		"2026-12-25T03:18:41.123Z  INFO 1 --- [main] o.s.b.web : error page removed",
		"03:18:41.123 [main] DEBUG c.a.Web - error page removed",
		"2026/12/25 03:18:41 [info] 1#1: error page removed",
		"[2026-12-25 03:18:00 +0000] [19] [INFO] error page removed",
		"I, [2026-12-25T03:18:41.123 #1]  INFO -- : error page removed",
		"[03:18:41 INF] error page removed",
		"info: error page removed",
	} {
		if line, _ := errorLineOf("ERROR: no database\n" + info + "\n"); line != "ERROR: no database" {
			t.Errorf("%q instead of the ERROR", line)
		}
		if line, n := errorLineOf("starting\n" + info + "\nbye\n"); line != info || n != 2 {
			t.Errorf("alone, %q is not cited: %q", info, line)
		}
	}
	for _, other := range []string{
		"Information about the error: no disk",
		"info error: no disk",
		"2026-12-25 03:18:41 WARN error: no disk",
		"[main] ERROR INFO table: no disk",
	} {
		if line, _ := errorLineOf("ERROR: no database\n" + other + "\n"); line != other {
			t.Errorf("%q instead of %q", line, other)
		}
	}
}

func errorLineOf(log string) (string, int) {
	p := pod()
	p.AddFile("logs/app.log", []byte(log))
	r := &rules{p: p, pod: p.Pod, msg: en}
	return r.lastErrorLine("logs/app.log")
}

// An error line that is only a header is cited with the lines that tell the cause.
func TestDetailAfterTheErrorLine(t *testing.T) {
	const spring = "2026-12-25T10:00:00.100Z ERROR 1 --- [main] o.s.b.d.LoggingFailureAnalysisReporter   : \n\n***************************\nAPPLICATION FAILED TO START\n***************************\n\nDescription:\n\nWeb server failed to start. Port 8080 was already in use.\n\nAction:\n\nStop it.\n"
	for name, tt := range map[string]struct {
		log, end string
		cited    []string
	}{
		"redis": {"\n*** FATAL CONFIG FILE ERROR (Redis 7.4.12) ***\nReading the configuration file, at line 2\n>>> 'maxmemoryy 100mb'\nBad directive or wrong number of arguments\n",
			"is: *** FATAL CONFIG FILE ERROR (Redis 7.4.12) ***, followed by: >>> 'maxmemoryy 100mb'; Bad directive or wrong number of arguments", []string{"L2", "L4", "L5"}},
		"redis, and a reason with a pattern": {"\n*** FATAL CONFIG FILE ERROR (Redis 7.4.12) ***\nReading the configuration file, at line 2\n>>> 'dir /dados'\nNo such file or directory\n",
			"is: *** FATAL CONFIG FILE ERROR (Redis 7.4.12) ***, followed by: >>> 'dir /dados'; No such file or directory", []string{"L2", "L4", "L5"}},
		"redis, and a password": {"*** FATAL CONFIG FILE ERROR (Redis 7.4.12) ***\nReading the configuration file, at line 2\n>>> 'requirepass a b'\nwrong number of arguments\n",
			"is: *** FATAL CONFIG FILE ERROR (Redis 7.4.12) ***, followed by: wrong number of arguments", []string{"L1", "L4"}},
		"pydantic": {"Traceback (most recent call last):\n  File \"/f/cfg.py\", line 5, in <module>\npydantic_core._pydantic_core.ValidationError: 2 validation errors for Settings\nDB_URL\n  Field required [type=missing, input_value={'PORT': 'abc'}, input_type=dict]\n    For further information visit https://errors.pydantic.dev/2.14/v/missing\nPORT\n  Input should be a valid integer [type=int_parsing, input_value='abc', input_type=str]\n    For further information visit https://errors.pydantic.dev/2.14/v/int_parsing\n",
			"2 validation errors for Settings, followed by: DB_URL: Field required; PORT: Input should be a valid integer", []string{"L3", "L4", "L5", "L7", "L8"}},
		"Spring Boot": {spring, "LoggingFailureAnalysisReporter   :, followed by: Web server failed to start. Port 8080 was already in use.", []string{"L1", "L9"}},
		"no detail":   {"error: no database\nbye\n", "is: error: no database", []string{"L1"}},
	} {
		p := crashed(1, 1, "Running", "logs/app.log")
		p.Files = nil
		p.AddFile("logs/app.log", []byte(tt.log))
		f := only(t, p, evidence.FindingContainerCrashing)
		var cited []string
		for _, c := range f.Evidence {
			if c.File == "raw/logs/app.log" {
				cited = append(cited, c.Path)
			}
			if c.Value == "" {
				t.Errorf("%s: %+v has no value", name, c)
			}
		}
		if !strings.HasSuffix(f.Text, tt.end) || strings.Join(cited, " ") != strings.Join(tt.cited, " ") {
			t.Errorf("%s: %q\n%v", name, f.Text, cited)
		}
	}
}
