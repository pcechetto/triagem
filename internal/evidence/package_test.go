package evidence

import (
	"testing"
	"time"
)

func TestTimeOfAnEvent(t *testing.T) {
	first := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	last := first.Add(time.Minute)
	for _, c := range []struct {
		e    Event
		want time.Time
	}{{Event{FirstSeen: &first, LastSeen: &last}, last}, {Event{FirstSeen: &first}, first}, {Event{LastSeen: &last}, last}, {Event{}, time.Time{}}} {
		if got := c.e.At(); !got.Equal(c.want) {
			t.Errorf("%+v: %s", c.e, got)
		}
	}
}

func TestLostContact(t *testing.T) {
	node := func(cs ...Condition) *Node { return &Node{Conditions: cs} }
	pressure := Condition{Type: "MemoryPressure", Status: "Unknown"}
	for name, c := range map[string]struct {
		n    *Node
		want bool
	}{
		"no node":              {nil, false},
		"no condition":         {node(), false},
		"without Ready":        {node(pressure), false},
		"unknown":              {node(pressure, Condition{Type: "Ready", Status: "Unknown"}), true},
		"the kubelet reports":  {node(pressure, Condition{Type: "Ready", Status: "False"}), false},
		"ready, other unknown": {node(pressure, Condition{Type: "Ready", Status: "True"}), false},
	} {
		if got := c.n.LostContact(); got != c.want {
			t.Errorf("%s: %t", name, got)
		}
	}
}

func TestHasGap(t *testing.T) {
	p := &Package{}
	if p.HasGap(GapPodGone) {
		t.Error("gap in an empty package")
	}
	p.Gap(GapEventsExpired, "x")
	p.Gap(GapPodGone, "y")
	if !p.HasGap(GapPodGone) || !p.HasGap(GapEventsExpired) || p.HasGap(GapLogUnavailable) {
		t.Errorf("gaps %+v", p.Gaps)
	}
}
