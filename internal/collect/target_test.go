package collect

import (
	"context"
	"reflect"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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

// kubectl's <type>/<name> form, as an analyst copies it from the terminal
// (exploratory lab of 2026-12-20, situations B7 and A11).
func TestCollectKubectlForm(t *testing.T) {
	objs := append(fixtureDeploy("prod"), testNode("worker-1"))
	cases := []struct {
		req               Request
		pkgKind, resolved string
	}{
		{Request{Input: "pod/api-7c9f8d6b5-aaaaa", Namespace: "prod"}, "pod", "Pod prod/api-7c9f8d6b5-aaaaa"},
		{Request{Input: "po/api-7c9f8d6b5-aaaaa"}, "pod", "Pod prod/api-7c9f8d6b5-aaaaa"},
		{Request{Input: "pods/api-7c9f8d6b5-aaaaa", Kind: KindPod}, "pod", "Pod prod/api-7c9f8d6b5-aaaaa"},
		{Request{Input: "deploy/api", Namespace: "prod"}, "deploy", "Deployment prod/api"},
		{Request{Input: "deployment/api", ContextNamespace: "prod"}, "deploy", "Deployment prod/api"},
		{Request{Input: "deployments/api"}, "deploy", "Deployment prod/api"},
		{Request{Input: "deployment.apps/api", Namespace: "prod", Kind: KindDeploy}, "deploy", "Deployment prod/api"},
		{Request{Input: "Deployment/api"}, "deploy", "Deployment prod/api"},
		{Request{Input: "node/worker-1", Namespace: "prod"}, "node", "Node worker-1"},
		{Request{Input: "no/worker-1"}, "node", "Node worker-1"},
	}
	for _, cs := range cases {
		t.Run(cs.req.Input, func(t *testing.T) {
			c, _ := testCollector(objs...)
			p, err := c.Collect(context.Background(), cs.req)
			if err != nil {
				t.Fatal(err)
			}
			if p.Kind != cs.pkgKind || p.Resolution == nil || p.Resolution.Resolved != cs.resolved || p.Resolution.Input != cs.req.Input {
				t.Fatalf("kind %s, resolution %+v", p.Kind, p.Resolution)
			}
			if !strings.Contains(strings.Join(p.Resolution.Steps, "; "), "read as kubectl's <type>/<name>") {
				t.Errorf("the kubectl form is not recorded: %v", p.Resolution.Steps)
			}
		})
	}

	// The type in the target restricts the lookup, and must agree with the command.
	errs := []struct {
		name    string
		req     Request
		wantErr string
	}{
		{"pod type, only a deployment", Request{Input: "pod/api", Namespace: "prod"}, "not found"},
		{"deployment type, only a pod", Request{Input: "deploy/api-7c9f8d6b5-aaaaa", Namespace: "prod"}, "not found"},
		{"triagem pod deploy/x", Request{Input: "deploy/api", Kind: KindPod}, `conflicting type: the target "deploy/api" is not a pod`},
		{"triagem deploy node/x", Request{Input: "node/worker-1", Kind: KindDeploy}, `conflicting type: the target "node/worker-1" is not a deployment`},
		{"missing node", Request{Input: "node/worker-9"}, "not found"},
	}
	for _, cs := range errs {
		t.Run(cs.name, func(t *testing.T) {
			c, _ := testCollector(objs...)
			_, err := c.Collect(context.Background(), cs.req)
			if err == nil || !strings.Contains(err.Error(), cs.wantErr) {
				t.Fatalf("expected an error containing %q, got %v", cs.wantErr, err)
			}
		})
	}
}

// A target that exists neither as a pod nor as a Deployment says what triagem
// collects; one written like kubectl's statefulset/db names the kind (situation B3).
func TestTargetHint(t *testing.T) {
	cases := []struct {
		req  Request
		want string
	}{
		{Request{Input: "db"}, "for a StatefulSet, DaemonSet, Job or CronJob, pass the name of one of its pods"},
		{Request{Input: "prod/db"}, "for a StatefulSet, DaemonSet, Job or CronJob"},
		{Request{Input: "db", ContextNamespace: "prod"}, "for a StatefulSet, DaemonSet, Job or CronJob"},
		{Request{Input: "statefulset/db"}, `"statefulset/db" was read as <namespace>/<name>; triagem collects pods, Deployments and nodes, not a StatefulSet`},
		{Request{Input: "sts/db"}, "not a StatefulSet"},
		{Request{Input: "jobs.batch/migrate"}, "not a Job"},
		{Request{Input: "cj/report"}, "not a CronJob"},
		{Request{Input: "ds/agent"}, "not a DaemonSet"},
		{Request{Input: "sts/db", Namespace: "prod"}, "not a StatefulSet"},
	}
	for _, cs := range cases {
		t.Run(cs.req.Input, func(t *testing.T) {
			c, _ := testCollector(fixtureDeploy("prod")...)
			_, err := c.Collect(context.Background(), cs.req)
			if hint := TargetHint(err, c.Msg); !strings.Contains(hint, cs.want) {
				t.Fatalf("error %v, hint %q; want %q", err, hint, cs.want)
			}
		})
	}
	// Other errors carry no such hint.
	c, _ := testCollector(append(fixtureDeploy("prod"), fixtureDeploy("hml")[0])...)
	if _, err := c.Collect(context.Background(), Request{Input: "api"}); err == nil || TargetHint(err, c.Msg) != "" {
		t.Errorf("ambiguity should not get the not-found hint: %v", err)
	}
	if _, err := c.Collect(context.Background(), Request{Input: "prod/api", Namespace: "hml"}); err == nil || TargetHint(err, c.Msg) != "" {
		t.Errorf("a plain namespace conflict should not get a hint: %v", err)
	}
}

// A pod and a Deployment with the same name: the pod comes first, as before,
// and the package says the Deployment was left out (lab situation B5).
func TestCollectSameNamePodAndDeployment(t *testing.T) {
	objs := append(fixtureDeploy("prod"), &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "prod", UID: "bare-pod"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "api:2"}}},
		Status:     corev1.PodStatus{Phase: corev1.PodRunning},
	})
	cases := []struct {
		req          Request
		kind         string
		notCollected []string
	}{
		{Request{Input: "prod/api"}, "pod", []string{"Deployment prod/api"}},
		{Request{Input: "api"}, "pod", []string{"Deployment prod/api"}},
		{Request{Input: "prod/api", Kind: KindPod}, "pod", nil},
		{Request{Input: "prod/api", Kind: KindDeploy}, "deploy", nil},
		{Request{Input: "deploy/api"}, "deploy", nil},
		{Request{Input: "prod/api-7c9f8d6b5-aaaaa"}, "pod", nil},
	}
	for _, cs := range cases {
		t.Run(cs.req.Input+"/"+cs.req.Kind, func(t *testing.T) {
			c, _ := testCollector(objs...)
			p, err := c.Collect(context.Background(), cs.req)
			if err != nil {
				t.Fatal(err)
			}
			if p.Kind != cs.kind || !reflect.DeepEqual(p.Resolution.NotCollected, cs.notCollected) {
				t.Fatalf("kind %s, notCollected %v; want %s, %v", p.Kind, p.Resolution.NotCollected, cs.kind, cs.notCollected)
			}
			mentions := strings.Contains(strings.Join(p.Resolution.Steps, "; "), "Deployment prod/api also exists and was not collected")
			if mentions != (cs.notCollected != nil) {
				t.Errorf("steps %v", p.Resolution.Steps)
			}
		})
	}
}
