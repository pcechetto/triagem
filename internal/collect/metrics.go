package collect

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/evidence"
)

// metrics.k8s.io is an aggregated API served by metrics-server. It does not exist
// in a freshly created kind cluster; in that case the collection goes on and records the gap.

func podMetricsViaAPI(cs kubernetes.Interface) PodMetricsSource {
	return func(ctx context.Context, ns, pod string) (*evidence.PodMetrics, error) {
		raw, err := cs.CoreV1().RESTClient().Get().
			AbsPath("/apis/metrics.k8s.io/v1beta1/namespaces", ns, "pods", pod).DoRaw(ctx)
		if err != nil {
			return nil, err
		}
		var m struct {
			Timestamp  time.Time `json:"timestamp"`
			Window     string    `json:"window"`
			Containers []struct {
				Name  string            `json:"name"`
				Usage map[string]string `json:"usage"`
			} `json:"containers"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("invalid metrics.k8s.io response: %w", err)
		}
		out := &evidence.PodMetrics{Timestamp: m.Timestamp.UTC(), Window: m.Window, Containers: map[string]map[string]string{}}
		for _, ct := range m.Containers {
			out.Containers[ct.Name] = ct.Usage
		}
		return out, nil
	}
}

func nodeMetricsViaAPI(cs kubernetes.Interface) NodeMetricsSource {
	return func(ctx context.Context, node string) (*evidence.NodeMetrics, error) {
		raw, err := cs.CoreV1().RESTClient().Get().
			AbsPath("/apis/metrics.k8s.io/v1beta1/nodes", node).DoRaw(ctx)
		if err != nil {
			return nil, err
		}
		var m struct {
			Timestamp time.Time         `json:"timestamp"`
			Window    string            `json:"window"`
			Usage     map[string]string `json:"usage"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("invalid metrics.k8s.io response: %w", err)
		}
		return &evidence.NodeMetrics{Timestamp: m.Timestamp.UTC(), Window: m.Window, Usage: m.Usage}, nil
	}
}

// metricsServed asks the API server whether metrics.k8s.io is registered; known
// is false when the discovery itself fails.
func (c *Collector) metricsServed(ctx context.Context, rd reads) (served, known bool) {
	groups, err := readOnce(rd, "groups", "", "", func() (*metav1.APIGroupList, error) {
		return c.CS.Discovery().ServerGroupsWithContext(ctx)
	})
	if err != nil {
		return false, false
	}
	for _, g := range groups.Groups {
		if g.Name == "metrics.k8s.io" {
			return true, true
		}
	}
	return false, true
}

// metricsGap records why object (Kind/name) has no real usage. The error alone
// does not tell: without metrics-server, an identity with no permission on
// metrics.k8s.io gets Forbidden, since RBAC comes before the missing API; and
// with it, NotFound only means that there is no sample of that pod or node.
// The same text is recorded once, even if both pod and node fail.
func (c *Collector) metricsGap(ctx context.Context, run *collectRun, object string, err error) {
	served, known := c.metricsServed(ctx, run.reads)
	cause := run.msg.T("failed to query metrics.k8s.io")
	switch {
	case apierrors.IsNotFound(err) && served:
		run.gapOnce(evidence.GapMetricsUnavailable, run.msg.Tf("real CPU and memory usage of %s unavailable: metrics-server has no sample of it (pod not running or just started, or node not reached)", object))
		return
	case known && !served, apierrors.IsNotFound(err), apierrors.IsServiceUnavailable(err):
		cause = run.msg.T("metrics-server missing or without data")
	case apierrors.IsForbidden(err):
		cause = run.msg.T("no permission on metrics.k8s.io")
	}
	run.gapOnce(evidence.GapMetricsUnavailable, run.msg.Tf("real CPU and memory usage unavailable (%s); only configured requests and limits", cause))
}

// gapOnce records a gap unless the same one is already there.
func (e *collectRun) gapOnce(code, text string) {
	for _, g := range e.p.Gaps {
		if g.Code == code && g.Text == text {
			return
		}
	}
	e.p.Gap(code, text)
}
