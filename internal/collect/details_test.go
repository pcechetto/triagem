package collect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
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
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	k8stesting "k8s.io/client-go/testing"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// The facts of the packages collected in the lab, read again from their data. Not the
// texts: some packages are from older versions, or in Portuguese.
func TestKeyFactsOfTheLab(t *testing.T) {
	files, _ := filepath.Glob("../diagnose/testdata/*/evidence.json")
	if len(files) < 30 {
		t.Fatalf("%d packages", len(files))
	}
	facts := 0
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var p evidence.Package
		if err := json.Unmarshal(data, &p); err != nil {
			t.Fatal(err)
		}
		if p.Kind == "deploy" {
			continue // has the facts of its pods too
		}
		got := keyFacts(&p, i18n.New(i18n.English))
		facts += len(got)
		for i := range got {
			got[i].Text = ""
		}
		for i := range p.KeyFacts {
			p.KeyFacts[i].Text = ""
		}
		if !reflect.DeepEqual(got, p.KeyFacts) {
			t.Errorf("%s:\ngot  %+v\nwant %+v", file, got, p.KeyFacts)
		}
	}
	if facts < 100 {
		t.Errorf("only %d facts", facts)
	}
}

func TestKeyFacts(t *testing.T) {
	texts := func(p *evidence.Package) []string {
		out := []string{}
		for _, f := range keyFacts(p, i18n.Printer{}) {
			out = append(out, f.Text)
		}
		return out
	}
	event := func(reason, message string, count int32, at time.Duration) evidence.Event {
		when := t0.Add(at)
		return evidence.Event{Object: "Pod/a", Type: "Warning", Reason: reason, Message: message, Count: count, LastSeen: &when}
	}
	ended := func(reason string, code int32) *evidence.Termination {
		return &evidence.Termination{Reason: reason, ExitCode: code}
	}
	p := &evidence.Package{
		Pod: &evidence.Pod{Name: "a", NodeName: "n1", Phase: "Running",
			Containers: []evidence.Container{
				{Name: "ok", State: evidence.State{Type: "running"}, LastTermination: ended("Completed", 0)},
				{Name: "odd", State: evidence.State{Type: "running"}, LastTermination: ended("Error", 0), RestartCount: 1},
				{Name: "failed", State: evidence.State{Type: "terminated", Termination: ended("Error", 2)}, LastTermination: ended("Completed", 3)},
				{Name: "done", State: evidence.State{Type: "terminated", Termination: ended("Completed", 0)}},
				{Name: "creating", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}},
				{Name: "starting", State: evidence.State{Type: "waiting", Reason: "PodInitializing"}},
				{Name: "new", State: evidence.State{Type: "waiting"}},
				{Name: "image", State: evidence.State{Type: "waiting", Reason: "ErrImagePull"}},
				{Name: "config", State: evidence.State{Type: "waiting", Reason: "CreateContainerConfigError", Message: `secret "cred" not found`}},
				{Name: "loop", State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff", Message: "back-off 10s restarting failed container"}},
			},
			Conditions: []evidence.Condition{{Type: "Initialized", Status: "True"}, {Type: "Ready", Status: "False"}}},
		Deployment: &evidence.Deployment{Name: "d", Desired: 2, Ready: 2, Conditions: []evidence.Condition{{Type: "Available", Status: "True"}}},
		Node: &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "True"}, {Type: "DiskPressure", Status: "False"},
			{Type: "MemoryPressure", Status: "True"}, {Type: "PIDPressure", Status: "Unknown"},
			{Type: "NetworkingReady", Status: "True"}, {Type: "StorageReady", Status: "False", Reason: "x"}}},
		Events: []evidence.Event{event("Rare", "x", 3, 0), event("Often", "newest", 2, time.Minute), event("Often", "older", 2, 0), event("Tie", "y", 3, 0)},
		Logs:   []evidence.Log{{Container: "ok"}, {Container: "app", ErrorLines: []string{"L1: ERROR"}}, {Container: "app", Previous: true, ErrorLines: []string{"L1: ERROR", "L2: ERROR"}}},
	}
	want := []string{
		"container odd: last termination Error, exit 0; 1 restart(s)",
		"container failed: last termination Completed, exit 3; 0 restart(s)",
		"container failed terminated: Error, exit 2",
		"container image in waiting: ErrImagePull",
		`container config in waiting: CreateContainerConfigError: secret "cred" not found`,
		"container loop in waiting: CrashLoopBackOff",
		"condition Ready=False (no reason)",
		"node n1: condition MemoryPressure=True (no reason)",
		"node n1: condition StorageReady=False (x)",
		"Pod/a: Often 4x; last message: newest",
		"Pod/a: Rare 3x; last message: x",
		"Pod/a: Tie 3x; last message: y",
		"current log of container app: 1 distinct error line(s) before the final excerpt",
		"previous log of container app: 2 distinct error line(s) before the final excerpt",
	}
	if got := texts(p); !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}

	p = &evidence.Package{
		Pod:        &evidence.Pod{Name: "a", Phase: "Failed", Reason: "Evicted", Message: "low on memory"},
		Deployment: &evidence.Deployment{Name: "d", Desired: 2, Ready: 1, Conditions: []evidence.Condition{{Type: "Available", Status: "False", Reason: "Min"}}},
		Node:       &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "Unknown", Reason: "NodeStatusUnknown"}}, Unschedulable: true},
	}
	want = []string{
		"pod without an assigned node (phase Failed)", "pod in phase Failed with reason Evicted: low on memory",
		"deployment with 1 of 2 replicas ready", "condition Available=False (Min)",
		"node n1: condition Ready=Unknown (NodeStatusUnknown)", "node n1 marked unschedulable (cordon)",
	}
	if got := texts(p); !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestShorten(t *testing.T) {
	for in, want := range map[string]string{"1234567890": "1234567890", "12345678901": "1234 … 678901", "a \n b": "a b"} {
		if got := clipMiddle(in, 10); got != want {
			t.Errorf("clipMiddle(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"1234567890": "1234567890", "12345678901": "1234567890…", "a\nb": "a b"} {
		if got := truncate(in, 10); got != want {
			t.Errorf("truncate(%q) = %q, want %q", in, got, want)
		}
	}
}

// Which pods of a Deployment go into the package: the ones that wait, then the ones that
// are not ready, then the ones that restarted, then the ones that ended; inside each group,
// more restarts first. A container of an ended pod may still be in waiting.
func TestPickPods(t *testing.T) {
	type state struct {
		phase    corev1.PodPhase
		waiting  bool
		ready    bool
		restarts []int32 // of each container
	}
	pod := func(name string, s state) corev1.Pod {
		p := corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name}, Status: corev1.PodStatus{Phase: s.phase}}
		status := corev1.ConditionFalse
		if s.ready {
			status = corev1.ConditionTrue
		}
		p.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodInitialized, Status: corev1.ConditionTrue}, {Type: corev1.PodReady, Status: status}}
		for i, n := range s.restarts {
			st := corev1.ContainerStatus{Name: fmt.Sprint(i), RestartCount: n}
			if s.waiting && i == 0 {
				st.State.Waiting = &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}
			}
			p.Status.ContainerStatuses = append(p.Status.ContainerStatuses, st)
		}
		return p
	}
	names := func(ps []corev1.Pod) string {
		var out []string
		for _, p := range ps {
			out = append(out, p.Name)
		}
		return strings.Join(out, " ")
	}
	running := corev1.PodRunning
	pods := []corev1.Pod{
		pod("healthy", state{running, false, true, []int32{0, 0}}),
		pod("restarted-5", state{running, false, true, []int32{2, 3}}),
		pod("restarted-4", state{running, false, true, []int32{4, 0}}),
		pod("restarted-1", state{running, false, true, []int32{1}}),
		pod("unready-b", state{running, false, false, []int32{7}}),
		pod("unready-a", state{running, false, false, []int32{7}}),
		pod("pending", state{corev1.PodPending, false, false, nil}),
		pod("waiting", state{running, true, true, []int32{9}}),
		pod("evicted", state{corev1.PodFailed, true, false, []int32{20}}),
		pod("completed", state{corev1.PodSucceeded, false, false, nil}),
	}
	const order = "waiting pending unready-a unready-b restarted-5 restarted-4 restarted-1 evicted completed"
	for _, c := range []struct {
		max            int
		want, criteria string
	}{
		{0, order, "9 of 10"},
		{9, order, "9 of 10"},
		{3, "waiting pending unready-a", "problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 9 of 10; collected 3, the most severe of each state first, then of each revision and node (--max-pods)"},
		{1, "waiting", "collected 1, the most severe"},
	} {
		for _, reversed := range []bool{false, true} {
			in := slices.Clone(pods)
			if reversed {
				slices.Reverse(in)
			}
			got, criteria := pickPods(in, c.max, i18n.Printer{})
			if names(got) != c.want || !strings.Contains(criteria, c.criteria) || c.max != 3 && c.max != 1 && strings.Contains(criteria, "max-pods") {
				t.Errorf("max %d: %s (%s)", c.max, names(got), criteria)
			}
		}
	}

	ended := pods[len(pods)-2:]
	if got, criteria := pickPods(ended, 3, i18n.Printer{}); names(got) != "evicted completed" || !strings.Contains(criteria, "2 of 2") {
		t.Errorf("only ended pods: %s (%s)", names(got), criteria)
	}

	healthy := state{running, false, true, []int32{0}}
	got, criteria := pickPods([]corev1.Pod{pod("b", healthy), pod("a", healthy), pod("c", healthy)}, 3, i18n.Printer{})
	if names(got) != "a" || !strings.Contains(criteria, "no problematic pods among 3") {
		t.Errorf("reference: %s (%s)", names(got), criteria)
	}
	if got, criteria := pickPods(nil, 3, i18n.Printer{}); got != nil || !strings.Contains(criteria, "no pods found") {
		t.Errorf("no pod: %v (%s)", got, criteria)
	}
}

