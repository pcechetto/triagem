package collect

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/report"
)

// secrets gives a different credential to each field and format, and remembers them all.
// Each field also has a word that has to reach the package, or its test proves nothing.
type secrets struct{ fields, values map[string]string }

func (s secrets) new(field, format string) string {
	v := fmt.Sprintf("leak%05dx", len(s.values))
	s.values[v] = field + ", as " + strings.ReplaceAll(format, "%s", "<secret>")
	return v
}

func (s secrets) seen(field string) string {
	v := fmt.Sprintf("seen%05dx", len(s.fields))
	s.fields[v] = field
	return v
}

// messageFormats are the formats masked in any text; programFormats are only for what a program wrote.
var (
	messageFormats = []string{
		"redis://:%s@h", "postgres://app:%s@h", "postgres://app:p@%s@h", "password=%s", "password='%s'", `password="two %s"`,
		`{"password": "%s"}`, `{'password': '%s'}`, `{"m":"{\"password\":\"%s\"}"}`, `{"password": "a\"%s"}`,
		"DB_PASSWD=%s", "senha=%s", "client_secret=%s", "token=%s", "api_key=%s", "access_key=%s", "private_key=%s",
		"Bearer %s", "Basic %s", "eyJhbGciOi.eyJzdWIiOi.%s", "-----BEGIN PRIVATE KEY-----%s-----END PRIVATE KEY-----",
		"DB_PASS=%s", `"pwd":"%s"`, "credential=%s", "--pass %s", `{"name":"DB_PASSWORD","value":"%s"}`,
		"mysql --password %s", `"--password", "%s"`, "/health?token=%s",
		"<password>%s</password>", "jdbc:oracle:thin:app/%s@h", "AccountKey=%s", "with password %s",
		"redis-cli -a %s", "ldapsearch -w %s", "sshpass -p %s ssh", "pwd %s", "encryption_key=%s",
		"https://hooks.slack.com/services/T0/B0/%s", "https://x.example/c?sv=1&sig=abcdefghijklmnop%s",
		"npm" + "_abcdefghijklmnopqrstuvwxyz%s", "hf" + "_abcdefghijklmnopqrstuvwxyz%s", "sk" + "_live_abcdefghijklmnop%s",
	}
	programFormats = append([]string{"password: %s", "token: '%s'"}, messageFormats...)
)

// lines has the field once in each format, and an AWS key of each kind.
func (s secrets) lines(field string, formats []string) []string {
	out := []string{s.seen(field)}
	for _, f := range formats {
		out = append(out, fmt.Sprintf(f, s.new(field, f)))
	}
	for _, kind := range []string{"AKIA", "ASIA"} {
		key := fmt.Sprintf("%s%016d", kind, len(s.values))
		s.values[key] = field + ", as an AWS key"
		out = append(out, "key "+key)
	}
	return out
}

func (s secrets) message(field string) string {
	return strings.Join(s.lines(field, messageFormats), " ; ")
}
func (s secrets) output(field string) string {
	return strings.Join(s.lines(field, programFormats), " ; ")
}

func (s secrets) command(field string) []string {
	return append(s.lines(field, programFormats), "--password", "two "+s.new(field, "--password, two %s"), "--db-token", s.new(field, "--db-token, %s"))
}

func (s secrets) handler(field string) (*corev1.ExecAction, *corev1.HTTPGetAction) {
	get := &corev1.HTTPGetAction{Path: "/" + s.seen(field+" path") + "?token=" + s.new(field+" path", "?token=%s") + "&password=" + s.new(field+" path", "&password=%s")}
	for _, name := range []string{"Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-Api-Key", "X-Token", "X-Pass"} {
		get.HTTPHeaders = append(get.HTTPHeaders, corev1.HTTPHeader{Name: name, Value: s.new(field+" header "+name, "%s")})
	}
	get.HTTPHeaders = append(get.HTTPHeaders, corev1.HTTPHeader{Name: "X-Other", Value: s.output(field + " header")})
	return &corev1.ExecAction{Command: s.command(field + " exec")}, get
}

func (s secrets) annotations(object string) map[string]string {
	out := map[string]string{
		corev1.LastAppliedConfigAnnotation: s.new(object+" last-applied", "%s"),
		"example.com/note":                 s.output(object + " annotation"),
	}
	for _, word := range []string{"password", "passwd", "senha", "secret", "token", "api-key", "credential", "db-pass", "pwd"} {
		out["example.com/"+word] = s.new(object+" annotation "+word, "%s")
	}
	return out
}

// container has a credential in all fields that go into the raw YAML. A handler has one
// action, so exec and httpGet take turns.
func (s secrets) container(name string) corev1.Container {
	c := corev1.Container{Name: name, Command: append(s.command(name+" command"), "--password"), // its value is the first of args
		Args: append([]string{s.new(name+" args", "--password in command, %s in args")}, s.command(name+" args")...),
		Env:  []corev1.EnvVar{{Name: "PLAIN", Value: s.new(name+" env", "%s")}}}
	exec, get := s.handler(name + " liveness")
	c.LivenessProbe = &corev1.Probe{ProbeHandler: corev1.ProbeHandler{Exec: exec}}
	c.ReadinessProbe = &corev1.Probe{ProbeHandler: corev1.ProbeHandler{HTTPGet: get}}
	exec, get = s.handler(name + " startup")
	c.StartupProbe = &corev1.Probe{ProbeHandler: corev1.ProbeHandler{Exec: exec}}
	c.Lifecycle = &corev1.Lifecycle{PostStart: &corev1.LifecycleHandler{HTTPGet: get}}
	exec, get = s.handler(name + " preStop")
	c.Lifecycle.PreStop = &corev1.LifecycleHandler{Exec: exec, HTTPGet: get}
	return c
}

