package diagnose

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The whole hypothesis: its text, everything it cites and every next step, in order.
// Whoever reads the card sees nothing else, so a line that is gone has to appear here.
func TestWholeFinding(t *testing.T) {
	before := func(d time.Duration) *time.Time { v := evidenceTime.Add(-d); return &v }
	waiting := func(reason, message string) evidence.State {
		return evidence.State{Type: "waiting", Reason: reason, Message: message}
	}
	image := func(reason, message string) *evidence.Package {
		return pod(evidence.Container{Name: "app", Image: "r.example/App:1", State: waiting(reason, message)})
	}
	looping := func(c evidence.Container) *evidence.Package {
		c.Name, c.RestartCount, c.State = "app", 7, waiting("CrashLoopBackOff", "")
		return pod(c)
	}
	claims := func(event *evidence.Event, c evidence.Claim) *evidence.Package {
		p := pod(evidence.Container{Name: "db", State: waiting("ContainerCreating", "")})
		p.Pod.Claims = []evidence.Claim{c}
		if event != nil {
			p.Events = []evidence.Event{*event}
		}
		return p
	}
	failed := func(reason, message string) *evidence.Event {
		e := warning(reason, message)
		e.LastSeen = before(time.Minute)
		return &e
	}
	held := func(h evidence.Holder) *evidence.Package {
		return claims(failed("FailedAttachVolume", `Multi-Attach error for volume "pv-1" Volume is already exclusively attached to one node and can't be attached to another`),
			evidence.Claim{Name: "data", Volume: "d", Phase: "Bound", VolumeName: "pv-1", HeldBy: []evidence.Holder{h}})
	}
	pressure := func(kind string) *evidence.Package {
		return nodeWith([]evidence.Condition{{Type: kind, Status: "True", Message: "kubelet has " + kind}})
	}
	ownedBy := func(p *evidence.Package) *evidence.Package {
		p.Pod.Owners = []evidence.Owner{{Kind: "Deployment", Name: "web"}}
		return p
	}
	lostNode := pod(evidence.Container{Name: "app", State: evidence.State{Type: "running"}})
	lostNode.Pod.DeletionTimestamp = before(time.Minute)
	lostNode.Node = &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "Unknown", Reason: "NodeStatusUnknown", LastTransition: before(7 * time.Minute)}}}
	network := pod(evidence.Container{Name: "app", State: waiting("ContainerCreating", "")})
	network.Node = &evidence.Node{Name: "n1", Pods: []evidence.PodSummary{{Namespace: "kube-system", Name: "calico-node-x7k2p", Ready: "0/1", Restarts: 4, LastReason: "OOMKilled"}}}
	network.Events = []evidence.Event{warning("FailedCreatePodSandBox", `Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1": plugin type="calico" failed (add): something new`)}
	probe := looping(evidence.Container{LastTermination: ran(5*time.Minute, 137), Probes: []evidence.Probe{{Type: "liveness", Action: "httpGet http :80/", Period: 10, FailureThreshold: 3}}})
	probe.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: rpc error: exec failed"), killing("app", "liveness", false)}
	notReady := pod(evidence.Container{Name: "app", State: evidence.State{Type: "running", StartedAt: before(time.Hour)}, Probes: []evidence.Probe{{Type: "readiness", Action: "exec ready", Period: 10, FailureThreshold: 3}}})
	notReady.Pod.Conditions = []evidence.Condition{{Type: "Ready", Status: "False", Reason: "ContainersNotReady"}}
	notReady.Events = []evidence.Event{warning("Unhealthy", "Readiness probe errored: rpc error: exec failed")}
	ended := pod(evidence.Container{Name: "app", RestartCount: 7, State: evidence.State{Type: "terminated", Reason: "Completed", Termination: ran(time.Second, 0)}, LastTermination: ran(10*time.Minute, 0),
		Probes: []evidence.Probe{{Type: "liveness", Action: "httpGet http :80/", Period: 10, FailureThreshold: 3}}})

	const (
		pvc      = "/pod/claims/0/"
		app      = "/pod/containers/0/"
		event    = "/events/0/message /events/0/count "
		ofNode   = "/node/conditions/0/"
		describe = "`kubectl -n lab describe pod x`"
		onNode   = "--field-selector spec.nodeName=n1`"
	)
	for _, c := range []struct {
		name           string
		p              *evidence.Package
		code           string
		text, evidence string
		next           []string // a part of each step
	}{
		{"scheduler", pendingOn("0/10 nodes are available: 1 node(s) didn't match Pod's node affinity/selector, 2 node(s) didn't match pod anti-affinity rules, 3 node(s) were unschedulable, 4 node(s) didn't have free ports for the requested pod ports."),
			evidence.FindingPodUnschedulable, "some nodes already use a hostPort the pod asks for; some nodes are cordoned; the pod's affinity or anti-affinity with other pods rules out some nodes; some nodes do not match the pod's nodeSelector or node affinity",
			"/pod/conditions/0/reason /pod/conditions/0/message", []string{"`kubectl get pods -A -o wide`", "`kubectl get nodes`", "`kubectl -n lab get pods -o wide`", "`kubectl get nodes --show-labels`"}},
		{"claim lost", claims(nil, evidence.Claim{Name: "data", Volume: "d", Phase: "Lost", VolumeName: "pv-1"}),
			evidence.FindingVolumeClaimNotBound, "PersistentVolumeClaim data lost its PersistentVolume pv-1", pvc + "phase " + pvc + "volumeName", []string{"describe pvc data", "get pv pv-1"}},
		{"claim pending", claims(&evidence.Event{Object: "PersistentVolumeClaim/data", Type: "Warning", Reason: "ProvisioningFailed", Message: "quota exceeded", Count: 1}, evidence.Claim{Name: "data", Volume: "d", Phase: "Pending", StorageClass: "fast"}),
			evidence.FindingVolumeClaimNotBound, "StorageClass fast failed to create the volume of PersistentVolumeClaim data (quota exceeded)", pvc + "phase " + pvc + "storageClass /events/0/message", []string{"describe pvc data", "provisioner (CSI driver) named in the class"}},
		{"evicted by its limit", evicted("Pod ephemeral local storage usage exceeds the total limit of containers 10Mi. "),
			evidence.FindingPodEvicted, "than its ephemeral-storage limit allows", "/pod/reason /pod/message /pod/nodeName " + app + "limits/ephemeral-storage", []string{"raise the ephemeral-storage limit", "it must be created again"}},
		{"evicted by a volume", evicted(`Usage of EmptyDir volume "cache" exceeds the limit "5Mi". `),
			evidence.FindingPodEvicted, "an emptyDir volume grew past its sizeLimit", "/pod/reason /pod/message /pod/nodeName", []string{"raise sizeLimit or clean it up", "it must be created again"}},
		{"disk", pressure("DiskPressure"),
			evidence.FindingNodeUnderPressure, "node n1 reports DiskPressure", ofNode + "type " + ofNode + "status " + ofNode + "message", []string{"describe node n1", "crictl images and du", onNode, "evictionHard"}},
		{"processes", pressure("PIDPressure"),
			evidence.FindingNodeUnderPressure, "node n1 reports PIDPressure", ofNode + "type " + ofNode + "status " + ofNode + "message", []string{"describe node n1", "PID limit per pod", onNode, "evictionHard"}},
		{"node lost", lostNode,
			evidence.FindingNodeNotReady, "7 min ago (-): likely the machine is off, its kubelet stopped, or the network between them failed; the phase and the container states of its pods are the last ones reported; a pod of this node marked for deletion stays Terminating",
			ofNode + "status " + ofNode + "reason " + ofNode + "lastTransition /collectedAt /pod/deletionTimestamp", []string{"`kubectl get nodes`", "describe node n1", "systemctl status kubelet", onNode}},
		{"image name", image("InvalidImageName", "couldn't parse image name"),
			evidence.FindingImagePullFailing, "the image name r.example/App:1 of container app is invalid", app + "state/reason " + app + "image " + app + "state/message", []string{"registry/name:tag or @sha256 digest"}},
		{"registry out of reach", image("ImagePullBackOff", "dial tcp: lookup r.example: no such host"),
			evidence.FindingImagePullFailing, "could not reach the registry", app + "state/reason " + app + "image " + app + "state/message", []string{describe}},
		{"registry that limits the pulls", image("ImagePullBackOff", "toomanyrequests: slow down"),
			evidence.FindingImagePullFailing, "limited the pulls", app + "state/reason " + app + "image " + app + "state/message",
			[]string{describe, "imagePullSecrets", "mirror"}},
		{"registry without the repository", image("ImagePullBackOff", "name unknown: repository name not known to registry"),
			evidence.FindingImagePullFailing, "does not have the repository", app + "state/reason " + app + "image " + app + "state/message",
			[]string{"name and the path of the repository", describe}},
		{"registry with another error", image("ImagePullBackOff", "received unexpected HTTP status: 500"),
			evidence.FindingImagePullFailing, "cannot be pulled (ImagePullBackOff)", app + "state/reason " + app + "image " + app + "state/message", []string{describe}},
		{"references", ownedBy(pod(evidence.Container{Name: "app", State: waiting("CreateContainerConfigError", "references non-existent keys: couldn't find key a in ConfigMap lab/x, couldn't find key b in Secret lab/y")})),
			evidence.FindingConfigMapOrSecretMissing, "it references key a of ConfigMap x, key b of Secret y, none of them found in namespace lab", app + "state/reason " + app + "state/message",
			[]string{"describe configmap x", "describe secret y", "if a deploy step creates it", "rollout history deployment/web"}},
		{"volume without a name", claims(failed("FailedMount", "Unable to attach or mount volumes: timed out waiting for the condition"), evidence.Claim{Name: "data", Volume: "d", Phase: "Bound", VolumeName: "pv-1"}),
			evidence.FindingVolumeNotMounting, "waiting for a volume for 1 min: the kubelet gave up waiting for it", event + app + "state/reason", []string{describe}},
		{"held by a pod that ends", held(evidence.Holder{Pod: "old", Node: "n2", NodeReady: "True", DeletionTimestamp: before(time.Minute)}),
			evidence.FindingVolumeNotMounting, "attached to node n2 until pod old, which is being deleted, ends", event + app + "state/reason " + pvc + "volumeName " + pvc + "heldBy/0/pod " + pvc + "heldBy/0/node " + pvc + "heldBy/0/nodeReady " + pvc + "heldBy/0/deletionTimestamp",
			[]string{"get pod old -o wide", "terminationGracePeriodSeconds", describe}},
		{"held by the same Deployment", ownedBy(held(evidence.Holder{Pod: "old", Node: "n2", NodeReady: "True", Owner: "Deployment/web"})),
			evidence.FindingVolumeNotMounting, "for pod old, also of Deployment web", event + app + "state/reason " + pvc + "volumeName " + pvc + "heldBy/0/pod " + pvc + "heldBy/0/node " + pvc + "heldBy/0/nodeReady " + pvc + "heldBy/0/owner",
			[]string{"get pod old -o wide", "get deployment web -o jsonpath", "the strategy Recreate", describe}},
		{"held by another workload", ownedBy(held(evidence.Holder{Pod: "old", Node: "n2", NodeReady: "True", Owner: "StatefulSet/db"})),
			evidence.FindingVolumeNotMounting, "attached to node n2 for pod old (StatefulSet/db)", event + app + "state/reason " + pvc + "volumeName " + pvc + "heldBy/0/pod " + pvc + "heldBy/0/node " + pvc + "heldBy/0/nodeReady " + pvc + "heldBy/0/owner",
			[]string{"get pod old -o wide", "`kubectl get volumeattachment`", describe}},
		{"network plugin", network,
			evidence.FindingPodSandboxFailing, "the network plugin calico failed: something new; the pod of the network plugin on this node, kube-system/calico-node-x7k2p, is not ready (0/1, 4 restarts, OOMKilled)",
			"/events/0/message /pod/nodeName " + app + "state/reason /node/pods/0/name /node/pods/0/ready /node/pods/0/restarts /node/pods/0/lastReason", []string{"`kubectl -n kube-system logs calico-node-x7k2p --all-containers --tail=50`", describe}},
		{"no memory limit", looping(evidence.Container{LastTermination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}}),
			evidence.FindingMemoryLimitExceeded, "has no memory limit: the node likely ran out of memory", app + "lastTermination/reason " + app + "lastTermination/exitCode /pod/nodeName " + app + "restartCount", []string{"describe node n1", "`kubectl top pods -A --sort-by=memory`"}},
		{"probe that fails", probe,
			evidence.FindingLivenessProbeFailing, "its liveness probe fails (rpc error: exec failed): the probe (httpGet http :80/)", event + app + "probes/0/action " + app + "restartCount", []string{describe, "logs x -c app --previous", "initialDelaySeconds"}},
		{"probe with an error", notReady,
			evidence.FindingReadinessProbeFailing, "its readiness probe fails (rpc error: exec failed)", event + app + "probes/0/action /pod/conditions/0/status " + app + "ready",
			[]string{describe, "logs x -c app`", "get endpointslices"}},
		{"not executable", looping(evidence.Container{LastTermination: ran(time.Second, 126)}),
			evidence.FindingContainerCrashing, "exits with code 126 and is restarted in a loop; code 126 usually means that a command that it ran is not executable", app + "state/reason " + app + "lastTermination/exitCode " + app + "lastTermination/reason " + app + "restartCount",
			[]string{"logs x -c app --previous", describe}},
		{"ends its work", looping(evidence.Container{LastTermination: ran(time.Second, 0)}),
			evidence.FindingContainerCompletesInLoop, "ends with code 0 (Error) and is restarted in a loop (7 restarts)", app + "state/reason " + app + "lastTermination/exitCode " + app + "lastTermination/reason " + app + "restartCount",
			[]string{"logs x -c app --previous", describe, "restartPolicy OnFailure or Never", "daemon mode"}},
		// The probe could have ended the run before, but not the last one, which is what counts.
		{"ended again", ended,
			evidence.FindingContainerCompletesInLoop, "ends with code 0 (Error) and is restarted in a loop (7 restarts)", app + "state/termination/exitCode " + app + "lastTermination/exitCode " + app + "lastTermination/reason " + app + "restartCount",
			[]string{"logs x -c app`", describe, "restartPolicy OnFailure or Never", "daemon mode"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := only(t, c.p, c.code)
			if !strings.Contains(f.Text, c.text) {
				t.Errorf("text %q\nwant  %q", f.Text, c.text)
			}
			var paths []string
			for _, e := range f.Evidence {
				paths = append(paths, e.Path)
			}
			if got := strings.Join(paths, " "); got != c.evidence {
				t.Errorf("evidence %s\nwant     %s", got, c.evidence)
			}
			if !slices.EqualFunc(f.NextSteps, c.next, strings.Contains) {
				t.Errorf("next steps %q\nwant       %q", f.NextSteps, c.next)
			}
		})
	}
}