// Who goes in the package when the pods do not fit, or when none has a problem now.
func TestPickPodsVariety(t *testing.T) {
	now := metav1.Now()
	old := metav1.NewTime(now.Add(-time.Hour))
	pod := func(name string, phase corev1.PodPhase, ready bool, restarts int32, waiting string, deleted *metav1.Time) corev1.Pod {
		status := corev1.ConditionFalse
		if ready {
			status = corev1.ConditionTrue
		}
		p := corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, DeletionTimestamp: deleted}, Status: corev1.PodStatus{Phase: phase,
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: status}}, ContainerStatuses: []corev1.ContainerStatus{{RestartCount: restarts}}}}
		if waiting != "" {
			p.Status.ContainerStatuses[0].State.Waiting = &corev1.ContainerStateWaiting{Reason: waiting}
		}
		return p
	}
	const running, pending, failed = corev1.PodRunning, corev1.PodPending, corev1.PodFailed
	healthy := pod("healthy", running, true, 0, "", nil)
	pendings := []corev1.Pod{pod("p1", pending, false, 0, "", nil), pod("p2", pending, false, 0, "", nil), pod("p3", pending, false, 0, "", nil)}
	leaving := []corev1.Pod{pod("t1", running, false, 0, "", &now), pod("t2", running, false, 0, "", &now)}
	evicted := []corev1.Pod{pod("e1", failed, false, 0, "", nil), pod("e2", failed, false, 0, "", nil), pod("e3", failed, false, 0, "", nil)}
	for _, c := range []struct {
		name string
		pods []corev1.Pod
		max  int
		want string
	}{
		{"one of each look first", append(pendings[:3:3], pod("unready", running, false, 0, "", nil), pod("image", pending, false, 0, "ImagePullBackOff", nil)), 3, "image p1 unready"},
		{"the ones being deleted come last", append(leaving[:2:2], pod("unready", running, false, 0, "", nil)), 1, "unready"},
		{"and only in the slots that are left", append(leaving[:2:2], pod("unready", running, false, 0, "", nil)), 2, "unready t1"},
		{"a scale-down of a healthy app", append(leaving[:2:2], healthy), 5, "healthy t1 t2"},
		{"the reference before the ones being deleted", append(leaving[:2:2], healthy), 1, "healthy"},
		{"everything is being deleted", leaving, 5, "t1 t2"},
		{"in a loop and running now, or never ready", []corev1.Pod{pod("loop-1", running, false, 5, "", nil), pod("loop-2", running, false, 4, "", nil), pod("never", running, false, 0, "", nil)},
			2, "loop-1 never"},
		{"stuck in its removal", append(evicted[:1:1], pod("stuck", running, false, 0, "", &old)), 1, "stuck"},
		{"ended ones leave room for a healthy pod", append(evicted[:3:3], healthy), 3, "e1 e2 healthy"},
		{"an old restart, with a reference", []corev1.Pod{pod("restarted", running, true, 1, "", nil), healthy}, 5, "restarted healthy"},
		{"a problem now needs no reference", []corev1.Pod{pod("unready", running, false, 1, "", nil), healthy}, 5, "unready"},
		{"only one", append(evicted[:1:1], healthy), 1, "e1"},
	} {
		got, criteria := pickPods(c.pods, c.max, i18n.Printer{})
		var names []string
		for _, p := range got {
			names = append(names, p.Name)
		}
		if strings.Join(names, " ") != c.want || strings.Contains(criteria, "as reference") != slices.Contains(names, "healthy") {
			t.Errorf("%s: %q (%s); want %q", c.name, names, criteria, c.want)
		}
	}
}

