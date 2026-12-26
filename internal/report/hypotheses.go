package report

import (
	"strings"

	"github.com/pcechetto/triagem/internal/evidence"
)

// hypothesis is a finding as the texts show it. pods has the collected pods that share it, when
// they are more than one: the evidence and the next steps are the ones of the first.
type hypothesis struct {
	evidence.Finding
	pods []string
}

// hypotheses joins the ones that say the same about many pods of a Deployment, which are most
// of the time copies of one problem. evidence.json keeps one for each pod. A difference in the
// text, such as another line of error, keeps them apart.
func (m *md) hypotheses(p *evidence.Package) []hypothesis {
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

	var out []hypothesis
	same := map[string]int{} // where in out is the first that says it
	for _, f := range p.Findings {
		o, ok := ofPod[key(f.Code, f.Object, f.Text)]
		if !ok { // of the Deployment, or of a node, which already comes once
			out = append(out, hypothesis{Finding: f})
			continue
		}
		k := key(f.Code, f.Container, o.text)
		i, ok := same[k]
		if !ok {
			same[k] = len(out)
			out = append(out, hypothesis{f, []string{o.pod}})
			continue
		}
		out[i].pods = append(out[i].pods, o.pod)
		out[i].Text = m.msg.Tf("pods %s: %s", strings.Join(out[i].pods, ", "), o.text)
	}
	for i := range out {
		if len(out[i].pods) == 1 {
			out[i].pods = nil
		}
	}
	return out
}
