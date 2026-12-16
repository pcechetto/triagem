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
				corev1.LastAppliedConfigAnnotation: `{"spec":{"containers":[{"env":[{"name":"A","value":"vazou-pela-anotacao"}]}]}}`,
				"outra":                            "mantida",
			},
			ManagedFields: []metav1.ManagedFieldsEntry{{Manager: "kubectl"}},
		},
		Spec: corev1.PodSpec{
			InitContainers: []corev1.Container{{Name: "init", Env: []corev1.EnvVar{{Name: "INIT_TOKEN", Value: "vazou-init"}}}},
			Containers: []corev1.Container{{Name: "app", Args: []string{"--db=postgres://app:vazou-args@db/x", "--api-key=vazou-chave"}, Env: []corev1.EnvVar{
				{Name: "DB_SENHA", Value: "vazou-app"},
				{Name: "DE_SECRET", ValueFrom: &corev1.EnvVarSource{SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "db"}, Key: "senha"}}},
			}}},
			EphemeralContainers: []corev1.EphemeralContainer{{EphemeralContainerCommon: corev1.EphemeralContainerCommon{
				Name: "debug", Env: []corev1.EnvVar{{Name: "X", Value: "vazou-efemero"}}}}},
		},
	}

	data, err := PodYAML(pod)
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, forbidden := range []string{"vazou", "last-applied-configuration", "managedFields"} {
		if strings.Contains(s, forbidden) {
			t.Errorf("yaml contains %q:\n%s", forbidden, s)
		}
	}
	for _, want := range []string{"DB_SENHA", "INIT_TOKEN", RedactedValue, "secretKeyRef", "outra: mantida", "kind: Pod"} {
		if !strings.Contains(s, want) {
			t.Errorf("yaml should contain %q:\n%s", want, s)
		}
	}
	if pod.Spec.Containers[0].Env[0].Value != "vazou-app" {
		t.Error("RedactPod must not change the original object")
	}
}

// Probes and lifecycle hooks also go into the raw YAML: exec and httpGet
// headers need the same treatment as command and args.
func TestYAMLRedactsProbesAndLifecycle(t *testing.T) {
	jwt := "eyJ" + "hbGciOiJIUzI1NiJ9" + ".eyJ" + "zdWIiOiIxMjM0In0" + ".vazou-assinatura"
	spec := corev1.PodSpec{Containers: []corev1.Container{{
		Name: "app",
		LivenessProbe: &corev1.Probe{ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{
			Command: []string{"sh", "-c", "redis-cli --password=vazou-liveness ping"}}}},
		ReadinessProbe: &corev1.Probe{ProbeHandler: corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{
			Path: "/saude",
			HTTPHeaders: []corev1.HTTPHeader{
				{Name: "Authorization", Value: "Basic vazou-basic"},
				{Name: "X-Api-Key", Value: "vazou-header"},
				{Name: "X-Debug", Value: "token=vazou-generico"},
				{Name: "Accept", Value: "application/json"},
			}}}},
		StartupProbe: &corev1.Probe{ProbeHandler: corev1.ProbeHandler{Exec: &corev1.ExecAction{
			Command: []string{"check", "--bearer", "Bearer " + jwt}}}},
		Lifecycle: &corev1.Lifecycle{
			PostStart: &corev1.LifecycleHandler{Exec: &corev1.ExecAction{Command: []string{"registrar", "--secret=vazou-poststart"}}},
			PreStop: &corev1.LifecycleHandler{HTTPGet: &corev1.HTTPGetAction{
				HTTPHeaders: []corev1.HTTPHeader{{Name: "Cookie", Value: "sessao=vazou-cookie"}}}},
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
		if strings.Contains(s, "vazou") {
			t.Errorf("%s contains a credential:\n%s", name, s)
		}
		for _, kept := range []string{"redis-cli", "/saude", "application/json", "registrar", "X-Api-Key"} {
			if !strings.Contains(s, kept) {
				t.Errorf("%s lost %q, which is not a credential", name, kept)
			}
		}
	}
	if pod.Spec.Containers[0].LivenessProbe.Exec.Command[2] != "redis-cli --password=vazou-liveness ping" {
		t.Error("redaction changed the original pod instead of a copy")
	}
}
