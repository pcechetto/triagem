package report

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Whoever reads only the evidence.json of a Deployment sees the gaps of its pods, apart from
// its own; the other packages do not have the field.
func TestJSONHasThePodGaps(t *testing.T) {
	pod := func() *evidence.Package {
		p := evidence.NewPackage("pod", "lab/x", time.Now())
		p.Gap(evidence.GapLogUnavailable, "no logs")
		return p
	}
	p := evidence.NewPackage("deploy", "lab/web", time.Now())
	p.Gap(evidence.GapEventsNotListed, "no events")
	p.AddSubpackage("pods/a", pod())
	p.AddSubpackage("pods/b", pod())

	read := func(p *evidence.Package) map[string]json.RawMessage {
		b, err := JSON(p)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	var gaps []struct {
		Code, Text string
		Pods       []string
	}
	m := read(p)
	if err := json.Unmarshal(m["podGaps"], &gaps); err != nil {
		t.Fatal(err)
	}
	if len(gaps) != 1 || gaps[0].Code != evidence.GapLogUnavailable || gaps[0].Text != "no logs" || len(gaps[0].Pods) != 2 || gaps[0].Pods[1] != "b" {
		t.Errorf("podGaps = %s", m["podGaps"])
	}
	var own []evidence.Item
	if err := json.Unmarshal(m["gaps"], &own); err != nil || len(own) != 1 || own[0].Code != evidence.GapEventsNotListed {
		t.Errorf("gaps = %s, %v", m["gaps"], err)
	}
	if string(m["kind"]) != `"deploy"` {
		t.Errorf("kind = %s: the fields of the package must stay at the top", m["kind"])
	}
	if _, ok := read(pod())["podGaps"]; ok {
		t.Error("podGaps in the package of a pod")
	}
}
