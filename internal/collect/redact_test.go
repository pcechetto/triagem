package collect

import (
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestPodYAMLRedacts(t *testing.T) {
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name: "x", Namespace: "lab",
			Annotations: map[string]string{
				corev1.LastAppliedConfigAnnotation: `{"spec":{"containers":[{"env":[{"name":"A","value":"leaked-via-annotation"}]}]}}`,
				"other":                            "kept",
			},
			ManagedFields: []metav1.ManagedFieldsEntry{{Manager: "kubectl"}},
		},
		Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "init", Env: []corev1.EnvVar{{Name: "INIT_TOKEN", Value: "leaked-init"}}}},
			Containers: []corev1.Container{{Name: "app", Args: []string{"--db=postgres://app:leaked-args@db/x", "--api-key=leaked-key"}, Env: []corev1.EnvVar{
				{Name: "DB_SENHA", Value: "leaked-app"},
				{Name: "DE_SECRET", ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "db"}, Key: "password"}}},
			}}},
			EphemeralContainers: []corev1.EphemeralContainer{{EphemeralContainerCommon: corev1.EphemeralContainerCommon{
				Name: "debug", Env: []corev1.EnvVar{{Name: "X", Value: "leaked-ephemeral"}}}}},
		},
	}

	data, err := PodYAML(pod)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, forbidden := range []string{"leaked", "last-applied-configuration", "managedFields"} {
		if strings.Contains(s, forbidden) {
			t.Errorf("yaml contains %q:\n%s", forbidden, s)
		}
	}
	for _, want := range []string{"DB_SENHA", "INIT_TOKEN", RedactedValue, "secretKeyRef", "other: kept", "kind: Pod"} {
		if !strings.Contains(s, want) {
			t.Errorf("yaml should contain %q:\n%s", want, s)
		}
	}
	if pod.Spec.Containers[0].Env[0].Value != "leaked-app" {
		t.Error("RedactPod must not change the original object")
	}
}

// Probes and lifecycle hooks also go into the raw YAML: exec and httpGet
// headers need the same treatment as command and args.
func TestYAMLRedactsProbesAndLifecycle(t *testing.T) {
	jwt := "eyJ" + "hbGciOiJIUzI1NiJ9" + ".eyJ" + "zdWIiOiIxMjM0In0" + ".leaked-signature"
	spec := corev1.PodSpec{Containers: []corev1.Container{{
		Name: "app",
		LivenessProbe: &corev1.Probe{ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{
			Command: []string{"sh", "-c", "redis-cli --password=leaked-liveness ping"}}}},
		ReadinessProbe: &corev1.Probe{ProbeHandler: corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{
			Path: "/health",
			HTTPHeaders: []corev1.HTTPHeader{
				{Name: "Authorization", Value: "Basic leaked-basic"},
				{Name: "X-Api-Key", Value: "leaked-header"},
				{Name: "X-Debug", Value: "token=leaked-generic"},
				{Name: "Accept", Value: "application/json"},
			}}}},
		StartupProbe: &corev1.Probe{ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{
			Command: []string{"check", "--bearer", "Bearer " + jwt}}}},
		Lifecycle: &corev1.Lifecycle{
			PostStart: &corev1.LifecycleHandler{Exec: &corev1.ExecAction{Command: []string{"register", "--secret=leaked-poststart"}}},
			PreStop: &corev1.LifecycleHandler{HTTPGet: &corev1.HTTPGetAction{
				HTTPHeaders: []corev1.HTTPHeader{{Name: "Cookie", Value: "session=leaked-cookie"}}}},
		},
	}}}

	pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "x", Namespace: "lab"}, Spec: spec}
	deploy := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "x", Namespace: "lab"},
		Spec: appsv1.DeploymentSpec{Template: corev1.PodTemplateSpec{Spec: *spec.DeepCopy()}}}

	podData, err := PodYAML(pod)
	if err != nil {
		t.Fatal(err)
	}
	deployData, err := DeploymentYAML(deploy)
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{"pod.yaml": podData, "deployment.yaml": deployData} {
		s := string(data)
		if strings.Contains(s, "leaked") {
			t.Errorf("%s contains a credential:\n%s", name, s)
		}
		for _, kept := range []string{"redis-cli", "/health", "application/json", "register", "X-Api-Key"} {
			if !strings.Contains(s, kept) {
				t.Errorf("%s lost %q, which is not a credential", name, kept)
			}
		}
	}
	if pod.Spec.Containers[0].LivenessProbe.Exec.Command[2] != "redis-cli --password=leaked-liveness ping" {
		t.Error("redaction changed the original pod instead of a copy")
	}
}

func TestNodeYAMLRedactsAnnotations(t *testing.T) {
	node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "n1", Annotations: map[string]string{
		corev1.LastAppliedConfigAnnotation: "leaked-via-annotation",
		"example.com/join-token":           "leaked-token",
		"example.com/zone":                 "kept",
	}}}
	data, err := NodeYAML(node)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	if strings.Contains(s, "leaked") {
		t.Errorf("node.yaml contains a credential:\n%s", s)
	}
	for _, want := range []string{"example.com/join-token: '" + RedactedValue + "'", "example.com/zone: kept"} {
		if !strings.Contains(s, want) {
			t.Errorf("node.yaml should contain %q:\n%s", want, s)
		}
	}
	if node.Annotations["example.com/join-token"] != "leaked-token" {
		t.Error("NodeYAML must not change the original object")
	}
}

func TestSafeLabels(t *testing.T) {
	in := map[string]string{
		"severity": "warning", "db_password": "leaked-by-name", "note": "Bearer leaked-by-value-123",
		"multi": "a\nb\x1b[31m", "long": strings.Repeat("x", 1000),
	}
	got := SafeLabels(in)
	if got["severity"] != "warning" || got["db_password"] != RedactedValue || got["note"] != "Bearer "+Masked || got["multi"] != "a b [31m" {
		t.Errorf("labels = %v", got)
	}
	if n := len([]rune(got["long"])); n > maxLabelChars+1 {
		t.Errorf("long label kept %d characters", n)
	}
	if in["db_password"] != "leaked-by-name" {
		t.Error("SafeLabels must not change the original map")
	}
	many := map[string]string{}
	for i := range 200 {
		many[strings.Repeat("k", i+1)] = "v"
	}
	if n := len(SafeLabels(many)); n != maxLabels {
		t.Errorf("%d labels kept, want %d", n, maxLabels)
	}
}