func (s secrets) spec(prefix string) corev1.PodSpec {
	debug := s.container(prefix + "debug")
	return corev1.PodSpec{NodeName: "n1", InitContainers: []corev1.Container{s.container(prefix + "init")}, Containers: []corev1.Container{s.container(prefix + "app")},
		EphemeralContainers: []corev1.EphemeralContainer{{EphemeralContainerCommon: corev1.EphemeralContainerCommon{
			Name: debug.Name, Command: debug.Command, Args: debug.Args, Env: debug.Env, LivenessProbe: debug.LivenessProbe, ReadinessProbe: debug.ReadinessProbe,
			StartupProbe: debug.StartupProbe, Lifecycle: debug.Lifecycle}}}}
}

func (s secrets) status(name, waiting, message string) corev1.ContainerStatus {
	return corev1.ContainerStatus{Name: name, RestartCount: 2,
		State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: waiting, Message: message}},
		LastTerminationState: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 1, Reason: "Error",
			StartedAt: metav1.NewTime(t0), FinishedAt: metav1.NewTime(t0.Add(time.Minute)), Message: s.output(name + " termination")}}}
}

// No credential reaches any file of a package: of a pod, of a deployment or of a node.
func TestNoCredentialInThePackage(t *testing.T) {
	s := secrets{map[string]string{}, map[string]string{}}
	pod := podOnNode("web", "n1", corev1.PodRunning, "10m", "16Mi", 1)
	pod.UID, pod.Labels, pod.Annotations = "u-web", map[string]string{"app": "web"}, s.annotations("pod")
	pod.Spec = s.spec("")
	pod.Status = corev1.PodStatus{Phase: corev1.PodRunning, Message: s.message("pod status"),
		Conditions:                 []corev1.PodCondition{{Type: "Ready", Status: "False", Message: s.message("pod condition")}},
		InitContainerStatuses:      []corev1.ContainerStatus{s.status("init", "CreateContainerError", s.message("init waiting"))},
		ContainerStatuses:          []corev1.ContainerStatus{s.status("app", "PostStartHookError", s.output("app waiting"))},
		EphemeralContainerStatuses: []corev1.ContainerStatus{s.status("debug", "CreateContainerError", s.message("debug waiting"))},
	}
	node := testNode("n1")
	node.Annotations = s.annotations("node")
	node.Status.Conditions = append(node.Status.Conditions, corev1.NodeCondition{Type: "DiskPressure", Status: "True", Message: s.message("node condition")})
	deploy := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "lab", UID: "u-deploy", Annotations: s.annotations("deployment")},
		Spec: appsv1.DeploymentSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}},
			Template: corev1.PodTemplateSpec{ObjectMeta: metav1.ObjectMeta{Annotations: s.annotations("template")}, Spec: s.spec("template-")}},
		Status: appsv1.DeploymentStatus{Conditions: []appsv1.DeploymentCondition{{Type: "ReplicaFailure", Status: "True", Message: s.message("deployment condition")}}}}
	objects := []runtimeObject{pod, node, deploy}
	event := func(kind, name, ns, uid, reason, message string) {
		objects = append(objects, testEvent("ev-"+strings.ToLower(kind+reason), ns, kind, name, uid, reason, message, t0.Add(time.Minute)))
	}
	// The kubelet puts what the program wrote in these. Not from the code, or one that is
	// gone from there would not be tested.
	for _, reason := range []string{"Unhealthy", "ProbeWarning", "FailedPostStartHook", "FailedPreStopHook"} {
		event("Pod", "web", "lab", "u-web", reason, s.output("event "+reason))
	}
	event("Pod", "web", "lab", "u-web", "FailedMount", s.message("event FailedMount"))
	event("Deployment", "web", "lab", "u-deploy", "FailedCreate", s.message("event of the deployment"))

	c, _ := testCollector(objects...)
	c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		var log strings.Builder
		for _, l := range s.lines(fmt.Sprintf("log of %s, previous %t", o.Container, o.Previous), programFormats) {
			fmt.Fprintf(&log, "2026-12-14T15:02:01Z ERROR %s\n", l)
		}
		return []byte(log.String()), nil
	}
	files := map[string]string{}
	for name, collect := range map[string]func() (*evidence.Package, error){
		"pod":    func() (*evidence.Package, error) { return c.CollectPod(t.Context(), "lab", "web") },
		"deploy": func() (*evidence.Package, error) { return c.CollectDeployment(t.Context(), "lab", "web", 1) },
		"node":   func() (*evidence.Package, error) { return c.CollectNode(t.Context(), "n1") },
	} {
		p, err := collect()
		if err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(t.TempDir(), name)
		if err := report.WriteAt(dir, p, time.UTC); err != nil {
			t.Fatal(err)
		}
		if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			files[name+strings.TrimPrefix(path, dir)] = string(data)
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}

	all := ""
	for name, content := range files {
		all += content
		for v, where := range s.values {
			if strings.Contains(content, v) {
				t.Errorf("%s has the credential of %s", name, where)
			}
		}
	}
	for v, field := range s.fields {
		if !strings.Contains(all, v) {
			t.Errorf("%s is in no file: its credentials were not tested", field)
		}
	}
	t.Logf("%d credentials in %d fields, %d files", len(s.values), len(s.fields), len(files))
}
