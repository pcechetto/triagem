package collect

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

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

// The pod is replaced between the resolution of the name and its reading.
func TestCollectPodGoneMeanwhile(t *testing.T) {
	collectGone := func(name string, objs ...runtime.Object) (*evidence.Package, error) {
		c, _ := testCollector(objs...)
		reads := 0
		c.CS.(*fake.Clientset).PrependReactor("get", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
			if a.(k8stesting.GetAction).GetName() != name {
				return false, nil, nil
			}
			if reads++; reads == 1 {
				return false, nil, nil
			}
			return true, nil, apierrors.NewNotFound(schema.GroupResource{Resource: "pods"}, name)
		})
		return c.Collect(context.Background(), Request{Input: "prod/" + name, MaxPods: 5})
	}

	old := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "api-7c9f8d6b5-x2k4q", Namespace: "prod", UID: "p-old"}}
	p, err := collectGone("api-7c9f8d6b5-x2k4q", append(fixtureDeploy("prod"), old)...)
	if err != nil {
		t.Fatal(err)
	}
	if p.Resolution.Resolved != "Deployment prod/api (derived from pod api-7c9f8d6b5-x2k4q)" || !p.HasGap(evidence.GapPodGone) {
		t.Errorf("resolution %+v, gaps %v", p.Resolution, p.Gaps)
	}
	if steps := strings.Join(p.Resolution.Steps, "; "); !strings.Contains(steps, "Pod prod/api-7c9f8d6b5-x2k4q was removed before it was collected") {
		t.Errorf("steps: %s", steps)
	}

	// A Deployment with the name of the pod is now collected, so it is not left out.
	same := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: "prod", UID: "p-api"}}
	p, err = collectGone("api", append(fixtureDeploy("prod"), same)...)
	if err != nil || p.Resolution.Resolved != "Deployment prod/api" || p.Resolution.NotCollected != nil {
		t.Errorf("pod and Deployment with the same name: %v, %+v", err, p)
	}

	// Nothing to derive: the target was not found.
	db := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "db-0", Namespace: "prod", UID: "p-db"}}
	_, err = collectGone("db-0", db)
	if te := (*TargetError)(nil); !errors.As(err, &te) || !te.NotFound || !strings.Contains(err.Error(), "was removed before it was collected") {
		t.Errorf("pod of a StatefulSet: %v", err)
	}
}

// The pods of a CronJob are <cronjob>-<minutes since the epoch>-<suffix>. Without 0, 1
// and 3, the minutes look like the hash of a ReplicaSet.
func TestCollectCronJobPodGone(t *testing.T) {
	const pod = "api-29966784-x2k4q"
	for _, input := range []string{"prod/" + pod, pod} {
		c, _ := testCollector(fixtureDeploy("prod")...)
		_, err := c.Collect(context.Background(), Request{Input: input, MaxPods: 5})
		if te := (*TargetError)(nil); !errors.As(err, &te) || !te.NotFound || !strings.Contains(err.Error(), "ReplicaSet prod/api-29966784 does not exist") {
			t.Errorf("%s: %v", input, err)
		}
	}

	// A hash may have only digits: the ReplicaSet tells.
	rs := &appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: "api-29966784", Namespace: "prod", UID: "rs-digits"}}
	c, _ := testCollector(append(fixtureDeploy("prod"), rs)...)
	p, err := c.Collect(context.Background(), Request{Input: "prod/" + pod, MaxPods: 5})
	if err != nil || p.Resolution.Resolved != "Deployment prod/api (derived from pod "+pod+")" {
		t.Errorf("with the ReplicaSet: %v", err)
	}

	// Not allowed to read it: the error says so, and nothing is guessed.
	c, _ = testCollector(fixtureDeploy("prod")...)
	c.CS.(*fake.Clientset).PrependReactor("get", "replicasets", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "apps", Resource: "replicasets"}, "api-29966784", nil)
	})
	if _, err = c.Collect(context.Background(), Request{Input: "prod/" + pod}); !apierrors.IsForbidden(err) {
		t.Errorf("ReplicaSet forbidden: %v", err)
	}
}

