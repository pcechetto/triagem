package collect

import (
	"regexp"
	"sort"
	"strings"
	"unicode"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/yaml"
)

const RedactedValue = "[REDACTED]"

// RedactPod returns a copy of the pod that is safe to write to disk:
//   - env[].value becomes [REDACTED] (the variable name stays; valueFrom keeps
//     only the reference to the Secret or ConfigMap, never the value);
//   - removes the last-applied-configuration annotation, which repeats the whole
//     spec, env values included;
//   - masks credentials in the messages of the status;
//   - removes managedFields (noise).
func RedactPod(pod *corev1.Pod) *corev1.Pod {
	c := pod.DeepCopy()
	c.APIVersion, c.Kind = "v1", "Pod"
	c.ManagedFields = nil
	redactAnnotations(c.Annotations)
	redactSpec(&c.Spec)
	maskPodStatus(&c.Status)
	return c
}

// redactAnnotations removes last-applied-configuration, which repeats the whole spec, hides
// the values of annotations whose name suggests a credential, and masks the others.
func redactAnnotations(a map[string]string) {
	delete(a, corev1.LastAppliedConfigAnnotation)
	for k := range a {
		if sensitiveAnnotationKey.MatchString(k) {
			a[k] = RedactedValue
		} else {
			a[k] = maskOutput(a[k])
		}
	}
}

// redactSpec redacts env and masks credentials in command, args, probes and
// lifecycle hooks (exec, httpGet path and headers) of all containers.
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

// Container and EphemeralContainer are different types with the same fields: the
// function takes the fields, which already belong to the DeepCopy.
func redactContainer(env []corev1.EnvVar, command, args []string, liveness, readiness, startup *corev1.Probe, lc *corev1.Lifecycle) {
	redactEnv(env)
	maskCommand(command, args)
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

// sensitiveHeader: httpGet headers whose value is a credential by their very name.
var sensitiveHeader = regexp.MustCompile(`(?i)^(proxy-)?authorization$|^(set-)?cookie$`)

// redactHandler handles what ProbeHandler and LifecycleHandler have in common:
// the exec command is masked like command and args, and so is the path of an httpGet; a
// header value is redacted if the name indicates a credential, masked otherwise.
func redactHandler(exec *corev1.ExecAction, get *corev1.HTTPGetAction) {
	if exec != nil {
		maskCommand(exec.Command)
	}
	if get != nil {
		get.Path = maskOutput(get.Path)
		for i := range get.HTTPHeaders {
			h := &get.HTTPHeaders[i]
			if sensitiveHeader.MatchString(h.Name) || sensitiveAnnotationKey.MatchString(h.Name) {
				h.Value = RedactedValue
			} else {
				h.Value = maskOutput(h.Value)
			}
		}
	}
}

// maskCommand masks the items of a command in place. The value of an option may be the
// next item, also when command ends with the option and args starts with the value. So may
// the program be in command and its options in args.
func maskCommand(lists ...[]string) {
	name := ""
	var of itemMask
	for _, l := range lists {
		for i := range l {
			l[i] = of.mask(l[i])
			if name != "" && l[i] != "" && !strings.HasPrefix(l[i], "-") && !ordinary([]byte(name), []byte(l[i])) {
				l[i], name = Masked, ""
				continue
			}
			name = optionName.FindString(l[i])
			l[i] = maskOutput(l[i])
		}
	}
}

func redactEnv(env []corev1.EnvVar) {
	for i := range env {
		if env[i].Value != "" {
			env[i].Value = RedactedValue
		}
	}
}

// Limits of SafeLabels: alert labels come from outside and go into the package.
const (
	maxLabels     = 50
	maxLabelChars = 256
)

// SafeLabels returns a copy of the labels of an alert that is safe to write to
// the package: values of sensitive names redacted, credentials masked, and size
// limited (the first 50 names in alphabetical order).
func SafeLabels(labels map[string]string) map[string]string {
	if len(labels) == 0 {
		return nil
	}
	names := make([]string, 0, len(labels))
	for k := range labels {
		names = append(names, k)
	}
	sort.Strings(names)
	out := map[string]string{}
	for _, k := range names[:min(len(names), maxLabels)] {
		out[SafeText(k)] = SafeText(labels[k])
		if sensitiveAnnotationKey.MatchString(k) {
			out[SafeText(k)] = RedactedValue
		}
	}
	return out
}

// SafeText masks credentials in a text that comes from outside, turns control
// characters into spaces and limits its size.
func SafeText(s string) string {
	s = string(MaskCredentials([]byte(strings.ToValidUTF8(s, "?"))))
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	return truncate(s, maxLabelChars)
}

func PodYAML(pod *corev1.Pod) ([]byte, error) {
	return yaml.Marshal(RedactPod(pod))
}

func NodeYAML(node *corev1.Node) ([]byte, error) {
	c := node.DeepCopy()
	c.APIVersion, c.Kind = "v1", "Node"
	c.ManagedFields = nil
	c.Status.Images = nil // node image cache: large, unrelated to the incident
	for i := range c.Status.Conditions {
		c.Status.Conditions[i].Message = maskMessage(c.Status.Conditions[i].Message)
	}
	redactAnnotations(c.Annotations)
	return yaml.Marshal(c)
}

// DeploymentYAML applies the same redaction to the Deployment's pod template.
func DeploymentYAML(d *appsv1.Deployment) ([]byte, error) {
	c := d.DeepCopy()
	c.APIVersion, c.Kind = "apps/v1", "Deployment"
	c.ManagedFields = nil
	redactAnnotations(c.Annotations)
	redactAnnotations(c.Spec.Template.Annotations)
	redactSpec(&c.Spec.Template.Spec)
	for i := range c.Status.Conditions {
		c.Status.Conditions[i].Message = maskMessage(c.Status.Conditions[i].Message)
	}
	return yaml.Marshal(c)
}
