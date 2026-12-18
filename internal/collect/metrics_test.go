package collect

import (
	"context"
	"errors"
	"strings"
	"testing"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The gap must name the real cause: the errors are the ones the lab cluster
// returns without metrics-server, without the RBAC, and for a pod with no sample.
func TestMetricsGap(t *testing.T) {
	res := schema.GroupResource{Group: "metrics.k8s.io", Resource: "pods"}
	forbidden := apierrors.NewForbidden(res, "x", errors.New("RBAC"))
	cases := []struct {
		name      string
		served    bool
		pod, node error
		want      []string // excerpt of each gap, in order
	}{
		{"missing, identity without permission", false, forbidden, forbidden, []string{"metrics-server missing"}},
		{"missing, admin", false, noMetrics, noMetrics, []string{"metrics-server missing"}},
		{"served, without permission", true, forbidden, forbidden, []string{"no permission on metrics.k8s.io"}},
		{"served, not answering", true, apierrors.NewServiceUnavailable("x"), apierrors.NewServiceUnavailable("x"), []string{"missing or without data"}},
		{"pod without a sample, node with one", true, noMetrics, nil, []string{"usage of Pod/oomkill-abc unavailable"}},
		{"neither has a sample", true, noMetrics, noMetrics, []string{"usage of Pod/oomkill-abc unavailable", "usage of Node/worker-1 unavailable"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := testCollector(podOOM(), testNode("worker-1"))
			if tc.served {
				cs := c.CS.(*fake.Clientset)
				cs.Resources = append(cs.Resources, &metav1.APIResourceList{GroupVersion: "metrics.k8s.io/v1beta1"})
			}
			c.PodMetrics = func(context.Context, string, string) (*evidence.PodMetrics, error) { return nil, tc.pod }
			c.NodeMetrics = func(context.Context, string) (*evidence.NodeMetrics, error) {
				if tc.node != nil {
					return nil, tc.node
				}
				return &evidence.NodeMetrics{Usage: map[string]string{"memory": "1Gi"}}, nil
			}
			p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, g := range p.Gaps {
				if g.Code == evidence.GapMetricsUnavailable {
					got = append(got, g.Text)
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("gaps = %q, want %q", got, tc.want)
			}
			for i := range got {
				if !strings.Contains(got[i], tc.want[i]) {
					t.Errorf("gap %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}
