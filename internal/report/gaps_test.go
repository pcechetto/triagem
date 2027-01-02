package report

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The page of the Rancher extension shows Gaps: what could not be read of a pod must be there
// too, as the gaps of its Deployment may be none.
func TestGapsHaveTheOnesOfThePods(t *testing.T) {
	pod := func(gaps ...string) *evidence.Package {
		p := evidence.NewPackage("pod", "lab/x", time.Now())
		for _, g := range gaps {
			p.Gap(evidence.GapLogUnavailable, g)
		}
		return p
	}
	p := evidence.NewPackage("deploy", "lab/web", time.Now())
	p.AddSubpackage("pods/a", pod("node n1 not read", "no logs <nil>"))
	p.AddSubpackage("pods/b", pod("node n1 not read"))

	want := []string{"pods a, b: node n1 not read", "pod a: no logs <nil>"}
	if got := Gaps(p); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	p.Gap(evidence.GapEventsNotListed, "no events")
	want = append([]string{"no events"}, want...)
	if got := Gaps(p); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	_, section, _ := strings.Cut(string(Markdown(p, time.UTC)), "## Collection gaps\n\n")
	if want := "- no events\n- pods a, b: node n1 not read\n- pod a: no logs \\<nil>\n"; !strings.HasPrefix(section, want) {
		t.Errorf("summary.md has\n%s\nwant\n%s", section, want)
	}
	if got := Gaps(pod()); len(got) != 0 {
		t.Errorf("gaps of a package without any: %q", got)
	}
}
