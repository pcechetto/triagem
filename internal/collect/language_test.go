package collect

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// The language changes only the text fields: the same collection in en and in
// pt-BR gives the same JSON after blanking those fields, and the raw files are equal.
func TestLanguageOnlyChangesText(t *testing.T) {
	rs, d := ownerObjects()
	oom := []runtimeObject{podOOM(), rs, d, testNode("worker-1"),
		testEvent("ev-pod", "lab", "Pod", "oomkill-abc", "pod-uid", "BackOff", "Back-off restarting failed container", t0.Add(3*time.Minute)),
	}
	cases := []struct {
		name string
		objs []runtimeObject
		run  func(*Collector) (*evidence.Package, error)
	}{
		{"pod", oom, func(c *Collector) (*evidence.Package, error) {
			return c.CollectPod(context.Background(), "lab", "oomkill-abc")
		}},
		{"derived-deploy", fixtureDeploy("prod"), func(c *Collector) (*evidence.Package, error) {
			return c.Collect(context.Background(), Request{Input: "api-7c9f8d6b5-zzzzz", MaxPods: 5})
		}},
		{"node", oom, func(c *Collector) (*evidence.Package, error) {
			return c.CollectNode(context.Background(), "worker-1")
		}},
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			collectIn := func(l i18n.Lang) *evidence.Package {
				c, _ := testCollector(cs.objs...)
				c.Msg = i18n.New(l)
				p, err := cs.run(c)
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			en, pt := collectIn(i18n.English), collectIn(i18n.Portuguese)
			if en.Language != "en" || pt.Language != "pt-BR" {
				t.Errorf("language: en=%q pt=%q", en.Language, pt.Language)
			}
			if texts(en) == texts(pt) {
				t.Errorf("the texts should change with the language:\n%s", texts(en))
			}
			ej, pj := neutral(t, en), neutral(t, pt)
			if !bytes.Equal(ej, pj) {
				t.Errorf("the language changed something besides text:\nen: %s\npt: %s", ej, pj)
			}
		})
	}
}

// texts joins the localized fields, to check that the translation reached them.
func texts(p *evidence.Package) string {
	b, _ := json.Marshal([]any{p.KeyFacts, p.Findings, p.Notes, p.Gaps, p.Parameters.Access})
	return string(b)
}

// neutral serializes the package (and its subpackages and raw files) without
// the localized text fields.
func neutral(t *testing.T, p *evidence.Package) []byte {
	t.Helper()
	q := *p
	q.Language = ""
	q.Parameters.Access = ""
	q.KeyFacts = blankFacts(p.KeyFacts)
	q.Findings = blankFindings(p.Findings)
	q.Notes = blankItems(p.Notes)
	q.Gaps = blankItems(p.Gaps)
	if r := p.Resolution; r != nil {
		q.Resolution = &evidence.Resolution{Input: r.Input}
	}
	if p.Pod != nil {
		pod := *p.Pod
		pod.Owners = append([]evidence.Owner(nil), p.Pod.Owners...)
		for i := range pod.Owners {
			pod.Owners[i].Detail = ""
		}
		pod.Containers = append([]evidence.Container(nil), p.Pod.Containers...)
		for i := range pod.Containers {
			pod.Containers[i].LogNote = ""
		}
		q.Pod = &pod
	}
	if p.Deployment != nil {
		d := *p.Deployment
		d.PodSelection = ""
		q.Deployment = &d
	}
	if p.Node != nil {
		n := *p.Node
		n.PodSelection = ""
		q.Node = &n
	}
	var subs [][]byte
	for _, s := range p.Subpackages {
		subs = append(subs, []byte(s.Dir), neutral(t, s.Package))
	}
	b, err := json.Marshal(struct {
		P     evidence.Package
		Files []evidence.File
		Subs  [][]byte
	}{q, p.Files, subs})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func blankFacts(fs []evidence.Fact) []evidence.Fact {
	r := append([]evidence.Fact(nil), fs...)
	for i := range r {
		r[i].Text = ""
	}
	return r
}

// blankFindings keeps code, object, container and citations; text and next steps are localized.
func blankFindings(fs []evidence.Finding) []evidence.Finding {
	r := append([]evidence.Finding(nil), fs...)
	for i := range r {
		r[i].Text, r[i].NextSteps = "", nil
	}
	return r
}

func blankItems(its []evidence.Item) []evidence.Item {
	r := append([]evidence.Item(nil), its...)
	for i := range r {
		r[i].Text = ""
	}
	return r
}
