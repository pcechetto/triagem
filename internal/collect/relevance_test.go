package collect

import (
	"context"
	"slices"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/pcechetto/triagem/internal/evidence"
)

func TestMaskCredentials(t *testing.T) {
	cases := map[string]string{
		"Authorization: Bearer abcdefgh12345678":                                        "Bearer [MASKED]",
		"token=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.abcdefghijk":                    "[MASKED",
		"jdbc:postgresql://app:hunter2@db:5432/x":                                       "app:[MASKED]@db",
		`{"password": "hunter2", "user": "app"}`:                                        `"password": "[MASKED]"`,
		"DB_SENHA=hunter2 starting":                                                     "DB_SENHA=[MASKED]",
		"key AKIAABCDEFGHIJKLMNOP used":                                                 "[MASKED: aws key]",
		"-----BEGIN RSA PRIVATE KEY-----\nMIIB\nhunter2\n-----END RSA PRIVATE KEY-----": "[MASKED: private key]",
	}
	for input, want := range cases {
		got := string(MaskCredentials([]byte(input)))
		if !strings.Contains(got, want) || strings.Contains(got, "hunter2") || strings.Contains(got, "abcdefgh12345678") {
			t.Errorf("MaskCredentials(%q) = %q; expected to contain %q", input, got, want)
		}
	}
	// The common text must not be altered.
	common := "GET /healthz 200; erro de conexão com o banco; token de cancelamento expirou"
	if string(MaskCredentials([]byte(common))) != common {
		t.Errorf("text without credentials was changed: %q", MaskCredentials([]byte(common)))
	}
}

// A marker placed by an earlier pattern is not a value for the key=value
// pattern: token=<jwt> used to become "token=[MASKED] jwt]".
func TestMaskCredentialsKeepsMarkers(t *testing.T) {
	cases := map[string]string{
		"token=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.abcdefghijk ok":                         "token=[MASKED: jwt] ok",
		"aws_access_key_id=AKIAABCDEFGHIJKLMNOP ok":                                             "aws_access_key_id=[MASKED: aws key] ok",
		`"private_key": "-----BEGIN RSA PRIVATE KEY-----\nMIIB\n-----END RSA PRIVATE KEY-----"`: `"private_key": "[MASKED: private key]"`,
		"password=[hunter2] ok":      "password=[MASKED] ok",
		"password=[MASKEDhunter2 ok": "password=[MASKED] ok",
	}
	for input, want := range cases {
		got := string(MaskCredentials([]byte(input)))
		if got != want {
			t.Errorf("MaskCredentials(%q) = %q; expected %q", input, got, want)
		}
		if again := string(MaskCredentials([]byte(got))); again != got {
			t.Errorf("masking twice changed %q into %q", got, again)
		}
	}
}

func TestCondensingAndErrorLines(t *testing.T) {
	var lines []string
	lines = append(lines, "2026-12-14T15:00:00.000000001Z ERROR java.lang.IllegalStateException: pool esgotado")
	for i := 0; i < 40; i++ {
		lines = append(lines, "2026-12-14T15:00:01.00000000"+string(rune('0'+i%10))+"Z 10.0.0.1 - - [14/Dec/2026:15:00:01 +0000] \"GET /healthz HTTP/1.1\" 200")
	}
	lines = append(lines, "2026-12-14T15:00:02Z aplicação encerrando")
	excerpt, start := condenseTail(lines, 2)
	if len(excerpt) != 2 || !strings.Contains(excerpt[0], "[repeated 40 times]") || !strings.Contains(excerpt[1], "encerrando") {
		t.Fatalf("unexpected condensing: %q", excerpt)
	}
	errLines := errorLines(lines[:start])
	if len(errLines) != 1 || !strings.HasPrefix(errLines[0], "L1: ") || !strings.Contains(errLines[0], "IllegalStateException") {
		t.Errorf("error line outside the excerpt not selected: %q", errLines)
	}
}

func TestEmptyAndMaskedLogInPackage(t *testing.T) {
	pod := podOOM()
	pod.Status.ContainerStatuses[0].State = corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(t0)}}
	pod.Spec.Containers[0].LivenessProbe = &corev1.Probe{
		ProbeHandler:  corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{Path: "/does-not-exist", Port: intstr.FromInt32(80)}},
		PeriodSeconds: 5, FailureThreshold: 2,
	}
	pod.Spec.Containers[0].Env = append(pod.Spec.Containers[0].Env, corev1.EnvVar{Name: "DB", ValueFrom: &corev1.EnvVarSource{
		SecretKeyRef: &corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "db"}, Key: "password"}}})
	pod.Status.ContainerStatuses[0].ImageID = "docker.io/library/python@sha256:0123456789abcdef"
	c, _ := testCollector(pod)
	c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		if o.Previous {
			return []byte("2026-12-14T15:00:00Z connecting with password=hunter2\n"), nil
		}
		return []byte("\n"), nil
	}
	p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}
	ct := p.Pod.Containers[0]
	if !strings.Contains(ct.LogNote, "current log empty") || !slices.Equal(ct.LogNoteCodes, []string{evidence.LogNoteCurrentEmpty}) || len(p.Logs) != 1 || !p.Logs[0].Previous {
		t.Errorf("empty log should become a note, without a file: note=%q logs=%+v", ct.LogNote, p.Logs)
	}
	for _, a := range p.Files {
		if strings.Contains(string(a.Content), "hunter2") {
			t.Errorf("plaintext credential in %s", a.Name)
		}
	}
	if len(ct.Probes) != 1 || ct.Probes[0].Action != "httpGet http :80/does-not-exist" || ct.Probes[0].FailureThreshold != 2 {
		t.Errorf("probe not summarized: %+v", ct.Probes)
	}
	env := map[string]string{}
	for _, e := range ct.Env {
		env[e.Name] = e.Source
	}
	if env["FAKE_PASSWORD"] != "literal, redacted" || env["DB"] != "secret db/password" {
		t.Errorf("wrong env sources: %v", env)
	}
	if ct.ImageID == "" {
		t.Error("image digest missing")
	}
}

