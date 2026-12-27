package collect

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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

// Fixture: Deployment prod/api at revision 2, with an old ReplicaSet (rev 1) and
// the current one (rev 2). Pods: aaaaa in CrashLoopBackOff, bbbbb healthy, ccccc not
// ready, and an "intruder" with the same label but no owner.
func fixtureDeploy(ns string) []runtime.Object {
	sel := map[string]string{"app": "api"}
	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "api", Namespace: ns, UID: typesUID(ns + "-dep"),
			Annotations: map[string]string{revisionAnnotation: "2"}, CreationTimestamp: metav1.NewTime(t0)},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr(int32(3)),
			Selector: &metav1.LabelSelector{MatchLabels: sel},
			Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{{
				Name: "app", Image: "api:2", Env: []corev1.EnvVar{{Name: "PASSWORD", Value: "template-secret"}},
			}}}},
		},
		Status: appsv1.DeploymentStatus{ReadyReplicas: 1, UpdatedReplicas: 3, UnavailableReplicas: 2,
			Conditions: []appsv1.DeploymentCondition{{Type: appsv1.DeploymentProgressing, Status: corev1.ConditionFalse,
				Reason: "ProgressDeadlineExceeded", LastTransitionTime: metav1.NewTime(t0.Add(8 * time.Minute))}}},
	}
	rs := func(name, rev string, created time.Time) *appsv1.ReplicaSet {
		return &appsv1.ReplicaSet{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, UID: typesUID(ns + "-" + name), Labels: sel,
				Annotations:       map[string]string{revisionAnnotation: rev},
				OwnerReferences:   controller("Deployment", "api", ns+"-dep"),
				CreationTimestamp: metav1.NewTime(created)},
			Spec: appsv1.ReplicaSetSpec{Replicas: ptr(int32(3)), Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{
				Containers: []corev1.Container{{Name: "app", Image: "api:" + rev}}}}},
		}
	}
	pod := func(name string, owner string, ready bool, restarts int32, waiting string) *corev1.Pod {
		p := &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, UID: typesUID(ns + "-" + name), Labels: sel},
			Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "api:2"}}},
			Status: corev1.PodStatus{Phase: corev1.PodRunning,
				Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionFalse}},
				ContainerStatuses: []corev1.ContainerStatus{{Name: "app", Ready: ready, RestartCount: restarts,
					State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(t0)}}}}},
		}
		if ready {
			p.Status.Conditions[0].Status = corev1.ConditionTrue
		}
		if waiting != "" {
			p.Status.ContainerStatuses[0].State = corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: waiting}}
		}
		if waiting == "CrashLoopBackOff" {
			p.Status.ContainerStatuses[0].LastTerminationState = corev1.ContainerState{
				Terminated: &corev1.ContainerStateTerminated{Reason: "Error", ExitCode: 1}}
		}
		if owner != "" {
			p.OwnerReferences = controller("ReplicaSet", owner, ns+"-"+owner)
		}
		return p
	}
	return []runtime.Object{
		dep,
		rs("api-5d4f8b7c9", "1", t0),
		rs("api-7c9f8d6b5", "2", t0.Add(5*time.Minute)),
		pod("api-7c9f8d6b5-aaaaa", "api-7c9f8d6b5", false, 4, "CrashLoopBackOff"),
		pod("api-7c9f8d6b5-bbbbb", "api-7c9f8d6b5", true, 0, ""),
		pod("api-7c9f8d6b5-ccccc", "api-7c9f8d6b5", false, 0, ""),
		pod("intruso", "", false, 9, "CrashLoopBackOff"),
	}
}

