package collect

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/evidence"
)

var t0 = time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)

func controller(kind, name, uid string) []metav1.OwnerReference {
	return []metav1.OwnerReference{{APIVersion: "apps/v1", Kind: kind, Name: name, UID: typesUID(uid), Controller: ptr(true)}}
}

func podOOM() *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "oomkill-abc", Namespace: "lab", UID: "pod-uid",
			CreationTimestamp: metav1.NewTime(t0),
			OwnerReferences:   controller("ReplicaSet", "oomkill-rs", "rs-uid"),
		},
		Spec: corev1.PodSpec{
			NodeName: "worker-1",
			Containers: []corev1.Container{{
				Name: "app", Image: "python:3.12-alpine",
				Env: []corev1.EnvVar{{Name: "FAKE_PASSWORD", Value: "secret-value"}},
				Resources: corev1.ResourceRequirements{
					Limits: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("64Mi")},
				},
			}},
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
			Conditions: []corev1.PodCondition{
				{Type: corev1.ContainersReady, Status: corev1.ConditionFalse, LastTransitionTime: metav1.NewTime(t0.Add(time.Minute))},
			},
			ContainerStatuses: []corev1.ContainerStatus{{
				Name: "app", RestartCount: 3,
				State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}},
				LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{
					Reason: "OOMKilled", ExitCode: 137,
					StartedAt: metav1.NewTime(t0.Add(2 * time.Minute)), FinishedAt: metav1.NewTime(t0.Add(2*time.Minute + 3*time.Second)),
				}},
			}},
		},
	}
}

func ownerObjects() (*appsv1.ReplicaSet, *appsv1.Deployment) {
	rs := &appsv1.ReplicaSet{
		ObjectMeta: metav1.ObjectMeta{Name: "oomkill-rs", Namespace: "lab", UID: "rs-uid",
			OwnerReferences: controller("Deployment", "oomkill", "dep-uid")},
		Spec:   appsv1.ReplicaSetSpec{Replicas: ptr(int32(1))},
		Status: appsv1.ReplicaSetStatus{ReadyReplicas: 0},
	}
	d := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Name: "oomkill", Namespace: "lab", UID: "dep-uid"},
		Spec:       appsv1.DeploymentSpec{Replicas: ptr(int32(1))},
	}
	return rs, d
}

func testEvent(name, ns, kind, objName, uid, reason, msg string, when time.Time) *corev1.Event {
	return &corev1.Event{
		ObjectMeta:     metav1.ObjectMeta{Name: name, Namespace: ns},
		InvolvedObject: corev1.ObjectReference{Kind: kind, Name: objName, UID: typesUID(uid), Namespace: ns},
		Reason:         reason, Message: msg, Type: corev1.EventTypeWarning, Count: 2,
		FirstTimestamp: metav1.NewTime(when), LastTimestamp: metav1.NewTime(when.Add(time.Minute)),
	}
}

func testNode(name string) *corev1.Node {
	return &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Status: corev1.NodeStatus{
			Allocatable: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("2"),
				corev1.ResourceMemory: resource.MustParse("4Gi"),
				corev1.ResourcePods:   resource.MustParse("110"),
			},
			Conditions: []corev1.NodeCondition{{Type: corev1.NodeReady, Status: corev1.ConditionTrue}},
		},
	}
}

var noMetrics = apierrors.NewNotFound(schema.GroupResource{Group: "metrics.k8s.io", Resource: "pods"}, "x")

func testCollector(objs ...runtimeObject) (*Collector, *[]corev1.PodLogOptions) {
	cs := fake.NewSimpleClientset(objs...)
	var requests []corev1.PodLogOptions
	c := New(cs)
	c.Now = func() time.Time { return t0.Add(10 * time.Minute) }
	c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		requests = append(requests, *o)
		if o.Previous {
			return []byte("2026-12-14T15:02:01Z alocando memória\n"), nil
		}
		return nil, errors.New(`container "app" in pod "oomkill-abc" is waiting to start: CrashLoopBackOff`)
	}
	c.PodMetrics = func(context.Context, string, string) (*evidence.PodMetrics, error) { return nil, noMetrics }
	c.NodeMetrics = func(context.Context, string) (*evidence.NodeMetrics, error) { return nil, noMetrics }
	return c, &requests
}

