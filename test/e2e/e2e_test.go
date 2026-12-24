//go:build e2e

// End-to-end test against the kind cluster. It authenticates as the lab
// ServiceAccount (TRIAGEM_KUBECONFIG, produced by hack/kubeconfig-sa.sh), which
// has no read access of its own, only impersonation: the collection impersonates
// triagem/triagem:read (--impersonate), which proves the minimal RBAC of the
// collection and of triagem serve. The client-side guard applies in both modes. The
// test checks the evidence that characterizes each scenario in scenarios/.
// Prerequisite: make rbac scenarios kubeconfig-sa (the make e2e target already does it).
package e2e

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/diagnose"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

const ns = "triagem-lab"

type scenario struct {
	app   string
	check func(p *evidence.Package) bool
	// collect overrides the default (the package of the app's pod).
	collect func(ctx context.Context, cs kubernetes.Interface) (*evidence.Package, error)
}

var scenarios = []scenario{
	{"oomkill", func(p *evidence.Package) bool {
		for _, c := range p.Pod.Containers {
			if t := c.LastTermination; t != nil && t.Reason == "OOMKilled" && t.ExitCode == 137 {
				return true
			}
		}
		return false
	}, nil},
	{"liveness", func(p *evidence.Package) bool {
		probeOK := false
		for _, c := range p.Pod.Containers {
			for _, pr := range c.Probes {
				probeOK = probeOK || (pr.Type == "liveness" && strings.HasSuffix(pr.Action, "/does-not-exist"))
			}
		}
		return probeOK && slices.ContainsFunc(p.Events, func(e evidence.Event) bool {
			return e.Reason == "Unhealthy" && e.Container == "web" && strings.HasPrefix(e.Message, "Liveness probe failed")
		})
	}, nil},
	{"readiness", func(p *evidence.Package) bool {
		for _, c := range p.Pod.Conditions {
			if c.Type == "ContainersReady" && c.Status == "False" {
				return p.Pod.Ready == "1/2"
			}
		}
		return false
	}, nil},
	{"imagepull", func(p *evidence.Package) bool {
		for _, c := range p.Pod.Containers {
			if c.State.Reason == "ImagePullBackOff" || c.State.Reason == "ErrImagePull" {
				return true
			}
		}
		return false
	}, nil},
	{"crashloop", func(p *evidence.Package) bool {
		var exit1, line bool
		for _, c := range p.Pod.Containers {
			if t := c.LastTermination; t != nil && t.ExitCode == 1 {
				exit1 = true
			}
		}
		for _, l := range p.Logs {
			// Right after a crash the previous log may be gone; the current one has the same line.
			if strings.Contains(strings.Join(l.Excerpt, "\n"), "DB_URL variable is missing") {
				line = true
			}
		}
		return exit1 && line
	}, nil},
	{"pending", func(p *evidence.Package) bool {
		return hasEvent(p, "FailedScheduling", "Insufficient memory")
	}, nil},
	{"pvc", func(p *evidence.Package) bool {
		return len(p.Pod.Claims) == 1 && p.Pod.Claims[0].Phase == "Pending" &&
			hasEvent(p, "ProvisioningFailed", `"does-not-exist" not found`)
	}, nil},
	{"pressure", func(p *evidence.Package) bool {
		// Rejected on arrival, or evicted soon after when the kubelet had not yet
		// evaluated the pressure (right after the cluster is created).
		return p.Pod.Reason == "Evicted" &&
			(strings.Contains(p.Pod.Message, "[MemoryPressure]") || strings.Contains(p.Pod.Message, "low on resource: memory"))
	}, nil},
	{"configmap", func(p *evidence.Package) bool {
		return len(p.Pod.Containers) == 1 && p.Pod.Containers[0].State.Reason == "CreateContainerConfigError" &&
			hasEvent(p, "Failed", `configmap "app-settings" not found`)
	}, nil},
	{"initwait", func(p *evidence.Package) bool {
		for _, c := range p.Pod.Containers {
			if c.Init && c.Name == "wait-db" {
				return c.State.Type == "running" && p.Pod.Phase == "Pending"
			}
		}
		return false
	}, nil},
	{"startup", func(p *evidence.Package) bool {
		return len(p.Pod.Containers) == 1 && p.Pod.Containers[0].RestartCount > 0 &&
			hasEvent(p, "Unhealthy", "Startup probe failed") && hasEvent(p, "Killing", "failed startup probe")
	}, nil},
	{"exitszero", func(p *evidence.Package) bool {
		if len(p.Pod.Containers) != 1 {
			return false
		}
		c := p.Pod.Containers[0]
		return c.RestartCount > 0 && c.LastTermination != nil && c.LastTermination.ExitCode == 0
	}, nil},
	{"volume", func(p *evidence.Package) bool {
		return len(p.Pod.Containers) == 1 && p.Pod.Containers[0].State.Reason == "ContainerCreating" &&
			hasEvent(p, "FailedMount", "hostPath type check failed")
	}, nil},
	{"sandbox", func(p *evidence.Package) bool {
		return len(p.Pod.Containers) == 1 && p.Pod.Containers[0].State.Reason == "ContainerCreating" &&
			hasEvent(p, "FailedCreatePodSandBox", "failed to setup network for sandbox")
	}, nil},
	{"noaccount", func(p *evidence.Package) bool {
		return len(p.Subpackages) == 0 && hasEvent(p, "FailedCreate", `serviceaccount "does-not-exist" not found`)
	}, func(ctx context.Context, cs kubernetes.Interface) (*evidence.Package, error) {
		return collect.New(cs).CollectDeployment(ctx, ns, "noaccount", 5)
	}},
	{"noprogram", func(p *evidence.Package) bool {
		if len(p.Pod.Containers) != 1 {
			return false
		}
		t := p.Pod.Containers[0].LastTermination
		return t != nil && t.Reason == "StartError" && t.ExitCode == 128
	}, nil},
	{"migration", func(p *evidence.Package) bool {
		if len(p.Pod.Containers) != 1 || p.Pod.Phase != "Failed" {
			return false
		}
		t := p.Pod.Containers[0].State.Termination
		return t != nil && t.ExitCode == 3 && slices.ContainsFunc(p.Pod.Owners, func(o evidence.Owner) bool { return o.Kind == "Job" && o.Name == "migration" })
	}, nil},
	{"node-pressure", func(p *evidence.Package) bool {
		for _, c := range p.Node.Conditions {
			if c.Type == "MemoryPressure" && c.Status == "True" {
				return true
			}
		}
		return false
	}, func(ctx context.Context, cs kubernetes.Interface) (*evidence.Package, error) {
		return collect.New(cs).CollectNode(ctx, pressureNode)
	}},
}

