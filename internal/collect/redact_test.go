package collect

import (
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestPodYAMLRedige(t *testing.T) {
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

	dados, err := PodYAML(pod)
	if err != nil {
		t.Fatal(err)
	}
	s := string(dados)
	for _, proibido := range []string{"vazou", "last-applied-configuration", "managedFields"} {
		if strings.Contains(s, proibido) {
			t.Errorf("yaml contém %q:\n%s", proibido, s)
		}
	}
	for _, esperado := range []string{"DB_SENHA", "INIT_TOKEN", ValorRedigido, "secretKeyRef", "outra: mantida", "kind: Pod"} {
		if !strings.Contains(s, esperado) {
			t.Errorf("yaml deveria conter %q:\n%s", esperado, s)
		}
	}
	if pod.Spec.Containers[0].Env[0].Value != "vazou-app" {
		t.Error("RedigirPod não pode alterar o objeto original")
	}
}

// Probes e lifecycle hooks também vão para o YAML bruto: exec e headers de
// httpGet precisam do mesmo tratamento que command e args.
func TestYAMLRedigeProbesELifecycle(t *testing.T) {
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

	dadosPod, err := PodYAML(pod)
	if err != nil {
		t.Fatal(err)
	}
	dadosDeploy, err := DeploymentYAML(deploy)
	if err != nil {
		t.Fatal(err)
	}
	for nome, dados := range map[string][]byte{"pod.yaml": dadosPod, "deployment.yaml": dadosDeploy} {
		s := string(dados)
		if strings.Contains(s, "vazou") {
			t.Errorf("%s contém credencial:\n%s", nome, s)
		}
		for _, mantido := range []string{"redis-cli", "/saude", "application/json", "registrar", "X-Api-Key"} {
			if !strings.Contains(s, mantido) {
				t.Errorf("%s perdeu %q, que não é credencial", nome, mantido)
			}
		}
	}
	if pod.Spec.Containers[0].LivenessProbe.Exec.Command[2] != "redis-cli --password=vazou-liveness ping" {
		t.Error("a redação alterou o pod original em vez de uma cópia")
	}
}
