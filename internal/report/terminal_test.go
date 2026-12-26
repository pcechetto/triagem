package report

import (
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

func TestTerminal(t *testing.T) {
	p := healthyPackage()
	at := p.CollectedAt
	p.KeyFacts = []evidence.Fact{{Text: "container `app`: exit 1", At: &at}, {Text: "no time"}}

	// Without a hypothesis, the facts say what there is.
	got := Terminal(p, time.UTC)
	for _, want := range []string{
		"What was observed:\n- Phase: Running, on node worker-1\n",
		"- Log of app: 2 line(s) collected",
		"\n\nNo rule matched the collected data.\nKey facts:\n- 2026-12-14 15:00:00: container app: exit 1\n- no time\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("without %q:\n%s", want, got)
		}
	}

	p.Findings = []evidence.Finding{
		{Code: "ContainerCrashing", Text: "pod web-1: it ends", NextSteps: []string{"kubectl logs"}, Evidence: []evidence.Citation{{File: "evidence.json"}}},
		{Code: "NodeNotReady", Text: "node n1 is not ready"},
	}
	got = Terminal(p, time.UTC)
	if want := "\n\nHypotheses (fixed rules, not a confirmed root cause):\n- ContainerCrashing: Pod web-1: it ends.\n- NodeNotReady: Node n1 is not ready.\n"; !strings.HasSuffix(got, want) {
		t.Errorf("want the end %q:\n%s", want, got)
	}
	for _, not := range []string{"kubectl logs", "evidence.json", "Key facts", "No rule matched"} {
		if strings.Contains(got, not) {
			t.Errorf("with %q:\n%s", not, got)
		}
	}

	p.Language = string(i18n.Portuguese)
	if got := Terminal(p, time.UTC); !strings.Contains(got, "O que foi observado:\n") || !strings.Contains(got, "\nHipóteses (regras fixas, não é causa raiz confirmada):\n") {
		t.Errorf("in Portuguese:\n%s", got)
	}
}

// The texts quote logs and events: none of them may command the terminal.
func TestTerminalLine(t *testing.T) {
	for in, want := range map[string]string{
		"error: \x1b[31mno DB\x1b[0m":       "error: no DB",
		"real\rfake":                        "real fake",
		"a\nb\tc":                           "a b c",
		"\x1b]0;title\x07x":                 "]0;title x", // the title of the window
		"\u009b2Jx":                         "2Jx",        // CSI in one character
		"abc\u202egnp.exe":                  "abcgnp.exe",
		"`app` não está pronto: <no value>": "app não está pronto: <no value>",
	} {
		if got := terminalLine(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestTerminalShowsTags(t *testing.T) {
	p := healthyPackage()
	p.Pod.Containers[0].LogNote = "x"
	p.Notes = []evidence.Item{{Code: evidence.NotePodStatusStale, Text: `\<none>`}}
	if got := Terminal(p, time.UTC); !strings.Contains(got, "- <none>\n") {
		t.Errorf("the escape of Markdown is in the terminal:\n%s", got)
	}
}
