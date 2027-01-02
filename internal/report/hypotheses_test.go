package report

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// The page reads it as a list, so it is never null.
func TestNoHypotheses(t *testing.T) {
	if got := Hypotheses(evidence.NewPackage("pod", "lab/x", time.Now())); got == nil || len(got) != 0 {
		t.Errorf("got %#v", got)
	}
}

// The same hypothesis of many pods comes once in the texts, with their names. What differs in
// the code, in the container or in the text stays apart, and evidence.json keeps them all.
func TestSameHypothesisOfManyPods(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.English, i18n.Portuguese} {
		msg := i18n.New(lang)
		p := evidence.NewPackage("deploy", "lab/web", time.Now())
		p.Language = string(lang)
		p.Deployment = &evidence.Deployment{Namespace: "lab", Name: "web"}
		p.Findings = []evidence.Finding{
			{Code: "NodeNotReady", Object: "Node/n1", Text: msg.Tf("pods %s: %s", "a, b", "lost")},
			{Code: "PodCreationFailing", Object: "Deployment/web", Text: "quota"},
		}
		pod := func(name string, fs ...evidence.Finding) {
			sp := evidence.NewPackage("pod", "lab/"+name, time.Now())
			sp.Pod = &evidence.Pod{Namespace: "lab", Name: name}
			for _, f := range fs {
				f.Object = "Pod/" + name
				f.NextSteps = []string{"kubectl logs " + name}
				sp.Findings = append(sp.Findings, f)
				f.Text = msg.Tf("pod %s: %s", name, f.Text) // as the collection does
				p.Findings = append(p.Findings, f)
			}
			p.AddSubpackage("pods/"+name, sp)
		}
		crash := evidence.Finding{Code: "ContainerCrashing", Container: "app", Text: "no DB_URL"}
		sidecar, other, probe := crash, crash, crash
		sidecar.Container, other.Text, probe.Code = "proxy", "no license", "ReadinessProbeFailing"
		pod("a", crash, probe)
		pod("b", other)
		pod("c", crash, sidecar)
		pod("d", crash)
		p.AddSubpackage("pods/gone", evidence.NewPackage("pod", "lab/gone", time.Now()))

		got := Terminal(p, time.UTC)
		_, got, _ = strings.Cut(got, "\n\n")
		want := []string{
			"- NodeNotReady: Pods a, b: lost.",
			"- PodCreationFailing: Quota.",
			"- ContainerCrashing: Pods a, c, d: no DB_URL.",
			"- ReadinessProbeFailing: Pod a: no DB_URL.",
			"- ContainerCrashing: Pod b: no license.",
			"- ContainerCrashing: Pod c: no DB_URL.",
		}
		if lines := strings.Split(strings.TrimSpace(got), "\n")[1:]; !slices.Equal(lines, want) {
			t.Errorf("%s: got\n%s\nwant\n%s", lang, strings.Join(lines, "\n"), strings.Join(want, "\n"))
		}

		summary := string(Markdown(p, time.UTC))
		title := "### ContainerCrashing: 3 pods, " + msg.Tf("container %s", "app") + "\n"
		notice := msg.Tf("The evidence and the next steps below are the ones of pod %s; the other pods have theirs in `pods/<pod>/%s`.", "a", "summary.md")
		if strings.Count(summary, title) != 1 || strings.Count(summary, notice) != 1 || strings.Count(summary, "### ") < 6 {
			t.Errorf("%s: want one %q and one %q:\n%s", lang, title, notice, summary)
		}
		// Of c, only the one of its other container; of d, none.
		if strings.Count(summary, "kubectl logs c") != 1 || strings.Contains(summary, "kubectl logs d") {
			t.Errorf("%s: next steps:\n%s", lang, summary)
		}
		// The page of the Rancher extension gets the same ones, in the same order.
		page := Hypotheses(p)
		if len(page) != len(want) || !slices.Equal(page[2].Pods, []string{"a", "c", "d"}) || page[2].Note != notice ||
			page[0].Pods != nil || page[4].Pods != nil || page[4].Note != "" {
			t.Errorf("%s: for the page: %+v", lang, page)
		}
		if len(p.Findings) != 8 || p.Findings[2].Text != msg.Tf("pod %s: %s", "a", "no DB_URL") {
			t.Errorf("%s: the package changed: %+v", lang, p.Findings)
		}
	}
}