func TestDigitsOwner(t *testing.T) {
	for name, want := range map[string]string{
		"report-29954222-x2k4q": "report-29954222",
		"a-b-29954222-x2k4q":    "a-b-29954222",
		"report-28394120-x7k2p": "", // no hash has 0, 1 or 3
		"api-7c9f8d6b5-x2k4q":   "",
		"api-7c9f8d6b5-29954":   "",
		"api":                   "",
	} {
		if got, ok := DigitsOwner(name); got != want || ok != (want != "") {
			t.Errorf("DigitsOwner(%q) = %q, %v; want %q", name, got, ok, want)
		}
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
		{"no-name", nil, Request{Input: "prod/"}, "empty target"},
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

// A name that is no pod and no Deployment may be the one of a node, as in an
// alert: the hint is the command that collects it (personal lab, v0.10.1).
func TestNodeHint(t *testing.T) {
	// The Deployment api exists in prod and in hml.
	objs := append(fixtureDeploy("prod"), fixtureDeploy("hml")[0])
	const want = "for a node, use: triagem node worker-3"
	cases := []struct {
		name string
		req  Request
		want string
	}{
		{"name only", Request{Input: "worker-3"}, want},
		{"spaces around", Request{Input: " worker-3 ", Namespace: "prod"}, want},
		{"context namespace", Request{Input: "worker-3", ContextNamespace: "prod"}, want},
		{"-n", Request{Input: "worker-3", Namespace: "prod"}, want},
		{"triagem pod", Request{Input: "worker-3", Kind: KindPod}, want},
		{"namespace in the target", Request{Input: "prod/db"}, ""},
		{"another kind", Request{Input: "statefulset/db"}, ""},
		{"kubectl form", Request{Input: "pod/db", Namespace: "prod"}, ""},
		{"ambiguous", Request{Input: "api"}, ""},
		{"namespace conflict", Request{Input: "prod/api", Namespace: "hml"}, ""},
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			c, _ := testCollector(objs...)
			_, err := c.Collect(context.Background(), cs.req)
			if err == nil {
				t.Fatal("expected an error")
			}
			if hint := NodeHint(err, "", c.Msg); hint != cs.want {
				t.Fatalf("error %v, hint %q; want %q", err, hint, cs.want)
			}
		})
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

// Pod names cut by the API server (exploratory lab of 2026-12-20, situation
// B4): the ReplicaSet of a 55-character Deployment has more than 58
// characters, and its pods get 63, without the -<hash>- separator.
const (
	longDeploy = "payments-reconciliation-service-worker-eu-west-primary1"
	longPod    = "payments-reconciliation-service-worker-eu-west-primary1-d9t5qt8" // collected in the lab
)

func TestTruncatedPodBase(t *testing.T) {
	if _, ok := DeploymentFromPod(longPod); ok {
		t.Fatal("the <deployment>-<hash>-<suffix> pattern finds it: this test no longer covers the cut")
	}
	base, ok := TruncatedPodBase(longPod)
	if !ok || base != longPod[:58] {
		t.Fatalf("TruncatedPodBase = %q, %v", base, ok)
	}
	for _, name := range []string{"api-7c9f8d6b5-x2k4q", longPod[:62], longPod[:58] + "aei01", longPod + "b"} {
		if _, ok := TruncatedPodBase(name); ok {
			t.Errorf("%q is not a cut name", name)
		}
	}

	cases := []struct {
		dep, base string
		want      bool
	}{
		{longDeploy, base, true},
		{"payments-reconciliation-service-worker-eu-west-primary", base, false}, // "1-d9" is not a hash
		{"payments-reconciliation-service-worker-eu-west", base, false},
		{"payments", base, false},
		{strings.Repeat("a", 57), strings.Repeat("a", 57) + "-", true}, // 57 characters and the dash fill the 58
		{strings.Repeat("a", 70), strings.Repeat("a", 58), true},       // the Deployment name itself was cut
		{strings.Repeat("a", 70), strings.Repeat("b", 58), false},
	}
	for _, c := range cases {
		if got := ownsTruncated(c.dep, c.base); got != c.want {
			t.Errorf("ownsTruncated(%q, %q) = %v, want %v", c.dep, c.base, got, c.want)
		}
	}
}

func TestCollectTruncatedPodName(t *testing.T) {
	deploy := func(ns, name string) *appsv1.Deployment {
		return &appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, UID: typesUID(ns + "-" + name), CreationTimestamp: metav1.NewTime(t0)},
			Spec:       appsv1.DeploymentSpec{Replicas: ptr(int32(1)), Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "payments"}}},
		}
	}
	// The ReplicaSet of the pod: its name starts with the part that the pod kept.
	rs := &appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: longPod[:58] + "8d6b5", Namespace: "prod"}}
	objs := []runtime.Object{deploy("prod", longDeploy), deploy("prod", "payments-reconciliation-service-worker-eu-west-primary"), rs}
	for _, req := range []Request{{Input: "prod/" + longPod}, {Input: longPod}, {Input: longPod, Kind: KindPod}} {
		t.Run(req.Input+"/"+req.Kind, func(t *testing.T) {
			c, _ := testCollector(objs...)
			p, err := c.Collect(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			want := "Deployment prod/" + longDeploy + " (derived from pod " + longPod + ")"
			if p.Kind != "deploy" || p.Resolution.Resolved != want {
				t.Fatalf("kind %s, resolved %q", p.Kind, p.Resolution.Resolved)
			}
			if !p.HasGap(evidence.GapPodGone) || !p.HasGap(evidence.GapLogsLostWithPod) {
				t.Errorf("gaps: %v", p.Gaps)
			}
			if !strings.Contains(strings.Join(p.Resolution.Steps, "; "), "the name has 63 characters") {
				t.Errorf("steps: %v", p.Resolution.Steps)
			}
		})
	}

	// --type deploy asks for a Deployment with that name: nothing is derived.
	c, _ := testCollector(objs...)
	if _, err := c.Collect(context.Background(), Request{Input: "prod/" + longPod, Kind: KindDeploy}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("--type deploy: %v", err)
	}

	// No Deployment matches the part kept.
	c, _ = testCollector(deploy("prod", "payments"))
	_, err := c.Collect(context.Background(), Request{Input: "prod/" + longPod})
	if err == nil || !strings.Contains(err.Error(), "no Deployment in prod matches the part kept") {
		t.Errorf("no match: %v", err)
	}

	// Two Deployments that keep the same 58 characters.
	long := strings.Repeat("a", 60)
	c, _ = testCollector(deploy("prod", long+"-x"), deploy("prod", long+"-y"))
	_, err = c.Collect(context.Background(), Request{Input: "prod/" + strings.Repeat("a", 58) + "bcdfg"})
	if err == nil || !strings.Contains(err.Error(), "matches more than one Deployment in prod") {
		t.Errorf("ambiguity: %v", err)
	}
	if te := (*TargetError)(nil); !errors.As(err, &te) || !reflect.DeepEqual(te.Deployments, []string{long + "-x", long + "-y"}) || te.NotFound {
		t.Errorf("ambiguity: %#v", err)
	}
}