// The API has only the mirror of a static pod, with a UID of its own: the kubelet writes the
// events with the one that is in the annotation.
func TestCollectStaticPodEvents(t *testing.T) {
	pod := podOOM()
	pod.Name, pod.Namespace, pod.UID, pod.OwnerReferences = "etcd-worker-1", "kube-system", "mirror-uid", nil
	pod.Annotations = map[string]string{corev1.MirrorPodAnnotationKey: "5f4c0f2a"}
	collect := func() (*Collector, func() (string, int)) {
		c, _ := testCollector(pod, testNode("worker-1"),
			testEvent("e1", "kube-system", "Pod", pod.Name, "5f4c0f2a", "Killing", "Container app failed liveness probe, will be restarted", t0.Add(4*time.Minute)),
			testEvent("e2", "kube-system", "Pod", pod.Name, "mirror-uid", "NodeNotReady", "Node is not ready", t0.Add(5*time.Minute)),
			testEvent("e3", "kube-system", "Pod", pod.Name, "older-uid", "BackOff", "must not appear", t0))
		return c, func() (string, int) {
			p, err := c.CollectPod(context.Background(), "kube-system", pod.Name)
			if err != nil {
				t.Fatal(err)
			}
			var reasons []string
			for _, e := range p.Events {
				reasons = append(reasons, e.Reason)
			}
			gaps := 0
			for _, g := range p.Gaps {
				if g.Code == evidence.GapEventsNotListed && strings.HasPrefix(g.Text, "pod events") {
					gaps++
				}
			}
			slices.Sort(reasons)
			return strings.Join(reasons, " "), gaps
		}
	}
	_, run := collect()
	if got, gaps := run(); got != "Killing NodeNotReady" || gaps != 0 {
		t.Errorf("events: %s; gaps: %d", got, gaps)
	}

	c, run := collect()
	c.CS.(*fake.Clientset).PrependReactor("list", "events", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("refused")
	})
	if got, gaps := run(); got != "" || gaps != 1 {
		t.Errorf("without the events: %s; gaps: %d, want only one", got, gaps)
	}
}

func TestCollectPodOOM(t *testing.T) {
	rs, d := ownerObjects()
	c, requests := testCollector(podOOM(), rs, d, testNode("worker-1"),
		testEvent("ev-pod", "lab", "Pod", "oomkill-abc", "pod-uid", "BackOff", "Back-off restarting failed container", t0.Add(3*time.Minute)),
		testEvent("ev-rs", "lab", "ReplicaSet", "oomkill-rs", "rs-uid", "FailedCreate", "exceeded quota", t0),
		testEvent("ev-outro", "lab", "Pod", "outro", "outro-uid", "Killing", "must not appear", t0),
	)

	p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}

	ct := p.Pod.Containers[0]
	if ct.LastTermination == nil || ct.LastTermination.Reason != "OOMKilled" || ct.LastTermination.ExitCode != 137 {
		t.Fatalf("expected last termination OOMKilled/137, got %+v", ct.LastTermination)
	}
	if ct.RestartCount != 3 || ct.State.Reason != "CrashLoopBackOff" || ct.Limits["memory"] != "64Mi" {
		t.Errorf("wrong container summary: %+v", ct)
	}
	if p.Pod.Ready != "0/1" {
		t.Errorf("ready = %s, expected 0/1", p.Pod.Ready)
	}

	if len(p.Pod.Owners) != 2 || p.Pod.Owners[0].Kind != "ReplicaSet" || p.Pod.Owners[1].Kind != "Deployment" {
		t.Errorf("wrong owner chain: %+v", p.Pod.Owners)
	}

	reasons := map[string]bool{}
	for _, e := range p.Events {
		reasons[e.Reason] = true
	}
	if !reasons["BackOff"] || !reasons["FailedCreate"] || reasons["Killing"] {
		t.Errorf("events filtered incorrectly: %v", reasons)
	}
	for i := 1; i < len(p.Events); i++ {
		if p.Events[i].At().Before(p.Events[i-1].At()) {
			t.Error("events out of chronological order")
		}
	}

	// The current log failed (waiting) and became a gap; previous was collected.
	if len(*requests) != 2 {
		t.Errorf("expected 2 log requests (current and previous), got %d", len(*requests))
	}
	if len(p.Logs) != 1 || !p.Logs[0].Previous || !strings.Contains(strings.Join(p.Logs[0].Excerpt, "\n"), "alocando memória") {
		t.Errorf("previous log missing: %+v", p.Logs)
	}
	for _, o := range *requests {
		if !o.Timestamps || o.TailLines == nil || *o.TailLines != 500 {
			t.Errorf("unexpected log options: %+v", o)
		}
	}

	if !p.HasGap(evidence.GapLogUnavailable) || !p.HasGap(evidence.GapMetricsUnavailable) {
		t.Errorf("expected gaps missing: %v", p.Gaps)
	}
	if p.Node == nil || p.Node.Name != "worker-1" {
		t.Error("pod node data missing")
	}

	names := strings.Join(p.RawFiles, ",")
	for _, want := range []string{"raw/pod.yaml", "raw/logs/app.previous.log"} {
		if !strings.Contains(names, want) {
			t.Errorf("raw file %s missing in %s", want, names)
		}
	}
	// node.yaml and eventos.yaml duplicated the JSON and were removed from the pod package.
	for _, missing := range []string{"node.yaml", "eventos.yaml"} {
		if strings.Contains(names, missing) {
			t.Errorf("%s should not be in the pod package: %s", missing, names)
		}
	}
	if len(p.Gaps) != 2 {
		t.Errorf("pod and node metrics should become a single gap: %v", p.Gaps)
	}
	found := false
	for _, f := range p.KeyFacts {
		found = found || (f.Code == evidence.FactContainerAbnormalTermination && f.Reason == "OOMKilled" &&
			f.Container == "app" && f.Object == "Pod/oomkill-abc" && f.Category == "container" &&
			strings.Contains(f.Text, "last termination OOMKilled, exit 137; 3 restart(s)"))
	}
	if !found {
		t.Errorf("OOMKilled key fact missing: %+v", p.KeyFacts)
	}
	if p.SchemaVersion != 3 || p.Parameters == nil || p.Parameters.TailLines != 500 || len(p.Notes) == 0 || p.Notes[0].Code == "" {
		t.Errorf("parameters and notes missing: %+v %v", p.Parameters, p.Notes)
	}
	for _, a := range p.Files {
		if strings.Contains(string(a.Content), "secret-value") {
			t.Errorf("env value leaked in %s", a.Name)
		}
	}
}

