package diagnose

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

var (
	en           = i18n.New(i18n.English)
	evidenceTime = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
)

// load reads a package collected in the lab (testdata/<name>, copied from
// examples/en) with its raw logs, as the rules see it at the end of a collection.
func load(t *testing.T, name string) (*evidence.Package, string) {
	t.Helper()
	dir := filepath.Join("testdata", name)
	data, err := os.ReadFile(filepath.Join(dir, evidence.EvidenceFile))
	if err != nil {
		t.Fatal(err)
	}
	var p evidence.Package
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	for _, f := range p.RawFiles {
		if content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f))); err == nil {
			p.Files = append(p.Files, evidence.File{Name: strings.TrimPrefix(f, evidence.RawDir+"/"), Content: content})
		}
	}
	return &p, dir
}

func codes(fs []evidence.Finding) []string {
	out := []string{}
	for _, f := range fs {
		out = append(out, f.Code+"/"+f.Container)
	}
	return out
}

// checkCitations requires evidence and next steps in every hypothesis, and every
// citation to resolve, in the package at dir, to the value it quotes.
func checkCitations(t *testing.T, dir string, fs []evidence.Finding) {
	t.Helper()
	for _, f := range fs {
		if len(f.Evidence) == 0 || len(f.NextSteps) == 0 || f.Text == "" {
			t.Errorf("%s: hypothesis without text, evidence or next steps: %+v", f.Code, f)
		}
		for _, c := range f.Evidence {
			got, err := Resolve(dir, c)
			if err != nil {
				t.Errorf("%s: citation %s %s does not resolve: %v", f.Code, c.File, c.Path, err)
			} else if got != c.Value {
				t.Errorf("%s: citation %s %s quotes %q, the package has %q", f.Code, c.File, c.Path, c.Value, got)
			}
		}
	}
}

func hasCitation(f evidence.Finding, file, value string) bool {
	for _, c := range f.Evidence {
		if c.File == file && strings.Contains(c.Value, value) {
			return true
		}
	}
	return false
}

func hasStep(f evidence.Finding, part string) bool {
	for _, s := range f.NextSteps {
		if strings.Contains(s, part) {
			return true
		}
	}
	return false
}

// Each lab scenario raises exactly its hypothesis, with citations that resolve.
func TestLabScenarios(t *testing.T) {
	cases := []struct {
		name  string
		want  []string
		check func(t *testing.T, f evidence.Finding)
	}{
		{"01-oomkill", []string{"MemoryLimitExceeded/app"}, func(t *testing.T, f evidence.Finding) {
			if !hasCitation(f, "evidence.json", "64Mi") || !strings.Contains(f.Text, "64Mi") {
				t.Errorf("the memory limit is not cited: %+v", f)
			}
		}},
		{"02-liveness", []string{"LivenessProbeFailing/web"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "statuscode: 404") || !strings.Contains(f.Text, "/does-not-exist") {
				t.Errorf("text without the probe failure or the probe: %s", f.Text)
			}
		}},
		{"03-readiness", []string{"ReadinessProbeFailing/sidecar"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "cat /tmp/ready") {
				t.Errorf("text without the probe action: %s", f.Text)
			}
		}},
		{"04-imagepull", []string{"ImagePullFailing/web"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "does not have the image") || !hasStep(f, "docker manifest inspect nginx:no-such-tag-0000") {
				t.Errorf("a missing tag should point to the tag: %+v", f)
			}
			if !hasStep(f, "rollout history deployment/imagepull") {
				t.Errorf("no step to compare with the previous revisions: %v", f.NextSteps)
			}
		}},
		{"05-crashloop", []string{"ContainerCrashing/app"}, func(t *testing.T, f evidence.Finding) {
			if !hasCitation(f, "raw/logs/app.previous.log", "DB_URL variable is missing") {
				t.Errorf("the log error line is not cited: %+v", f.Evidence)
			}
			if !strings.Contains(f.Text, "error: DB_URL variable is missing") || strings.Contains(f.Text, "2026-") {
				t.Errorf("text should quote the error line without the kubelet timestamp: %s", f.Text)
			}
		}},
		{"06-pending", []string{"PodUnschedulable/"}, func(t *testing.T, f evidence.Finding) {
			if !hasCitation(f, "evidence.json", "64Gi") || !strings.Contains(f.Text, "requests more memory") {
				t.Errorf("the memory request is not cited: %+v", f)
			}
			if !hasStep(f, "kubectl describe nodes") || !hasStep(f, "TAINTS") {
				t.Errorf("steps should cover resources and taints: %v", f.NextSteps)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, dir := load(t, c.name)
			fs := Run(p, en)
			if got := codes(fs); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			checkCitations(t, dir, fs)
			c.check(t, fs[0])
		})
	}
}

