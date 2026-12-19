package collect

import (
	"context"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"

	"github.com/pcechetto/triagem/internal/evidence"
)

func TestDeploymentFromPod(t *testing.T) {
	cases := map[string]string{
		"api-7c9f8d6b5-x2k4q":          "api",
		"loja-portal-6b8f9c7d4f-bcd2f": "loja-portal",
		"api":                          "",
		"redis-0":                      "", // StatefulSet does not match
		"api-7c9f8d6b5":                "",
		// Kubernetes draws hashes and suffixes without vowels, 0, 1 and 3: these are
		// the pods of a Job, a DaemonSet and a CronJob, not of Deployments.
		"backup-postgres-x2k4q":      "",
		"node-exporter-x2k4q":        "",
		"report-28394120-x7k2p":      "",
		"crashloop-7c6cd645cc-aei01": "",
	}
	for input, want := range cases {
		got, ok := DeploymentFromPod(input)
		if got != want || ok != (want != "") {
			t.Errorf("DeploymentFromPod(%q) = %q, %v; expected %q", input, got, ok, want)
		}
	}
}

func TestCollectResolution(t *testing.T) {
	oldPodEvent := testEvent("ev-antigo", "prod", "Pod", "api-7c9f8d6b5-zzzzz", "uid-antigo", "OOMKilling", "Memory cgroup out of memory", t0)
	objs := append(fixtureDeploy("prod"), oldPodEvent)

	cases := []struct {
		input, pkgKind, resolved string
		gap                      string
	}{
		{"prod/api-7c9f8d6b5-aaaaa", "pod", "Pod prod/api-7c9f8d6b5-aaaaa", ""},
		{"api-7c9f8d6b5-aaaaa", "pod", "Pod prod/api-7c9f8d6b5-aaaaa", ""},
		{"prod/api", "deploy", "Deployment prod/api", ""},
		{"api", "deploy", "Deployment prod/api", ""},
		{"api-7c9f8d6b5-zzzzz", "deploy", "Deployment prod/api (derived from pod api-7c9f8d6b5-zzzzz)", evidence.GapPodGone},
	}
	for _, cs := range cases {
		t.Run(cs.input, func(t *testing.T) {
			c, _ := testCollector(objs...)
			p, err := c.Collect(context.Background(), Request{Input: cs.input, MaxPods: 5})
			if err != nil {
				t.Fatal(err)
			}
			if p.Kind != cs.pkgKind || p.Resolution == nil || p.Resolution.Resolved != cs.resolved {
				t.Fatalf("kind %s, resolution %+v", p.Kind, p.Resolution)
			}
			if p.Resolution.Input != cs.input || len(p.Resolution.Steps) == 0 {
				t.Errorf("resolution without input or steps: %+v", p.Resolution)
			}
			if cs.gap != "" {
				if !p.HasGap(cs.gap) || !p.HasGap(evidence.GapLogsLostWithPod) {
					t.Errorf("gap %q missing: %v", cs.gap, p.Gaps)
				}
				found := false
				for _, e := range p.Events {
					found = found || (e.Object == "Pod/api-7c9f8d6b5-zzzzz" && e.Reason == "OOMKilling")
				}
				if !found {
					t.Error("events of the replaced pod should be looked up by name")
				}
			}
		})
	}
}

func TestCollectErrors(t *testing.T) {
	both := append(fixtureDeploy("prod"), fixtureDeploy("hml")[0]) // deployment api also in hml
	cases := []struct {
		name    string
		objs    []runtime.Object
		req     Request
		wantErr string
	}{
		{"ambiguous", both, Request{Input: "api"}, "more than one namespace"},
		{"nonexistent", fixtureDeploy("prod"), Request{Input: "nada"}, "not found"},
		{"conflict", fixtureDeploy("prod"), Request{Input: "prod/api", Namespace: "hml"}, "conflicting namespace"},
		{"deploy-type-with-pod", fixtureDeploy("prod"), Request{Input: "prod/api-7c9f8d6b5-aaaaa", Kind: KindDeploy}, "not found"},
		{"invalid-type", nil, Request{Input: "x", Kind: "statefulset"}, "invalid type"},
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			c, _ := testCollector(cs.objs...)
			_, err := c.Collect(context.Background(), cs.req)
			if err == nil || !strings.Contains(err.Error(), cs.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", cs.wantErr, err)
			}
		})
	}

	// With --namespace the ambiguity is resolved.
	c, _ := testCollector(both...)
	p, err := c.Collect(context.Background(), Request{Input: "api", Namespace: "hml"})
	if err != nil || p.Deployment.Namespace != "hml" {
		t.Fatalf("--namespace should resolve the ambiguity: %v", err)
	}
}