func TestCollectPodPending(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "pending-x", Namespace: "lab", UID: "p-uid"},
		Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "busybox"}}},
		Status:     corev1.PodStatus{Phase: corev1.PodPending},
	}
	c, requests := testCollector(pod,
		testEvent("ev", "lab", "Pod", "pending-x", "p-uid", "FailedScheduling", "0/3 nodes are available: 3 Insufficient memory.", t0))

	p, err := c.CollectPod(context.Background(), "lab", "pending-x")
	if err != nil {
		t.Fatal(err)
	}
	if len(*requests) != 0 {
		t.Error("should not request logs of a container that never started")
	}
	// A pod without a node and a container that never started are facts, not gaps.
	if p.Node != nil || hasGapText(p, "not scheduled") || hasGapText(p, "never started") {
		t.Errorf("facts recorded as gaps: %v", p.Gaps)
	}
	if !strings.Contains(p.Pod.Containers[0].LogNote, "never started") {
		t.Errorf("log note missing: %+v", p.Pod.Containers[0])
	}
	if len(p.KeyFacts) == 0 || p.KeyFacts[0].Code != evidence.FactPodUnscheduled ||
		!strings.Contains(p.KeyFacts[0].Text, "pod without an assigned node") {
		t.Errorf("pod-without-node fact missing: %+v", p.KeyFacts)
	}
	if len(p.Events) != 1 || p.Events[0].Reason != "FailedScheduling" {
		t.Errorf("FailedScheduling event missing: %+v", p.Events)
	}
}

func TestCollectPodNotFound(t *testing.T) {
	c, _ := testCollector()
	_, err := c.CollectPod(context.Background(), "lab", "does-not-exist")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected a not-found error, got %v", err)
	}
}

func hasGapText(p *evidence.Package, excerpt string) bool {
	for _, l := range p.Gaps {
		if strings.Contains(l.Text, excerpt) {
			return true
		}
	}
	return false
}