// Codes, objects and citations do not depend on the language; only the texts do.
func TestLanguageIndependent(t *testing.T) {
	pt := i18n.New(i18n.Portuguese)
	for _, name := range []string{"01-oomkill", "02-liveness", "03-readiness", "04-imagepull", "05-crashloop", "06-pending"} {
		p, _ := load(t, name)
		a, b := Run(p, en), Run(p, pt)
		for i := range a {
			if a[i].Code != b[i].Code || a[i].Object != b[i].Object || !reflect.DeepEqual(a[i].Evidence, b[i].Evidence) {
				t.Errorf("%s: en and pt-BR differ beyond the texts:\n%+v\n%+v", name, a[i], b[i])
			}
			if a[i].Text == b[i].Text {
				t.Errorf("%s: text not translated: %s", name, a[i].Text)
			}
		}
	}
}

func pod(cs ...evidence.Container) *evidence.Package {
	p := evidence.NewPackage("pod", "lab/x", evidenceTime)
	p.Pod = &evidence.Pod{Namespace: "lab", Name: "x", NodeName: "n1", Containers: cs,
		Conditions: []evidence.Condition{{Type: "Ready", Status: "False"}}}
	return p
}

func warning(reason, msg string) evidence.Event {
	return evidence.Event{Object: "Pod/x", Type: "Warning", Reason: reason, Message: msg, Count: 3}
}