// The reference is the newest healthy pod, which in a rollout is usually of the new revision. The API
// keeps the time in seconds, so pods created together are told apart by the name.
func TestPickPodsReference(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	pod := func(name string, age time.Duration, restarts int32) corev1.Pod {
		return corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, CreationTimestamp: metav1.NewTime(now.Add(-age))},
			Status: corev1.PodStatus{Phase: corev1.PodRunning, Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}},
				ContainerStatuses: []corev1.ContainerStatus{{RestartCount: restarts}}}}
	}
	a, b, c := pod("a", time.Hour, 0), pod("b", time.Minute, 0), pod("c", time.Minute, 0)
	for _, tt := range []struct {
		pods []corev1.Pod
		want string
	}{
		{[]corev1.Pod{a, b, c}, "b"},
		{[]corev1.Pod{c, b, a}, "b"},
		{[]corev1.Pod{c, a}, "c"},
		{[]corev1.Pod{a, pod("restarted", time.Second, 1), c}, "restarted c"}, // the newest, but not healthy
	} {
		got, _ := pickPods(tt.pods, 5, i18n.Printer{})
		var names []string
		for _, p := range got {
			names = append(names, p.Name)
		}
		if strings.Join(names, " ") != tt.want {
			t.Errorf("got %q, want %q", names, tt.want)
		}
	}
}

// The same look on another node or in another revision comes before a second one of the same
// place, and never before another look.
func TestPickPodsPlaces(t *testing.T) {
	pod := func(name, rs, node, waiting string) corev1.Pod {
		p := corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, OwnerReferences: []metav1.OwnerReference{{UID: typesUID(rs), Controller: ptr(true)}}},
			Spec: corev1.PodSpec{NodeName: node}, Status: corev1.PodStatus{Phase: corev1.PodRunning}}
		if waiting != "" {
			p.Status.ContainerStatuses = []corev1.ContainerStatus{{State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: waiting}}}}
		}
		return p
	}
	const crash = "CrashLoopBackOff"
	pods := []corev1.Pod{
		pod("a1", "new", "n1", crash), pod("a2", "new", "n1", crash), pod("a3", "new", "n1", crash),
		pod("b1", "new", "n2", crash), pod("c1", "new", "n3", crash), pod("d1", "old", "n1", crash),
		pod("z1", "new", "n1", ""), pod("z2", "new", "n1", ""),
	}
	for max, want := range map[int]string{1: "a1", 2: "a1 z1", 3: "a1 b1 z1", 5: "a1 b1 c1 d1 z1", 6: "a1 a2 b1 c1 d1 z1", 8: "a1 a2 a3 b1 c1 d1 z1 z2"} {
		got, _ := pickPods(pods, max, i18n.Printer{})
		var names []string
		for _, p := range got {
			names = append(names, p.Name)
		}
		if strings.Join(names, " ") != want {
			t.Errorf("max %d: %q, want %q", max, names, want)
		}
	}

	// What the criterion says about the ones being deleted.
	now := metav1.Now()
	leaving := pod("t1", "new", "n1", "")
	leaving.DeletionTimestamp = &now
	healthy := pod("h1", "new", "n1", "")
	healthy.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}
	if _, got := pickPods([]corev1.Pod{leaving, healthy}, 1, i18n.Printer{}); got != "no problematic pods among 2; 1 collected as reference; being deleted, which is not a problem in itself: 1, and 0 of them collected" {
		t.Error(got)
	}
	if _, got := pickPods([]corev1.Pod{leaving}, 1, i18n.Printer{}); got != "no problematic pods among 1; being deleted, which is not a problem in itself: 1, and 1 of them collected" {
		t.Error(got)
	}
}

// The init containers in the choice of the pods: a native sidecar counts as a regular
// container, and one that runs once and finished does not.
func TestSeverityOfInitContainers(t *testing.T) {
	always := ptr(corev1.ContainerRestartPolicyAlways)
	waiting := corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}}
	done := corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Completed"}}
	for _, c := range []struct {
		name     string
		policy   *corev1.ContainerRestartPolicy
		phase    corev1.PodPhase
		ready    bool
		status   corev1.ContainerStatus
		severity int
		restarts int32
	}{
		{"sidecar that restarted", always, corev1.PodRunning, true, corev1.ContainerStatus{RestartCount: 12}, 2, 13},
		{"sidecar in waiting", always, corev1.PodRunning, false, corev1.ContainerStatus{RestartCount: 12, State: waiting}, 4, 13},
		{"init that restarted and finished", nil, corev1.PodRunning, true, corev1.ContainerStatus{RestartCount: 12, State: done}, 2, 1},
		{"init in waiting", nil, corev1.PodPending, false, corev1.ContainerStatus{RestartCount: 12, State: waiting}, 4, 1},
	} {
		ready := corev1.ConditionFalse
		if c.ready {
			ready = corev1.ConditionTrue
		}
		c.status.Name = "first"
		pod := corev1.Pod{
			Spec: corev1.PodSpec{InitContainers: []corev1.Container{{Name: "first", RestartPolicy: c.policy}}},
			Status: corev1.PodStatus{Phase: c.phase, Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: ready}},
				InitContainerStatuses: []corev1.ContainerStatus{c.status}, ContainerStatuses: []corev1.ContainerStatus{{Name: "app", RestartCount: 1}}},
		}
		if s, r := severity(pod); s != c.severity || r != c.restarts {
			t.Errorf("%s: severity %d with %d restarts, want %d with %d", c.name, s, r, c.severity, c.restarts)
		}
	}
}

