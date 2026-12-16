package collect

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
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

// metricsGap records a single gap per package, even if both pod and node fail.
func metricsGap(run *collectRun, err error) {
	if run.p.HasGap(evidence.GapMetricsUnavailable) {
		return
	}
	cause := run.msg.T("failed to query metrics.k8s.io")
	switch {
	case apierrors.IsForbidden(err):
		cause = run.msg.T("no permission on metrics.k8s.io")
	case apierrors.IsNotFound(err), apierrors.IsServiceUnavailable(err):
		cause = run.msg.T("metrics-server missing or without data")
	}
	run.p.Gap(evidence.GapMetricsUnavailable, run.msg.Tf("real CPU and memory usage unavailable (%s); only configured requests and limits", cause))
}
