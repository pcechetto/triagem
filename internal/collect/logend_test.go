package collect

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/pcechetto/triagem/internal/evidence"
)

// kubeletLog answers as the kubelet does: it goes back tailLines in the file of the node,
// then writes forward and stops at limitBytes. A line of the app that the runtime split is
// in more than one line of the file; only the last one ends with a line break.
func kubeletLog(file []string, o *corev1.PodLogOptions) []byte {
	file = file[max(0, len(file)-int(*o.TailLines)):]
	out := strings.Join(file, "")
	return []byte(out[:min(len(out), int(*o.LimitBytes))])
}

func logLines(n, size int) []string {
	out := make([]string, n)
	for i := range out {
		line := fmt.Sprintf("2026-12-14T15:02:01.%06dZ line %d ", i, i)
		out[i] = line + strings.Repeat("x", size-len(line)-1) + "\n"
	}
	return out
}

const lastLine = "2026-12-14T15:02:59Z FATAL cannot open the data file\n"

// A log over the byte limit: the package has its end, or says that it does not.
func TestLogOverTheByteLimit(t *testing.T) {
	const part = 16 << 10
	giant := "2026-12-14T15:02:58Z " + strings.Repeat("y", 50_000) + "\n"
	var split []string // lines of 64 KiB, that the runtime wrote in 4 parts
	for i := range 100 {
		split = append(split, fmt.Sprintf("2026-12-14T15:02:01.%06dZ ", i)+strings.Repeat("z", part), strings.Repeat("z", part), strings.Repeat("z", part), strings.Repeat("z", part)+"\n")
	}
	// Short lines, then the long ones: the first answer says nothing about the size of the end.
	uneven := append(logLines(3000, 100), logLines(400, 9000)...)

	for _, tt := range []struct {
		name     string
		file     []string
		limit    int64
		tail     int64
		requests int
		gap      string // code; empty when nothing is missing
		text     string
		last     string // of the package; lastLine when empty
	}{
		{"fits", append(logLines(100, 100), lastLine), 20_000, 500, 1, "", "", ""},
		{"exactly the limit", append(logLines(100, 100), lastLine), int64(10_000 + len(lastLine)), 500, 1, "", "", ""},
		{"one byte over", append(logLines(100, 100), lastLine), int64(10_000 + len(lastLine) - 1), 500, 2, evidence.GapLogStartOmitted, "without its start", ""},
		{"even lines", append(logLines(1000, 100), lastLine), 20_000, 5000, 2, evidence.GapLogStartOmitted, "the last 180", ""},
		{"longer lines at the end", append(uneven, lastLine), 100_000, 5000, 3, evidence.GapLogStartOmitted, "the last 6", ""},
		{"lines that the runtime split", append(split, lastLine), 200_000, 500, 2, evidence.GapLogStartOmitted, "the last 4", ""},
		{"giant line before the last", append(logLines(100, 100), giant, lastLine), 20_000, 500, 3, evidence.GapLogStartOmitted, "the last 1", ""},
		{"giant last line", append(logLines(100, 100), giant), 20_000, 500, 3, evidence.GapLogEndMissing, "its last line alone is larger than the limit", giant[:20_000]},
		{"giant line, one line asked", []string{giant}, 20_000, 1, 1, evidence.GapLogEndMissing, "its last line alone is larger than the limit", giant[:20_000]},
	} {
		for _, previous := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/previous=%t", tt.name, previous), func(t *testing.T) {
				c, _ := testCollector(podOOM(), testNode("worker-1"))
				c.LogByteLimit, c.TailLines, c.ExcerptLines = tt.limit, tt.tail, 2
				requests := 0
				c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
					if o.Previous != previous {
						return nil, nil
					}
					requests++
					return kubeletLog(tt.file, o), nil
				}
				content, gaps := collectLog(t, c)
				if want := cmp.Or(tt.last, lastLine); !strings.HasSuffix(content, want) || int64(len(content)) > tt.limit {
					t.Errorf("%d bytes, end %.80q", len(content), content[max(0, len(content)-80):])
				}
				if requests != tt.requests {
					t.Errorf("%d requests, want %d", requests, tt.requests)
				}
				which := map[bool]string{false: "current log of container app", true: "previous log of container app"}[previous]
				checkLogGap(t, gaps, tt.gap, which, tt.text)
			})
		}
	}
}