func TestProbeAndVariableSources(t *testing.T) {
	port := intstr.FromInt32(8080)
	for want, h := range map[string]corev1.ProbeHandler{
		"httpGet http :8080/health": {HTTPGet: &corev1.HTTPGetAction{Port: port, Path: "/health"}},
		"httpGet https :web/":       {HTTPGet: &corev1.HTTPGetAction{Port: intstr.FromString("web"), Path: "/", Scheme: "HTTPS"}},
		"tcpSocket :8080":           {TCPSocket: &corev1.TCPSocketAction{Port: port}},
		"grpc :9090":                {GRPC: &corev1.GRPCAction{Port: 9090}},
		"exec cat /ready":           {Exec: &corev1.ExecAction{Command: []string{"cat", "/ready"}}},
	} {
		if got := probeAction(h); got != want {
			t.Errorf("probe %q, want %q", got, want)
		}
	}
	name := func(n string) corev1.LocalObjectReference { return corev1.LocalObjectReference{Name: n} }
	got := envRefs(corev1.Container{
		EnvFrom: []corev1.EnvFromSource{{Prefix: "DB_", SecretRef: &corev1.SecretEnvSource{LocalObjectReference: name("db")}}, {ConfigMapRef: &corev1.ConfigMapEnvSource{LocalObjectReference: name("settings")}}},
		Env: []corev1.EnvVar{
			{Name: "A", Value: "hunter2"}, {Name: "B"},
			{Name: "C", ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{LocalObjectReference: name("db"), Key: "url"}}},
			{Name: "D", ValueFrom: &corev1.EnvVarSource{ConfigMapKeyRef: &corev1.ConfigMapKeySelector{LocalObjectReference: name("settings"), Key: "mode"}}},
			{Name: "E", ValueFrom: &corev1.EnvVarSource{FieldRef: &corev1.ObjectFieldSelector{FieldPath: "metadata.name"}}},
			{Name: "F", ValueFrom: &corev1.EnvVarSource{ResourceFieldRef: &corev1.ResourceFieldSelector{Resource: "limits.cpu"}}},
			{Name: "G", ValueFrom: &corev1.EnvVarSource{FileKeyRef: &corev1.FileKeySelector{VolumeName: "config", Path: "app/db.env", Key: "DB_HOST"}}},
			{Name: "H", ValueFrom: &corev1.EnvVarSource{}}, // a source newer than this client
		},
	})
	want := []evidence.EnvRef{
		{Name: "DB_*", Source: "envFrom secret db"}, {Name: "*", Source: "envFrom configMap settings"},
		{Name: "A", Source: "literal, redacted"}, {Name: "B", Source: "literal, empty"},
		{Name: "C", Source: "secret db/url"}, {Name: "D", Source: "configMap settings/mode"},
		{Name: "E", Source: "fieldRef metadata.name"}, {Name: "F", Source: "resourceFieldRef limits.cpu"},
		{Name: "G", Source: "fileKeyRef config/app/db.env/DB_HOST"}, {Name: "H", Source: "unknown"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestLogSelection(t *testing.T) {
	var lines []string
	for i := range maxErrorLines + 5 {
		lines = append(lines, fmt.Sprintf("ERROR: number %d", i))
	}
	got := errorLines(lines)
	if len(got) != maxErrorLines || got[0] != "L6: ERROR: number 5" || !strings.HasSuffix(got[len(got)-1], fmt.Sprintf("number %d", maxErrorLines+4)) {
		t.Errorf("%d lines, from %q to %q", len(got), got[0], got[len(got)-1])
	}
	if got := errorLines(lines[:maxErrorLines]); len(got) != maxErrorLines || got[0] != "L1: ERROR: number 0" {
		t.Errorf("at the limit: %d lines from %q", len(got), got[0])
	}
	for _, c := range []struct {
		lines string
		n     int
		want  string
		start int
	}{
		{"a b c", 2, "b c", 1},
		{"a b b", 2, "a b  [repeated 2 times]", 0},
		{"x a b a", 2, "b a  [repeated 2 times]", 1},
		{"a b", 0, "a b", 0},
		{"a b", 5, "a b", 0},
	} {
		got, start := condenseTail(strings.Fields(c.lines), c.n)
		if strings.Join(got, " ") != c.want || start != c.start {
			t.Errorf("the last %d of %q: %q from %d", c.n, c.lines, got, start)
		}
	}
}

func TestExcerptOfThePreviousRun(t *testing.T) {
	log := func(previous bool, excerpt, errors []string) evidence.Log {
		return evidence.Log{Container: "app", Previous: previous, Excerpt: excerpt, ErrorLines: errors}
	}
	same := []string{"2026-12-16T11:59:00Z start"}
	for _, c := range []struct {
		name string
		logs []evidence.Log
		want bool
	}{
		{"the same", []evidence.Log{log(false, same, nil), log(true, []string{"2026-12-16T12:00:00Z start"}, nil)}, true},
		{"the previous first", []evidence.Log{log(true, same, nil), log(false, same, nil)}, true},
		{"other lines", []evidence.Log{log(false, same, nil), log(true, []string{"2026-12-16T12:00:00Z stop"}, nil)}, false},
		{"more lines", []evidence.Log{log(false, same, nil), log(true, append(slices.Clone(same), "x"), nil)}, false},
		{"more error lines", []evidence.Log{log(false, same, []string{"L1: ERROR"}), log(true, same, nil)}, false},
		{"another error line", []evidence.Log{log(false, same, []string{"L1: ERROR: license expired"}), log(true, same, []string{"L1: ERROR: database refused"})}, false},
		{"one of two is another", []evidence.Log{log(false, same, []string{"L1: ERROR", "L2: ERROR: a"}), log(true, same, []string{"L1: ERROR", "L2: ERROR: b"})}, false},
		{"the same error later, on another line", []evidence.Log{log(false, same, []string{"L1: 2026-12-16T11:59:00Z ERROR"}), log(true, same, []string{"L12: 2026-12-16T12:00:00Z ERROR"})}, true},
		{"only the current", []evidence.Log{log(false, same, nil)}, false},
		{"only the previous", []evidence.Log{log(true, same, nil)}, false},
	} {
		omitRepeatedExcerpt(c.logs, "app")
		for _, l := range c.logs {
			if omitted := l.SameAsPrevious && len(l.Excerpt) == 0; omitted != (c.want && !l.Previous) {
				t.Errorf("%s: %+v", c.name, l)
			}
			if l.SameAsPrevious && len(l.ErrorLines) != 0 {
				t.Errorf("%s: the error lines stay: %+v", c.name, l)
			}
		}
	}
}

func TestNeverStarted(t *testing.T) {
	waiting := corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ErrImagePull"}}
	for _, c := range []struct {
		status *corev1.ContainerStatus
		want   bool
	}{
		{nil, true},
		{&corev1.ContainerStatus{State: waiting}, true},
		{&corev1.ContainerStatus{State: waiting, RestartCount: 1}, false},
		{&corev1.ContainerStatus{State: waiting, LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{}}}, false},
		{&corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}}, false},
		{&corev1.ContainerStatus{}, false},
	} {
		if got := neverStarted(c.status); got != c.want {
			t.Errorf("%+v = %t", c.status, got)
		}
	}
	// The note says what the container waits for.
	pod := podOOM()
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: pod.Spec.Containers[0].Name, State: waiting}}
	c, requests := testCollector(pod, testNode("worker-1"))
	p, err := c.CollectPod(t.Context(), "lab", "oomkill-abc")
	if err != nil || len(*requests) != 0 || !strings.Contains(p.Pod.Containers[0].LogNote, "never started (ErrImagePull)") ||
		!slices.Equal(p.Pod.Containers[0].LogNoteCodes, []string{evidence.LogNoteNeverStarted}) {
		t.Errorf("%v, %d requests, note %q", err, len(*requests), p.Pod.Containers[0].LogNote)
	}
	// Until its postStart hook ends, the kubelet shows as waiting a container that runs.
	started := &corev1.Event{ObjectMeta: metav1.ObjectMeta{Name: "started", Namespace: "lab"}, Type: "Normal", Reason: "Started", Message: "Container started",
		InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: pod.Name, Namespace: "lab", UID: pod.UID, FieldPath: "spec.containers{" + pod.Spec.Containers[0].Name + "}"}}
	c, _ = testCollector(pod, testNode("worker-1"), started)
	p, err = c.CollectPod(t.Context(), "lab", "oomkill-abc")
	if err != nil || !strings.Contains(p.Pod.Containers[0].LogNote, "postStart hook") ||
		!slices.Equal(p.Pod.Containers[0].LogNoteCodes, []string{evidence.LogNotePostStartRunning}) {
		t.Errorf("%v, note %q", err, p.Pod.Containers[0].LogNote)
	}
}