// pressureNode is the kind worker whose kubelet always reports MemoryPressure (hack/kind.yaml).
const pressureNode = "triagem-worker3"

// wantFinding is the only hypothesis each scenario must raise.
var wantFinding = map[string]string{
	"oomkill":   evidence.FindingMemoryLimitExceeded,
	"liveness":  evidence.FindingLivenessProbeFailing,
	"readiness": evidence.FindingReadinessProbeFailing,
	"imagepull": evidence.FindingImagePullFailing,
	"crashloop": evidence.FindingContainerCrashing,
	"pending":   evidence.FindingPodUnschedulable,
	"pvc":       evidence.FindingVolumeClaimNotBound,
	"pressure":  evidence.FindingPodEvicted,
	"configmap": evidence.FindingConfigMapOrSecretMissing,
	"initwait":  evidence.FindingInitContainerNotFinishing,
	"startup":   evidence.FindingStartupProbeFailing,
	"exitszero": evidence.FindingContainerCompletesInLoop,
	"volume":    evidence.FindingVolumeNotMounting,
	"sandbox":   evidence.FindingPodSandboxFailing,
	"noaccount": evidence.FindingPodCreationFailing,
	"noprogram": evidence.FindingContainerNotStarting,
	"migration": evidence.FindingContainerExitedWithError,
	// The node package: the pod packages of the pressure scenario cite the
	// condition in PodEvicted instead.
	"node-pressure": evidence.FindingNodeUnderPressure,
}

func findingCodes(p *evidence.Package) []string {
	var cs []string
	for _, f := range p.Findings {
		cs = append(cs, f.Code)
	}
	return cs
}

// checkCitations requires every citation to resolve, in the package written
// at dir, to the value it quotes.
func checkCitations(t *testing.T, dir string, p *evidence.Package) {
	t.Helper()
	for _, f := range p.Findings {
		for _, ci := range f.Evidence {
			if got, err := diagnose.Resolve(dir, ci); err != nil || got != ci.Value {
				t.Errorf("%s: citation %s %s = %q, %v; want %q", f.Code, ci.File, ci.Path, got, err, ci.Value)
			}
		}
	}
}

func hasEvent(p *evidence.Package, reason, excerpt string) bool {
	for _, e := range p.Events {
		if e.Reason == reason && strings.Contains(e.Message, excerpt) {
			return true
		}
	}
	return false
}

func TestScenarios(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("set TRIAGEM_KUBECONFIG to the ServiceAccount kubeconfig (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	output := t.TempDir()

	// The scenarios that need the pressure node of kind do not exist in another cluster.
	skip := strings.Split(os.Getenv("TRIAGEM_SKIP_SCENARIOS"), ",")
	for _, c := range scenarios {
		t.Run(c.app, func(t *testing.T) {
			if slices.Contains(skip, c.app) {
				t.Skip("in TRIAGEM_SKIP_SCENARIOS")
			}
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()

			var last *evidence.Package
			var err error
			for {
				var p *evidence.Package
				if c.collect != nil {
					p, err = c.collect(ctx, cs)
				} else {
					p, err = collectByApp(ctx, cs, c.app)
				}
				if err == nil {
					last = p
					// The hypothesis may lag the evidence (liveness needs a restart).
					if cs := findingCodes(p); c.check(p) && len(cs) == 1 && cs[0] == wantFinding[c.app] {
						break
					}
				}
				select {
				case <-ctx.Done():
					t.Fatalf("evidence of %s did not show up in time; last package: %+v, error: %v", c.app, last, err)
				case <-time.After(10 * time.Second):
				}
			}

			dir, err := report.Write(output, last, loc)
			if err != nil {
				t.Fatal(err)
			}
			checkNoLeak(t, dir)
			checkCitations(t, dir, last)
			t.Logf("package of %s: %s (%d gaps)", c.app, dir, len(last.Gaps))
		})
	}
}

func collectByApp(ctx context.Context, cs kubernetes.Interface, app string) (*evidence.Package, error) {
	pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: "app=" + app})
	if err != nil {
		return nil, err
	}
	if len(pods.Items) == 0 {
		return nil, os.ErrNotExist
	}
	return collect.New(cs).CollectPod(ctx, ns, pods.Items[0].Name)
}