func TestCollectPodClaims(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "db-0", Namespace: "lab", UID: "p-uid"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "db", Image: "postgres"}},
			Volumes: []corev1.Volume{
				{Name: "data", VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "db-data"}}},
				{Name: "cache", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{}}},
				{Name: "old", VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "gone"}}},
				{Name: "scratch", VolumeSource: corev1.VolumeSource{Ephemeral: &corev1.EphemeralVolumeSource{}}},
			},
		},
		Status: corev1.PodStatus{Phase: corev1.PodPending, Conditions: []corev1.PodCondition{{
			Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: "Unschedulable",
			Message: "0/3 nodes are available: pod has unbound immediate PersistentVolumeClaims.",
		}}},
	}
	class := "fast"
	pending := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: "db-data", Namespace: "lab", UID: "pvc-uid"},
		Spec: corev1.PersistentVolumeClaimSpec{
			StorageClassName: &class, AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("10Gi")}},
		},
		Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimPending},
	}
	bound := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: "db-0-scratch", Namespace: "lab", UID: "eph-uid"},
		Spec:       corev1.PersistentVolumeClaimSpec{VolumeName: "pvc-123"},
		Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound,
			Capacity: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("1Gi")}},
	}
	c, _ := testCollector(pod, pending, bound,
		testEvent("ev", "lab", "PersistentVolumeClaim", "db-data", "pvc-uid", "ProvisioningFailed", `storageclass.storage.k8s.io "fast" not found`, t0))

	p, err := c.CollectPod(context.Background(), "lab", "db-0")
	if err != nil {
		t.Fatal(err)
	}
	want := []evidence.Claim{
		{Name: "db-data", Volume: "data", Phase: "Pending", StorageClass: "fast", AccessModes: []string{"ReadWriteOnce"}, Requested: "10Gi"},
		{Name: "gone", Volume: "old", Missing: true},
		{Name: "db-0-scratch", Volume: "scratch", Phase: "Bound", Capacity: "1Gi", VolumeName: "pvc-123"},
	}
	if len(p.Pod.Claims) != len(want) {
		t.Fatalf("claims = %+v", p.Pod.Claims)
	}
	for i := range want {
		if got := p.Pod.Claims[i]; got.Name != want[i].Name || got.Volume != want[i].Volume || got.Missing != want[i].Missing ||
			got.Phase != want[i].Phase || got.StorageClass != want[i].StorageClass || got.Requested != want[i].Requested ||
			got.Capacity != want[i].Capacity || got.VolumeName != want[i].VolumeName || strings.Join(got.AccessModes, ",") != strings.Join(want[i].AccessModes, ",") {
			t.Errorf("claim %d = %+v, want %+v", i, got, want[i])
		}
	}
	if len(p.Events) != 1 || p.Events[0].Object != "PersistentVolumeClaim/db-data" {
		t.Errorf("the claim's event is missing: %+v", p.Events)
	}
	var facts []string
	for _, f := range p.KeyFacts {
		if f.Code == evidence.FactClaimNotBound {
			facts = append(facts, f.Object+" "+f.Reason)
		}
	}
	if strings.Join(facts, "; ") != "PersistentVolumeClaim/db-data Pending; PersistentVolumeClaim/gone " {
		t.Errorf("claim facts = %q", facts)
	}
	if len(p.Findings) != 2 || p.Findings[0].Code != evidence.FindingVolumeClaimNotBound || p.Findings[1].Code != evidence.FindingVolumeClaimNotBound {
		t.Errorf("findings = %+v", p.Findings)
	}
	if p.HasGap(evidence.GapClaimNotRead) {
		t.Errorf("a missing claim is data, not a gap: %v", p.Gaps)
	}
}

func TestCollectPodClaimForbidden(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "db-0", Namespace: "lab", UID: "p-uid"},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{{Name: "db", Image: "postgres"}},
			Volumes: []corev1.Volume{{Name: "data", VolumeSource: corev1.VolumeSource{
				PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: "db-data"}}}},
		},
		Status: corev1.PodStatus{Phase: corev1.PodPending},
	}
	c, _ := testCollector(pod)
	c.CS.(*fake.Clientset).PrependReactor("get", "persistentvolumeclaims", func(k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "persistentvolumeclaims"}, "db-data", errors.New("RBAC"))
	})
	p, err := c.CollectPod(context.Background(), "lab", "db-0")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Pod.Claims) != 1 || p.Pod.Claims[0].Phase != "" || p.Pod.Claims[0].Missing || !p.HasGap(evidence.GapClaimNotRead) {
		t.Errorf("claims %+v, gaps %v", p.Pod.Claims, p.Gaps)
	}
	if len(p.Findings) != 0 {
		t.Errorf("an unread claim raises nothing: %+v", p.Findings)
	}
}