// Kubernetes 1.34 takes limits for the pod as a whole, beside the ones of its containers.
func TestLimitsOfThePod(t *testing.T) {
	pod := podOOM()
	if got := summarizePod(pod).Limits; got != nil {
		t.Errorf("limits of a pod without them: %v", got)
	}
	pod.Spec.Resources = &corev1.ResourceRequirements{Limits: corev1.ResourceList{corev1.ResourceMemory: resource.MustParse("128Mi")}}
	if got := summarizePod(pod).Limits; got["memory"] != "128Mi" {
		t.Errorf("limits = %v", got)
	}
}

// metrics.k8s.io is read by its path, so the answer is parsed here and not by client-go.
func TestMetricsAnswers(t *testing.T) {
	answer := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if answer == "" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, strings.ReplaceAll(answer, "PATH", r.URL.Path))
	}))
	defer srv.Close()
	cs, err := kubernetes.NewForConfig(&rest.Config{Host: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	answer = `{"timestamp":"2026-12-16T09:00:00-03:00","window":"15s","containers":[{"name":"PATH","usage":{"cpu":"5m","memory":"10Mi"}}]}`
	pod, err := podMetricsViaAPI(cs)(t.Context(), "lab", "api-1")
	if err != nil || pod.Window != "15s" || pod.Containers["/apis/metrics.k8s.io/v1beta1/namespaces/lab/pods/api-1"]["memory"] != "10Mi" || pod.Timestamp.Format(time.RFC3339) != "2026-12-16T12:00:00Z" {
		t.Errorf("pod: %+v, %v", pod, err)
	}
	answer = `{"timestamp":"2026-12-16T12:00:00Z","window":"15s","usage":{"PATH":"1"}}`
	node, err := nodeMetricsViaAPI(cs)(t.Context(), "n1")
	if err != nil || node.Usage["/apis/metrics.k8s.io/v1beta1/nodes/n1"] != "1" {
		t.Errorf("node: %+v, %v", node, err)
	}
	for _, answer = range []string{"", "<html>"} {
		if pod, err := podMetricsViaAPI(cs)(t.Context(), "lab", "api-1"); err == nil || pod != nil {
			t.Errorf("%q: pod %+v, %v", answer, pod, err)
		}
		if node, err := nodeMetricsViaAPI(cs)(t.Context(), "n1"); err == nil || node != nil {
			t.Errorf("%q: node %+v, %v", answer, node, err)
		}
	}
}

func TestStamp(t *testing.T) {
	// A server, because the fake client answers even when the context has ended.
	version := http.StatusOK
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(version)
		fmt.Fprint(w, `{"major":"1","minor":"37","gitVersion":"v1.37.0"}`)
	}))
	defer api.Close()
	cs, err := kubernetes.NewForConfig(&rest.Config{Host: api.URL})
	if err != nil {
		t.Fatal(err)
	}
	c := New(cs)
	ended, cancel := context.WithCancel(t.Context())
	cancel() // the collection may have ended by its deadline
	p := &evidence.Package{}
	c.Stamp(ended, p, "lab", "v1")
	if p.Context != "lab" || p.CLIVersion != "v1" || p.ClusterVersion != "v1.37.0" || len(p.Gaps) != 0 {
		t.Errorf("%+v", p)
	}
	version = http.StatusForbidden
	p = &evidence.Package{}
	c.Stamp(t.Context(), p, "lab", "v1")
	if p.ClusterVersion != "" || len(p.Gaps) != 1 || p.Gaps[0].Code != evidence.GapClusterVersionUnavailable {
		t.Errorf("without the version: %+v", p)
	}
}

func TestTemporary(t *testing.T) {
	status := func(code int) error {
		return apierrors.NewGenericServerResponse(code, "get", schema.GroupResource{}, "x", "", 0, true)
	}
	for _, c := range []struct {
		err  error
		want bool
	}{
		{nil, false},
		{status(404), false}, {status(403), false}, {status(429), true}, {status(499), false}, {status(500), true}, {status(503), true},
		{fmt.Errorf("reading: %w", status(503)), true},
		{context.DeadlineExceeded, true}, {context.Canceled, false},
		{&url.Error{Op: "Get", URL: "https://api", Err: errors.New("connection refused")}, true},
		{errors.New("client rate limiter Wait returned an error: rate: Wait(n=1) would exceed context deadline"), true},
		{errors.New("pod not found"), false},
	} {
		if got := Temporary(c.err); got != c.want {
			t.Errorf("%v = %t", c.err, got)
		}
	}
	// Without a timeout, or a package, there is nothing to mark.
	ended, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	p := &evidence.Package{}
	p.Gap(evidence.GapPodsNotListed, "context deadline exceeded")
	if n := (&Collector{}).MarkTimeout(ended, p); n != 0 || p.Gaps[0].Text != "context deadline exceeded" {
		t.Errorf("without a timeout: %d, %+v", n, p.Gaps)
	}
	if n := (&Collector{Timeout: time.Second}).MarkTimeout(ended, nil); n != 0 {
		t.Errorf("without a package: %d", n)
	}
}

