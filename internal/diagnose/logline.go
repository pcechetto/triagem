package diagnose

import (
	"regexp"
	"strconv"
	"strings"
)

// The kubelet repeats the timezone in which the runtime wrote the line: the one of the node.
var kubeletTimestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T[\d:.]+(?:Z|[+-]\d{2}:\d{2}) `)

// ansi is a terminal sequence, such as the one that starts a color. Its last letter is next to
// the word that it colors.
var ansi = regexp.MustCompile(`\x1b\[[0-9;:?]*[ -/]*[@-~]`)

// plain is a line of a raw log as the app wrote it, without colors.
func plain(line string) string {
	return ansi.ReplaceAllString(kubeletTimestamp.ReplaceAllString(line, ""), "")
}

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
	// What npm, yarn and make say after the program that they ran has failed: the cause is above.
	wrapperLine = regexp.MustCompile(`^(?:npm (?:ERR!|error)|error Command failed with|make(?:\[\d+\])?: \*\*\* )`)
	// The end of what npm says: where its own log is.
	npmLogPath = regexp.MustCompile(`^npm (?:ERR!|error)\s*(?:$|A complete log of this run|/\S+\.log$)`)
	traceback  = regexp.MustCompile(`^Traceback \(most recent call last\):`)
)

// lastErrorLine returns the last line with an error pattern in a raw text file of the package
// and its line number (1-based); 0 if there is none. A Python traceback ends with the
// exception, whose name may have no error pattern: that is its line.
func (r *rules) lastErrorLine(name string) (string, int) {
	for _, keep := range []func(string) bool{
		func(s string) bool { return !wrapperLine.MatchString(plain(s)) },
		func(s string) bool { return !npmLogPath.MatchString(strings.TrimSpace(plain(s))) },
	} {
		if line, n := r.lastLineWhere(name, func(s string) bool { return IsErrorLine(s) && keep(s) }); n > 0 {
			return r.endOfTraceback(name, line, n)
		}
	}
	return "", 0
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
