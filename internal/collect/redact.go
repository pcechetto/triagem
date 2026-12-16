package collect

import (
	"regexp"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"
)

const RedactedValue = "[REDIGIDO]"

// RedactPod devolve uma cópia do pod segura para gravar em disco:
//   - env[].value vira [REDIGIDO] (o nome da variável fica; valueFrom guarda só
//     a referência ao Secret ou ConfigMap, nunca o valor);
//   - remove a anotação last-applied-configuration, que repete o spec inteiro,
//     valores de env incluídos;
//   - remove managedFields (ruído).
func RedactPod(pod *corev1.Pod) *corev1.Pod {
	c := pod.DeepCopy()
	c.APIVersion, c.Kind = "v1", "Pod"
	c.ManagedFields = nil
	delete(c.Annotations, corev1.LastAppliedConfigAnnotation)
	redactAnnotations(c.Annotations)
	redactSpec(&c.Spec)
	return c
}

// redactAnnotations esconde valores de anotações cujo nome sugere credencial.
func redactAnnotations(a map[string]string) {
	for k := range a {
		if sensitiveAnnotationKey.MatchString(k) {
			a[k] = RedactedValue
		}
	}
}

// redactSpec redige env e mascara credenciais em command, args, probes e
// lifecycle hooks (exec e headers de httpGet), de todos os containers.
func redactSpec(s *corev1.PodSpec) {
	for i := range s.InitContainers {
		c := &s.InitContainers[i]
		redactContainer(c.Env, c.Command, c.Args, c.LivenessProbe, c.ReadinessProbe, c.StartupProbe, c.Lifecycle)
	}
	for i := range s.Containers {
		c := &s.Containers[i]
		redactContainer(c.Env, c.Command, c.Args, c.LivenessProbe, c.ReadinessProbe, c.StartupProbe, c.Lifecycle)
	}
	for i := range s.EphemeralContainers {
		c := &s.EphemeralContainers[i]
		redactContainer(c.Env, c.Command, c.Args, c.LivenessProbe, c.ReadinessProbe, c.StartupProbe, c.Lifecycle)
	}
}

// Container e EphemeralContainer são tipos diferentes com os mesmos campos: a
// função recebe os campos, que já são da cópia feita por DeepCopy.
func redactContainer(env []corev1.EnvVar, command, args []string, liveness, readiness, startup *corev1.Probe, lc *corev1.Lifecycle) {
	redactEnv(env)
	maskList(command)
	maskList(args)
	for _, p := range []*corev1.Probe{liveness, readiness, startup} {
		if p != nil {
			redactHandler(p.Exec, p.HTTPGet)
		}
	}
	if lc != nil {
		for _, h := range []*corev1.LifecycleHandler{lc.PostStart, lc.PreStop} {
			if h != nil {
				redactHandler(h.Exec, h.HTTPGet)
			}
		}
	}
}

// sensitiveHeader: headers de httpGet cujo valor é credencial pelo próprio nome.
var sensitiveHeader = regexp.MustCompile(`(?i)^(proxy-)?authorization$|^(set-)?cookie$`)

// redactHandler trata o que ProbeHandler e LifecycleHandler têm em comum: o
// comando de exec é mascarado como command e args; o valor de um header de
// httpGet é redigido se o nome indicar credencial, senão mascarado.
func redactHandler(exec *corev1.ExecAction, get *corev1.HTTPGetAction) {
	if exec != nil {
		maskList(exec.Command)
	}
	if get != nil {
		for i := range get.HTTPHeaders {
			h := &get.HTTPHeaders[i]
			if sensitiveHeader.MatchString(h.Name) || sensitiveAnnotationKey.MatchString(h.Name) {
				h.Value = RedactedValue
			} else {
				h.Value = string(MaskCredentials([]byte(h.Value)))
			}
		}
	}
}

func maskList(l []string) {
	for i := range l {
		l[i] = string(MaskCredentials([]byte(l[i])))
	}
}

func redactEnv(env []corev1.EnvVar) {
	for i := range env {
		if env[i].Value != "" {
			env[i].Value = RedactedValue
		}
	}
}

func PodYAML(pod *corev1.Pod) ([]byte, error) {
	return yaml.Marshal(RedactPod(pod))
}

func NodeYAML(node *corev1.Node) ([]byte, error) {
	c := node.DeepCopy()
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
	redactAnnotations(c.Annotations)
	redactAnnotations(c.Spec.Template.Annotations)
	redactSpec(&c.Spec.Template.Spec)
	return yaml.Marshal(c)
}