func TestPodsOfANode(t *testing.T) {
	pod := func(ns, name string, restarts ...int32) corev1.Pod {
		p := corev1.Pod{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
		for i, n := range restarts {
			p.Status.ContainerStatuses = append(p.Status.ContainerStatuses, corev1.ContainerStatus{Name: fmt.Sprint(i), RestartCount: n})
		}
		return p
	}
	names := func(ps []evidence.PodSummary) string {
		var out []string
		for _, p := range ps {
			out = append(out, p.Namespace+"/"+p.Name)
		}
		return strings.Join(out, " ")
	}
	pods := []corev1.Pod{pod("b", "y", 1), pod("b", "x", 1), pod("a", "z", 1), pod("c", "w", 2, 3), pod("a", "none")}
	const order = "c/w a/z b/x b/y a/none"
	for max, want := range map[int]string{0: order, 5: order, 2: "c/w a/z"} {
		got := nodePods(pods, max)
		if names(got) != want || got[0].Restarts != 5 {
			t.Errorf("max %d: %s, %d restarts", max, names(got), got[0].Restarts)
		}
	}
	waiting := pod("a", "b", 0)
	waiting.Status.ContainerStatuses[0].State.Waiting = &corev1.ContainerStateWaiting{Reason: "ErrImagePull"}
	if got := nodePods([]corev1.Pod{waiting}, 0); got[0].LastReason != "ErrImagePull" {
		t.Errorf("reason of a container that never ran: %+v", got)
	}
	// The containers wait for the init container: its reason is the cause.
	wait := func(reason string) corev1.ContainerStatus {
		return corev1.ContainerStatus{State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: reason}}}
	}
	running := corev1.ContainerStatus{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}}
	for want, init := range map[string][]corev1.ContainerStatus{
		"ImagePullBackOff": {wait("ImagePullBackOff"), wait("PodInitializing")},
		"ErrImagePull":     {running, wait("ErrImagePull")},
		"PodInitializing":  {running, wait("PodInitializing")},
	} {
		waiting.Status.InitContainerStatuses = init
		waiting.Status.ContainerStatuses[0] = wait("PodInitializing")
		if got := nodePods([]corev1.Pod{waiting}, 0); got[0].LastReason != want {
			t.Errorf("reason with the init container in %s: %q", want, got[0].LastReason)
		}
	}

	all := []evidence.PodSummary{
		{Namespace: "mine", Name: "small", Phase: "Running", Ready: "1/1", MemoryRequest: "1Mi"},
		{Namespace: "x", Name: "unready", Phase: "Running", Ready: "0/1"},
		{Namespace: "x", Name: "pending", Phase: "Pending", Ready: "0/1"},
		{Namespace: "x", Name: "finished", Phase: "Succeeded", Ready: "0/1"},
		{Namespace: "x", Name: "restarted", Phase: "Running", Ready: "1/1", Restarts: 1},
		{Namespace: "x", Name: "odd", Phase: "Running", Ready: "?"},
		{Namespace: "x", Name: "medium", Phase: "Running", Ready: "1/1", MemoryRequest: "900Mi"},
		{Namespace: "x", Name: "large", Phase: "Running", Ready: "1/1", MemoryRequest: "1Gi"},
		{Namespace: "x", Name: "as-large", Phase: "Running", Ready: "1/1", MemoryRequest: "1Gi"},
		{Namespace: "kube-system", Name: "aws-node-x7k2p", Phase: "Running", Ready: "1/1"},
	}
	for max, want := range map[int]string{
		0: "mine/small x/unready x/pending x/restarted kube-system/aws-node-x7k2p",
		1: "mine/small x/unready x/pending x/restarted x/large kube-system/aws-node-x7k2p",
		3: "mine/small x/unready x/pending x/restarted x/medium x/large x/as-large kube-system/aws-node-x7k2p",
	} {
		if got := names(selectNodePods(all, "mine", max)); got != want {
			t.Errorf("max %d: %s", max, got)
		}
	}
}

func TestNodeSummary(t *testing.T) {
	n := testNode("worker-1")
	n.Spec.Taints = []corev1.Taint{{Key: "team", Value: "data", Effect: corev1.TaintEffectNoExecute}, {Key: "only-key", Effect: corev1.TaintEffectNoSchedule}}
	started := testEvent("ev-1", "default", "Node", "worker-1", "worker-1", "Synced", "Node synced successfully", t0)
	started.Type = corev1.EventTypeNormal
	restarted := testEvent("ev-5", "default", "Node", "worker-1", "worker-1", "Starting", "Starting kubelet.", t0)
	restarted.Type = corev1.EventTypeNormal
	disk := testEvent("ev-6", "default", "Node", "worker-1", "worker-1", "InvalidDiskCapacity", "invalid capacity 0", t0)
	image := testEvent("ev-2", "default", "Node", "worker-1", "worker-1", "ImageGCFailed", "no space", t0)
	other := testEvent("ev-3", "default", "Node", "worker-2", "worker-2", "NodeNotReady", "x", t0)
	sameName := testEvent("ev-4", "default", "Pod", "worker-1", "worker-1", "Failed", "x", t0)
	c, _ := testCollector(podOOM(), n, started, restarted, disk, image, other, sameName)
	p, err := c.CollectNode(t.Context(), "worker-1")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.Node.Taints, []string{"team=data:NoExecute", "only-key:NoSchedule"}) || !slices.Contains(p.RawFiles, "raw/node.yaml") {
		t.Errorf("taints %v, files %v", p.Node.Taints, p.RawFiles)
	}
	if len(p.Events) != 4 {
		t.Errorf("events of the node: %+v", p.Events)
	}
	// In the package of a pod, only what may explain the pod.
	if p, err = c.CollectPod(t.Context(), "lab", "oomkill-abc"); err != nil {
		t.Fatal(err)
	}
	var reasons []string
	for _, e := range p.Events {
		if e.Object != "Pod/oomkill-abc" {
			reasons = append(reasons, e.Object+" "+e.Reason)
		}
	}
	slices.Sort(reasons)
	if want := []string{"Node/worker-1 ImageGCFailed", "Node/worker-1 InvalidDiskCapacity", "Node/worker-1 Starting"}; !slices.Equal(reasons, want) {
		t.Errorf("events of the node in the package of a pod: %q, want %q", reasons, want)
	}
}

func TestSidecarCountsWhenItStarted(t *testing.T) {
	always := corev1.ContainerRestartPolicyAlways
	for _, c := range []struct {
		name    string
		ready   bool
		started *bool
		want    string
	}{{"proxy", true, ptr(true), "2/2"}, {"proxy", false, ptr(true), "1/2"}, {"proxy", true, ptr(false), "1/2"}, {"proxy", true, nil, "1/2"}, {"init", true, ptr(true), "1/2"}} {
		pod := &corev1.Pod{
			Spec: corev1.PodSpec{InitContainers: []corev1.Container{{Name: "init"}, {Name: "proxy", RestartPolicy: &always}}, Containers: []corev1.Container{{Name: "app"}}},
			Status: corev1.PodStatus{ContainerStatuses: []corev1.ContainerStatus{{Name: "app", Ready: true}},
				InitContainerStatuses: []corev1.ContainerStatus{{Name: c.name, Ready: c.ready, Started: c.started}}},
		}
		if got := readyCount(pod); got != c.want {
			t.Errorf("%+v: %s", c, got)
		}
	}
}

