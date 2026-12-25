package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

var at = time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)

func rendered(p *evidence.Package) string { return string(Markdown(p, time.UTC)) }

// emptyHeadings returns the headings with nothing below them: no text, a table without
// rows, or only punctuation. One that is followed by a heading of a lower level has content.
func emptyHeadings(markdown string) []string {
	var empty []string
	heading, level, content, rows := "", 0, false, 0
	end := func(next int) {
		if heading != "" && !content && rows <= 2 && next <= level { // 2: the names of the columns, and the line below
			empty = append(empty, heading)
		}
	}
	inLog := false
	for line := range strings.Lines(markdown) {
		line = strings.TrimSpace(line)
		name := strings.TrimLeft(line, "#")
		switch {
		case strings.HasPrefix(line, "````"):
			inLog, content = !inLog, true
		case inLog:
		case name != line && strings.HasPrefix(name, " "):
			end(len(line) - len(name))
			heading, level, content, rows = line, len(line)-len(name), false, 0
		case strings.HasPrefix(line, "|"):
			rows++
		case strings.Trim(line, " .:-") != "":
			content = true
		}
	}
	end(0)
	return empty
}

func TestEmptyHeadings(t *testing.T) {
	for text, want := range map[string]string{
		"# A\n\n## B\n\ntext\n":                  "",
		"## A\n\n## B\n\ntext\n":                 "## A",
		"## A\n\ntext\n\n### B\n\n.\n":           "### B",
		"### A\n\n.\n\n## B\n\n- x\n":            "### A",
		"### A\n\n| N |\n|---|\n\n## B\n\n- x\n": "### A",
		"### A\n\n| N |\n|---|\n| x |\n":         "",
		"### A\n\n````\n# not a heading\n````\n": "",
	} {
		if got := strings.Join(emptyHeadings(text), ", "); got != want {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
}

// What a package does not have leaves no empty heading behind.
func TestNoEmptyHeadings(t *testing.T) {
	deployment, node := evidence.NewPackage("deploy", "lab/d", at), evidence.NewPackage("node", "n1", at)
	deployment.Deployment = &evidence.Deployment{Name: "d", Desired: 2}
	deployment.Gap(evidence.GapPodsNotListed, "deployment pods not listed: context deadline exceeded")
	node.Node = &evidence.Node{Name: "n1", Info: &evidence.NodeInfo{Kubelet: "v1.37.0"}} // the least that the API has
	for _, p := range []*evidence.Package{deployment, node} {
		if empty := emptyHeadings(rendered(p)); len(empty) > 0 {
			t.Errorf("%s: %q in:\n%s", p.Target, empty, rendered(p))
		}
	}

	p := evidence.NewPackage("pod", "lab/a", at)
	p.Pod = &evidence.Pod{Name: "a", Containers: []evidence.Container{{Name: "app", State: evidence.State{Type: "running", StartedAt: &at}}}}
	p.Node = &evidence.Node{Name: "n1", Info: node.Node.Info}
	p.Deployment = &evidence.Deployment{Name: "d"}
	p.Events = []evidence.Event{{Object: "Pod/a", Type: "Normal", Reason: "Pulled", Message: "ok", Count: 1, LastSeen: &at}}
	p.Logs = []evidence.Log{{Container: "app", File: "raw/logs/app.log", Lines: 1, Excerpt: []string{"x"}}}
	got := rendered(p)
	if empty := emptyHeadings(got); len(empty) > 0 {
		t.Errorf("%q in:\n%s", empty, got)
	}
	for _, never := range []string{"### ReplicaSets", "Owner:", "env:", "### Allocation", "### Node pods", "Error lines before", "Taints", "Unschedulable", "(1x", "termination message", "\n\n\n"} {
		if strings.Contains(got, never) {
			t.Errorf("found %q in:\n%s", never, got)
		}
	}
	p.Pod.Owners = []evidence.Owner{{Kind: "Job", Name: "j"}, {Kind: "CronJob", Name: "c", Detail: "x"}}
	p.Events[0].Count = 2
	got = rendered(p)
	for _, want := range []string{"- Owner: CronJob/c (x) → Job/j → Pod\n", "Pulled: ok (2x, first at"} {
		if !strings.Contains(got, want) {
			t.Errorf("without %q in:\n%s", want, got)
		}
	}
}

func TestTriggerOfThePackage(t *testing.T) {
	p := evidence.NewPackage("node", "n1", at)
	p.Trigger = &evidence.Trigger{Source: "alertmanager", Alert: "Down`", ReceivedAt: at.Add(5 * time.Minute)}
	if got := rendered(p); !strings.Contains(got, "alertmanager, alert `Down'`, received at 2026-12-14 15:05:00") || strings.Contains(got, "firing since") {
		t.Errorf("without the start:\n%s", got)
	}
	p.Trigger.StartsAt = &at
	if got := rendered(p); !strings.Contains(got, "  - alert firing since 2026-12-14 15:00:00") {
		t.Errorf("with the start:\n%s", got)
	}
}

func TestNodeMarks(t *testing.T) {
	p := evidence.NewPackage("node", "n1", at)
	info := &evidence.NodeInfo{Kubelet: "v1.37.0"}
	for _, c := range []struct {
		node evidence.Node
		want string
	}{
		{evidence.Node{Unschedulable: true, Info: info}, "- Unschedulable: true (cordon)\n\n- Kubelet"},
		{evidence.Node{Taints: []string{"a:NoSchedule", "b:NoExecute"}, Info: info}, "- Taints: a:NoSchedule, b:NoExecute\n\n- Kubelet"},
		{evidence.Node{Unschedulable: true, Taints: []string{"a:NoSchedule"}, Info: info}, "(cordon)\n- Taints: a:NoSchedule\n\n- Kubelet"},
	} {
		if p.Node = &c.node; !strings.Contains(rendered(p), c.want) {
			t.Errorf("without %q in:\n%s", c.want, rendered(p))
		}
	}
}

// What the container wrote when it ended: the current run, the previous one, or both.
func TestTerminationMessages(t *testing.T) {
	ended := func(message string) *evidence.Termination {
		return &evidence.Termination{Reason: "Error", ExitCode: 137, Signal: 9, Message: message}
	}
	const current, last = "app, termination message: ", "app, message of the last termination: "
	for name, c := range map[string]struct {
		state, last *evidence.Termination
		want        []string
	}{
		"only the current":   {ended("now"), ended(""), []string{current + "now"}},
		"only the previous":  {nil, ended("before"), []string{last + "before"}},
		"both":               {ended("now"), ended("before"), []string{current + "now", last + "before"}},
		"the same, one line": {ended("same"), ended(" same\n"), []string{current + "same"}},
		"none":               {ended(" "), ended(""), nil},
	} {
		p := evidence.NewPackage("pod", "lab/a", at)
		p.Pod = &evidence.Pod{Name: "a", Containers: []evidence.Container{{Name: "app", State: evidence.State{Type: "terminated", Termination: c.state}, LastTermination: c.last}}}
		got := rendered(p)
		if n := strings.Count(got, current) + strings.Count(got, last); n != len(c.want) {
			t.Errorf("%s: %d messages in:\n%s", name, n, got)
		}
		for _, w := range c.want {
			if !strings.Contains(got, "- "+w+"\n") {
				t.Errorf("%s: without %q in:\n%s", name, w, got)
			}
		}
		if !strings.Contains(got, "Error, exit 137, signal 9") {
			t.Errorf("%s: without the signal:\n%s", name, got)
		}
	}
}

func TestShortTexts(t *testing.T) {
	for in, want := range map[string]string{"1234567890": "1234567890", "12345678901": "1234 … 678901"} {
		if got := clipMiddle(in, 10); got != want {
			t.Errorf("clipMiddle(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"a": "`a`", "a`b": "``a`b``", "`a": "`` `a ``", "a`": "`` a` ``", "a``b": "```a``b```", "": "``"} {
		if got := inlineCode(in); got != want {
			t.Errorf("inlineCode(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{
		"sha256:0123456789ab":              "sha256:0123456789ab",
		"sha256:0123456789abc":             "sha256:0123456789ab",
		"docker.io/x@sha256:0123456789abc": "sha256:0123456789ab",
		"x@sha256:0123456789a":             "x@sha256:0123456789a",
		"docker.io/library/busybox:1.36.1": "docker.io/library/busybox:1.36.1",
	} {
		if got := shortDigest(in); got != want {
			t.Errorf("shortDigest(%q) = %q, want %q", in, got, want)
		}
	}
	for _, c := range [][3]string{
		{"memory", "1Gi", "1.0 Gi"}, {"memory", "1023Mi", "1023 Mi"}, {"memory", "1Mi", "1 Mi"}, {"memory", "1023Ki", "1023Ki"}, {"memory", "0", "0"},
		{"ephemeral-storage", "1536Mi", "1.5 Gi"}, {"memory", "many", "many"}, {"cpu", "2000Mi", "2000Mi"}, {"pods", "110", "110"},
	} {
		if got := readable(c[0], c[1]); got != c[2] {
			t.Errorf("readable(%s, %s) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

// The last free name is used, and with none the half-written package is removed.
func TestWriteWithoutAFreeName(t *testing.T) {
	base := t.TempDir()
	p := evidence.NewPackage("node", "n1", at)
	for i := 1; i < maxCollisions; i++ {
		name := DirName(p)
		if i > 1 {
			name = fmt.Sprintf("%s-%d", name, i)
		}
		if err := os.Mkdir(filepath.Join(base, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	dir, err := Write(base, p, time.UTC)
	if err != nil || filepath.Base(dir) != fmt.Sprintf("%s-%d", DirName(p), maxCollisions) {
		t.Errorf("the last name: %s, %v", dir, err)
	}
	if dir, err = Write(base, p, time.UTC); err == nil || !strings.Contains(err.Error(), "use another --output-dir") {
		t.Errorf("without a free name: %s, %v", dir, err)
	}
	if left, _ := filepath.Glob(filepath.Join(base, TempPrefix+"*")); len(left) != 0 {
		t.Errorf("left over: %v", left)
	}
}

func TestWriteAt(t *testing.T) {
	base := t.TempDir()
	p := evidence.NewPackage("node", "n1", at)
	p.Language = string(i18n.English)
	if err := WriteAt(filepath.Join(base, "example"), p, time.UTC); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, "example", "summary.md")); err != nil {
		t.Error(err)
	}
	if err := WriteAt(filepath.Join(base, "none", "example"), p, time.UTC); err == nil {
		t.Error("written in a folder that does not exist")
	}
	if left, _ := filepath.Glob(filepath.Join(base, TempPrefix+"*")); len(left) != 0 {
		t.Errorf("left over: %v", left)
	}
}

// The kubelet repeats the time that the runtime wrote, which may be the local one of the node.
func TestTimezoneOfTheLogs(t *testing.T) {
	const utc, local = "Lines carry the kubelet timestamp in UTC", "Lines carry the timestamp in the timezone of the node"
	z, offset := "2026-12-14T15:02:01.5Z starting", "2026-12-14T12:02:01.5-03:00 starting"
	for _, c := range []struct {
		log  evidence.Log
		want string
	}{
		{evidence.Log{Excerpt: []string{z}}, utc},
		{evidence.Log{Excerpt: []string{z, "2026-12-14T15:02:02Z since 2026-12-14T12:02:01-03:00 "}}, utc},
		{evidence.Log{Excerpt: []string{offset}}, local},
		{evidence.Log{ErrorLines: []string{"L7: " + offset}, Excerpt: []string{}}, local},
	} {
		c.log.Container = "app"
		got := rendered(&evidence.Package{Logs: []evidence.Log{{Container: "init", SameAsPrevious: true}, c.log}})
		if strings.Contains(got, utc) != (c.want == utc) || strings.Contains(got, local) != (c.want == local) {
			t.Errorf("%+v: want %q in\n%s", c.log, c.want, got)
		}
	}
}

// A namespace has up to 63 characters and a name up to 253, and a file name up to 255
// bytes, with the suffix of a collision and the .tar.gz of the download.
func TestLongTarget(t *testing.T) {
	at := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	ns := strings.Repeat("n", 63)
	for _, target := range []string{ns + "/api-" + strings.Repeat("p", 243) + "x2k4q", strings.Repeat("a", 249) + ".lan"} {
		p := evidence.NewPackage("deploy", target, at)
		base := t.TempDir()
		for range 2 {
			dir, err := Write(base, p, time.UTC)
			if err != nil {
				t.Fatal(err)
			}
			if name := filepath.Base(dir) + ".tar.gz"; !strings.HasPrefix(name, "20261214T150000Z_deploy_"+target[:63]) || len(name) > 255 {
				t.Errorf("%d bytes: %s", len(name), name)
			}
		}
		if name := DirName(p); len(name) != maxDirName || !strings.HasSuffix(name, target[len(target)-20:]) || !strings.Contains(name, "...") {
			t.Errorf("%d bytes: %s", len(name), name)
		}
	}
	// The longest name that fits is not changed.
	fits := strings.Repeat("a", maxDirName-len("20261214T150000Z_node_"))
	if name := DirName(evidence.NewPackage("node", fits, at)); name != "20261214T150000Z_node_"+fits {
		t.Errorf("got %s", name)
	}
}

// A rendered page hides what looks like an HTML tag, and the texts of Kubernetes have <nil>.
func TestTagsStayVisible(t *testing.T) {
	for in, want := range map[string]string{
		"value <nil> and <none>":     `value \<nil> and \<none>`,
		"`kubectl get <pod>` or <b>": "`kubectl get <pod>` or \\<b>",
		"an odd ` and <nil>":         "an odd ` and \\<nil>",
		"1 < 2, a <- b, <1 min":      "1 < 2, a <- b, <1 min",
	} {
		if got := visible(in); got != want {
			t.Errorf("visible(%q) = %q, want %q", in, got, want)
		}
	}
	p := oomPackage(i18n.Printer{})
	p.Events[0].Message = "invalid value <nil>"
	p.KeyFacts = []evidence.Fact{{Text: "message <none>"}}
	p.Gaps, p.Notes = []evidence.Item{{Text: "gap <nil>"}}, []evidence.Item{{Text: "note <nil>"}}
	got := rendered(p)
	for _, want := range []string{`invalid value \<nil>`, `message \<none>`, `gap \<nil>`, `note \<nil>`} {
		if !strings.Contains(got, want) {
			t.Errorf("a tag would be hidden, without %q:\n%s", want, got)
		}
	}
}

func TestLimitsOfThePod(t *testing.T) {
	p := oomPackage(i18n.Printer{})
	const line = "Limits of the pod as a whole: memory=128Mi"
	if strings.Contains(rendered(p), "Limits of the pod as a whole") {
		t.Error("limits of a pod without them")
	}
	p.Pod.Limits = map[string]string{"memory": "128Mi"}
	if got := rendered(p); !strings.Contains(got, line) {
		t.Errorf("without %q:\n%s", line, got)
	}
}

// A line of the log may have megabytes: the summary has its two ends.
func TestVeryLongLogLine(t *testing.T) {
	p := oomPackage(i18n.Printer{})
	p.Logs = []evidence.Log{{Container: "app", Lines: 1, Excerpt: []string{"start " + strings.Repeat("á", 1<<20) + " end"}}}
	if got := rendered(p); len(got) > 50_000 || !strings.Contains(got, "start á") || !strings.Contains(got, "á end") || !strings.Contains(got, "á … á") {
		t.Errorf("%d bytes", len(got))
	}
}
