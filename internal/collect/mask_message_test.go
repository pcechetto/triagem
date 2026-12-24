package collect

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The sentences the rules read stay as Kubernetes wrote them.
func TestMaskMessageKeepsSentences(t *testing.T) {
	for _, s := range []string{
		`MountVolume.SetUp failed for volume "app-secret" : secret "app-tls" not found`,
		`MountVolume.SetUp failed for volume "db-token" : configmap "db" not found`,
		`Error: couldn't find key password in Secret lab/db`,
		`Failed to pull image "r/x": failed to authorize: failed to fetch oauth token: unexpected status from GET request to https://auth.example/token: 401 Unauthorized`,
		`Failed to pull image "r/x": failed to fetch anonymous token: unauthorized: authentication required`,
		`error mounting "/x" to rootfs at "/etc/passwd": mount src=/x, dst=/etc/passwd, flags=0x5001: not a directory`,
		`container runtime network not ready: NetworkReady=false reason:NetworkPluginNotReady`,
	} {
		if got := maskMessage(s); got != s {
			t.Errorf("changed:\n%s\n%s", s, got)
		}
	}
}

func TestMaskMessageHidesCredentials(t *testing.T) {
	for s, want := range map[string]string{
		`Mounting arguments: -t cifs -o username=u,password=leak //srv/x /y`: `Mounting arguments: -t cifs -o username=u,password=[MASKED] //srv/x /y`,
		`exec: "/app --token=leak"`:                      `exec: "/app --token=[MASKED]"`,
		`body {"password": "leak", "user": "u"}`:         `body {"password": "[MASKED]", "user": "u"}`,
		`pull https://user:leak@registry.example/x`:      `pull https://user:[MASKED]@registry.example/x`,
		`Authorization: Bearer leak1234567890`:           `Authorization: Bearer [MASKED]`,
		`secret=[MASKED: jwt] stays, api_key:leak hides`: `secret=[MASKED: jwt] stays, api_key:[MASKED] hides`,
	} {
		if got := maskMessage(s); got != want {
			t.Errorf("%s\n got %s\nwant %s", s, got, want)
		}
	}
}

// No message of the API reaches the package with a credential, in the JSON or in the YAML.
func TestMessagesMasked(t *testing.T) {
	leak := func(where string) string { return "failed with password=leak-" + where }
	waiting := func(where string) corev1.ContainerState {
		return corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "RunContainerError", Message: leak(where)}}
	}
	ended := func(where string) corev1.ContainerState { // the end of the log, as the program wrote it
		return corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{ExitCode: 1, Reason: "Error", Message: "db password: leak-" + where}}
	}
	pod := podOnNode("web", "worker-1", corev1.PodRunning, "10m", "16Mi", 1)
	pod.UID = "u-web"
	pod.Labels = map[string]string{"app": "web"}
	pod.Spec.InitContainers = []corev1.Container{{Name: "init"}}
	pod.Status.Message = leak("pod")
	pod.Status.Conditions = []corev1.PodCondition{{Type: "Ready", Status: "False", Message: leak("condition")}}
	pod.Status.InitContainerStatuses = []corev1.ContainerStatus{{Name: "init", State: ended("init")}}
	pod.Status.ContainerStatuses[0].State = waiting("waiting")
	pod.Status.ContainerStatuses[0].LastTerminationState = ended("termination")
	node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "worker-1"}}
	node.Status.Conditions = []corev1.NodeCondition{{Type: "Ready", Status: "False", Message: leak("node")}}
	event := func(name, reason, message string) *corev1.Event {
		return &corev1.Event{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "lab"}, Type: "Warning", Reason: reason, Message: message,
			InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "web", Namespace: "lab", UID: "u-web"}}
	}
	c, _ := testCollector(pod, node, event("a", "FailedMount", leak("mount")), event("b", "Unhealthy", "Liveness probe failed: token: leak-probe"))
	p, err := c.CollectPod(context.Background(), "lab", "web")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Events) != 2 || strings.Count(string(data), Masked) < 9 {
		t.Errorf("%d events, %d masks", len(p.Events), strings.Count(string(data), Masked))
	}
	texts := map[string]string{"evidence.json": string(data)}
	for _, f := range p.Files {
		texts[f.Name] = string(f.Content)
	}
	if !strings.Contains(texts["pod.yaml"], Masked) {
		t.Errorf("pod.yaml without masks: %v", len(p.Files))
	}
	nodeYAML, err := NodeYAML(node)
	if err != nil {
		t.Fatal(err)
	}
	deployYAML, err := DeploymentYAML(&appsv1.Deployment{Status: appsv1.DeploymentStatus{Conditions: []appsv1.DeploymentCondition{{Type: "ReplicaFailure", Message: leak("deployment")}}}})
	if err != nil {
		t.Fatal(err)
	}
	texts["node.yaml"], texts["deployment.yaml"] = string(nodeYAML), string(deployYAML)
	for name, s := range texts {
		if i := strings.Index(s, "leak-"); i >= 0 {
			t.Errorf("%s: %s", name, s[max(0, i-60):min(len(s), i+20)])
		}
	}
	if pod.Status.Message != leak("pod") || node.Status.Conditions[0].Message != leak("node") {
		t.Error("the object read from the API must not change")
	}
}

// The mask takes the tag of these images for a password, only in the messages: the cause of the pull error must be found.
func TestImagePullCauseWithAMaskedTag(t *testing.T) {
	for _, image := range []string{"sshpass:1.10", "registry.example.com:5000/tools/dbpass:1.2", "db-pass:1.2", "app:1.2"} {
		pod := podOnNode("web", "worker-1", corev1.PodPending, "10m", "16Mi", 0)
		pod.UID = "u-web"
		pod.Spec.Containers[0].Image = image
		pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: pod.Spec.Containers[0].Name, Image: image,
			State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "ImagePullBackOff", Message: `Back-off pulling image "` + image + `"`}}}}
		event := &corev1.Event{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "lab"}, Type: "Warning", Reason: "Failed",
			Message:        `Failed to pull image "` + image + `": rpc error: code = NotFound desc = failed to resolve reference: not found`,
			InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "web", Namespace: "lab", UID: "u-web"}}
		c, _ := testCollector(pod, event)
		p, err := c.CollectPod(context.Background(), "lab", "web")
		if err != nil {
			t.Fatal(err)
		}
		var texts []string
		for _, f := range p.Findings {
			texts = append(texts, f.Text)
		}
		if len(texts) != 1 || !strings.Contains(texts[0], "the registry does not have the image "+image) {
			t.Errorf("%s: %q, event %q", image, texts, p.Events[0].Message)
		}
	}
}

func TestDeploymentConditionMasked(t *testing.T) {
	d := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "lab", UID: "u-deploy"},
		Spec: appsv1.DeploymentSpec{Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}}}}
	d.Status.Conditions = []appsv1.DeploymentCondition{{Type: "ReplicaFailure", Status: "True", Reason: "FailedCreate", Message: "webhook denied: token=leak"}}
	c, _ := testCollector(d)
	p, err := c.CollectDeployment(context.Background(), "lab", "web", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.Deployment.Conditions[0].Message; got != "webhook denied: token="+Masked {
		t.Errorf("condition = %q", got)
	}
}