func TestRules(t *testing.T) {
	crashLoop := evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}
	cases := []struct {
		name  string
		p     func() *evidence.Package
		want  []string
		check func(t *testing.T, fs []evidence.Finding)
	}{
		{"healthy pod", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running"}})
		}, []string{}, nil},
		{"node package", func() *evidence.Package {
			p := evidence.NewPackage("node", "n1", evidenceTime)
			p.Node = &evidence.Node{Name: "n1"}
			return p
		}, []string{}, nil},
		{"OOM without a limit points to the node", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 2, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}})
		}, []string{"MemoryLimitExceeded/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "no memory limit") || !hasCitation(fs[0], "evidence.json", "n1") || !hasStep(fs[0], "describe node n1") {
				t.Errorf("no-limit variant: %+v", fs[0])
			}
		}},
		{"OOM in the current state, without a restart (Job)", func() *evidence.Package {
			return pod(evidence.Container{Name: "job", State: evidence.State{Type: "terminated",
				Termination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}}, Limits: map[string]string{"memory": "1Gi"}})
		}, []string{"MemoryLimitExceeded/job"}, func(t *testing.T, fs []evidence.Finding) {
			if fs[0].Evidence[0].Path != "/pod/containers/0/state/termination/reason" {
				t.Errorf("path = %s", fs[0].Evidence[0].Path)
			}
		}},
		{"liveness explains the crash loop", func() *evidence.Package {
			p := pod(evidence.Container{Name: "web", RestartCount: 5, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 137},
				Probes:          []evidence.Probe{{Type: "liveness", Action: "httpGet http :8080/health"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: Get \"http://10.0.0.1:8080/health\": context deadline exceeded")}
			return p
		}, []string{"LivenessProbeFailing/web"}, nil},
		{"liveness failing before any restart is not raised yet", func() *evidence.Package {
			p := pod(evidence.Container{Name: "web", State: evidence.State{Type: "running"},
				Probes: []evidence.Probe{{Type: "liveness", Action: "httpGet http :8080/health"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: timeout")}
			return p
		}, []string{}, nil},
		{"readiness passing again", func() *evidence.Package {
			p := pod(evidence.Container{Name: "web", Ready: true, State: evidence.State{Type: "running"},
				Probes: []evidence.Probe{{Type: "readiness", Action: "exec cat /tmp/ready"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Readiness probe failed: no such file")}
			return p
		}, []string{}, nil},
		{"one past crash, running now", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", Ready: true, RestartCount: 1, State: evidence.State{Type: "running"},
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1}})
		}, []string{}, nil},
		{"crash loop with command not found", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "ContainerCannotRun", ExitCode: 127}})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "not found in the image") {
				t.Errorf("text: %s", fs[0].Text)
			}
		}},
		{"crash loop without log points to configuration", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 2},
				Env:             []evidence.EnvRef{{Name: "DB_URL", Source: "secret db/url"}}})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "no error line") || !hasStep(fs[0], "/pod/containers/0/env") {
				t.Errorf("no-log variant: %+v", fs[0])
			}
		}},
		{"registry refuses the pull", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", Image: "registry.example/app:1", State: evidence.State{Type: "waiting", Reason: "ErrImagePull",
				Message: "failed to authorize: 401 Unauthorized"}})
			p.Pod.Owners = []evidence.Owner{{Kind: "ReplicaSet", Name: "app-1"}}
			return p
		}, []string{"ImagePullFailing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !hasStep(fs[0], "imagePullSecrets") || hasStep(fs[0], "rollout history") {
				t.Errorf("auth variant, without a deployment: %v", fs[0].NextSteps)
			}
		}},
		{"registry unreachable", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", Image: "registry.internal/app:1", State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff",
				Message: `dial tcp: lookup registry.internal: no such host`}})
		}, []string{"ImagePullFailing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "could not reach the registry") {
				t.Errorf("network variant: %s", fs[0].Text)
			}
		}},
		{"pending on a PVC, only the event left", func() *evidence.Package {
			p := pod(evidence.Container{Name: "db"})
			p.Pod.NodeName = ""
			p.Events = []evidence.Event{warning("FailedScheduling", "0/3 nodes are available: 3 pod has unbound immediate PersistentVolumeClaims. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.")}
			return p
		}, []string{"PodUnschedulable/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "PersistentVolumeClaim of the pod is not bound") || !hasStep(fs[0], "get pvc") {
				t.Errorf("volume variant: %+v", fs[0])
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := Run(c.p(), en)
			if got := codes(fs); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			for _, f := range fs {
				if len(f.Evidence) == 0 || len(f.NextSteps) == 0 {
					t.Errorf("hypothesis without evidence or next steps: %+v", f)
				}
			}
			if c.check != nil {
				c.check(t, fs)
			}
		})
	}
}

func TestParseScheduler(t *testing.T) {
	cases := map[string][]string{
		"0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.": {"taint", "resource/memory"},
		"0/5 nodes are available: 2 Insufficient cpu, 3 node(s) didn't match Pod's node affinity/selector.":                                                                    {"resource/cpu", "nodeAffinity"},
		"0/2 nodes are available: 1 Too many pods, 1 node(s) were unschedulable.":                                                                                              {"resource/pods", "cordon"},
		"0/4 nodes are available: 4 node(s) didn't match pod anti-affinity rules.":                                                                                             {"podAffinity"},
		"0/1 nodes are available: 1 node(s) had volume node affinity conflict.":                                                                                                {"volume"},
		"0/1 nodes are available: 1 node(s) didn't have free ports for the requested pod ports.":                                                                               {"ports"},
		"0/1 nodes are available: 1 Insufficient nvidia.com/gpu.":                                                                                                              {"resource/nvidia.com/gpu"},
		"no nodes available to schedule pods":                                                                                                                                  nil,
	}
	for m, want := range cases {
		var got []string
		for _, it := range parseScheduler(m) {
			k := it.class
			if it.resource != "" {
				k += "/" + it.resource
			}
			got = append(got, k)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("parseScheduler(%q) = %v, want %v", m, got, want)
		}
	}
}

func TestPointerEscapes(t *testing.T) {
	if got := pointer("pod", "containers", 0, "requests", "nvidia.com/gpu", "a~b"); got != "/pod/containers/0/requests/nvidia.com~1gpu/a~0b" {
		t.Errorf("pointer = %s", got)
	}
	doc := map[string]any{"a/b": map[string]any{"c~d": []any{"x"}}}
	if v, err := walk(doc, "/a~1b/c~0d/0"); err != nil || v != "x" {
		t.Errorf("walk = %v, %v", v, err)
	}
}
