package report

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// factCount finds, in the text of a fact without its pod, the number that differs between
// pods with the same problem: how many restarts, how many times an event came.
var factCount = map[string]*regexp.Regexp{
	evidence.FactContainerAbnormalTermination: regexp.MustCompile(`^(.*; )(\d+)( restart\(s\))$`),
	evidence.FactWarningEvent:                 regexp.MustCompile(`^(\S+ )(\d+)(x; .*)$`),
}

// podsFact is a key fact that one or more pods of a Deployment share.
type podsFact struct {
	first         evidence.Fact
	pods          []string
	before, after string // the text around the count, or the whole text in before
	min, max      int    // of the count; -1 without one
	from, to      *time.Time
}

// keyFacts are the lines of the key facts. The same fact about many pods of a Deployment
// comes once, with their names, and with the range of the times, restarts and occurrences.
// evidence.json keeps one for each pod. Any other difference in the text, such as another
// exit code or message, keeps them apart.
func (m *md) keyFacts(p *evidence.Package) []string {
	var facts []*podsFact
	same := map[string]*podsFact{}
	for _, f := range p.KeyFacts {
		pf := &podsFact{first: f, min: -1, max: -1, from: f.At, to: f.At}
		facts = append(facts, pf)
		pod, text, ok := m.factOfPod(f)
		if !ok || p.Deployment == nil {
			continue
		}
		pf.pods, pf.before = []string{pod}, text
		if re := factCount[f.Code]; re != nil {
			if g := re.FindStringSubmatch(text); g != nil {
				if n, err := strconv.Atoi(g[2]); err == nil {
					pf.before, pf.after, pf.min, pf.max = g[1], g[3], n, n
				}
			}
		}
		k := strings.Join([]string{f.Code, f.Container, f.Reason, pf.before, pf.after, strconv.FormatBool(pf.min < 0)}, "\x00")
		g := same[k]
		if g == nil {
			same[k] = pf
			continue
		}
		facts = facts[:len(facts)-1]
		if !slices.Contains(g.pods, pod) {
			g.pods = append(g.pods, pod)
		}
		g.min, g.max = min(g.min, pf.min), max(g.max, pf.max)
		if f.At != nil && (g.from == nil || f.At.Before(*g.from)) {
			g.from = f.At
		}
		if f.At != nil && (g.to == nil || f.At.After(*g.to)) {
			g.to = f.At
		}
	}

	lines := make([]string, len(facts))
	for i, g := range facts {
		if len(g.pods) < 2 {
			lines[i] = m.fact(g.first)
			continue
		}
		text := g.before
		if g.min >= 0 {
			text += m.span(strconv.Itoa(g.min), strconv.Itoa(g.max)) + g.after
		}
		lines[i] = m.msg.Tf("pods %s: %s", strings.Join(g.pods, ", "), text)
		if g.from != nil {
			lines[i] = m.span(m.fmtTime(g.from), m.fmtTime(g.to)) + ": " + lines[i]
		}
	}
	return lines
}

// factOfPod takes the pod out of the text of a fact that the collection lifted from its package.
func (m *md) factOfPod(f evidence.Fact) (pod, text string, ok bool) {
	pod, ok = strings.CutPrefix(f.Object, "Pod/")
	if !ok {
		return "", "", false
	}
	prefix := m.msg.Tf("pod %s: %s", pod, "")
	if f.Code == evidence.FactWarningEvent {
		prefix = f.Object + ": "
	}
	text, ok = strings.CutPrefix(f.Text, prefix)
	return pod, text, ok
}

// span is a range, or only one value when both ends are the same.
func (m *md) span(from, to string) string {
	if from == to {
		return from
	}
	return m.msg.Tf("%s to %s", from, to)
}
