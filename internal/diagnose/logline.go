package diagnose

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The kubelet repeats the timezone in which the runtime wrote the line: the one of the node.
var kubeletTimestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T[\d:.]+(?:Z|[+-]\d{2}:\d{2}) `)

// ansi is a terminal sequence, such as the one that starts a color. Its last letter is next to
// the word that it colors.
var ansi = regexp.MustCompile(`\x1b\[[0-9;:?]*[ -/]*[@-~]`)

// plain is a line of a raw log as the app wrote it, without colors.
func plain(line string) string {
	return WithoutColors(kubeletTimestamp.ReplaceAllString(line, ""))
}

// WithoutColors takes the terminal sequences, such as colors, out of a text.
func WithoutColors(s string) string { return ansi.ReplaceAllString(s, "") }

// quote is plain for the text of a hypothesis. The citation keeps the raw line, which is what
// Resolve reads.
func quote(line string) string { return clip(plain(line)) }

// The textual error patterns of the logs, documented in docs/evidence.md.
var (
	errorWord = regexp.MustCompile(`(?i)\b(?:error|erro|fatal|panic|exception|caused by|traceback)\b` +
		`|\[(?:emerg|alert|crit|critical)\]` +
		`|\b(?:permission denied|address already in use|no such file or directory|command not found|connection refused|segmentation fault)\b`)
	// The case tells the name of an exception class, and a level, from common words.
	errorName = regexp.MustCompile(`\b[A-Z]\w*(?:Error|Exception)\b|\b(?:CRITICAL|SEVERE|ERR|FTL|CRIT|EMERG)\b`)
	// What says that there was no error.
	noError = regexp.MustCompile(`(?i)\b(?:error|err|erro|exception)"?\s*[:=]\s*(?:null|nil|<nil>|none|false|0|""|''|\[\]|\{\})(?:[,;}\])]|\s*$|\s+[\w.]+=)` +
		`|\b(?:0|no|zero|without|sem|nenhum) (?:error|erro|exception)\b`)
	stackFrame = regexp.MustCompile(`^\s+at\s+\S`)
	// What the JVM writes when it starts, and the options may name an error: -XX:+ExitOnOutOfMemoryError.
	jvmOptions = regexp.MustCompile(`^(?:NOTE: )?Picked up (?:JAVA_TOOL_OPTIONS|_JAVA_OPTIONS|JDK_JAVA_OPTIONS): `)

	jsonLevel   = regexp.MustCompile(`(?i)"(?:level|lvl|severity|levelname|loglevel|log\.level)"\s*:\s*"?(\w+)`)
	levelName   = regexp.MustCompile(`"level_name"\s*:\s*"(\w+)"`) // Monolog, next to its own numbers
	logfmtLevel = regexp.MustCompile(`(?i)(?:^|\s)(?:level|lvl|severity)="?(\w+)`)
	logfmtStart = regexp.MustCompile(`^[\w.]+=`)
	klogLevel   = regexp.MustCompile(`^([IWEF])\d{4} \d{2}:\d{2}:\d{2}`)
)

// IsErrorLine reports whether a log line has an error pattern. The level that a structured line
// declares decides, except for a warning, which may be about an error.
func IsErrorLine(s string) bool {
	s = plain(s)
	if stackFrame.MatchString(s) || jvmOptions.MatchString(s) {
		return false
	}
	if isError, known := lineLevel(s); known {
		return isError
	}
	s = noError.ReplaceAllString(s, " ")
	return errorWord.MatchString(s) || errorName.MatchString(s)
}

// lineLevel tells whether the level of a line in JSON, logfmt or klog is one of error. It is
// not known in a line of plain text.
func lineLevel(s string) (isError, known bool) {
	var m []string
	switch {
	case strings.HasPrefix(s, "{"):
		if m = levelName.FindStringSubmatch(s); m == nil {
			m = jsonLevel.FindStringSubmatch(s)
		}
	case logfmtStart.MatchString(s):
		m = logfmtLevel.FindStringSubmatch(s)
	default:
		m = klogLevel.FindStringSubmatch(s)
	}
	if m == nil {
		return false, false
	}
	switch strings.ToLower(m[1]) {
	case "e", "f", "error", "err", "fatal", "panic", "dpanic", "critical", "crit", "alert", "emerg", "emergency", "severe":
		return true, true
	case "i", "info", "information", "informational", "debug", "trace", "notice", "verbose":
		return false, true
	}
	n, err := strconv.Atoi(m[1])
	switch {
	case err != nil:
	case n >= 10 && n <= 60 && n != 40: // pino and bunyan: 10 (trace) to 60 (fatal), and 40 is a warning
		return n >= 50, true
	case n == 100 || n == 200 || n == 250: // Monolog: 100 (debug) to 600 (emergency), and 300 is a warning
		return false, true
	case n == 400 || n == 500 || n == 550 || n == 600:
		return true, true
	}
	return false, false
}