func TestCollectContextNamespace(t *testing.T) {
	both := append(fixtureDeploy("prod"), fixtureDeploy("hml")[0]) // deployment api also in hml
	cases := []struct {
		name    string
		req     Request
		wantNS  string
		step    string // expected excerpt in the resolution steps
		notStep string // excerpt that must not appear
	}{
		{"context-resolves", Request{Input: "api", ContextNamespace: "hml"}, "hml", "namespace hml from the context", "searching all"},
		{"context-breaks-ambiguity", Request{Input: "api", ContextNamespace: "prod"}, "prod", "namespace prod from the context", "searching all"},
		{"target-wins", Request{Input: "prod/api", ContextNamespace: "hml"}, "prod", "Deployment prod/api exists", "from the context"},
		{"flag-wins", Request{Input: "api", Namespace: "prod", ContextNamespace: "hml"}, "prod", "Deployment prod/api exists", "from the context"},
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			c, _ := testCollector(both...)
			p, err := c.Collect(context.Background(), cs.req)
			if err != nil {
				t.Fatal(err)
			}
			steps := strings.Join(p.Resolution.Steps, "; ")
			if p.Deployment.Namespace != cs.wantNS || !strings.Contains(steps, cs.step) || strings.Contains(steps, cs.notStep) {
				t.Fatalf("namespace %s, steps %q", p.Deployment.Namespace, steps)
			}
		})
	}

	// Target outside the context namespace: searches all and records it.
	c, _ := testCollector(fixtureDeploy("prod")...)
	p, err := c.Collect(context.Background(), Request{Input: "api-7c9f8d6b5-aaaaa", Kind: KindPod, ContextNamespace: "default"})
	if err != nil {
		t.Fatal(err)
	}
	steps := strings.Join(p.Resolution.Steps, "; ")
	if p.Resolution.Resolved != "Pod prod/api-7c9f8d6b5-aaaaa" ||
		!strings.Contains(steps, "not found in namespace default from the context") ||
		!strings.Contains(steps, "namespace prod found by searching") {
		t.Fatalf("resolution %q, steps %q", p.Resolution.Resolved, steps)
	}

	// Replaced pod requested as a pod: falls back to the derived deployment, also via the context.
	c, _ = testCollector(fixtureDeploy("prod")...)
	p, err = c.Collect(context.Background(), Request{Input: "api-7c9f8d6b5-zzzzz", Kind: KindPod, ContextNamespace: "prod"})
	if err != nil || p.Resolution.Resolved != "Deployment prod/api (derived from pod api-7c9f8d6b5-zzzzz)" {
		t.Fatalf("expected derived deployment: %v %+v", err, p)
	}

	// An explicit namespace has no fallback, even with a context.
	c, _ = testCollector(fixtureDeploy("prod")...)
	if _, err := c.Collect(context.Background(), Request{Input: "api", Namespace: "hml", ContextNamespace: "prod"}); err == nil ||
		!strings.Contains(err.Error(), "not found in namespace hml") {
		t.Fatalf("expected an error without fallback, got %v", err)
	}

	// Not found anywhere: the error mentions the context namespace.
	c, _ = testCollector(fixtureDeploy("prod")...)
	if _, err := c.Collect(context.Background(), Request{Input: "nada", ContextNamespace: "loja"}); err == nil ||
		!strings.Contains(err.Error(), "the context points to namespace loja") {
		t.Fatalf("expected the context hint, got %v", err)
	}
}
