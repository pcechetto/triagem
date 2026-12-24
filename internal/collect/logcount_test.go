package collect

import (
	"context"
	"fmt"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

// The count takes the whole log: also the end, which errorLines leaves out, and the lines
// over its limit.
func TestErrorLineCount(t *testing.T) {
	var log strings.Builder
	for i := range maxErrorLines + 80 {
		fmt.Fprintf(&log, "2026-12-14T15:00:04Z ERROR number %d\n", i)
	}
	log.WriteString("2026-12-14T15:00:09Z listening\n")
	for _, tt := range []struct {
		log  string
		want int
	}{
		{"2026-12-14T15:00:04Z listening\n2026-12-14T15:00:09Z ERROR database timeout\n", 1},
		{log.String(), maxErrorLines + 80},
		{"2026-12-14T15:00:04Z listening\n", 0},
	} {
		c, _ := testCollector(podOOM(), testNode("worker-1"))
		c.Logs = func(context.Context, string, string, *corev1.PodLogOptions) ([]byte, error) {
			return []byte(tt.log), nil
		}
		p, err := c.CollectPod(t.Context(), "lab", podOOM().Name)
		if err != nil || len(p.Logs) == 0 {
			t.Fatalf("%v, %d logs", err, len(p.Logs))
		}
		for _, l := range p.Logs {
			if l.ErrorLineCount != tt.want {
				t.Errorf("previous %t, same as previous %t: %d error lines, want %d", l.Previous, l.SameAsPrevious, l.ErrorLineCount, tt.want)
			}
		}
	}
}