func TestParametersAndNotes(t *testing.T) {
	c := &Collector{Now: func() time.Time { return t0 }}
	if got := c.newRun("pod", "a/b").p.Parameters.Access; got != AccessPersonal {
		t.Errorf("access: %q", got)
	}
	c.Access = AccessSession
	if got := c.newRun("pod", "a/b").p.Parameters.Access; got != AccessSession {
		t.Errorf("access: %q", got)
	}
	run := c.newRun("pod", "a/b")
	run.addLogNote("app", evidence.LogNoteNeverStarted, "no pod yet")
	run.p.Pod = &evidence.Pod{Containers: []evidence.Container{{Name: "app"}, {Name: "agent"}}}
	run.addLogNote("app", evidence.LogNoteCurrentEmpty, "current log empty")
	run.addLogNote("app", evidence.LogNotePreviousEmpty, "previous log empty")
	if a, b := run.p.Pod.Containers[0].LogNote, run.p.Pod.Containers[1].LogNote; a != "current log empty; previous log empty" || b != "" {
		t.Errorf("notes %q and %q", a, b)
	}
	if got := run.p.Pod.Containers[0].LogNoteCodes; !slices.Equal(got, []string{evidence.LogNoteCurrentEmpty, evidence.LogNotePreviousEmpty}) {
		t.Errorf("codes %q", got)
	}
}

// The owners say how many replicas are ready, out of how many. Without the number in the
// object, the API server means 1.
func TestOwners(t *testing.T) {
	collectOwners := func(change func(rs, dep runtimeObject), objs []runtimeObject) []evidence.Owner {
		change(objs[1], objs[0])
		c, _ := testCollector(objs...)
		p, err := c.CollectPod(t.Context(), "prod", "api-5d4f8b7c9-zzzzz")
		if err != nil {
			t.Fatal(err)
		}
		return p.Pod.Owners
	}
	objects := func() []runtimeObject {
		objs := fixtureDeploy("prod")
		pod := objs[4].(*corev1.Pod).DeepCopy()
		pod.Name, pod.OwnerReferences = "api-5d4f8b7c9-zzzzz", controller("ReplicaSet", "api-5d4f8b7c9", "prod-api-5d4f8b7c9")
		return []runtimeObject{objs[0], objs[1], pod}
	}
	for name, c := range map[string]struct {
		change  func(rs, dep runtimeObject)
		details []string
	}{
		"with the numbers": {func(rs, _ runtimeObject) { rs.(*appsv1.ReplicaSet).Status.ReadyReplicas = 2 },
			[]string{"ReplicaSet/api-5d4f8b7c9 replicas ready 2/3", "Deployment/api replicas ready 1/3, updated 3"}},
		"without them": {func(rs, dep runtimeObject) {
			rs.(*appsv1.ReplicaSet).Spec.Replicas, dep.(*appsv1.Deployment).Spec.Replicas = nil, nil
		}, []string{"ReplicaSet/api-5d4f8b7c9 replicas ready 0/1", "Deployment/api replicas ready 1/1, updated 3"}},
		"another controller": {func(rs, _ runtimeObject) {
			rs.(*appsv1.ReplicaSet).OwnerReferences = controller("Rollout", "api", "u-rollout")
		}, []string{"ReplicaSet/api-5d4f8b7c9 replicas ready 0/3", "Rollout/api "}},
		"no controller": {func(rs, _ runtimeObject) { rs.(*appsv1.ReplicaSet).OwnerReferences = nil },
			[]string{"ReplicaSet/api-5d4f8b7c9 replicas ready 0/3"}},
	} {
		var got []string
		for _, o := range collectOwners(c.change, objects()) {
			got = append(got, o.Kind+"/"+o.Name+" "+o.Detail)
			// The same numbers, for who does not read the text.
			numbers := ""
			if o.Ready != nil && o.Desired != nil {
				numbers = fmt.Sprintf("replicas ready %d/%d", *o.Ready, *o.Desired)
			}
			if o.Updated != nil {
				numbers += fmt.Sprintf(", updated %d", *o.Updated)
			}
			if numbers != o.Detail {
				t.Errorf("%s: %s/%s has %q in the fields and %q in the text", name, o.Kind, o.Name, numbers, o.Detail)
			}
		}
		if !slices.Equal(got, c.details) {
			t.Errorf("%s: %q, want %q", name, got, c.details)
		}
	}
}

// Of an owner that is not a ReplicaSet, only the events are read, by its UID, and never the
// object. A static pod is owned by its node, whose events the package already has.
func TestOwnerEvents(t *testing.T) {
	collected := func(kind string, refuse bool) (*evidence.Package, map[string]int) {
		pod := podOOM()
		pod.OwnerReferences = controller(kind, "web", "owner-uid")
		c, _ := testCollector(pod, testNode("worker-1"),
			testEvent("e1", "lab", kind, "web", "owner-uid", "FailedCreate", "exceeded quota", t0),
			testEvent("e2", "lab", kind, "web", "earlier-uid", "FailedDelete", "of an earlier one with the same name", t0))
		asked := countRequests(c)
		if refuse {
			c.CS.(*fake.Clientset).PrependReactor("list", "events", func(k8stesting.Action) (bool, runtime.Object, error) {
				return true, nil, errors.New("refused")
			})
		}
		p, err := c.CollectPod(t.Context(), "lab", pod.Name)
		if err != nil {
			t.Fatal(err)
		}
		return p, asked
	}
	for kind, want := range map[string]string{"StatefulSet": "FailedCreate", "DaemonSet": "FailedCreate", "Job": "FailedCreate", "Node": ""} {
		p, asked := collected(kind, false)
		var got []string
		for _, e := range p.Events {
			got = append(got, e.Reason)
		}
		if strings.Join(got, " ") != want || len(p.Pod.Owners) != 1 {
			t.Errorf("%s: events %q, want %q; owners %+v", kind, got, want, p.Pod.Owners)
		}
		for request := range asked {
			if strings.Contains(request, "statefulsets") || strings.Contains(request, "daemonsets") || strings.Contains(request, "jobs") {
				t.Errorf("%s: the owner was read: %s", kind, request)
			}
		}
	}
	p, _ := collected("StatefulSet", true)
	if !slices.ContainsFunc(p.Gaps, func(g evidence.Item) bool {
		return g.Code == evidence.GapEventsNotListed && strings.Contains(g.Text, "events of StatefulSet web not listed: refused")
	}) {
		t.Errorf("gaps %+v", p.Gaps)
	}
}

// The finalizers are in the package only while they matter.
func TestFinalizers(t *testing.T) {
	pod := podOOM()
	pod.Finalizers = []string{"example.com/cleanup"}
	if got := summarizePod(pod).Finalizers; got != nil {
		t.Errorf("not being deleted: %q", got)
	}
	pod.DeletionTimestamp = &metav1.Time{Time: t0}
	if got := summarizePod(pod).Finalizers; !slices.Equal(got, pod.Finalizers) {
		t.Errorf("being deleted: %q", got)
	}
}