// A request for the end that fails does not lose what was read.
func TestLogEndNotRead(t *testing.T) {
	file := append(logLines(1000, 100), lastLine)
	for _, tt := range []struct {
		name   string
		answer func() ([]byte, error)
		text   string
	}{
		{"deadline", func() ([]byte, error) { return nil, context.DeadlineExceeded }, "reading only its end failed: context deadline exceeded"},
		{"rotated", func() ([]byte, error) { return nil, nil }, "reading only its end failed: empty answer"},
		{"removed", func() ([]byte, error) { return []byte("unable to retrieve container logs for containerd://abc"), nil }, "unable to retrieve container logs"},
		{"refused", func() ([]byte, error) { return nil, errors.New("too many requests") }, "failed: too many requests"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := testCollector(podOOM(), testNode("worker-1"))
			c.LogByteLimit, c.TailLines = 10_050, 5000
			requests := 0
			c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
				if o.Previous {
					return nil, nil
				}
				if requests++; requests > 1 {
					return tt.answer()
				}
				return kubeletLog(file, o), nil
			}
			content, gaps := collectLog(t, c)
			// The line that the limit cut in the middle is not there.
			if content != strings.Join(file[:100], "") {
				t.Errorf("%d bytes, end %.80q", len(content), content[max(0, len(content)-80):])
			}
			if requests != 2 {
				t.Errorf("%d requests", requests)
			}
			checkLogGap(t, gaps, evidence.GapLogEndMissing, "current log of container app without its end", tt.text)
		})
	}
}

// The log of a running container grows between the requests: the last answer that fits is
// the one in the package, and there is always an end to the requests.
func TestLogThatGrows(t *testing.T) {
	for _, tt := range []struct {
		name     string
		growth   []string
		requests int
		gap      string
	}{
		{"slow", logLines(5, 100), 2, evidence.GapLogStartOmitted},
		{"longer lines at each request", logLines(5000, 5000), 4, evidence.GapLogStartOmitted},
		{"giant lines at each request", logLines(1, 50_000), 4, evidence.GapLogEndMissing},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := testCollector(podOOM(), testNode("worker-1"))
			c.LogByteLimit, c.TailLines = 10_000, 5000
			file := logLines(1000, 100)
			requests := 0
			c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
				if o.Previous {
					return nil, nil
				}
				requests++
				out := kubeletLog(file, o)
				file = append(file, tt.growth...)
				return out, nil
			}
			content, gaps := collectLog(t, c)
			if content == "" || len(content) > 10_000 || requests != tt.requests {
				t.Errorf("%d bytes in %d requests, want %d requests", len(content), requests, tt.requests)
			}
			checkLogGap(t, gaps, tt.gap, "current log of container app", "")
		})
	}
}

// In a node that lost contact, only the first request has the short wait: the kubelet
// answered it, and a failure of the next one is not taken for silence.
func TestLostNodeLogOverTheByteLimit(t *testing.T) {
	c, _ := testCollector(twoContainers("web", "worker-1"), lostNode("worker-1"))
	c.LogByteLimit, c.TailLines = 10_050, 5000
	file := append(logLines(1000, 100), lastLine)
	requests := map[string]int{}
	c.Logs = func(ctx context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		log := fmt.Sprint(o.Container, o.Previous)
		requests[log]++
		if d, ok := ctx.Deadline(); requests[log] > 1 && ok && time.Until(d) <= lostNodeLogWait {
			t.Errorf("the end of a log asked with the short wait")
		}
		if len(requests) == 1 && requests[log] > 1 {
			return nil, errors.New("connection reset")
		}
		return kubeletLog(file, o), nil
	}
	p, err := c.CollectPod(context.Background(), "lab", "web")
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]int{}
	for _, g := range p.Gaps {
		codes[g.Code]++
	}
	if len(p.Logs) != 3 || codes[evidence.GapLogEndMissing] != 1 || codes[evidence.GapLogStartOmitted] != 2 || codes[evidence.GapLogUnavailable] != 0 {
		t.Errorf("%d logs, gaps %+v", len(p.Logs), p.Gaps)
	}
	if c.silentKubelet("worker-1") {
		t.Error("the kubelet that answered was taken for silent")
	}
}

// collectLog collects the pod of the tests and returns its only log, and the gaps of logs.
func collectLog(t *testing.T, c *Collector) (string, []evidence.Item) {
	t.Helper()
	p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}
	var content []byte
	for _, f := range p.Files {
		if strings.HasPrefix(f.Name, "logs/") {
			content = append(content, f.Content...)
		}
	}
	if len(p.Logs) != 1 || p.Logs[0].Bytes != len(content) || p.Logs[0].Lines != max(1, bytes.Count(content, []byte("\n"))) {
		t.Errorf("logs do not match the file of %d bytes: %d", len(content), len(p.Logs))
	}
	var gaps []evidence.Item
	for _, g := range p.Gaps {
		if strings.HasPrefix(g.Code, "Log") {
			gaps = append(gaps, g)
		}
	}
	return string(content), gaps
}

func checkLogGap(t *testing.T, gaps []evidence.Item, code string, texts ...string) {
	t.Helper()
	if code == "" {
		if len(gaps) != 0 {
			t.Errorf("gaps: %+v", gaps)
		}
		return
	}
	if len(gaps) != 1 || gaps[0].Code != code {
		t.Fatalf("gaps: %+v, want one %s", gaps, code)
	}
	for _, text := range texts {
		if !strings.Contains(gaps[0].Text, text) {
			t.Errorf("the gap has no %q: %s", text, gaps[0].Text)
		}
	}
}
