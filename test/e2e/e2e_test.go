//go:build e2e

// End-to-end test against the kind cluster. It authenticates as the lab
// ServiceAccount (TRIAGEM_KUBECONFIG, produced by hack/kubeconfig-sa.sh), which
// has no read access of its own, only impersonation: the collection impersonates
// triagem/triagem:leitura (--impersonate), which proves the minimal RBAC of the
// collection and of phase 3. The client-side guard applies in both modes. The
// test checks the evidence that characterizes each scenario in scenarios/.
// Prerequisite: make rbac cenarios kubeconfig-sa (the make e2e target already does it).
package e2e

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

const ns = "triagem-lab"

type scenario struct {
	app   string
	check func(p *evidence.Package) bool
}

var scenarios = []scenario{
	{"oomkill", func(p *evidence.Package) bool {
		for _, c := range p.Pod.Containers {
			if t := c.LastTermination; t != nil && t.Reason == "OOMKilled" && t.ExitCode == 137 {
				return true
			}
		}
		return false
	}},
	{"liveness", func(p *evidence.Package) bool {
		probeOK := false
		for _, c := range p.Pod.Containers {
			for _, pr := range c.Probes {
				probeOK = probeOK || (pr.Type == "liveness" && strings.HasSuffix(pr.Action, "/nao-existe"))
			}
		}
		return probeOK && hasEvent(p, "Unhealthy", "Liveness probe failed")
	}},
	{"readiness", func(p *evidence.Package) bool {
		for _, c := range p.Pod.Conditions {
			if c.Type == "ContainersReady" && c.Status == "False" {
				return p.Pod.Ready == "1/2"
			}
		}
		return false
	}},
	{"imagepull", func(p *evidence.Package) bool {
		for _, c := range p.Pod.Containers {
			if c.State.Reason == "ImagePullBackOff" || c.State.Reason == "ErrImagePull" {
				return true
			}
		}
		return false
	}},
	{"crashloop", func(p *evidence.Package) bool {
		var exit1, line bool
		for _, c := range p.Pod.Containers {
			if t := c.LastTermination; t != nil && t.ExitCode == 1 {
				exit1 = true
			}
		}
		for _, l := range p.Logs {
			if l.Previous && strings.Contains(strings.Join(l.Excerpt, "\n"), "DB_URL ausente") {
				line = true
			}
		}
		return exit1 && line
	}},
	{"pending", func(p *evidence.Package) bool {
		return hasEvent(p, "FailedScheduling", "Insufficient memory")
	}},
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
		t.Skip("defina TRIAGEM_KUBECONFIG com o kubeconfig da ServiceAccount (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	output := t.TempDir()

	for _, c := range scenarios {
		t.Run(c.app, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()

			var last *evidence.Package
			var err error
			for {
				var p *evidence.Package
				p, err = collectByApp(ctx, cs, c.app)
				if err == nil {
					last = p
					if c.check(p) {
						break
					}
				}
				select {
				case <-ctx.Done():
					t.Fatalf("evidência de %s não apareceu a tempo; último pacote: %+v, erro: %v", c.app, last, err)
				case <-time.After(10 * time.Second):
				}
			}

			dir, err := report.Write(output, last, loc)
			if err != nil {
				t.Fatal(err)
			}
			checkNoLeak(t, dir)
			t.Logf("pacote de %s: %s (%d lacunas)", c.app, dir, len(last.Gaps))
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
		for _, forbidden := range []string{"valor-que-nao-pode-vazar", "senha-falsa-123", "tokenfalso1234567890"} {
			if strings.Contains(string(data), forbidden) {
				t.Errorf("credencial %q vazou em %s", forbidden, path)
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
		t.Skip("defina TRIAGEM_KUBECONFIG com o kubeconfig da ServiceAccount (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = collect.New(cs).Collect(context.Background(), collect.Request{Input: ns + "/crashloop", MaxPods: 1})
	if err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("sem impersonation a SA não deveria ler; erro: %v", err)
	}
}

// TestCollect covers the four forms in which the target arrives from the Zabbix alert.
func TestCollect(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("defina TRIAGEM_KUBECONFIG com o kubeconfig da ServiceAccount (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: "app=crashloop"})
	if err != nil || len(pods.Items) == 0 {
		t.Fatalf("pod do cenário crashloop não encontrado: %v", err)
	}
	podCrash := pods.Items[0].Name

	cases := []struct {
		input, kind, resolved string
	}{
		{"crashloop", "deploy", "Deployment " + ns + "/crashloop"},
		{ns + "/oomkill", "deploy", "Deployment " + ns + "/oomkill"},
		{podCrash, "pod", "Pod " + ns + "/" + podCrash},
		{"crashloop-aaaaaaaaaa-zzzzz", "deploy", "Deployment " + ns + "/crashloop (derived from pod crashloop-aaaaaaaaaa-zzzzz)"},
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			p, err := collect.New(cs).Collect(ctx, collect.Request{Input: c.input, MaxPods: 5})
			if err != nil {
				t.Fatal(err)
			}
			if p.Kind != c.kind || p.Resolution.Resolved != c.resolved {
				t.Fatalf("tipo %s, resolvido %q", p.Kind, p.Resolution.Resolved)
			}
			if p.Kind == "deploy" && len(p.Subpackages) == 0 {
				t.Error("deployment com pods problemáticos deveria ter subpacotes")
			}
			dir, err := report.Write(t.TempDir(), p, loc)
			if err != nil {
				t.Fatal(err)
			}
			checkNoLeak(t, dir)
		})
	}
}