// Access to some namespaces only (exploratory lab, situation C1): a target
// without a namespace cannot be searched, and the error says what to pass.
func TestCollectSearchDenied(t *testing.T) {
	for _, kind := range []string{KindAuto, KindDeploy} {
		c, _ := testCollector(fixtureDeploy("prod")...)
		c.CS.(*fake.Clientset).PrependReactor("list", "*", func(a k8stesting.Action) (bool, runtime.Object, error) {
			if a.GetNamespace() != "" {
				return false, nil, nil
			}
			return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: a.GetResource().Resource}, "", errors.New("RBAC"))
		})
		_, err := c.Collect(context.Background(), Request{Input: "api", Kind: kind})
		resource := map[string]string{KindAuto: "pods", KindDeploy: "deployments"}[kind]
		want := `cannot search all namespaces for "api": no permission to list ` + resource + ` at the cluster scope; pass <namespace>/api or -n <namespace>`
		if err == nil || err.Error() != want {
			t.Errorf("%s: %v", kind, err)
		}
		if apierrors.IsForbidden(err) {
			t.Errorf("%s: the generic access hint would be added", kind)
		}
		// With the namespace, the same access collects.
		if _, err := c.Collect(context.Background(), Request{Input: "prod/api", Kind: kind}); err != nil {
			t.Errorf("%s with the namespace: %v", kind, err)
		}
	}
}

