package report

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/pcechetto/triagem/internal/diagnose"
	"github.com/pcechetto/triagem/internal/evidence"
)

// Terminal is the short version of summary.md that the CLI prints after a collection: what
// was observed and the hypotheses, without their evidence and next steps. When no rule
// matched, the key facts take their place, as that does not mean that all is well.
func Terminal(p *evidence.Package, loc *time.Location) string {
	m := newMD(p, loc)
	list := func(title string, lines []string) {
		m.f("%s\n", title)
		for _, line := range lines {
			m.f("- %s\n", terminalLine(line))
		}
	}

	observed := m.observed(p)
	for i := range observed {
		observed[i] = strings.ReplaceAll(observed[i], `\<`, "<") // see visible
	}
	list(m.msg.T("What was observed")+":", observed)
	m.f("\n")

	if len(p.Findings) > 0 {
		hypotheses := m.hypotheses(p)
		lines := make([]string, len(hypotheses))
		for i, h := range hypotheses {
			lines[i] = h.Code + ": " + sentence(h.Text)
		}
		list(m.msg.T("Hypotheses (fixed rules, not a confirmed root cause):"), lines)
		return m.b.String()
	}
	m.f("%s\n", m.msg.T("No rule matched the collected data."))
	if len(p.KeyFacts) > 0 {
		lines := make([]string, len(p.KeyFacts))
		for i, f := range p.KeyFacts {
			lines[i] = m.fact(f)
		}
		list(m.msg.T("Key facts")+":", lines)
	}
	return m.b.String()
}

// fact is the text of a key fact, with its time when it has one.
func (m *md) fact(f evidence.Fact) string {
	if f.At == nil {
		return f.Text
	}
	return fmt.Sprintf("%s: %s", m.fmtTime(f.At), f.Text)
}

// terminalLine takes out of a line the code marks of Markdown and what a terminal would obey
// instead of showing. The texts quote logs and events, and whoever writes a log must not move
// the cursor, change the title of the window or hide a line of the person who collects.
func terminalLine(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '`', unicode.Is(unicode.Bidi_Control, r):
			return -1
		case unicode.IsControl(r):
			return ' '
		}
		return r
	}, diagnose.WithoutColors(s))
	return strings.Join(strings.Fields(s), " ")
}
