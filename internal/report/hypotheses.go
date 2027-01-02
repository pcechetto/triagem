package report

import (
	"strings"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// Hypothesis is a finding as the texts and the page of the Rancher extension show it. Pods has
// the collected pods that share it, when they are more than one: the evidence and the next steps
// are the ones of the first, and Note says so.
type Hypothesis struct {
	evidence.Finding
	Pods []string `json:"pods,omitempty"`
	Note string   `json:"note,omitempty"`
}

// Hypotheses are the ones of summary.md, for the page to show the same.
func Hypotheses(p *evidence.Package) []Hypothesis {
	return (&md{msg: i18n.New(i18n.Lang(p.Language))}).hypotheses(p)
}

// hypotheses joins the ones that say the same about many pods of a Deployment, which are most
// of the time copies of one problem. evidence.json keeps one for each pod. A difference in the
// text, such as another line of error, keeps them apart.
func (m *md) hypotheses(p *evidence.Package) []Hypothesis {
	type own struct{ pod, text string }
	key := func(parts ...string) string { return strings.Join(parts, "\x00") }
	ofPod := map[string]own{} // by the text that the collection gives it in the Deployment
	for _, sp := range p.Subpackages {
		if sp.Package.Pod == nil {
			continue
		}
		name := sp.Package.Pod.Name
		for _, f := range sp.Package.Findings {
			ofPod[key(f.Code, f.Object, m.msg.Tf("pod %s: %s", name, f.Text))] = own{name, f.Text}
		}
	}

	out := []Hypothesis{}
	same := map[string]int{} // where in out is the first that says it
	for _, f := range p.Findings {
		o, ok := ofPod[key(f.Code, f.Object, f.Text)]
		if !ok { // of the Deployment, or of a node, which already comes once
			out = append(out, Hypothesis{Finding: f})
			continue
		}
		k := key(f.Code, f.Container, o.text)
		i, ok := same[k]
		if !ok {
			same[k] = len(out)
			out = append(out, Hypothesis{Finding: f, Pods: []string{o.pod}})
			continue
		}
		out[i].Pods = append(out[i].Pods, o.pod)
		out[i].Text = m.msg.Tf("pods %s: %s", strings.Join(out[i].Pods, ", "), o.text)
	}
	for i := range out {
		switch len(out[i].Pods) {
		case 0:
		case 1:
			out[i].Pods = nil
		default:
			out[i].Note = m.msg.Tf("The evidence and the next steps below are the ones of pod %s; the other pods have theirs in `pods/<pod>/%s`.", out[i].Pods[0], evidence.SummaryFile)
		}
	}
	return out
}