// The Deployment derived from the name of a pod is a guess. With the namespace of the
// context, a Deployment with the same name there hid the pod, alive in another namespace.
func TestCollectContextDerivedDeployment(t *testing.T) {
	const pod = "api-7c9f8d6b5-x2k4q"
	alive := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: pod, Namespace: "prod", UID: "uid-alive"}}
	cases := []struct {
		name     string
		req      Request
		alive    bool // the pod exists in prod
		denied   bool // no permission to list pods in all namespaces
		resolved string
		gap      string // excerpt of the PodGone gap; empty: no gap
		logsLost bool
		otherRS  bool // the ReplicaSets of the Deployment have other hashes
	}{
		{"alive-in-another", Request{Input: pod, ContextNamespace: "hml"}, true, false, "Pod prod/" + pod, "", false, false},
		{"alive-in-another-as-pod", Request{Input: pod, Kind: KindPod, ContextNamespace: "hml"}, true, false, "Pod prod/" + pod, "", false, false},
		{"gone", Request{Input: pod, ContextNamespace: "hml"}, false, false, "Deployment hml/api (derived from pod " + pod + ")", "no longer exists in the cluster", true, false},
		{"another-cluster", Request{Input: pod, ContextNamespace: "hml"}, false, false, "Deployment hml/api (derived from pod " + pod + ")", "may be of another cluster or namespace", false, true},
		{"explicit-another-cluster", Request{Input: "hml/" + pod}, false, false, "Deployment hml/api (derived from pod " + pod + ")", "may be of another cluster or namespace", false, true},
		{"explicit-gone", Request{Input: "hml/" + pod}, false, false, "Deployment hml/api (derived from pod " + pod + ")", "no longer exists in the cluster", true, false},
		{"explicit-gone-search-denied", Request{Input: "hml/" + pod}, false, true, "Deployment hml/api (derived from pod " + pod + ")", "no longer exists in the cluster", true, false},
		{"explicit-search-denied", Request{Input: "hml/" + pod}, true, true, "Deployment hml/api (derived from pod " + pod + ")", "may exist in another namespace", false, true},
		{"search-denied", Request{Input: pod, ContextNamespace: "hml"}, true, true, "Deployment hml/api (derived from pod " + pod + ")", "may exist in another namespace", false, true},
	}
	for _, cs := range cases {
		t.Run(cs.name, func(t *testing.T) {
			objs := []runtime.Object{fixtureDeploy("hml")[0]}
			if !cs.otherRS {
				objs = append(objs, &appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: "api-7c9f8d6b5", Namespace: "hml"}})
			}
			if cs.alive {
				objs = append(objs, alive.DeepCopy())
			}
			c, _ := testCollector(objs...)
			if cs.denied {
				c.CS.(*fake.Clientset).PrependReactor("list", "pods", func(a k8stesting.Action) (bool, runtime.Object, error) {
					if a.GetNamespace() != "" {
						return false, nil, nil
					}
					return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "pods"}, "", errors.New("RBAC"))
				})
			}
			p, err := c.Collect(context.Background(), cs.req)
			if err != nil {
				t.Fatal(err)
			}
			if p.Resolution.Resolved != cs.resolved {
				t.Fatalf("resolved %q, want %q; steps %q", p.Resolution.Resolved, cs.resolved, p.Resolution.Steps)
			}
			if p.HasGap(evidence.GapLogsLostWithPod) != cs.logsLost {
				t.Errorf("logs lost: want %v, gaps %v", cs.logsLost, p.Gaps)
			}
			text := ""
			for _, g := range p.Gaps {
				if g.Code == evidence.GapPodGone {
					text = g.Text
				}
			}
			if cs.gap != "" && !strings.Contains(text, cs.gap) {
				t.Errorf("gap %q does not say %q", text, cs.gap)
			}
		})
	}
}