func TestCollectDeployment(t *testing.T) {
	c, _ := testCollector(fixtureDeploy("prod")...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	d := p.Deployment
	if d.Desired != 3 || d.Ready != 1 || d.Revision != "2" {
		t.Errorf("wrong deployment status: %+v", d)
	}
	if len(d.ReplicaSets) != 2 || d.ReplicaSets[0].Revision != "2" || !d.ReplicaSets[0].Current || d.ReplicaSets[1].Current {
		t.Errorf("ReplicaSets out of order or without the current mark: %+v", d.ReplicaSets)
	}
	if d.PodsTotal != 3 {
		t.Errorf("pod without owner should not count: total %d", d.PodsTotal)
	}
	if len(p.Subpackages) != 2 || p.Subpackages[0].Dir != "pods/api-7c9f8d6b5-aaaaa" || p.Subpackages[1].Dir != "pods/api-7c9f8d6b5-ccccc" {
		t.Errorf("expected subpackages aaaaa (waiting) and ccccc (not ready): %v", p.SubpackageDirs)
	}
	lifted := false
	for _, f := range p.KeyFacts {
		lifted = lifted || (f.Code == evidence.FactContainerWaiting && f.Object == "Pod/api-7c9f8d6b5-aaaaa" &&
			f.Container == "app" && f.Reason == "CrashLoopBackOff" &&
			strings.HasPrefix(f.Text, "pod api-7c9f8d6b5-aaaaa: container app in waiting: CrashLoopBackOff"))
	}
	if !lifted {
		t.Errorf("the pod fact should be lifted to the deployment: %+v", p.KeyFacts)
	}
	// The pod's hypothesis is lifted too, with its citations pointing into the
	// subpackage; the subpackage keeps its own paths.
	if len(p.Findings) != 1 {
		t.Fatalf("expected the crash hypothesis of aaaaa lifted: %+v", p.Findings)
	}
	h := p.Findings[0]
	if h.Code != evidence.FindingContainerCrashing || h.Object != "Pod/api-7c9f8d6b5-aaaaa" ||
		!strings.HasPrefix(h.Text, "pod api-7c9f8d6b5-aaaaa: container app exits on its own with code 1") {
		t.Errorf("lifted hypothesis: %+v", h)
	}
	for _, ci := range h.Evidence {
		if !strings.HasPrefix(ci.File, "pods/api-7c9f8d6b5-aaaaa/") {
			t.Errorf("citation not relative to the deployment package: %+v", ci)
		}
	}
	if f := p.Subpackages[0].Package.Findings[0].Evidence[0].File; f != evidence.EvidenceFile {
		t.Errorf("the subpackage citation changed: %s", f)
	}
	if !strings.Contains(d.PodSelection, "2 of 3") {
		t.Errorf("unexpected criterion: %s", d.PodSelection)
	}
	for _, a := range p.Files {
		if strings.Contains(string(a.Content), "template-secret") {
			t.Errorf("template env value leaked in %s", a.Name)
		}
	}
	if !strings.Contains(strings.Join(p.RawFiles, ","), "raw/deployment.yaml") {
		t.Error("deployment.yaml missing")
	}
}

// Without the ReplicaSets, the pods are recognized by the name of the ReplicaSet that
// controls them. The ones that it does not tell are not taken for none.
func TestCollectDeploymentWithoutReplicaSets(t *testing.T) {
	const hash = "7c9f8d6b5"
	label := func(objs []runtime.Object, hash string) []runtime.Object {
		for _, o := range objs[3:6] {
			pod := o.(*corev1.Pod)
			pod.Labels = map[string]string{"app": "api", appsv1.DefaultDeploymentUniqueLabelKey: hash}
		}
		return objs
	}
	other := func(name, owner, hash string) *corev1.Pod {
		p := fixtureDeploy("prod")[3].(*corev1.Pod)
		p.Name, p.UID, p.OwnerReferences = name, typesUID(name), controller("ReplicaSet", owner, owner)
		p.Labels = map[string]string{"app": "api", appsv1.DefaultDeploymentUniqueLabelKey: hash}
		return p
	}
	const unknown = "the pods of the deployment are not known"
	for _, tt := range []struct {
		name      string
		objs      []runtime.Object
		listed    bool // the ReplicaSets
		total     int
		collected string
		selection string
		gap       []string
		notInGap  string
	}{
		{"recognized", append(label(fixtureDeploy("prod"), hash), other("api-canary-1", "api-canary-"+hash, hash)), false,
			3, "pods/api-7c9f8d6b5-aaaaa pods/api-7c9f8d6b5-ccccc", "2 of 3", []string{"forbidden", "recognized by the name of their ReplicaSet"}, "left out"},
		{"some unknown", append(label(fixtureDeploy("prod"), hash), other("manual-1", "manual", "")), false,
			3, "pods/api-7c9f8d6b5-aaaaa pods/api-7c9f8d6b5-ccccc", "2 of 3", []string{"recognized by the name", "; 1 pod(s) that match the selector were left out"}, ""},
		{"all unknown", fixtureDeploy("prod"), false, 0, "", unknown, []string{"; 3 pod(s) that match the selector were left out"}, "recognized"},
		{"no pod", fixtureDeploy("prod")[:3], false, 0, "", "no pods found for the deployment", []string{"ReplicaSets not listed"}, ";"},
		{"listed and empty", append(label(fixtureDeploy("prod"), hash)[:1:1], label(fixtureDeploy("prod"), hash)[3:]...), true,
			0, "", "no pods found for the deployment", nil, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := testCollector(tt.objs...)
			if !tt.listed {
				c.CS.(*fake.Clientset).PrependReactor("list", "replicasets", func(k8stesting.Action) (bool, runtime.Object, error) {
					return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "apps", Resource: "replicasets"}, "", nil)
				})
			}
			p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
			if err != nil {
				t.Fatal(err)
			}
			if d := p.Deployment; d.PodsTotal != tt.total || !strings.Contains(d.PodSelection, tt.selection) || strings.Join(p.SubpackageDirs, " ") != tt.collected {
				t.Errorf("total %d, selection %q, collected %v", d.PodsTotal, d.PodSelection, p.SubpackageDirs)
			}
			var gaps []string
			for _, g := range p.Gaps {
				if g.Code == evidence.GapReplicaSetsNotListed {
					gaps = append(gaps, g.Text)
				}
			}
			if tt.gap == nil {
				if len(gaps) != 0 {
					t.Errorf("gaps: %q", gaps)
				}
				return
			}
			if len(gaps) != 1 || tt.notInGap != "" && strings.Contains(gaps[0], tt.notInGap) {
				t.Fatalf("gaps: %q", gaps)
			}
			for _, want := range tt.gap {
				if !strings.Contains(gaps[0], want) {
					t.Errorf("the gap has no %q: %s", want, gaps[0])
				}
			}
		})
	}
}

