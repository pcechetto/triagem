package collect

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// The table of the node adds the pods as the scheduler and "kubectl describe node" do.
// The rules come from a library of Kubernetes and change with it: 1.38 changed what a
// container without a limit does to the sum.
func TestAllocation(t *testing.T) {
	list := func(cpu, memory string) corev1.ResourceList {
		l := corev1.ResourceList{}
		if cpu != "" {
			l[corev1.ResourceCPU] = resource.MustParse(cpu)
		}
		if memory != "" {
			l[corev1.ResourceMemory] = resource.MustParse(memory)
		}
		return l
	}
	container := func(requests, limits corev1.ResourceList) corev1.Container {
		return corev1.Container{Resources: corev1.ResourceRequirements{Requests: requests, Limits: limits}}
	}
	always := corev1.ContainerRestartPolicyAlways
	sidecar := container(list("50m", "64Mi"), list("100m", "128Mi"))
	sidecar.RestartPolicy = &always
	app := container(list("100m", "256Mi"), list("200m", "512Mi"))
	pod := func(phase corev1.PodPhase, spec corev1.PodSpec) corev1.Pod {
		return corev1.Pod{Spec: spec, Status: corev1.PodStatus{Phase: phase}}
	}
	running := func(spec corev1.PodSpec) []corev1.Pod { return []corev1.Pod{pod(corev1.PodRunning, spec)} }
	containers := func(cs ...corev1.Container) corev1.PodSpec { return corev1.PodSpec{Containers: cs} }

	type amounts struct{ cpuReq, cpuLim, memReq, memLim, pods string }
	for _, c := range []struct {
		name string
		pods []corev1.Pod
		want amounts
	}{
		{"no pod", nil, amounts{"0", "0", "0", "0", "0"}},
		{"two containers", running(containers(app, app)), amounts{"200m", "400m", "512Mi", "1Gi", "1"}},
		{"no request and no limit", running(containers(container(nil, nil))), amounts{"0", "0", "0", "0", "1"}},
		// The pod can use more than the limits of the others, so it has no limit to sum. It is
		// the rule of kubectl describe node since 1.38; before, the others were summed.
		{"one container without limits", running(containers(app, container(list("10m", "16Mi"), nil))),
			amounts{"110m", "0", "272Mi", "0", "1"}},
		{"one container without a CPU limit", running(containers(app, container(list("10m", "16Mi"), list("", "32Mi")))),
			amounts{"110m", "0", "272Mi", "544Mi", "1"}},
		{"a pod without limits does not change the sum of the others", append(running(containers(app)), running(containers(app, container(nil, nil)))...),
			amounts{"200m", "200m", "512Mi", "512Mi", "2"}},
		{"a native sidecar adds to the app", running(corev1.PodSpec{InitContainers: []corev1.Container{sidecar}, Containers: []corev1.Container{app}}),
			amounts{"150m", "300m", "320Mi", "640Mi", "1"}},
		{"an init container counts only when it asks for more than the app", running(corev1.PodSpec{
			InitContainers: []corev1.Container{container(list("500m", "32Mi"), list("1", "64Mi"))}, Containers: []corev1.Container{app}}),
			amounts{"500m", "1", "256Mi", "512Mi", "1"}},
		{"overhead of the RuntimeClass", running(corev1.PodSpec{Overhead: list("250m", "120Mi"), Containers: []corev1.Container{app}}),
			amounts{"350m", "450m", "376Mi", "632Mi", "1"}},
		{"resources of the whole pod", running(corev1.PodSpec{Resources: &corev1.ResourceRequirements{Requests: list("1", "1Gi"), Limits: list("2", "2Gi")},
			Containers: []corev1.Container{app, container(nil, nil)}}),
			amounts{"1", "2", "1Gi", "2Gi", "1"}},
		{"a pod that ended holds nothing, one that waits does", []corev1.Pod{
			pod(corev1.PodSucceeded, containers(app)), pod(corev1.PodFailed, containers(app)), pod(corev1.PodPending, containers(app))},
			amounts{"100m", "200m", "256Mi", "512Mi", "1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			allocatable := list("4", "8Gi")
			allocatable[corev1.ResourcePods] = resource.MustParse("110")
			var got amounts
			for _, a := range allocation(allocatable, c.pods) {
				switch a.Resource {
				case "cpu":
					got.cpuReq, got.cpuLim = a.Requests, a.Limits
				case "memory":
					got.memReq, got.memLim = a.Requests, a.Limits
				case "pods":
					got.pods = a.Requests
				}
			}
			if got != c.want {
				t.Errorf("got  %+v\nwant %+v", got, c.want)
			}
		})
	}
}

func TestAllocationPercent(t *testing.T) {
	pods := []corev1.Pod{*podOnNode("a", "n", corev1.PodRunning, "500m", "1Gi", 0)}
	allocatable := corev1.ResourceList{corev1.ResourceCPU: resource.MustParse("3"), corev1.ResourceMemory: resource.MustParse("4Gi"), corev1.ResourceEphemeralStorage: resource.MustParse("0")}
	out := allocation(allocatable, pods)
	if len(out) != 3 || out[0].PctRequests != 16.7 || out[0].PctLimits != 0 || out[1].PctRequests != 25 || out[1].PctLimits != 25 || out[2].PctRequests != 0 {
		t.Errorf("percentages: %+v", out)
	}
}
