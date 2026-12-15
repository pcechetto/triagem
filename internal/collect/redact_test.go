package collect

import (
	"strings"
	"testing"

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