// The kubelet answers 200 with this text when the container is already gone. A
// log line of the app with the same words has a timestamp, and is kept.
func TestKubeletAnswerIsNotALog(t *testing.T) {
	const answer = "unable to retrieve container logs for containerd://4298a8b2a250"
	c, _ := testCollector(podOOM())
	c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		if o.Previous {
			return []byte(answer), nil
		}
		return []byte("2026-12-14T15:00:00Z " + answer + "\n"), nil
	}
	p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Logs) != 1 || p.Logs[0].Previous {
		t.Errorf("logs = %+v", p.Logs)
	}
	for _, g := range p.Gaps {
		if g.Code == evidence.GapLogUnavailable && strings.Contains(g.Text, "previous log of container") && strings.Contains(g.Text, answer) {
			return
		}
	}
	t.Errorf("no gap for the previous log: %+v", p.Gaps)
}

func TestEventsAndNodePodsInPodPackage(t *testing.T) {
	n := testNode("worker-1")
	objs := []runtimeObject{n, podOOM(),
		testEvent("rotina", "default", "Node", "worker-1", "worker-1", "NodeHasSufficientMemory", "ok", t0),
		testEvent("reboot", "default", "Node", "worker-1", "worker-1", "Rebooted", "Node rebooted", t0),
	}
	objs[2].(*corev1.Event).Type = corev1.EventTypeNormal
	objs[3].(*corev1.Event).Type = corev1.EventTypeWarning
	for i, ns := range []string{"outro", "outro", "outro", "outro", "outro", "outro", "outro"} {
		mem := []string{"64Mi", "128Mi", "256Mi", "512Mi", "1Gi", "2Gi", "32Mi"}[i]
		objs = append(objs, podOnNode("vizinho-"+string(rune('a'+i)), "worker-1", corev1.PodRunning, "10m", mem, 0))
		objs[len(objs)-1].(*corev1.Pod).Namespace = ns
	}
	for _, name := range []string{"cilium-x2k4q", "cilium-operator-6d4b9c7f8-x2k4q"} {
		objs = append(objs, podOnNode(name, "worker-1", corev1.PodRunning, "10m", "16Mi", 0))
		objs[len(objs)-1].(*corev1.Pod).Namespace = "kube-system"
	}
	c, _ := testCollector(objs...)
	p, err := c.CollectPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range p.Events {
		if e.Reason == "NodeHasSufficientMemory" {
			t.Error("routine node event should not go into the pod package")
		}
	}
	// 1 from namespace lab + the agent of the network plugin + the 5 largest by memory out
	// of 7 healthy neighbors. The operator of the plugin is a neighbor as any other.
	if len(p.Node.Pods) != 7 || p.Node.PodsOmitted != 3 || p.Node.Pods[1].Name != "cilium-x2k4q" || p.Node.Pods[0].Name != "oomkill-abc" {
		t.Errorf("unexpected node pod selection: %d listed, %d omitted: %+v", len(p.Node.Pods), p.Node.PodsOmitted, p.Node.Pods)
	}
	if p.Node.Info == nil {
		t.Error("nodeInfo missing")
	}

	cn, _ := testCollector(objs...)
	pn, err := cn.CollectNode(context.Background(), "worker-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(pn.Events) != 2 || len(pn.Node.Pods) != 10 {
		t.Errorf("node package must keep all events and pods: %d events, %d pods", len(pn.Events), len(pn.Node.Pods))
	}
}

func TestOmitRepeatedExcerpt(t *testing.T) {
	logs := []evidence.Log{
		{Container: "app", Excerpt: []string{"2026-12-14T15:00:10Z starting", "2026-12-14T15:00:11Z failed X"}},
		{Container: "app", Previous: true, Excerpt: []string{"2026-12-14T14:59:10Z starting", "2026-12-14T14:59:11Z failed X"}},
		{Container: "side", Excerpt: []string{"a"}},
	}
	omitRepeatedExcerpt(logs, "app")
	if !logs[0].SameAsPrevious || len(logs[0].Excerpt) != 0 || len(logs[1].Excerpt) != 2 {
		t.Errorf("current excerpt identical to the previous one should be omitted: %+v", logs[:2])
	}
	logs[1].Excerpt[1] = "2026-12-14T14:59:11Z erro Y"
	logs[0] = evidence.Log{Container: "app", Excerpt: []string{"2026-12-14T15:00:10Z starting", "2026-12-14T15:00:11Z failed X"}}
	omitRepeatedExcerpt(logs, "app")
	if logs[0].SameAsPrevious {
		t.Error("different excerpts must not be omitted")
	}
}