// Without pods/log (exploratory lab, situation C3) the API answers 403 with no
// message: one gap says the permission is missing, instead of "unknown" for
// each log.
func TestCollectPodLogsForbidden(t *testing.T) {
	rs, d := ownerObjects()
	c, _ := testCollector(podOOM(), rs, d, testNode("worker-1"))
	c.Logs = func(_ context.Context, _, name string, _ *corev1.PodLogOptions) ([]byte, error) {
		return nil, apierrors.NewForbidden(schema.GroupResource{Resource: "pods/log"}, name, errors.New("unknown"))
	}
	p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}
	var logGaps []string
	for _, g := range p.Gaps {
		if g.Code == evidence.GapLogUnavailable {
			logGaps = append(logGaps, g.Text)
		}
	}
	if len(logGaps) != 1 || logGaps[0] != "logs of this pod unavailable: no permission to get pods/log" {
		t.Errorf("log gaps: %q", logGaps)
	}
}

// kubectl counts native sidecars in READY (exploratory lab, situation A5): a
// pod with a crashing sidecar showed 1/1 where kubectl shows 1/2.
func TestReadyCountsSidecars(t *testing.T) {
	always := corev1.ContainerRestartPolicyAlways
	pod := &corev1.Pod{
		Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "migrate"}, {Name: "proxy", RestartPolicy: &always}},
			Containers:     []corev1.Container{{Name: "app"}},
		},
		Status: corev1.PodStatus{
			InitContainerStatuses: []corev1.ContainerStatus{{Name: "migrate", Ready: true}, {Name: "proxy", Ready: false, Started: ptr(false)}},
			ContainerStatuses:     []corev1.ContainerStatus{{Name: "app", Ready: true}},
		},
	}
	if got := readyCount(pod); got != "1/2" {
		t.Errorf("crashing sidecar: %s, want 1/2", got)
	}
	pod.Status.InitContainerStatuses[1] = corev1.ContainerStatus{Name: "proxy", Ready: true, Started: ptr(true)}
	if got := readyCount(pod); got != "2/2" {
		t.Errorf("running sidecar: %s, want 2/2", got)
	}
	r := summarizePod(pod)
	if r.Ready != "2/2" || !r.Containers[1].Sidecar || !r.Containers[1].Init || r.Containers[0].Sidecar {
		t.Errorf("summary: ready %s, containers %+v", r.Ready, r.Containers)
	}
	if got := nodePods([]corev1.Pod{*pod}, 5)[0].Ready; got != "2/2" {
		t.Errorf("node pod list: %s", got)
	}
}

// The cause of a long event message is at its end (exploratory lab, A7).
func TestKeyFactKeepsTheCause(t *testing.T) {
	m := `Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory: unknown`
	got := clipMiddle(m, 200)
	if !strings.HasPrefix(got, "Error: failed to create containerd task") || !strings.HasSuffix(got, "no such file or directory: unknown") {
		t.Errorf("clipMiddle = %q", got)
	}
}

// The log of a container added with kubectl debug is not collected, and the package says so.
func TestEphemeralContainersAreAGap(t *testing.T) {
	gaps := func(names ...string) (out []string) {
		pod := podOOM()
		for _, n := range names {
			pod.Spec.EphemeralContainers = append(pod.Spec.EphemeralContainers, corev1.EphemeralContainer{EphemeralContainerCommon: corev1.EphemeralContainerCommon{Name: n}})
			pod.Status.EphemeralContainerStatuses = append(pod.Status.EphemeralContainerStatuses, corev1.ContainerStatus{Name: n, State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "state-of-" + n}}})
		}
		c, _ := testCollector(pod, testNode("worker-1"))
		p, err := c.CollectPod(context.Background(), "lab", pod.Name)
		if err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(p.Files, func(f evidence.File) bool { return f.Name == "pod.yaml" })
		for _, n := range names {
			if i < 0 || !strings.Contains(string(p.Files[i].Content), "state-of-"+n) {
				t.Errorf("the state of %s is not in pod.yaml", n)
			}
		}
		for _, g := range p.Gaps {
			if g.Code == evidence.GapEphemeralContainerOmitted {
				out = append(out, g.Text)
			}
		}
		return out
	}
	if got := gaps(); len(got) != 0 {
		t.Errorf("gap in a pod without ephemeral containers: %q", got)
	}
	if got := gaps("debugger-x2k4q", "debugger-b7m9z"); len(got) != 1 || !strings.Contains(got[0], "debugger-x2k4q, debugger-b7m9z") {
		t.Errorf("gaps: %q", got)
	}
}
