package collect

import (
	"regexp"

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

// redigirSpec redige env e mascara credenciais em command, args, probes e
// lifecycle hooks (exec e headers de httpGet), de todos os containers.
func redigirSpec(s *corev1.PodSpec) {
	for i := range s.InitContainers {
		c := &s.InitContainers[i]
		redigirContainer(c.Env, c.Command, c.Args, c.LivenessProbe, c.ReadinessProbe, c.StartupProbe, c.Lifecycle)
	}
	for i := range s.Containers {
		c := &s.Containers[i]
		redigirContainer(c.Env, c.Command, c.Args, c.LivenessProbe, c.ReadinessProbe, c.StartupProbe, c.Lifecycle)
	}
	for i := range s.EphemeralContainers {
		c := &s.EphemeralContainers[i]
		redigirContainer(c.Env, c.Command, c.Args, c.LivenessProbe, c.ReadinessProbe, c.StartupProbe, c.Lifecycle)
	}
}

// Container e EphemeralContainer são tipos diferentes com os mesmos campos: a
// função recebe os campos, que já são da cópia feita por DeepCopy.
func redigirContainer(env []corev1.EnvVar, command, args []string, liveness, readiness, startup *corev1.Probe, lc *corev1.Lifecycle) {
	redigirEnv(env)
	mascararLista(command)
	mascararLista(args)
	for _, p := range []*corev1.Probe{liveness, readiness, startup} {
		if p != nil {
			redigirHandler(p.Exec, p.HTTPGet)
		}
	}
	if lc != nil {
		for _, h := range []*corev1.LifecycleHandler{lc.PostStart, lc.PreStop} {
			if h != nil {
				redigirHandler(h.Exec, h.HTTPGet)
			}
		}
	}
}

// headerSensivel: headers de httpGet cujo valor é credencial pelo próprio nome.
var headerSensivel = regexp.MustCompile(`(?i)^(proxy-)?authorization$|^(set-)?cookie$`)

// redigirHandler trata o que ProbeHandler e LifecycleHandler têm em comum: o
// comando de exec é mascarado como command e args; o valor de um header de
// httpGet é redigido se o nome indicar credencial, senão mascarado.
func redigirHandler(exec *corev1.ExecAction, get *corev1.HTTPGetAction) {
	if exec != nil {
		mascararLista(exec.Command)
	}
	if get != nil {
		for i := range get.HTTPHeaders {
			h := &get.HTTPHeaders[i]
			if headerSensivel.MatchString(h.Name) || chaveAnotacaoSensivel.MatchString(h.Name) {
				h.Value = ValorRedigido
			} else {
				h.Value = string(MascararCredenciais([]byte(h.Value)))
			}
		}
	}
}

func mascararLista(l []string) {
	for i := range l {
		l[i] = string(MascararCredenciais([]byte(l[i])))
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