func checkNoLeak(t *testing.T, dir string) {
	t.Helper()
	filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, _ := os.ReadFile(path)
		for _, forbidden := range []string{"value-that-must-not-leak", "fake-password-123", "faketoken1234567890"} {
			if strings.Contains(string(data), forbidden) {
				t.Errorf("credential %q leaked in %s", forbidden, path)
			}
		}
		return nil
	})
}

// TestNoImpersonationCannotRead proves that reading comes from the impersonated
// identity: the same credential, without impersonation, reads nothing.
func TestNoImpersonationCannotRead(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("set TRIAGEM_KUBECONFIG to the ServiceAccount kubeconfig (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = collect.New(cs).Collect(context.Background(), collect.Request{Input: ns + "/crashloop", MaxPods: 1})
	if err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("without impersonation the SA should not read; error: %v", err)
	}
}

// TestCollect covers the four forms in which the target arrives from an alert.
func TestCollect(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("set TRIAGEM_KUBECONFIG to the ServiceAccount kubeconfig (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: "app=crashloop"})
	if err != nil || len(pods.Items) == 0 {
		t.Fatalf("crashloop scenario pod not found: %v", err)
	}
	podCrash := pods.Items[0].Name

	cases := []struct {
		input, kind, resolved string
	}{
		{"crashloop", "deploy", "Deployment " + ns + "/crashloop"},
		{ns + "/oomkill", "deploy", "Deployment " + ns + "/oomkill"},
		{podCrash, "pod", "Pod " + ns + "/" + podCrash},
		{"crashloop-bbbbbbbbbb-zzzzz", "deploy", "Deployment " + ns + "/crashloop (derived from pod crashloop-bbbbbbbbbb-zzzzz)"},
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			p, err := collect.New(cs).Collect(ctx, collect.Request{Input: c.input, MaxPods: 5})
			if err != nil {
				t.Fatal(err)
			}
			if p.Kind != c.kind || p.Resolution.Resolved != c.resolved {
				t.Fatalf("kind %s, resolved %q", p.Kind, p.Resolution.Resolved)
			}
			if p.Kind == "deploy" && len(p.Subpackages) == 0 {
				t.Error("deployment with problematic pods should have subpackages")
			}
			dir, err := report.Write(t.TempDir(), p, loc)
			if err != nil {
				t.Fatal(err)
			}
			checkNoLeak(t, dir)
			checkCitations(t, dir, p)
		})
	}
}

// TestMetrics holds with and without metrics-server (make metrics): with it, the
// running pod and its node have real usage, and a pod that never ran has a gap
// about itself; without it, the gap names metrics-server, not the permission.
func TestMetrics(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("set TRIAGEM_KUBECONFIG to the ServiceAccount kubeconfig (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	groups, err := cs.Discovery().ServerGroups()
	if err != nil {
		t.Fatal(err)
	}
	served := false
	for _, g := range groups.Groups {
		served = served || g.Name == "metrics.k8s.io"
	}
	t.Logf("metrics.k8s.io served: %t", served)
	gap := func(p *evidence.Package) string {
		var texts []string
		for _, g := range p.Gaps {
			if g.Code == evidence.GapMetricsUnavailable {
				texts = append(texts, g.Text)
			}
		}
		return strings.Join(texts, "; ")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	// readiness: the only scenario whose containers keep running.
	var p *evidence.Package
	for {
		if p, err = collectByApp(ctx, cs, "readiness"); err != nil {
			t.Fatal(err)
		}
		if !served || (p.Pod.Metrics != nil && p.Node != nil && p.Node.Metrics != nil) {
			break
		}
		select { // metrics-server needs two scrapes of a new container
		case <-ctx.Done():
			t.Fatalf("no real usage in time; gap: %s", gap(p))
		case <-time.After(5 * time.Second):
		}
	}
	if !served {
		if !strings.Contains(gap(p), "metrics-server missing") {
			t.Errorf("gap without metrics-server: %q", gap(p))
		}
		return
	}
	if gap(p) != "" || len(p.Pod.Metrics.Containers) != 2 || p.Node.Metrics.Usage["memory"] == "" {
		t.Errorf("pod usage %+v, node usage %+v, gap %q", p.Pod.Metrics, p.Node.Metrics, gap(p))
	}
	if p, err = collectByApp(ctx, cs, "pending"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gap(p), "no sample of it") {
		t.Errorf("gap of a pod that never ran: %q", gap(p))
	}
}
