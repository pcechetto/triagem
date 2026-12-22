package evidence

import "testing"

func TestNetworkPlugin(t *testing.T) {
	for name, want := range map[string]bool{
		"aws-node-x2k4q": true, "calico-node-8kbww": true, "canal-8kbww": true, "rke2-canal-8kbww": true,
		"cilium-8kbww": true, "kube-flannel-ds-8kbww": true, "kindnet-8kbww": true, "kube-multus-ds-8kbww": true,
		// Not the agent of a node.
		"cilium-operator-6d4b9c7f8-x2k4q": false, "calico-kube-controllers-6d4b9c7f8-x2k4q": false, "cilium-envoy-8kbww": false,
		"kube-proxy-8kbww": false, "my-canal-8kbww": false, "canal": false,
	} {
		if got := (PodSummary{Name: name}).NetworkPlugin(); got != want {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
}