func TestReplicaSetsAndOldPod(t *testing.T) {
	objs := fixtureDeploy("prod")
	objs[1].(*appsv1.ReplicaSet).Spec.Replicas = ptr(int32(0))
	c, _ := testCollector(objs...)
	p, err := c.CollectDeployment(t.Context(), "prod", "api", 1)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, rs := range p.Deployment.ReplicaSets {
		got = append(got, fmt.Sprintf("%s desired %d current %t", rs.Revision, rs.Desired, rs.Current))
	}
	if want := []string{"2 desired 3 current true", "1 desired 0 current false"}; !slices.Equal(got, want) {
		t.Errorf("ReplicaSets %q, want %q", got, want)
	}

	// The events of a pod that is gone, and not those of another object with its name.
	gone := "api-7c9f8d6b5-ddddd"
	for name, c := range map[string]struct {
		kind, object string
		want         bool // the gap: no events left
	}{"of the pod": {"Pod", gone, false}, "of another pod": {"Pod", "api-7c9f8d6b5-eeeee", true}, "of another kind": {"Job", gone, true}} {
		col, _ := testCollector(append(fixtureDeploy("prod"), testEvent("ev", "prod", c.kind, c.object, "u-gone", "Killing", "x", t0))...)
		p, err := col.Collect(t.Context(), Request{Input: "prod/" + gone, MaxPods: 1})
		if err != nil {
			t.Fatal(err)
		}
		if p.HasGap(evidence.GapEventsExpired) != c.want {
			t.Errorf("%s: gaps %+v", name, p.Gaps)
		}
	}
}

func TestHolderNames(t *testing.T) {
	event := func(reason string, at time.Duration, volume, pods string) evidence.Event {
		when := t0.Add(at)
		return evidence.Event{Reason: reason, LastSeen: &when, Message: `Multi-Attach error for volume "` + volume + `" Volume is already used by pod(s) ` + pods}
	}
	const attach = "FailedAttachVolume"
	for name, c := range map[string]struct {
		events []evidence.Event
		volume string
		want   []string
	}{
		"the newest, last":  {[]evidence.Event{event(attach, 0, "pv-1", "a"), event(attach, time.Minute, "pv-1", "b, c")}, "pv-1", []string{"b", "c"}},
		"the newest, first": {[]evidence.Event{event(attach, time.Minute, "pv-1", "b"), event(attach, 0, "pv-1", "a")}, "pv-1", []string{"b"}},
		"another reason":    {[]evidence.Event{event("FailedMount", 0, "pv-1", "a")}, "pv-1", nil},
		"another volume":    {[]evidence.Event{event(attach, 0, "pv-1", "a"), event(attach, time.Minute, "pv-2", "b")}, "pv-1", []string{"a"}},
		"no volume yet":     {[]evidence.Event{event(attach, 0, "", "a")}, "", nil},
		"four pods":         {[]evidence.Event{event(attach, 0, "pv-1", "a, b, c, d")}, "pv-1", []string{"a", "b", "c"}},
	} {
		if got := holderNames(c.events, c.volume); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	for want, pod := range map[string]*corev1.Pod{
		"":                    {},
		"Deployment/web":      {ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"pod-template-hash": "5f6d"}, OwnerReferences: controller("ReplicaSet", "web-5f6d", "u")}},
		"ReplicaSet/web":      {ObjectMeta: metav1.ObjectMeta{OwnerReferences: controller("ReplicaSet", "web", "u")}},
		"ReplicaSet/web-":     {ObjectMeta: metav1.ObjectMeta{OwnerReferences: controller("ReplicaSet", "web-", "u")}},
		"ReplicaSet/other":    {ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"pod-template-hash": "5f6d"}, OwnerReferences: controller("ReplicaSet", "other", "u")}},
		"StatefulSet/db-5f6d": {ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"pod-template-hash": "5f6d"}, OwnerReferences: controller("StatefulSet", "db-5f6d", "u")}},
	} {
		if got := controllerOf(pod); got != want {
			t.Errorf("controller %q, want %q", got, want)
		}
	}
}

// A kubelet that did not answer is asked again after a minute.
func TestSilentKubeletForAMinute(t *testing.T) {
	now := t0
	c := &Collector{Now: func() time.Time { return now }}
	if c.silentKubelet("n1") {
		t.Error("silent before the first try")
	}
	c.rememberSilent("n1")
	for after, want := range map[time.Duration]bool{0: true, silentFor - time.Second: true, silentFor: false} {
		if now = t0.Add(after); c.silentKubelet("n1") != want || c.silentKubelet("n2") {
			t.Errorf("after %s: silent %t", after, !want)
		}
	}
}

// The search in all namespaces.
func TestSearchedTarget(t *testing.T) {
	deploy := func(ns, name string) *appsv1.Deployment {
		return &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns, UID: typesUID(ns + "-" + name)},
			Spec: appsv1.DeploymentSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "x"}}}}
	}
	// --type deploy with the name of a pod: nothing is derived, in any namespace.
	c, _ := testCollector(deploy("prod", "api"))
	if _, err := c.Collect(t.Context(), Request{Input: "api-7c9f8d6b5-ddddd", Kind: KindDeploy}); err == nil || !strings.Contains(err.Error(), "in any namespace") {
		t.Errorf("--type deploy: %v", err)
	}
	// The target was removed between the search and the reading.
	c, _ = testCollector(podOOM(), testNode("worker-1"))
	c.CS.(*fake.Clientset).PrependReactor("get", "pods", func(k8stesting.Action) (bool, runtimeObject, error) {
		return true, nil, apierrors.NewNotFound(schema.GroupResource{Resource: "pods"}, "oomkill-abc")
	})
	var target *TargetError
	if p, err := c.Collect(t.Context(), Request{Input: "oomkill-abc", Kind: KindPod}); p != nil || !errors.As(err, &target) || !target.NotFound {
		t.Errorf("removed: %v, %v", p, err)
	}
	// The candidates come sorted, whatever the order of the API server.
	long := strings.Repeat("a", 60)
	c, _ = testCollector()
	c.CS.(*fake.Clientset).PrependReactor("list", "deployments", func(k8stesting.Action) (bool, runtimeObject, error) {
		return true, &appsv1.DeploymentList{Items: []appsv1.Deployment{*deploy("prod", long+"-y"), *deploy("prod", long+"-x"), *deploy("dev", long+"-z")}}, nil
	})
	got, err := c.deploymentsOwning(t.Context(), "", long[:58])
	if err != nil || len(got) != 3 || got[0].Namespace != "dev" || got[1].Name != long+"-x" || got[2].Name != long+"-y" {
		t.Errorf("candidates %v, %v", got, err)
	}
	if !ownsTruncated(long[:58], long[:58]) {
		t.Error("a Deployment with exactly the part kept")
	}
}