var (
	// What a program says after the one that it ran has failed, or after it told the error: the
	// cause is above.
	closingLine = regexp.MustCompile(`^(?:npm (?:ERR!|error)|error Command failed with|make(?:\[\d+\])?: \*\*\* ` +
		`|\(Background on this error at: ` + // SQLAlchemy
		`|Emitted 'error' event (?:on \S+ instance )?at:` + // Node
		`|\[[^\]]+\] \[\d+\] \[ERROR\] (?:Worker \(pid:\d+\) exited with code|Shutting down: Master|Reason: )` + // gunicorn
		`|\[ALERT\]\s+\(\d+\) : (?:config : )?(?:Fatal errors found in configuration|Error\(s\) found in configuration file)` + // haproxy
		`|\s*--- End of (?:inner exception )?stack trace)`) // .NET
	// The end of what npm says: where its own log is.
	npmLogPath = regexp.MustCompile(`^npm (?:ERR!|error)\s*(?:(?:enoent)?$|enoent This is related to npm|A complete log of this run|/\S+\.log$)`)
	traceback  = regexp.MustCompile(`^Traceback \(most recent call last\):`)
	// A frame of a Go stack has the function in one line, such as panic({0x1, 0x2}), and the file in the next.
	goFrame = regexp.MustCompile(`^\t\S.*\.go:\d+(?: \+0x[0-9a-f]+)?$`)
	// What dotnet says of a file that is missing has no pattern of error.
	dotnetNoFile = regexp.MustCompile(`^\s*The application '.+' does not exist\.$`)
	// A line of plain text that declares a level below a warning: after the time, if there is
	// one, and after the thread or the process in brackets.
	lowLevel = regexp.MustCompile(`^\s*(?:\[?\d[\dTZ:.,/+ -]*\]?\s+)?(?:\[[^\]\s]+\]\s+){0,2}(?:\[?(?:INFO|DEBUG|TRACE)(?:[\]:|\s]|$)|\[(?:info|debug|trace)\]|(?:info|debug|trace): )` +
		`|^[DI], \[[^\]]*\]\s+(?:INFO|DEBUG) -- ` + // Ruby
		`|^\[\d[\d:. -]* (?:INF|DBG|VRB)\]`) // Serilog
)

// lastErrorLine returns the last line with an error pattern in a raw text file of the package
// and its line number (1-based); 0 if there is none. The lines that close what a program
// says, and the ones that declare a level of information, are left for when there is no other.
// A Python traceback ends with the exception, whose name may have no error pattern: that is
// its line.
func (r *rules) lastErrorLine(name string) (string, int) {
	lines := r.rawLines(name)
	inFrame := func(i int) bool {
		return goFrame.MatchString(plain(lines[i])) || i+1 < len(lines) && goFrame.MatchString(plain(lines[i+1]))
	}
	closing := func(i int) bool { return closingLine.MatchString(plain(lines[i])) || inFrame(i) }
	low := func(i int) bool { return lowLevel.MatchString(plain(lines[i])) }
	for _, skip := range []func(int) bool{
		func(i int) bool { return closing(i) || low(i) },
		closing,
		func(i int) bool { return npmLogPath.MatchString(strings.TrimSpace(plain(lines[i]))) },
		func(int) bool { return false },
	} {
		for i := len(lines) - 1; i >= 0; i-- {
			if (IsErrorLine(lines[i]) || dotnetNoFile.MatchString(plain(lines[i]))) && !skip(i) {
				line, n := r.endOfTraceback(name, lines[i], i+1)
				return redisHeader(lines, line, n)
			}
		}
	}
	return "", 0
}

var (
	redisError    = regexp.MustCompile(`^\*\*\* FATAL CONFIG FILE ERROR`)
	redisLine     = regexp.MustCompile(`^>>> '\S+`)
	credential    = regexp.MustCompile(`(?i)pass|auth|secret|user`)
	pydanticError = regexp.MustCompile(`\b\d+ validation errors? for \S+$`)
	springError   = regexp.MustCompile(`LoggingFailureAnalysisReporter\s*:\s*$`)
)