// A pod that is gone may be of any Deployment with the derived name: the namespace of the
// context does not choose one. It still chooses for the name of a Deployment.
func TestCollectContextDerivedAmbiguous(t *testing.T) {
	const pod = "api-7c9f8d6b5-x2k4q"
	// The same template gives the same hash in both.
	rs := &appsv1.ReplicaSet{ObjectMeta: metav1.ObjectMeta{Name: "api-7c9f8d6b5", Namespace: "hml"}}
	objs := append(fixtureDeploy("prod"), fixtureDeploy("hml")[0], rs)
	for _, kind := range []string{KindAuto, KindPod} {
		c, _ := testCollector(objs...)
		_, err := c.Collect(context.Background(), Request{Input: pod, Kind: kind, ContextNamespace: "hml"})
		var te *TargetError
		if !errors.As(err, &te) || strings.Join(te.Candidates, ", ") != "derived Deployment hml/api, derived Deployment prod/api" {
			t.Errorf("%s: expected both candidates, got %v", kind, err)
		} else if !strings.Contains(err.Error(), "was not found, and more than one namespace has a Deployment") {
			t.Errorf("%s: the message says that the pod exists: %v", kind, err)
		}
	}
	for _, input := range []string{"api", "hml/" + pod} {
		c, _ := testCollector(objs...)
		p, err := c.Collect(context.Background(), Request{Input: input, ContextNamespace: "hml"})
		if err != nil || p.Deployment == nil || p.Deployment.Namespace != "hml" {
			t.Errorf("%s: expected the Deployment of hml: %v", input, err)
		}
	}
}

// Rancher itself refuses every request of a token that expired, or of a user that is not a
// member of the cluster. A namespace would not help, so its answer stays in the error, and
// the hint for the credential comes from it.
func TestCollectSearchRefusedByRancher(t *testing.T) {
	const answer = `clusters.management.cattle.io "c-m-abc12" is forbidden: User "system:unauthenticated" cannot get resource "clusters" in API group "management.cattle.io" at the cluster scope`
	for _, kind := range []string{KindAuto, KindDeploy} {
		for _, contextNS := range []string{"", "prod"} {
			c, _ := testCollector()
			c.CS.(*fake.Clientset).PrependReactor("list", "*", func(k8stesting.Action) (bool, runtime.Object, error) {
				return true, nil, &apierrors.StatusError{ErrStatus: metav1.Status{Reason: metav1.StatusReasonForbidden, Code: 403, Message: answer}}
			})
			_, err := c.Collect(context.Background(), Request{Input: "api", Kind: kind, ContextNamespace: contextNS})
			var target *TargetError
			if err == nil || !strings.Contains(err.Error(), answer) || !apierrors.IsForbidden(err) || errors.As(err, &target) {
				t.Errorf("%s, context namespace %q: %v", kind, contextNS, err)
			}
		}
	}
}

// With the Deployment in two namespaces, the ReplicaSet in the name tells whose pod it was.
func TestCollectDerivedByReplicaSet(t *testing.T) {
	c, _ := testCollector(append(fixtureDeploy("prod"), fixtureDeploy("hml")[0])...)
	p, err := c.Collect(context.Background(), Request{Input: "api-7c9f8d6b5-x2k4q", ContextNamespace: "hml", MaxPods: 1})
	if err != nil || p.Deployment == nil || p.Deployment.Namespace != "prod" || !p.HasGap(evidence.GapLogsLostWithPod) {
		t.Fatalf("expected the Deployment of prod: %v", err)
	}
}

