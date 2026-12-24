package collect

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

// The kubelet tells the container in the path of the object (kubernetes/pkg/kubelet/container/ref.go).
func TestEventContainer(t *testing.T) {
	const failed = "Liveness probe failed: HTTP probe failed with statuscode: 404"
	for _, c := range []struct{ name, path, message, want string }{
		{"container", "spec.containers{app}", failed, "app"},
		{"init container or native sidecar", "spec.initContainers{proxy-2}", failed, "proxy-2"},
		{"ephemeral container", "spec.ephemeralContainers{debugger}", failed, "debugger"},
		{"whole pod", "", "Successfully assigned lab/x to n1", ""},
		{"container without a name", "spec.containers[2]", failed, ""},
		{"another field", "spec.volumes{data}", failed, ""},
		// It keeps the path of the first event, and has the messages of all containers.
		{"similar events in one", "spec.containers{app}", "(combined from similar events): " + failed, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := eventFrom(corev1.Event{Reason: "Unhealthy", Message: c.message,
				InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "x", FieldPath: c.path}})
			if e.Container != c.want || e.Object != "Pod/x" || e.Message != c.message {
				t.Errorf("event = %+v, want container %q", e, c.want)
			}
		})
	}
}