// redisHeader goes from the reason that redis gives for refusing its configuration, which may
// have an error pattern, to the header that starts it: errorDetail tells the rest.
func redisHeader(lines []string, line string, n int) (string, int) {
	for i := n - 2; i >= max(0, n-4); i-- {
		if redisError.MatchString(plain(lines[i])) {
			return lines[i], i + 1
		}
	}
	return line, n
}

// errorDetail are the lines that tell the cause when the error line is only the header of it:
// the numbers of the lines, and what a hypothesis quotes of them.
func (r *rules) errorDetail(file, line string, n int) (numbers []int, said []string) {
	lines, header := r.rawLines(file), strings.TrimSpace(plain(line))
	switch {
	case redisError.MatchString(header):
		for i := n; i < min(n+3, len(lines)); i++ {
			if s := plain(lines[i]); redisLine.MatchString(s) && i+1 < len(lines) {
				if !credential.MatchString(s) { // the line of the configuration may have a password
					numbers, said = append(numbers, i+1), append(said, s)
				}
				return append(numbers, i+2), append(said, plain(lines[i+1]))
			}
		}
	case pydanticError.MatchString(header):
		// Each field has a line, and the reason in the next, up to the value that it had.
		for i := n; i+1 < len(lines) && len(numbers) < 4; i++ {
			field, reason := plain(lines[i]), plain(lines[i+1])
			if strings.HasPrefix(field, "    ") {
				continue // the address of the documentation
			}
			if field == "" || field[0] == ' ' || !strings.HasPrefix(reason, "  ") {
				break
			}
			reason, _, _ = strings.Cut(strings.TrimSpace(reason), " [type=")
			numbers, said = append(numbers, i+1, i+2), append(said, field+": "+reason)
			i++
		}
	case springError.MatchString(header):
		for i := n; i < min(n+10, len(lines)); i++ {
			if strings.TrimSpace(plain(lines[i])) != "Description:" {
				continue
			}
			for i++; i < len(lines); i++ {
				if s := strings.TrimSpace(plain(lines[i])); s != "" {
					return []int{i + 1}, []string{s}
				}
			}
		}
	}
	return numbers, said
}

// quoteError is quote for an error line, with what follows it when it is only a header, and
// the citations of that.
func (r *rules) quoteError(file, line string, n int) (string, []evidence.Citation) {
	numbers, said := r.errorDetail(file, line, n)
	if len(said) == 0 {
		return quote(line), nil
	}
	var ev []evidence.Citation
	lines := r.rawLines(file)
	for _, k := range numbers {
		ev = append(ev, inLog(file, lines[k-1], k))
	}
	return r.msg.Tf("%s, followed by: %s", quote(line), clip(strings.Join(said, "; "))), ev
}

// endOfTraceback goes from a line of a Python traceback to the exception that ends it, and
// returns any other line as it is.
func (r *rules) endOfTraceback(name, line string, n int) (string, int) {
	lines := r.rawLines(name)
	indented := func(s string) bool { return s == "" || s[0] == ' ' || s[0] == '\t' }
	head := n - 1
	for head > 0 && indented(plain(lines[head])) {
		head--
	}
	if !traceback.MatchString(plain(lines[head])) {
		return line, n
	}
	for i := n; i < len(lines); i++ {
		if !indented(plain(lines[i])) {
			return lines[i], i + 1
		}
	}
	return line, n
}

// lastLine returns the last line with text in a raw text file of the package and
// its line number (1-based); 0 if there is none.
func (r *rules) lastLine(name string) (string, int) {
	return r.lastLineWhere(name, func(s string) bool { return strings.TrimSpace(plain(s)) != "" })
}

func (r *rules) lastLineWhere(name string, keep func(string) bool) (string, int) {
	lines := r.rawLines(name)
	for i := len(lines) - 1; i >= 0; i-- {
		if keep(lines[i]) {
			return lines[i], i + 1
		}
	}
	return "", 0
}

// rawLines are the lines of a raw text file of the package, or none without the file.
func (r *rules) rawLines(name string) []string {
	for _, f := range r.p.Files {
		if f.Name == name {
			return strings.Split(strings.TrimRight(string(f.Content), "\n"), "\n")
		}
	}
	return nil
}
