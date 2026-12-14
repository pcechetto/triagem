package collect

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"
)

const ValorRedigido = "[REDIGIDO]"

// RedigirPod devolve uma cópia do pod segura para gravar em disco:
//   - env[].value vira [REDIGIDO] (o nome da variável fica; valueFrom guarda só
//     a referência ao Secret ou ConfigMap, nunca o valor);
//   - remove a anotação last-applied-configuration, que repete o spec inteiro,
//     valores de env incluídos;
//   - remove managedFields (ruído).
func RedigirPod(pod *corev1.Pod) *corev1.Pod {
	c := pod.DeepCopy()
	c.APIVersion, c.Kind = "v1", "Pod"
	c.ManagedFields = nil
	delete(c.Annotations, corev1.LastAppliedConfigAnnotation)
	redigirSpec(&c.Spec)
	return c
}

func redigirSpec(s *corev1.PodSpec) {
	for i := range s.InitContainers {
		redigirEnv(s.InitContainers[i].Env)
	}
	for i := range s.Containers {
		redigirEnv(s.Containers[i].Env)
	}
	for i := range s.EphemeralContainers {
		redigirEnv(s.EphemeralContainers[i].Env)
	}
}

func redigirEnv(env []corev1.EnvVar) {
	for i := range env {
		if env[i].Value != "" {
			env[i].Value = ValorRedigido
		}
	}
}

func PodYAML(pod *corev1.Pod) ([]byte, error) {
	return yaml.Marshal(RedigirPod(pod))
}

func NoYAML(no *corev1.Node) ([]byte, error) {
	c := no.DeepCopy()
	c.APIVersion, c.Kind = "v1", "Node"
	c.ManagedFields = nil
	delete(c.Annotations, corev1.LastAppliedConfigAnnotation)
	return yaml.Marshal(c)
}

// DeploymentYAML aplica a mesma redação ao template de pod do Deployment.
func DeploymentYAML(d *appsv1.Deployment) ([]byte, error) {
	c := d.DeepCopy()
	c.APIVersion, c.Kind = "apps/v1", "Deployment"
	c.ManagedFields = nil
	delete(c.Annotations, corev1.LastAppliedConfigAnnotation)
	redigirSpec(&c.Spec.Template.Spec)
	return yaml.Marshal(c)
}