// A target that was not found, with what the cluster has of that name, and the command.
func TestCollectFound(t *testing.T) {
	const pod = "api-7c9f8d6b5-aaaaa"
	for _, cs := range []struct {
		req             Request
		msg, hint, cmds string
	}{
		{Request{Input: "api", Kind: KindPod}, `"api" not found as a pod in any namespace`, "Deployment prod/api", "triagem deploy prod/api --context k"},
		{Request{Input: "pod/api"}, "as a pod in any namespace", "Deployment prod/api", "triagem deploy prod/api --context k"},
		{Request{Input: "pod/api", Namespace: "prod"}, "not found in namespace prod", "Deployment prod/api", "triagem deploy prod/api --context k"},
		{Request{Input: pod, Kind: KindDeploy}, "as a deployment in any namespace", "Pod prod/" + pod, "triagem pod prod/" + pod + " --context k"},
		{Request{Input: "api-7c9f8d6b5-x2k4q", Kind: KindDeploy}, "as a deployment in any namespace", "derived Deployment prod/api", "triagem deploy prod/api --context k"},
		{Request{Input: "hml/" + pod}, "not found in namespace hml", "Pod prod/" + pod, "triagem pod prod/" + pod + " --context k"},
		{Request{Input: "api", Namespace: "hml"}, "not found in namespace hml", "Deployment prod/api", "triagem deploy prod/api --context k"},
		{Request{Input: "api-7c9f8d6b5"}, "not found as a pod or deployment", "derived Deployment prod/api", "triagem deploy prod/api --context k"},
		{Request{Input: "worker-3", Namespace: "nope"}, "the cluster has no namespace nope", "for a StatefulSet", ""},
	} {
		c, _ := testCollector(fixtureDeploy("prod")...)
		_, err := c.Collect(context.Background(), cs.req)
		if err == nil || !strings.Contains(err.Error(), cs.msg) || !strings.Contains(TargetHint(err, c.Msg), cs.hint) {
			t.Errorf("%+v: %v\nhint %q", cs.req, err, TargetHint(err, c.Msg))
			continue
		}
		if got := FoundHint(err, " --context k", c.Msg); !strings.HasSuffix(got, cs.cmds) || (cs.cmds == "") != (got == "") || got != "" && NodeHint(err, "", c.Msg) != "" {
			t.Errorf("%+v: commands %q", cs.req, got)
		}
	}
}

func TestTypeThatIsNotCollected(t *testing.T) {
	c, _ := testCollector()
	for _, input := range []string{"shop/statefulset/db", "sts/shop/db"} {
		_, err := c.Collect(context.Background(), Request{Input: input, Kind: KindAuto})
		if err == nil || !strings.Contains(err.Error(), "not a StatefulSet; pass the name of one of its pods") {
			t.Errorf("%s: %v", input, err)
		}
	}
}

func TestParseTarget(t *testing.T) {
	const pod = "api-7c9f8d6b5-x2k4q"
	for input, want := range map[string]target{
		pod: {name: pod}, " " + pod + "\n": {name: pod}, pod + ":": {name: pod}, pod + ",": {name: pod}, pod + ".": {name: pod},
		`"` + pod + `"`: {name: pod}, "“shop/api”": {ns: "shop", name: "api"}, "`api`": {name: "api"}, "API": {name: "api"},
		"shop/api": {ns: "shop", name: "api"}, "shop:api": {ns: "shop", name: "api"},
		"pod/api": {kind: KindPod, name: "api"}, "Deployment/api": {kind: KindDeploy, name: "api"}, "node/n1": {kind: KindNode, name: "n1"},
		"shop/pod/api": {kind: KindPod, ns: "shop", name: "api"}, "pod/shop/api": {kind: KindPod, ns: "shop", name: "api"},
		"deployment.apps/shop/api":                          {kind: KindDeploy, ns: "shop", name: "api"},
		pod + "_shop(0b1c2d3e-1111-2222-3333-444455556666)": {kind: KindPod, ns: "shop", name: pod}, pod + "_shop": {kind: KindPod, ns: "shop", name: pod},
		"node-1.example.com": {name: "node-1.example.com"}, "shop/": {ns: "shop"}, "": {},
	} {
		if got, ok := parseTarget(input); !ok || got != want {
			t.Errorf("parseTarget(%q) = %+v, %v; want %+v", input, got, ok, want)
		}
	}
	for _, input := range []string{"a/b/c", "a/b/c/d", "shop/sts/db", "/pod/api"} {
		if got, ok := parseTarget(input); ok {
			t.Errorf("parseTarget(%q) = %+v", input, got)
		}
	}
}