func TestCollectDeploymentLimitAndReference(t *testing.T) {
	c, _ := testCollector(fixtureDeploy("prod")...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 1 || !strings.Contains(p.Deployment.PodSelection, "--max-pods") {
		t.Errorf("pod limit not applied: %v / %s", p.SubpackageDirs, p.Deployment.PodSelection)
	}

	healthy := fixtureDeploy("prod")[:5] // deployment, RSs, aaaaa and bbbbb
	healthy = append(healthy[:3], healthy[4])
	c, _ = testCollector(healthy...)
	p, err = c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Subpackages) != 1 || !strings.Contains(p.Deployment.PodSelection, "reference") {
		t.Errorf("expected 1 reference pod: %v / %s", p.SubpackageDirs, p.Deployment.PodSelection)
	}
}

// Old evicted pods may be more than the package takes. They do not hide that Kubernetes
// refuses to create the pods that are missing.
func TestCollectDeploymentActivePods(t *testing.T) {
	objs := fixtureDeploy("prod")
	dep, old, current, healthy := objs[0].(*appsv1.Deployment), objs[1].(*appsv1.ReplicaSet), objs[2].(*appsv1.ReplicaSet), objs[4].(*corev1.Pod)
	dep.Spec.Replicas, dep.Status.ReadyReplicas = ptr(int32(5)), 3
	dep.Status.Conditions = append(dep.Status.Conditions, appsv1.DeploymentCondition{Type: appsv1.DeploymentReplicaFailure,
		Status: corev1.ConditionTrue, Reason: "FailedCreate", Message: "no room"})
	old.Spec.Replicas = ptr(int32(0))
	current.Spec.Replicas, current.Status.ReadyReplicas = ptr(int32(5)), 3
	objs = []runtime.Object{dep, old, current}
	add := func(name string, change func(*corev1.Pod)) {
		pod := healthy.DeepCopy()
		pod.Name, pod.UID = "api-7c9f8d6b5-"+name, typesUID(name)
		change(pod)
		objs = append(objs, pod)
	}
	for _, n := range []string{"r1", "r2", "r3"} {
		add(n, func(*corev1.Pod) {})
	}
	for i := range 10 {
		add(fmt.Sprintf("e%d", i), func(p *corev1.Pod) { p.Status = corev1.PodStatus{Phase: corev1.PodFailed, Reason: "Evicted"} })
	}
	add("done", func(p *corev1.Pod) { p.Status.Phase = corev1.PodSucceeded })
	add("deleted", func(p *corev1.Pod) {
		p.DeletionTimestamp, p.Finalizers = &metav1.Time{Time: t0}, []string{"example.com/wait"}
	})

	c, _ := testCollector(objs...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	if d := p.Deployment; d.PodsTotal != 15 || d.PodsActive != 3 || len(p.Subpackages) != 5 {
		t.Errorf("total %d, active %d, collected %v", d.PodsTotal, d.PodsActive, p.SubpackageDirs)
	}
	node := healthy.Spec.NodeName
	if want := []evidence.PodGroup{
		{State: evidence.PodStateDeletionStuck, Revision: "2", Node: node, Count: 1},
		{State: evidence.PodStateEnded, Reason: "Evicted", Revision: "2", Node: node, Count: 10},
		{State: evidence.PodStateEnded, Reason: "Succeeded", Revision: "2", Node: node, Count: 1},
		{State: evidence.PodStateReady, Revision: "2", Node: node, Count: 3},
	}; !slices.Equal(p.Deployment.PodGroups, want) {
		t.Errorf("groups: %+v", p.Deployment.PodGroups)
	}
	if !slices.ContainsFunc(p.Findings, func(f evidence.Finding) bool { return f.Code == evidence.FindingPodCreationFailing }) {
		t.Errorf("findings: %+v", p.Findings)
	}
}

// The cause of a pod that no rule reads is often in its events (exploratory
// lab of 2026-12-20, situations A1, A2 and A6): the deployment summary showed
// only CreateContainerConfigError, or nothing at all.
func TestDeploymentLiftsPodEvent(t *testing.T) {
	objs := fixtureDeploy("prod")
	ev := func(name, pod, uid, reason, msg string, n int32) runtime.Object {
		e := testEvent(name, "prod", "Pod", pod, uid, reason, msg, t0.Add(9*time.Minute))
		e.Type, e.Count = "Warning", n
		return e
	}
	objs = append(objs,
		ev("aaaaa-backoff", "api-7c9f8d6b5-aaaaa", "prod-api-7c9f8d6b5-aaaaa", "BackOff", "Back-off restarting failed container app", 20),
		ev("aaaaa-failed", "api-7c9f8d6b5-aaaaa", "prod-api-7c9f8d6b5-aaaaa", "Failed", `Error: configmap "app-config" not found`, 9),
		ev("ccccc-backoff", "api-7c9f8d6b5-ccccc", "prod-api-7c9f8d6b5-ccccc", "BackOff", "Back-off restarting failed container app", 3),
	)
	c, _ := testCollector(objs...)
	p, err := c.CollectDeployment(context.Background(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	var lifted []string
	for _, f := range p.KeyFacts {
		if f.Code == evidence.FactWarningEvent && strings.HasPrefix(f.Object, "Pod/") {
			lifted = append(lifted, f.Object+" "+f.Reason)
		}
	}
	// aaaaa: Failed, ahead of a BackOff with more occurrences; ccccc: only a
	// BackOff, which the container facts already tell.
	want := []string{"Pod/api-7c9f8d6b5-aaaaa Failed"}
	if strings.Join(lifted, ", ") != strings.Join(want, ", ") {
		t.Errorf("lifted events %v, want %v", lifted, want)
	}
	for _, f := range p.KeyFacts {
		if f.Reason == "Failed" && !strings.Contains(f.Text, `configmap "app-config" not found`) {
			t.Errorf("lifted text: %q", f.Text)
		}
	}
}

// A liveness probe that does not run leaves the container looking healthy: the fact goes into
// the package of the pod and, with the pod, into the one of the Deployment.
func TestLivenessNotRunIsAFact(t *testing.T) {
	const name = "api-7c9f8d6b5-ccccc"
	objs := fixtureDeploy("prod")
	for _, o := range objs {
		if pod, ok := o.(*corev1.Pod); ok && pod.Name == name {
			pod.Spec.Containers = []corev1.Container{{Name: "app", LivenessProbe: &corev1.Probe{
				ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{Command: []string{"curl", "localhost"}}}}}}
			pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: "app", Ready: true,
				State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(t0)}}}}
		}
	}
	e := testEvent("probe", "prod", "Pod", name, "prod-"+name, "Unhealthy",
		`Liveness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: failed to start exec "a": OCI runtime exec failed: exec failed: unable to start container process: exec: "curl": executable file not found in $PATH`, t0.Add(9*time.Minute))
	e.Type, e.InvolvedObject.FieldPath = "Warning", "spec.containers{app}"
	c, _ := testCollector(append(objs, e)...)

	facts := func(p *evidence.Package) (found []evidence.Fact) {
		for _, f := range p.KeyFacts {
			if f.Code == evidence.FactLivenessProbeNotRun {
				found = append(found, f)
			}
		}
		return found
	}
	pod, err := c.CollectPod(t.Context(), "prod", name)
	if err != nil {
		t.Fatal(err)
	}
	dep, err := c.CollectDeployment(t.Context(), "prod", "api", 5)
	if err != nil {
		t.Fatal(err)
	}
	for where, p := range map[string]*evidence.Package{"pod": pod, "deployment": dep} {
		got := facts(p)
		if len(got) != 1 || got[0].Object != "Pod/"+name || got[0].Container != "app" || got[0].Category != "container" || !strings.Contains(got[0].Text, "curl") {
			t.Errorf("%s: %+v", where, got)
		}
	}
}
