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
	redigirAnotacoes(c.Annotations)
	redigirSpec(&c.Spec)
	return c
}

// redigirAnotacoes esconde valores de anotações cujo nome sugere credencial.
func redigirAnotacoes(a map[string]string) {
	for k := range a {
		if chaveAnotacaoSensivel.MatchString(k) {
			a[k] = ValorRedigido
		}
	}
}

// redigirSpec redige env e mascara credenciais em command e args (ex.: --password=...).
func redigirSpec(s *corev1.PodSpec) {
	for i := range s.InitContainers {
		redigirContainer(&s.InitContainers[i].Env, s.InitContainers[i].Command, s.InitContainers[i].Args)
	}
	for i := range s.Containers {
		redigirContainer(&s.Containers[i].Env, s.Containers[i].Command, s.Containers[i].Args)
	}
	for i := range s.EphemeralContainers {
		c := &s.EphemeralContainers[i]
		redigirContainer(&c.Env, c.Command, c.Args)
	}
}

func redigirContainer(env *[]corev1.EnvVar, listas ...[]string) {
	redigirEnv(*env)
	for _, l := range listas {
		for i := range l {
			l[i] = string(MascararCredenciais([]byte(l[i])))
		}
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
	c.Status.Images = nil // cache de imagens do nó: volume grande, sem relação com o incidente
	delete(c.Annotations, corev1.LastAppliedConfigAnnotation)
	return yaml.Marshal(c)
}

// DeploymentYAML aplica a mesma redação ao template de pod do Deployment.
func DeploymentYAML(d *appsv1.Deployment) ([]byte, error) {
	c := d.DeepCopy()
	c.APIVersion, c.Kind = "apps/v1", "Deployment"
	c.ManagedFields = nil
	delete(c.Annotations, corev1.LastAppliedConfigAnnotation)
	redigirAnotacoes(c.Annotations)
	redigirAnotacoes(c.Spec.Template.Annotations)
	redigirSpec(&c.Spec.Template.Spec)
	return yaml.Marshal(c)
}
