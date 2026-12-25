package diagnose

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

var (
	en           = i18n.New(i18n.English)
	evidenceTime = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
)

// load reads a package collected in the lab (testdata/<name>, copied from
// examples/en) with its raw logs, as the rules see it at the end of a collection.
func load(t *testing.T, name string) (*evidence.Package, string) {
	t.Helper()
	dir := filepath.Join("testdata", name)
	data, err := os.ReadFile(filepath.Join(dir, evidence.EvidenceFile))
	if err != nil {
		t.Fatal(err)
	}
	var p evidence.Package
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatal(err)
	}
	for _, f := range p.RawFiles {
		if content, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f))); err == nil {
			p.Files = append(p.Files, evidence.File{Name: strings.TrimPrefix(f, evidence.RawDir+"/"), Content: content})
		}
	}
	return &p, dir
}

func codes(fs []evidence.Finding) []string {
	out := []string{}
	for _, f := range fs {
		out = append(out, f.Code+"/"+f.Container)
	}
	return out
}

// checkCitations requires evidence and next steps in every hypothesis, and every
// citation to resolve, in the package at dir, to the value it quotes.
func checkCitations(t *testing.T, dir string, fs []evidence.Finding) {
	t.Helper()
	for _, f := range fs {
		if len(f.Evidence) == 0 || len(f.NextSteps) == 0 || f.Text == "" {
			t.Errorf("%s: hypothesis without text, evidence or next steps: %+v", f.Code, f)
		}
		for _, c := range f.Evidence {
			got, err := Resolve(dir, c)
			if err != nil {
				t.Errorf("%s: citation %s %s does not resolve: %v", f.Code, c.File, c.Path, err)
			} else if got != c.Value {
				t.Errorf("%s: citation %s %s quotes %q, the package has %q", f.Code, c.File, c.Path, c.Value, got)
			}
		}
	}
}

func hasCitation(f evidence.Finding, file, value string) bool {
	for _, c := range f.Evidence {
		if c.File == file && strings.Contains(c.Value, value) {
			return true
		}
	}
	return false
}

func hasStep(f evidence.Finding, part string) bool {
	for _, s := range f.NextSteps {
		if strings.Contains(s, part) {
			return true
		}
	}
	return false
}

// Each lab scenario raises exactly its hypothesis, with citations that resolve.
func TestLabScenarios(t *testing.T) {
	cases := []struct {
		name  string
		want  []string
		check func(t *testing.T, f evidence.Finding)
	}{
		{"01-oomkill", []string{"MemoryLimitExceeded/app"}, func(t *testing.T, f evidence.Finding) {
			if !hasCitation(f, "evidence.json", "64Mi") || !strings.Contains(f.Text, "64Mi") {
				t.Errorf("the memory limit is not cited: %+v", f)
			}
		}},
		{"02-liveness", []string{"LivenessProbeFailing/web"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "statuscode: 404") || !strings.Contains(f.Text, "/does-not-exist") {
				t.Errorf("text without the probe failure or the probe: %s", f.Text)
			}
		}},
		{"03-readiness", []string{"ReadinessProbeFailing/sidecar"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "cat /tmp/ready") {
				t.Errorf("text without the probe action: %s", f.Text)
			}
		}},
		{"04-imagepull", []string{"ImagePullFailing/web"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "does not have the image") || !hasStep(f, "docker manifest inspect nginx:no-such-tag-0000") {
				t.Errorf("a missing tag should point to the tag: %+v", f)
			}
			if !hasStep(f, "rollout history deployment/imagepull") {
				t.Errorf("no step to compare with the previous revisions: %v", f.NextSteps)
			}
		}},
		{"05-crashloop", []string{"ContainerCrashing/app"}, func(t *testing.T, f evidence.Finding) {
			if !hasCitation(f, "raw/logs/app.previous.log", "DB_URL variable is missing") {
				t.Errorf("the log error line is not cited: %+v", f.Evidence)
			}
			if !strings.Contains(f.Text, "error: DB_URL variable is missing") || strings.Contains(f.Text, "2026-") {
				t.Errorf("text should quote the error line without the kubelet timestamp: %s", f.Text)
			}
		}},
		{"06-pending", []string{"PodUnschedulable/"}, func(t *testing.T, f evidence.Finding) {
			if !hasCitation(f, "evidence.json", "64Gi") || !strings.Contains(f.Text, "requests more memory") {
				t.Errorf("the memory request is not cited: %+v", f)
			}
			if !hasStep(f, "kubectl describe nodes") || !hasStep(f, "TAINTS") {
				t.Errorf("steps should cover resources and taints: %v", f.NextSteps)
			}
		}},
		{"09-pvc-pending", []string{"VolumeClaimNotBound/"}, func(t *testing.T, f evidence.Finding) {
			if f.Object != "PersistentVolumeClaim/pvc-data" || !strings.Contains(f.Text, "StorageClass does-not-exist, which does not exist") {
				t.Errorf("class variant: %+v", f)
			}
			if !hasCitation(f, "evidence.json", `"does-not-exist" not found`) || !hasCitation(f, "evidence.json", "unbound immediate") {
				t.Errorf("the claim event and the scheduler are not cited: %+v", f.Evidence)
			}
		}},
		{"10-pod-evicted", []string{"PodEvicted/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "rejected the pod on arrival") || !hasCitation(f, "evidence.json", "MemoryPressure") {
				t.Errorf("admission variant citing the node: %+v", f)
			}
			if !hasStep(f, "not recreated") || !hasStep(f, "evictionHard") {
				t.Errorf("steps: %v", f.NextSteps)
			}
		}},
		// From the exploratory lab (situation A9): a new revision that crashes. The
		// readiness probe "errored" only because the container had exited.
		{"13-configmap-missing", []string{"ConfigMapOrSecretMissing/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "ConfigMap app-config, not found in namespace triagem-explore") ||
				!hasCitation(f, "evidence.json", "configMap app-config/db-host") || !hasCitation(f, "evidence.json", `Error: configmap "app-config" not found`) ||
				!hasStep(f, "get configmap app-config") || !hasStep(f, "rollout history deployment/cm-missing") {
				t.Errorf("missing ConfigMap: %+v", f)
			}
		}},
		{"14-secret-volume-missing", []string{"ConfigMapOrSecretMissing/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "volume tls references Secret app-tls, not found in namespace triagem-explore") ||
				!hasCitation(f, "evidence.json", "ContainerCreating") || !hasStep(f, "get secret app-tls") {
				t.Errorf("missing Secret volume: %+v", f)
			}
		}},
		// From the exploratory lab (situation A4): an init container that waits for
		// a database that does not exist, collected 1 min 43 s after it started.
		{"15-init-container-waits", []string{"InitContainerNotFinishing/wait-db"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "init container wait-db has been running for 1 min without finishing") ||
				!strings.HasSuffix(f.Text, "the last line of its log is: waiting for db:5432") ||
				!hasCitation(f, "raw/logs/wait-db.log", "waiting for db:5432") ||
				!hasCitation(f, "evidence.json", "containers with incomplete status: [wait-db]") ||
				!hasCitation(f, "evidence.json", "PodInitializing") ||
				!hasStep(f, "logs init-waits-76b94bc65-bs5h5 -c wait-db -f") || !hasStep(f, "rollout history deployment/init-waits") {
				t.Errorf("init container that waits: %+v", f)
			}
		}},
		// From the exploratory lab (situation A6): nginx listens on 80, the startup
		// probe asks 8080, and nginx ends with code 0 each time the kubelet kills it.
		{"16-startup-probe", []string{"StartupProbeFailing/web"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "startup probe fails (Get \"http://10.244.3.6:8080/healthz\": dial tcp 10.244.3.6:8080: connect: connection refused)") ||
				!strings.Contains(f.Text, "gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3)") ||
				!strings.HasSuffix(f.Text, "its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own") ||
				!hasCitation(f, "evidence.json", "Container web failed startup probe, will be restarted") ||
				!hasStep(f, "logs startup-fails-b64d97cc7-sq5sg -c web --previous") {
				t.Errorf("startup probe on the wrong port: %+v", f)
			}
		}},
		// A Rancher pod that exits on its own after 4 s. One check of its startup probe
		// failed meanwhile, but the probe only kills after 110 s.
		{"39-startup-probe-app-exits", []string{"ContainerCrashing/rancher"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "exits on its own with code 1") || !strings.Contains(f.Text, "[FATAL] failed to setup TLS listener") ||
				!hasCitation(f, "raw/logs/rancher.previous.log", "[FATAL]") {
				t.Errorf("app that exits while its startup probe fails: %+v", f)
			}
		}},
		// From the exploratory lab (situation A8): a batch that ends with code 0
		// under a Deployment, restarted 4 times.
		{"17-exits-zero", []string{"ContainerCompletesInLoop/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "container app ends with code 0 (Completed) and is restarted in a loop (4 restarts)") ||
				!strings.HasSuffix(f.Text, "the last line of the last run is: batch finished: 120 records") ||
				!hasCitation(f, "raw/logs/app.log", "batch finished: 120 records") || !hasCitation(f, "evidence.json", "Back-off restarting failed container app") ||
				!hasStep(f, "logs exits-zero-d4bc6f87-bsfh6 -c app`") || !hasStep(f, "the pods of a Deployment restart") || !hasStep(f, "daemon mode") {
				t.Errorf("batch under a Deployment: %+v", f)
			}
		}},
		// From the kind lab: a child process gets kill -9 and the container ends with
		// "Error" 137. The package cannot tell it from an OOM kill reported as Error.
		{"19-sigkill", []string{"ContainerCrashing/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "is killed with SIGKILL (code 137)") || !strings.Contains(f.Text, "more memory than its limit (64Mi), although Kubernetes did not report OOMKilled") ||
				!hasCitation(f, "evidence.json", "64Mi") || !hasStep(f, "top pod kill9-limit --containers") || !hasStep(f, "logs kill9-limit -c app`") {
				t.Errorf("SIGKILL with a limit: %+v", f)
			}
		}},
		// From the kind lab: the kubelet stops an app that ends with 143 on SIGTERM, as
		// the JVM does, for its liveness probe; the events were removed, as if expired.
		{"20-sigterm-probe", []string{"ContainerCrashing/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "is stopped by SIGTERM (code 143)") || !strings.Contains(f.Text, "failing liveness probe (exec false), although the package has no event of that") ||
				!hasCitation(f, "evidence.json", "exec false") || !hasStep(f, "Killing") || !hasStep(f, "logs term-liveness -c app --previous`") {
				t.Errorf("SIGTERM of a probe kill: %+v", f)
			}
		}},
		// From the kind lab: the kubelet of the node stopped, with its port blocked, and
		// after 5 minutes Kubernetes marked the pod of a StatefulSet for deletion.
		{"21-node-lost-statefulset", []string{"NodeNotReady/"}, func(t *testing.T, f evidence.Finding) {
			if f.Object != "Node/triagem-worker2" || !strings.Contains(f.Text, "lost contact with the control plane 5 min ago") || !strings.Contains(f.Text, "stays Terminating until the node returns") ||
				!hasCitation(f, "evidence.json", "node.kubernetes.io/unreachable:NoExecute") || !hasStep(f, "StatefulSet db only replaces pod db-0") {
				t.Errorf("StatefulSet on a lost node: %+v", f)
			}
		}},
		// From the kind lab: the CNI configuration of the node was taken away.
		{"22-node-network", []string{"NodeNotReady/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "because its network plugin (CNI) is not working") || !strings.Contains(f.Text, "cni plugin not initialized") ||
				!hasCitation(f, "evidence.json", "node.kubernetes.io/not-ready:NoSchedule") || !hasStep(f, "pods of the network plugin") {
				t.Errorf("node without its network plugin: %+v", f)
			}
		}},
		// From the kind lab: one volume problem in each pod, with the messages of Kubernetes 1.37.
		{"23-volume-hostpath", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `path /srv/data does not exist on node vol-worker`) || !hasStep(f, "on the node, check the path") || !hasCitation(f, "evidence.json", `failed for volume "data"`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"24-volume-local", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `volume pv-localmissing (PersistentVolumeClaim localmissing)`) || !hasStep(f, "on the node, check the path") || !hasCitation(f, "evidence.json", `/mnt/does-not-exist`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"25-volume-nfs", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `could not mount it: mount.nfs: Connection refused for 127.0.0.1:/x`) || !hasStep(f, "2049") || !hasCitation(f, "evidence.json", `mount failed: exit status 32`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"26-volume-csi-driver", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `CSI driver noattach.csi.example is not registered on node vol-worker`) || !hasStep(f, "get csinode vol-worker") || !hasCitation(f, "evidence.json", `driver name noattach.csi.example not found`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"27-volume-csi-attacher", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `the controller of CSI driver attach.csi.example (external-attacher) did not answer`) || !hasStep(f, "logs of the controller") || !hasCitation(f, "evidence.json", `timed out waiting for external-attacher`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"28-volume-held-no-name", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `attached to another node, which the event does not name`) || !hasStep(f, "get volumeattachment") || !hasCitation(f, "evidence.json", `already exclusively attached to one node`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"29-volume-held-rollout", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `also of Deployment rwo, and only one node can use it at a time`) || !hasStep(f, "strategy Recreate") || !hasCitation(f, "evidence.json", `Deployment/rwo`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"30-volume-held-terminating", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `stays attached to node triagem-worker until pod rwo-7bb95bf965-5xtv4, which is being deleted, ends`) || !hasStep(f, "finalizers") || !hasCitation(f, "evidence.json", `2026-12-22T01:54:03Z`) {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		{"31-volume-held-lost-node", []string{"VolumeNotMounting/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "still attached to node triagem-worker2 for pod volume-holder, and that node lost contact") || !hasStep(f, "confirm that the machine is off") || !hasCitation(f, "evidence.json", "Unknown") {
				t.Errorf("volume that does not mount: %+v", f)
			}
		}},
		// The volume was mounted on the second try, and then the sandbox failed.
		{"32-volume-mounted-later", []string{"PodSandboxFailing/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "its RuntimeClass asks for the handler does-not-exist") || !hasStep(f, "get runtimeclass") || !hasCitation(f, "evidence.json", "no runtime for") {
				t.Errorf("handler that the node does not have: %+v", f)
			}
		}},
		{"33-volume-of-another-node", []string{"PodUnschedulable/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "volume edge-local of the pod can only be used from some nodes") || !hasStep(f, "get pv edge-local") || !hasCitation(f, "evidence.json", "edge-local") {
				t.Errorf("volume that only another node can use: %+v", f)
			}
		}},
		// From the kind lab: pods whose sandbox fails, with the messages of containerd 2.3.
		{"34-sandbox-bandwidth", []string{"PodSandboxFailing/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit))") || !hasStep(f, "ingress-bandwidth") ||
				!hasCitation(f, "raw/pod.yaml", `kubernetes.io/ingress-bandwidth: "1"`) || !hasCitation(f, "evidence.json", "(combined from similar events)") {
				t.Errorf("invalid bandwidth: %+v", f)
			}
		}},
		{"35-sandbox-no-plugin", []string{"PodSandboxFailing/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "the program of the network plugin ptp is not on the node, in /opt/cni/bin") || strings.Contains(f.Text, "kindnet") ||
				!hasStep(f, "ls -l /opt/cni/bin") || !hasStep(f, "kubectl -n kube-system logs kindnet-j5tw7") {
				t.Errorf("plugin that is not on the node: %+v", f)
			}
		}},
		// The pod of the network plugin of that node was restarted, too.
		{"36-sandbox-no-ip", []string{"PodSandboxFailing/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "the network plugin ptp has no free IP address") || !strings.Contains(f.Text, "the node has 4 of the 110 pods it accepts") ||
				!strings.Contains(f.Text, "kube-system/kindnet-8kbww, is ready now, but was restarted (1/1, 1 restarts, Error)") ||
				!hasStep(f, "get node triagem-worker -o jsonpath='{.spec.podCIDR}'") || !hasCitation(f, "evidence.json", "kindnet-8kbww") {
				t.Errorf("node without a free IP: %+v", f)
			}
		}},
		{"37-sandbox-lost", []string{"PodSandboxFailing/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.HasPrefix(f.Text, "the pod lost its sandbox, which holds its network, 4 min ago") || !hasCitation(f, "evidence.json", "137") {
				t.Errorf("pod that was running: %+v", f)
			}
		}},
		// The same sandbox failure, and then the node lost its network plugin.
		{"38-sandbox-node-network", []string{"NodeNotReady/"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "because its network plugin (CNI) is not working") {
				t.Errorf("node without its network plugin: %+v", f)
			}
		}},
		// From the exploratory lab: a namespace whose quota allows no pods (situation A10).
		{"40-quota", []string{"PodCreationFailing/"}, func(t *testing.T, f evidence.Finding) {
			if f.Object != "Deployment/quota" || !strings.Contains(f.Text, "ResourceQuota no-pods of namespace triagem-explore-quota") || !strings.Contains(f.Text, "0 of 1 ready") ||
				!hasCitation(f, "evidence.json", "(combined from similar events): Error creating") || !hasStep(f, "kubectl -n triagem-explore-quota describe resourcequota no-pods") {
				t.Errorf("quota: %+v", f)
			}
		}},
		// A command that the image does not have (situation A7).
		{"41-no-command", []string{"ContainerNotStarting/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `"/app/server"`) || !hasCitation(f, "evidence.json", "StartError") || !hasCitation(f, "evidence.json", "128") ||
				!hasStep(f, "describe pod no-command-58776745bd-4ddwv") || !hasStep(f, "rollout history deployment/no-command") {
				t.Errorf("program that is not in the image: %+v", f)
			}
		}},
		// A Job that fails, with an error line in the log, and one of a CronJob, without it
		// (situations B2j and B2c).
		{"42-job-fails", []string{"ContainerExitedWithError/migrate"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "of Job migrate ended with code 3") || !strings.HasSuffix(f.Text, "ERROR: relation orders does not exist") ||
				!hasCitation(f, "raw/logs/migrate.log", "ERROR: relation orders does not exist") || !hasStep(f, "describe job migrate") {
				t.Errorf("Job: %+v", f)
			}
		}},
		{"43-cronjob-fails", []string{"ContainerExitedWithError/report"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "of Job report-29963502 ended with code 4") || !strings.HasSuffix(f.Text, "recognized as an error, and the last one is: report: timeout talking to s3") || !hasStep(f, "logs report-29963502-kgf8s -c report`") {
				t.Errorf("Job of a CronJob: %+v", f)
			}
		}},
		// The quota was raised while the Deployment was paused: its three pods are there, not
		// ready, and its condition still tells of the refusal.
		{"44-quota-solved", []string{}, nil},
		{"45-not-executable", []string{"ContainerNotStarting/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, `there is no executable file named "run.sh" in the PATH`) || !hasStep(f, "chmod +x") {
				t.Errorf("file of the PATH without the permission: %+v", f)
			}
		}},
		// The kubelet does not name the probe when it stops the last container of the pod.
		{"46-job-liveness", []string{"ContainerExitedWithError/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.HasSuffix(f.Text, "ended as Failed: the kubelet stopped it for its failing liveness probe, it did not exit on its own") ||
				!hasCitation(f, "evidence.json", "Stopping container app") || !hasCitation(f, "evidence.json", "Liveness probe failed:") {
				t.Errorf("Job with a failing probe: %+v", f)
			}
		}},
		// The mask of the package hides a word of the message.
		{"47-mount-over-file", []string{"ContainerNotStarting/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "volume ca cannot be mounted at /etc/passwd") {
				t.Errorf("directory over a file: %+v", f)
			}
		}},
		{"12-rollout-stuck", []string{"ContainerCrashing/app"}, func(t *testing.T, f evidence.Finding) {
			if !strings.Contains(f.Text, "FATAL: missing env PAYMENT_GATEWAY_URL") {
				t.Errorf("text without the error line: %s", f.Text)
			}
		}},
		{"11-node-pressure", []string{"NodeUnderPressure/"}, func(t *testing.T, f evidence.Finding) {
			if f.Object != "Node/triagem-worker3" || !hasCitation(f, "evidence.json", "memory-pressure:NoSchedule") {
				t.Errorf("node variant: %+v", f)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, dir := load(t, c.name)
			fs := Run(p, en)
			if got := codes(fs); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			checkCitations(t, dir, fs)
			if len(fs) > 0 {
				c.check(t, fs[0])
			}
		})
	}
}

// From the exploratory lab (situation A11): the init container was running when
// its node lost contact. The status is only the last one reported.
func TestNodeLost(t *testing.T) {
	p, dir := load(t, "18-node-lost")
	fs := Run(p, en)
	if got := codes(fs); !reflect.DeepEqual(got, []string{"NodeNotReady/"}) {
		t.Fatalf("hypotheses = %v, want only the node", got)
	}
	checkCitations(t, dir, fs)
	if f := fs[0]; f.Object != "Node/triagem-worker2" ||
		!strings.HasPrefix(f.Text, "node triagem-worker2 lost contact with the control plane <1 min ago (Kubelet stopped posting node status): ") ||
		!hasCitation(f, "evidence.json", "Node triagem-worker2 status is now: NodeNotReady") || !hasCitation(f, "evidence.json", "node.kubernetes.io/unreachable:NoExecute") {
		t.Errorf("lost node: %+v", f)
	}
	p.Node = nil // without the node, the status is all there is
	if got := codes(Run(p, en)); !reflect.DeepEqual(got, []string{"InitContainerNotFinishing/wait-db"}) {
		t.Errorf("without the node: hypotheses = %v", got)
	}
}

func TestNodeNotReady(t *testing.T) {
	since := evidenceTime.Add(-7*time.Minute - 30*time.Second)
	node := func(status, reason, message string) *evidence.Node {
		return &evidence.Node{Name: "n1", Conditions: []evidence.Condition{
			{Type: "MemoryPressure", Status: "Unknown"},
			{Type: "Ready", Status: status, Reason: reason, Message: message, LastTransition: &since}}}
	}
	lost := func() *evidence.Node {
		return node("Unknown", "NodeStatusUnknown", "Kubelet stopped posting node status.")
	}
	crash := evidence.Container{Name: "app", RestartCount: 4, State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"},
		LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1}}
	nodeEvent := func(at time.Time) evidence.Event {
		return evidence.Event{Object: "Node/n1", Type: "Normal", Reason: "NodeNotReady", Message: "Node n1 status is now: NodeNotReady", Count: 1, LastSeen: &at}
	}
	const cni = "container runtime network not ready: NetworkReady=false reason:NetworkPluginNotReady message:Network plugin returns error: cni plugin not initialized"
	cases := []struct {
		name     string
		pod      *evidence.Pod
		node     *evidence.Node
		events   []evidence.Event
		want     []string
		text     []string // parts of the text
		notText  []string
		step     []string
		notSteps []string
		cites    []string
	}{
		{"node package", nil, lost(), []evidence.Event{nodeEvent(since)}, []string{"NodeNotReady/"},
			[]string{"node n1 lost contact with the control plane 7 min ago (Kubelet stopped posting node status): likely the machine is off", "the last ones reported"},
			[]string{"cordoned", "Terminating"}, []string{"kubectl get nodes", "describe node n1", "journalctl -u kubelet", "spec.nodeName=n1"}, []string{"StatefulSet"},
			[]string{"Unknown", "NodeStatusUnknown", "Node n1 status is now: NodeNotReady"}},
		{"the event of an earlier time is not cited", nil, lost(), []evidence.Event{nodeEvent(since.Add(-20 * time.Minute))}, []string{"NodeNotReady/"},
			nil, nil, nil, nil, nil},
		{"never reported", nil, node("Unknown", "NodeStatusNeverUpdated", "Kubelet never posted node status."), nil, []string{"NodeNotReady/"},
			[]string{"the kubelet of node n1 never reported its status (Kubelet never posted node status): "}, []string{"lost contact"}, []string{"systemctl status kubelet"}, nil, nil},
		{"network plugin", nil, node("False", "KubeletNotReady", cni), nil, []string{"NodeNotReady/"},
			[]string{"node n1 has not been ready for 7 min because its network plugin (CNI)", "cni plugin not initialized"}, []string{"last ones reported"}, []string{"pods of the network plugin"}, []string{"see what runs"}, []string{"False", cni}},
		{"container runtime", nil, node("False", "KubeletNotReady", "[container runtime is down, PLEG is not healthy]"), nil, []string{"NodeNotReady/"},
			[]string{"its kubelet still reports, and says why: [container runtime is down, PLEG is not healthy]"}, []string{"CNI"}, []string{"systemctl status kubelet containerd"}, nil, nil},
		{"cordoned", nil, func() *evidence.Node { n := lost(); n.Unschedulable = true; return n }(), nil, []string{"NodeNotReady/"},
			[]string{"may be planned maintenance"}, nil, nil, nil, []string{"true"}},
		{"ready", nil, node("True", "KubeletReady", "kubelet is posting ready status"), nil, []string{}, nil, nil, nil, nil, nil},
		{"pod already crashing: both, the node first", &evidence.Pod{Containers: []evidence.Container{crash}}, lost(), nil,
			[]string{"NodeNotReady/", "ContainerCrashing/app"}, nil, []string{"Terminating"}, nil, []string{"StatefulSet"}, nil},
		{"pod of a StatefulSet marked for deletion", &evidence.Pod{DeletionTimestamp: &evidenceTime, Owners: []evidence.Owner{{Kind: "StatefulSet", Name: "db"}}}, lost(), nil,
			[]string{"NodeNotReady/"}, []string{"stays Terminating until the node returns"}, nil, []string{"StatefulSet db only replaces pod x"}, nil, []string{evidenceTime.Format(time.RFC3339Nano)}},
		{"the same pod with the kubelet reporting ends by itself", &evidence.Pod{DeletionTimestamp: &evidenceTime, Owners: []evidence.Owner{{Kind: "StatefulSet", Name: "db"}}}, node("False", "KubeletNotReady", cni), nil,
			[]string{"NodeNotReady/"}, nil, []string{"Terminating"}, nil, []string{"StatefulSet"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := evidence.NewPackage("node", "n1", evidenceTime)
			p.Node, p.Events = c.node, c.events
			if c.pod != nil {
				p.Kind = "pod"
				p.Pod = c.pod
				p.Pod.Namespace, p.Pod.Name, p.Pod.NodeName, p.Pod.Phase = "lab", "x", "n1", "Running"
			}
			fs := Run(p, en)
			if got := codes(fs); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			if len(fs) == 0 {
				return
			}
			f := fs[0]
			if f.Object != "Node/n1" {
				t.Errorf("object = %s", f.Object)
			}
			for _, s := range c.text {
				if !strings.Contains(f.Text, s) {
					t.Errorf("text without %q: %s", s, f.Text)
				}
			}
			for _, s := range c.notText {
				if strings.Contains(f.Text, s) {
					t.Errorf("text with %q: %s", s, f.Text)
				}
			}
			for _, s := range c.step {
				if !hasStep(f, s) {
					t.Errorf("no step with %q: %q", s, f.NextSteps)
				}
			}
			for _, s := range c.notSteps {
				if hasStep(f, s) {
					t.Errorf("step with %q: %q", s, f.NextSteps)
				}
			}
			for _, s := range c.cites {
				if !hasCitation(f, "evidence.json", s) {
					t.Errorf("no citation of %q: %+v", s, f.Evidence)
				}
			}
			if len(c.events) > 0 && c.cites == nil && hasCitation(f, "evidence.json", "NodeNotReady") {
				t.Errorf("cites an old event: %+v", f.Evidence)
			}
		})
	}
}

func TestVolumeNotMounting(t *testing.T) {
	scheduled := evidenceTime.Add(-9 * time.Minute)
	event := func(ago time.Duration, reason, message string) evidence.Event {
		at := evidenceTime.Add(-ago)
		typ := "Warning"
		if !strings.HasPrefix(reason, "Failed") {
			typ = "Normal"
		}
		return evidence.Event{Object: "Pod/x", Type: typ, Reason: reason, Message: message, Count: 3, FirstSeen: &at, LastSeen: &at}
	}
	events := func(es ...evidence.Event) []evidence.Event { return es }
	held := func(hs ...evidence.Holder) []evidence.Claim {
		return []evidence.Claim{{Name: "data", Volume: "d", Phase: "Bound", VolumeName: "pv-1", AccessModes: []string{"ReadWriteOnce"}, HeldBy: hs}}
	}
	const (
		inUse  = `Waiting for detach for volume "pv-1" Volume is already used by pod(s) old`
		before = `Multi-Attach error for volume "pv-1" Volume is already used by pod(s) old`
		noName = `Multi-Attach error for volume "pv-1" Volume is already exclusively attached to one node and can't be attached to another`
	)
	old := evidence.Holder{Pod: "old", Phase: "Running", Owner: "Deployment/web", Node: "n2", NodeReady: "True"}
	with := func(change func(*evidence.Holder)) evidence.Holder { h := old; change(&h); return h }
	web := []evidence.Owner{{Kind: "ReplicaSet", Name: "web-1"}, {Kind: "Deployment", Name: "web"}}
	cases := []struct {
		name          string
		events        []evidence.Event
		claims        []evidence.Claim
		owners        []evidence.Owner
		change        func(*evidence.Pod)
		want          int
		text, notText string
		step          string
		cites         []string
	}{
		{name: "held on a lost node", events: events(event(time.Minute, "FailedAttachVolume", inUse)), owners: web,
			claims: held(old, with(func(h *evidence.Holder) { h.Pod, h.DeletionTimestamp = "leaving", &evidenceTime }), with(func(h *evidence.Holder) { h.Pod, h.NodeReady = "lost", "Unknown" })), want: 1,
			text: "waiting for volume pv-1 (PersistentVolumeClaim data) for 9 min: it is still attached to node n2 for pod lost, and that node lost contact", step: "confirm that the machine is off",
			cites: []string{"lost", "Unknown", "ReadWriteOnce", "pv-1", inUse}},
		{name: "held by a pod being deleted", events: events(event(time.Minute, "FailedAttachVolume", inUse)), owners: web,
			claims: held(with(func(h *evidence.Holder) { h.DeletionTimestamp = &evidenceTime })), want: 1,
			text: "stays attached to node n2 until pod old, which is being deleted, ends", notText: "attempts", step: "finalizers"},
		{name: "held by the same Deployment", events: events(event(time.Minute, "FailedAttachVolume", before)), owners: web, claims: held(old), want: 1,
			text: "for pod old, also of Deployment web, and only one node can use it at a time", step: "strategy Recreate", cites: []string{"Deployment/web"}},
		{name: "held by another workload", events: events(event(time.Minute, "FailedAttachVolume", before)), claims: held(old), want: 1,
			text: "for pod old (Deployment/web), and only one node", notText: "rolling update", step: "get volumeattachment"},
		{name: "held by another Deployment", events: events(event(time.Minute, "FailedAttachVolume", before)), want: 1,
			owners: web, claims: held(with(func(h *evidence.Holder) { h.Owner = "Deployment/api" })),
			text: "for pod old (Deployment/api), and only one node", notText: "rolling update"},
		{name: "held, but the pod is gone", events: events(event(time.Minute, "FailedAttachVolume", before)), claims: held(), want: 1,
			text: "it was still in use on another node, for pod old", step: "get volumeattachment"},
		{name: "held, without a name", events: events(event(time.Minute, "FailedAttachVolume", noName)), claims: held(), want: 1,
			text: "attached to another node, which the event does not name", step: "get volumeattachment"},
		{name: "attached, and then not mounted", want: 1, claims: held(), events: events(event(5*time.Minute, "FailedAttachVolume", noName),
			event(4*time.Minute, "SuccessfulAttachVolume", `AttachVolume.Attach succeeded for volume "pv-1"`),
			event(time.Minute, "FailedMount", `MountVolume.MountDevice failed for volume "pv-1" : rpc error: code = Internal desc = wrong fs type.`)),
			text: "node n1 could not mount it: rpc error: code = Internal desc = wrong fs type", notText: "another node"},
		{name: "attached after the failure", claims: held(), events: events(event(5*time.Minute, "FailedAttachVolume", noName),
			event(4*time.Minute, "SuccessfulAttachVolume", `AttachVolume.Attach succeeded for volume "pv-1"`))},
		{name: "another volume attached", want: 1, claims: held(), text: "pv-1", events: events(event(5*time.Minute, "FailedAttachVolume", noName),
			event(4*time.Minute, "SuccessfulAttachVolume", `AttachVolume.Attach succeeded for volume "pv-2"`))},
		{name: "attach refused by the cloud", want: 1, claims: held(), events: events(event(time.Minute, "FailedAttachVolume", `AttachVolume.Attach failed for volume "pv-1" : rpc error: code = NotFound desc = volume vol-1 not found`)),
			text: "it could not be attached to node n1: rpc error: code = NotFound", step: "controller of the CSI driver"},
		{name: "the mount command failed", want: 1, events: events(event(time.Minute, "FailedMount", "MountVolume.SetUp failed for volume \"d\" : mount failed: exit status 32\nMounting command: mount\nMounting arguments: -t nfs nfs.example:/x /var/lib/kubelet/pods/u-1/volumes/kubernetes.io~nfs/d\nOutput: Created symlink /run/x.\nmount.nfs: Connection refused for nfs.example:/x on /var/lib/kubelet/pods/u-1/volumes/kubernetes.io~nfs/d\n")),
			text: "node n1 could not mount it: mount.nfs: Connection refused for nfs.example:/x", notText: "/var/lib/kubelet", step: "2049"},
		{name: "raw block volume", want: 1, claims: held(), events: events(event(time.Minute, "FailedMapVolume", `MapVolume.SetUpDevice failed for volume "pv-1" : no device`)), text: "node n1 could not mount it: no device"},
		{name: "wrong type of path", want: 1, events: events(event(time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : hostPath type check failed: /etc/hostname is not a directory, it's a File`)),
			text: "path /etc/hostname of node n1 is not what the hostPath type asks for (directory): it is a File", step: "hostPath"},
		{name: "two volumes", want: 2, events: events(event(2*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "a" : path "/a" does not exist`),
			event(time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "b" : path "/b" does not exist`)), text: "volume a for 9 min: path /a"},
		{name: "the latest failure of a volume", want: 1, events: events(event(time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "a" : path "/new" does not exist`),
			event(3*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "a" : path "/before" does not exist`)), text: "path /new does not exist on node n1 (3 failed attempts)"},
		{name: "only the summary of an older kubelet", want: 1, events: events(event(time.Minute, "FailedMount", `Unable to attach or mount volumes: unmounted volumes=[d cfg], unattached volumes=[]: timed out waiting for the condition`)),
			text: "waiting for volume d, cfg for 9 min: the kubelet gave up"},
		{name: "the summary and the cause", want: 1, text: "path /a", events: events(event(2*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`),
			event(time.Minute, "FailedMount", `Unable to attach or mount volumes: unmounted volumes=[d], unattached volumes=[]: timed out waiting for the condition`))},
		{name: "mounted later: the image is being pulled", events: events(event(3*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`), event(time.Minute, "Pulling", `Pulling image "x"`))},
		{name: "mounted later: the sandbox failed", events: events(event(3*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`),
			event(time.Minute, "FailedCreatePodSandBox", `Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox`))},
		{name: "mounted later: the sandbox changed", events: events(event(3*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`),
			event(time.Minute, "SandboxChanged", `Pod sandbox changed, it will be killed and re-created.`))},
		{name: "not mounted again after the sandbox", want: 1, text: "path /a", events: events(event(3*time.Minute, "FailedCreatePodSandBox", `Failed to create pod sandbox: x`),
			event(time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`))},
		{name: "mounted later: the sandbox exists", events: events(event(3*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`)),
			change: func(p *evidence.Pod) {
				p.Conditions = append(p.Conditions, evidence.Condition{Type: "PodReadyToStartContainers", Status: "True"})
			}},
		{name: "the containers run", events: events(event(3*time.Minute, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`)),
			change: func(p *evidence.Pod) { p.Containers[0].State = evidence.State{Type: "running"} }},
		{name: "no failure yet", events: events(event(time.Minute, "Scheduled", "Successfully assigned lab/x to n1"))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
			p.Events = c.events
			p.Pod.Name, p.Pod.NodeName, p.Pod.Phase, p.Pod.Claims, p.Pod.Owners = "x", "n1", "Pending", c.claims, c.owners
			p.Pod.Conditions = []evidence.Condition{{Type: "PodScheduled", Status: "True", LastTransition: &scheduled}}
			if c.change != nil {
				c.change(p.Pod)
			}
			fs := slices.DeleteFunc(Run(p, en), func(f evidence.Finding) bool { return f.Code == evidence.FindingPodSandboxFailing })
			if len(fs) != c.want {
				t.Fatalf("hypotheses = %v, want %d", codes(fs), c.want)
			}
			if c.want == 0 {
				return
			}
			f := fs[0]
			if f.Code != evidence.FindingVolumeNotMounting || !strings.Contains(f.Text, c.text) || c.notText != "" && strings.Contains(f.Text, c.notText) {
				t.Errorf("%s: %s", f.Code, f.Text)
			}
			if !hasStep(f, c.step) || !hasStep(f, "describe pod x") {
				t.Errorf("no step with %q: %q", c.step, f.NextSteps)
			}
			for _, s := range append(c.cites, "ContainerCreating", scheduled.Format(time.RFC3339Nano)) {
				if !hasCitation(f, "evidence.json", s) {
					t.Errorf("no citation of %q: %+v", s, f.Evidence)
				}
			}
		})
	}
}

// The messages are those in the source of each project; the kind lab only has containerd
// with the plugins ptp and host-local.
func TestPodSandboxFailing(t *testing.T) {
	scheduled := evidenceTime.Add(-9 * time.Minute)
	event := func(ago time.Duration, reason, msg string) evidence.Event {
		last := evidenceTime.Add(-ago)
		typ := "Warning"
		if !strings.HasPrefix(reason, "Failed") {
			typ = "Normal"
		}
		return evidence.Event{Object: "Pod/x", Type: typ, Reason: reason, Message: msg, Count: 1, FirstSeen: &last, LastSeen: &last}
	}
	id := strings.Repeat("0a", 32)
	failed := func(desc string) []evidence.Event {
		return []evidence.Event{event(time.Minute, "FailedCreatePodSandBox", "Failed to create pod sandbox: rpc error: code = Unknown desc = "+desc)}
	}
	containerd := func(err string) []evidence.Event {
		return failed(`failed to setup network for sandbox "` + id + `": ` + err)
	}
	agent := func(name, ready string, restarts int32, reason string) *evidence.Node {
		return &evidence.Node{Name: "n1", Pods: []evidence.PodSummary{{Namespace: "kube-system", Name: name, Phase: "Running", Ready: ready, Restarts: restarts, LastReason: reason}},
			Allocation: []evidence.Allocation{{Resource: "cpu", Requests: "1", Allocatable: "2"}, {Resource: "pods", Requests: "29", Allocatable: "110"}}}
	}
	const ptp = `plugin type="ptp" failed (add): failed to find plugin "ptp" in path [/opt/cni/bin]`
	cases := []struct {
		name    string
		events  []evidence.Event
		node    *evidence.Node
		change  func(p *evidence.Pod)
		text    []string // without any, no hypothesis
		notText string
		step    string
	}{
		{name: "AWS: no free IP", node: agent("aws-node-x2k4q", "2/2", 0, ""), events: containerd(`plugin type="aws-cni" name="aws-cni" failed (add): add cmd: failed to assign an IP address to container`),
			text: []string{"for 9 min, node n1", "the network plugin aws-cni has no free IP address", "29 of the 110 pods"}, notText: "1 of the 2 pods", step: "aws ec2 describe-subnets"},
		{name: "AWS: the agent does not answer", node: agent("aws-node-x2k4q", "1/2", 14, "Error"), events: containerd(`plugin type="aws-cni" name="aws-cni" failed (add): add cmd: Error received from AddNetwork gRPC call: rpc error: code = Unavailable desc = connection error: desc = "transport: Error while dialing: dial tcp 127.0.0.1:50051: connect: connection refused"`),
			text: []string{"aws-cni depends on its agent on this node", "kube-system/aws-node-x2k4q, is not ready (1/2, 14 restarts, Error)"}, step: "kubectl -n kube-system logs aws-node-x2k4q --all-containers"},
		{name: "Calico: the agent did not start", node: agent("calico-node-abcde", "0/1", 0, ""), events: containerd(`plugin type="calico" failed (add): stat /var/lib/calico/nodename: no such file or directory: check that the calico/node container is running and has mounted /var/lib/calico/`),
			text: []string{"the network plugin calico depends on its agent", "calico-node-abcde, is not ready (0/1, 0 restarts, -)"}, step: "logs calico-node-abcde"},
		{name: "Calico: credential", events: containerd(`plugin type="calico" failed (add): error getting ClusterInformation: connection is unauthorized: Unauthorized`),
			text: []string{"calico could not authenticate to the API server"}, step: "spec.nodeName=n1"},
		{name: "Calico: no free IP", events: containerd(`plugin type="calico" failed (add): failed to request IPv4 addresses: Assigned 0 out of 1 requested IPv4 addresses; No more free affine blocks and strict affinity enabled`),
			text: []string{"calico has no free IP address"}, step: "calicoctl ipam show"},
		{name: "Canal: no free IP", events: containerd(`plugin type="calico" failed (add): failed to allocate for range 0: no IP addresses available in range set: 10.42.1.1-10.42.1.254`),
			text: []string{"calico has no free IP address"}, step: "get node n1 -o jsonpath='{.spec.podCIDR}'"},
		{name: "Cilium: no free IP, in a long message", events: containerd(`plugin type="cilium-cni" failed (add): unable to allocate IP via local cilium agent: ` + strings.Repeat("[POST /ipam][502] ", 15) + `range is full`),
			text: []string{"cilium-cni has no free IP address"}, step: "get ciliumnode n1"},
		{name: "flannel: the agent did not start", events: containerd(`plugin type="flannel" failed (add): failed to load flannel 'subnet.env' file: open /run/flannel/subnet.env: no such file or directory. Check the flannel pod log for this node.`),
			text: []string{"flannel depends on its agent"}, step: "pods of the network plugin"},
		{name: "Cilium: the agent does not answer", events: containerd(`plugin type="cilium-cni" failed (add): unable to connect to Cilium agent: failed to create cilium agent client after 30.000000 seconds timeout: Get "http://localhost/v1/config": dial unix /var/run/cilium/cilium.sock: connect: no such file or directory` + "\nIs the agent running?"),
			text: []string{"cilium-cni depends on its agent"}},
		{name: "a plugin that calls another", events: containerd(`plugin type="multus" name="multus-cni-network" failed (add): [ns/x/u:k8s-pod-network]: error adding container to network "k8s-pod-network": plugin type="calico" failed (add): some error`),
			text: []string{"the network plugin calico failed: some error"}, notText: "multus"},
		{name: "CRI-O", events: failed(`failed to create pod network sandbox k8s_x_lab_u-1_0(` + id + `): error adding pod lab_x to CNI network "cbr0": plugin type="bridge" failed (add): some error`),
			text: []string{"the network plugin bridge failed: some error"}, notText: "0a0a"},
		{name: "CRI-O without the plugin", events: failed(`failed to create pod network sandbox k8s_x_lab_u-1_0(` + id + `): error adding pod lab_x to CNI network "cbr0": timed out`),
			text: []string{"the network plugin failed: timed out"}, notText: "0a0a"},
		{name: "cri-dockerd", events: failed(`failed to set up sandbox container "` + id + `" network for pod "x": networkPlugin cni failed to set up pod "x_lab" network: stat /var/lib/calico/nodename: no such file or directory`),
			text: []string{"the network plugin depends on its agent on this node, which did not answer or had not finished starting (stat /var/lib/calico/nodename"}, notText: "0a0a"},
		{name: "combined event", events: []evidence.Event{event(time.Minute, "FailedCreatePodSandBox", `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "`+id+`": some error`)},
			text: []string{"the network plugin failed: some error"}},
		{name: "RuntimeClass in CRI-O", events: failed(`failed to find runtime handler kata from runtime list map[crun:0xc0]`),
			text: []string{"asks for the handler kata, which"}, notText: "network plugin", step: "get runtimeclass"},
		{name: "image of the sandbox", node: agent("calico-node-abcde", "0/1", 3, "Error"), events: failed(`failed to start sandbox "` + id + `": failed to get sandbox image "registry.k8s.io/pause:3.10": failed to pull image "registry.k8s.io/pause:3.10": dial tcp: i/o timeout`),
			text: []string{"could not get image registry.k8s.io/pause:3.10", "i/o timeout"}, notText: "calico", step: "imagePullSecrets of the pod do not apply"},
		{name: "another error of the runtime", events: failed(`failed to start sandbox "` + id + `": failed to create containerd task: no space left on device`),
			text: []string{"any container: failed to start sandbox: failed to create containerd task: no space left on device"}, notText: "0a0a", step: "journalctl -u kubelet -u containerd"},
		{name: "older Kubernetes, without the condition", events: containerd(ptp), change: func(p *evidence.Pod) { p.Conditions = p.Conditions[1:] }, text: []string{"for 9 min, node n1"}},
		{name: "the sandbox changed later", events: append(containerd(ptp), event(0, "SandboxChanged", "Pod sandbox changed, it will be killed and re-created.")), text: []string{"plugin ptp is not on the node"}},
		{name: "ran before, and lost its sandbox", events: append(containerd(ptp), event(8*time.Minute, "Started", "Container started")),
			change: func(p *evidence.Pod) {
				p.Phase = "Running"
				p.Containers[0].State = evidence.State{Type: "terminated", Termination: &evidence.Termination{ExitCode: 137, Reason: "Error"}}
			}, text: []string{"the pod lost its sandbox, which holds its network, 9 min ago"}},

		{name: "created later: the image is being pulled", events: append(containerd(ptp), event(0, "Pulling", `Pulling image "x"`))},
		{name: "created later: the container was created", events: append(containerd(ptp), event(0, "Created", "Container created"))},
		{name: "created later: the image fails, in an older Kubernetes", events: containerd(ptp), change: func(p *evidence.Pod) {
			p.Conditions = p.Conditions[1:]
			p.Containers[0].State.Reason = "CreateContainerConfigError"
		}},
		{name: "created later: the condition", events: containerd(ptp), change: func(p *evidence.Pod) { p.Conditions[0].Status = "True" }},
		{name: "a container runs", events: containerd(ptp), change: func(p *evidence.Pod) { p.Containers[0].State = evidence.State{Type: "running"} }},
		{name: "the pod ended", events: containerd(ptp), change: func(p *evidence.Pod) { p.Phase = "Failed" }},
		{name: "the network plugin of the node is down", events: containerd(ptp), node: &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "False", Message: "container runtime network not ready: NetworkReady=false"}}}},
		{name: "no failure yet", events: []evidence.Event{event(time.Minute, "Scheduled", "Successfully assigned lab/x to n1")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
			p.Events, p.Node, p.Pod.Phase = c.events, c.node, "Pending"
			p.Pod.Conditions = []evidence.Condition{{Type: "PodReadyToStartContainers", Status: "False", LastTransition: &scheduled}, {Type: "PodScheduled", Status: "True", LastTransition: &scheduled}}
			if c.change != nil {
				c.change(p.Pod)
			}
			fs := slices.DeleteFunc(Run(p, en), func(f evidence.Finding) bool { return f.Code == evidence.FindingNodeNotReady })
			if len(c.text) == 0 {
				if len(fs) > 0 {
					t.Fatalf("hypotheses = %v, want none: %s", codes(fs), fs[0].Text)
				}
				return
			}
			if got := codes(fs); !slices.Equal(got, []string{"PodSandboxFailing/"}) {
				t.Fatalf("hypotheses = %v", got)
			}
			f := fs[0]
			for _, s := range c.text {
				if !strings.Contains(f.Text, s) {
					t.Errorf("no %q in: %s", s, f.Text)
				}
			}
			if c.notText != "" && strings.Contains(f.Text, c.notText) {
				t.Errorf("%q in: %s", c.notText, f.Text)
			}
			if !hasStep(f, c.step) || !hasStep(f, "describe pod x") {
				t.Errorf("no step with %q: %q", c.step, f.NextSteps)
			}
			for _, s := range []string{"Failed to create pod sandbox", "n1", scheduled.Format(time.RFC3339Nano)} {
				if !hasCitation(f, "evidence.json", s) {
					t.Errorf("no citation of %q: %+v", s, f.Evidence)
				}
			}
		})
	}
	// A volume that fails after the sandbox: the kubelet started again from the volumes.
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
	p.Events = append(containerd(ptp), event(0, "FailedMount", `MountVolume.SetUp failed for volume "d" : path "/a" does not exist`))
	if got := codes(Run(p, en)); !slices.Equal(got, []string{"VolumeNotMounting/"}) {
		t.Errorf("a volume that fails after the sandbox: %v", got)
	}
}

// triagem serve decides with the pod, its events, its claims and the conditions of the
// node whether a pod of a lost node has a problem of its own (collect.OnlyLostNode): for
// a pod that has a node, the codes must not depend on the rest of the package.
func TestCodesWithoutTheRest(t *testing.T) {
	dirs, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, d := range dirs {
		p, _ := load(t, d.Name())
		if p.Kind != "pod" || p.Node == nil {
			continue
		}
		n++
		want := codes(Run(p, en))
		p.Logs, p.Files, p.Pod.Owners, p.Pod.Metrics = nil, nil, nil, nil
		p.Node = &evidence.Node{Name: p.Node.Name, Conditions: p.Node.Conditions, Taints: p.Node.Taints}
		p.Events = slices.DeleteFunc(p.Events, func(e evidence.Event) bool { return e.Object != "Pod/"+p.Pod.Name })
		if got := codes(Run(p, en)); !slices.Equal(got, want) {
			t.Errorf("%s: %v without the rest of the package, want %v", d.Name(), got, want)
		}
	}
	if n < 15 {
		t.Errorf("only %d packages checked", n)
	}
}

// Codes, objects and citations do not depend on the language; only the texts do.
func TestLanguageIndependent(t *testing.T) {
	pt := i18n.New(i18n.Portuguese)
	for _, name := range []string{"01-oomkill", "02-liveness", "03-readiness", "04-imagepull", "05-crashloop", "06-pending", "09-pvc-pending", "10-pod-evicted", "11-node-pressure", "12-rollout-stuck", "13-configmap-missing", "14-secret-volume-missing", "15-init-container-waits", "16-startup-probe", "17-exits-zero", "18-node-lost", "19-sigkill", "20-sigterm-probe", "21-node-lost-statefulset", "22-node-network", "23-volume-hostpath", "24-volume-local", "25-volume-nfs", "26-volume-csi-driver", "27-volume-csi-attacher", "28-volume-held-no-name", "29-volume-held-rollout", "30-volume-held-terminating", "31-volume-held-lost-node", "32-volume-mounted-later", "33-volume-of-another-node", "34-sandbox-bandwidth", "35-sandbox-no-plugin", "36-sandbox-no-ip", "37-sandbox-lost", "38-sandbox-node-network", "39-startup-probe-app-exits", "40-quota", "41-no-command", "42-job-fails", "43-cronjob-fails", "44-quota-solved", "45-not-executable", "46-job-liveness", "47-mount-over-file"} {
		p, _ := load(t, name)
		a, b := Run(p, en), Run(p, pt)
		for i := range a {
			if a[i].Code != b[i].Code || a[i].Object != b[i].Object || !reflect.DeepEqual(a[i].Evidence, b[i].Evidence) {
				t.Errorf("%s: en and pt-BR differ beyond the texts:\n%+v\n%+v", name, a[i], b[i])
			}
			if a[i].Text == b[i].Text {
				t.Errorf("%s: text not translated: %s", name, a[i].Text)
			}
		}
	}
}

func pod(cs ...evidence.Container) *evidence.Package {
	p := evidence.NewPackage("pod", "lab/x", evidenceTime)
	p.Pod = &evidence.Pod{Namespace: "lab", Name: "x", NodeName: "n1", Containers: cs,
		Conditions: []evidence.Condition{{Type: "Ready", Status: "False"}}}
	return p
}

func warning(reason, msg string) evidence.Event {
	return evidence.Event{Object: "Pod/x", Type: "Warning", Reason: reason, Message: msg, Count: 3}
}

// pendingOn returns a pod left out by the scheduler with the message, using the claims.
func pendingOn(schedMsg string, claims ...evidence.Claim) *evidence.Package {
	p := pod(evidence.Container{Name: "db", State: evidence.State{Type: "unknown"}})
	p.Pod.NodeName = ""
	p.Pod.Phase = "Pending"
	p.Pod.Conditions = []evidence.Condition{{Type: "PodScheduled", Status: "False", Reason: "Unschedulable", Message: schedMsg}}
	p.Pod.Claims = claims
	return p
}

// evicted returns a pod the kubelet of n1 ended with the message; the node has the conditions.
func evicted(msg string, conds ...evidence.Condition) *evidence.Package {
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "unknown"}, Limits: map[string]string{"ephemeral-storage": "10Mi"}})
	p.Pod.Phase, p.Pod.Reason, p.Pod.Message = "Failed", "Evicted", msg
	p.Node = &evidence.Node{Name: "n1", Conditions: conds}
	return p
}

// When the kubelet can have killed for a probe, one failed check is an explanation.
// Otherwise the container ended on its own and the check only failed while it started.
func TestProbeOrApp(t *testing.T) {
	liveness := evidence.Probe{Type: "liveness", Action: "httpGet http :8080/health", Period: 10, FailureThreshold: 3}                 // kills after 20 s
	startup := evidence.Probe{Type: "startup", Action: "httpGet http :8080/started", InitialDelay: 5, Period: 10, FailureThreshold: 3} // from 25 to 80 s
	slow := startup
	slow.Timeout = 20 // up to 120 s
	const crash, killed, stopped = 1, 137, 143
	oom := ran(time.Minute, killed)
	oom.Reason = "OOMKilled"
	noTimes := func(code int32) *evidence.Termination { return &evidence.Termination{Reason: "Error", ExitCode: code} }
	for _, c := range []struct {
		name    string
		probe   evidence.Probe
		run     *evidence.Termination
		killing string // container of the Killing event
		want    []string
	}{
		{"startup, crash 20 min later", startup, ran(20*time.Minute, crash), "", []string{"ContainerCrashing/app"}},
		{"startup, SIGKILL 20 min later", startup, ran(20*time.Minute, killed), "", []string{"ContainerCrashing/app"}},
		{"startup, ends with 0 20 min later", startup, ran(20*time.Minute, 0), "", []string{"ContainerCompletesInLoop/app"}},
		{"startup, one second before the first kill", startup, ran(24*time.Second, stopped), "", []string{"ContainerCrashing/app"}},
		{"startup, at the first kill", startup, ran(25*time.Second, stopped), "", []string{"StartupProbeFailing/app"}},
		{"startup, at the last kill", startup, ran(80*time.Second, killed), "", []string{"StartupProbeFailing/app"}},
		{"startup, one second after the last kill", startup, ran(81*time.Second, killed), "", []string{"ContainerCrashing/app"}},
		{"startup, checks that take longer than the period", slow, ran(120*time.Second, killed), "", []string{"StartupProbeFailing/app"}},
		{"startup, crash at the time of a kill", startup, ran(40*time.Second, crash), "", []string{"ContainerCrashing/app"}},
		{"startup, killed and ends with 1", startup, ran(40*time.Second, crash), "app", []string{"StartupProbeFailing/app"}},
		{"startup, killed before, crash 20 min later", startup, ran(20*time.Minute, crash), "app", []string{"StartupProbeFailing/app", "ContainerCrashing/app"}},
		{"startup, the kill is of another container", startup, ran(2*time.Second, crash), "app-2", []string{"ContainerCrashing/app"}},
		{"liveness, crash 20 min later", liveness, ran(20*time.Minute, crash), "", []string{"ContainerCrashing/app"}},
		{"liveness, stopped 20 min later", liveness, ran(20*time.Minute, stopped), "", []string{"LivenessProbeFailing/app"}},
		{"liveness, one second before a kill", liveness, ran(19*time.Second, killed), "", []string{"ContainerCrashing/app"}},
		{"liveness, at the first kill", liveness, ran(20*time.Second, killed), "", []string{"LivenessProbeFailing/app"}},
		{"liveness, killed before, crash after 2 s", liveness, ran(2*time.Second, crash), "app", []string{"LivenessProbeFailing/app", "ContainerCrashing/app"}},
		{"liveness, out of memory", liveness, oom, "", []string{"MemoryLimitExceeded/app"}},
		{"liveness, unknown duration and a crash", liveness, noTimes(crash), "", []string{"ContainerCrashing/app"}},
		{"liveness, unknown duration and stopped", liveness, noTimes(stopped), "", []string{"LivenessProbeFailing/app"}},
	} {
		for _, sidecar := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, sidecar=%t", c.name, sidecar), func(t *testing.T) {
				p := pod(evidence.Container{Name: "app", Init: sidecar, Sidecar: sidecar, RestartCount: 4, LastTermination: c.run,
					State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}, Probes: []evidence.Probe{c.probe}})
				kind := strings.ToUpper(c.probe.Type[:1]) + c.probe.Type[1:]
				p.Events = []evidence.Event{warning("Unhealthy", kind+" probe failed: dial tcp 10.0.0.9:8080: connect: connection refused")}
				if c.killing != "" {
					p.Events = slices.Insert(p.Events, 0, killing(c.killing, c.probe.Type, sidecar))
				}
				p.AddFile("logs/app.previous.log", []byte("2026-12-16T11:59:00Z FATAL: lost the database\n"))
				fs := Run(p, en)
				if got := codes(fs); !slices.Equal(got, c.want) {
					t.Fatalf("hypotheses = %v, want %v", got, c.want)
				}
				blamed := c.probe.Type == "startup" && c.killing == "app" && len(c.want) == 1
				if strings.Contains(fs[0].Text, "is the kubelet stopping it") != blamed {
					t.Errorf("the last termination was a kill = %t: %s", blamed, fs[0].Text)
				}
				last := fs[len(fs)-1]
				if c.run.ExitCode == crash && last.Code == evidence.FindingContainerCrashing && !hasCitation(last, "raw/logs/app.previous.log", "FATAL: lost the database") {
					t.Errorf("a crash without the line of the log: %+v", last)
				}
			})
		}
	}
}

// killing is the event of the kubelet when it kills a container for a probe. The one of a
// native sidecar has another text.
func killing(container, probe string, sidecar bool) evidence.Event {
	text := fmt.Sprintf("Container %s failed %s probe, will be restarted", container, probe)
	if sidecar {
		text = fmt.Sprintf("Init container %s failed %s probe", container, probe)
	}
	return evidence.Event{Object: "Pod/x", Type: "Normal", Reason: "Killing", Count: 1, Message: text}
}

// The time of the events tells more than how long the run lasted: a kill during the run is
// what ended it, and so is, for a process that was stopped, a check that failed when the
// kubelet kills for it, even if the app took minutes to stop.
func TestProbeAndTheTimeOfTheEvents(t *testing.T) {
	liveness := evidence.Probe{Type: "liveness", Action: "httpGet http :8080/health", Period: 10, FailureThreshold: 3}                 // kills after 20 s
	startup := evidence.Probe{Type: "startup", Action: "httpGet http :8080/started", InitialDelay: 5, Period: 10, FailureThreshold: 3} // from 25 to 45 s, and 35 s to stop
	const none, before = -time.Hour, -30 * time.Minute                                                                                 // no event, and one from before the run
	const startupText, livenessText = "or the kubelet stopped it for the failing startup probe", "or the kubelet stopped it for the failing liveness probe"
	for _, c := range []struct {
		name         string
		probe        evidence.Probe
		lasted       time.Duration
		code         int32
		failed, kill time.Duration // from the start of the run
		want         []string
		text         string // in the last hypothesis
	}{
		{"startup, 2 min to stop, SIGKILL", startup, 156 * time.Second, 137, 35 * time.Second, none, []string{"StartupProbeFailing/app"}, ""},
		{"startup, 1 min to stop, code 0", startup, 96 * time.Second, 0, 35 * time.Second, none, []string{"StartupProbeFailing/app"}, ""},
		{"startup, 1 min to stop, code 1", startup, 96 * time.Second, 1, 35 * time.Second, 35 * time.Second, []string{"StartupProbeFailing/app"}, "the kubelet stopping it"},
		{"startup, slow to stop, killed in a run before", startup, 156 * time.Second, 137, before, before, []string{"StartupProbeFailing/app"}, ""},
		{"startup, check at the first moment of a kill, then SIGKILL", startup, 156 * time.Second, 137, 25 * time.Second, none, []string{"StartupProbeFailing/app"}, ""},
		{"startup, check too early for a kill, then SIGKILL", startup, 156 * time.Second, 137, 24 * time.Second, none, []string{"ContainerCrashing/app"}, "the kubelet may have killed it for a failing liveness or startup probe"},
		{"startup, check too early for a kill, then code 0", startup, 156 * time.Second, 0, 24 * time.Second, none, []string{"ContainerCompletesInLoop/app"}, ""},
		{"startup, last check at the time of a kill, 20 min before the end", startup, 20 * time.Minute, 137, 35 * time.Second, none, []string{"ContainerCrashing/app"}, "memory"},
		{"startup, last check of a run before", startup, 156 * time.Second, 137, before, none, []string{"ContainerCrashing/app"}, ""},
		{"startup, stopped with 1", startup, 36 * time.Second, 1, 35 * time.Second, none, []string{"StartupProbeFailing/app", "ContainerCrashing/app"}, startupText},
		{"liveness, stopped with 1", liveness, 10 * time.Minute, 1, 10 * time.Minute, none, []string{"LivenessProbeFailing/app", "ContainerCrashing/app"}, livenessText},
		{"liveness, stopped with 130 in 2 s", liveness, 10 * time.Minute, 130, 598 * time.Second, none, []string{"LivenessProbeFailing/app", "ContainerCrashing/app"}, livenessText},
		{"liveness, crash 3 s after a failed check", liveness, 10 * time.Minute, 1, 597 * time.Second, none, []string{"ContainerCrashing/app"}, "FATAL: lost the database"},
		{"liveness, crash with a failed check too early for a kill", liveness, 19 * time.Second, 1, 19 * time.Second, none, []string{"ContainerCrashing/app"}, "FATAL: lost the database"},
		{"liveness, killed and ends with 1", liveness, 10 * time.Minute, 1, 9 * time.Minute, 9 * time.Minute, []string{"LivenessProbeFailing/app"}, ""},
	} {
		for _, sidecar := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, sidecar=%t", c.name, sidecar), func(t *testing.T) {
				run := ran(c.lasted, c.code)
				p := pod(evidence.Container{Name: "app", Init: sidecar, Sidecar: sidecar, RestartCount: 4, LastTermination: run, Limits: map[string]string{"memory": "1Gi"},
					State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}, Probes: []evidence.Probe{c.probe}})
				p.AddFile("logs/app.previous.log", []byte("2026-12-16T11:59:00Z FATAL: lost the database\n"))
				kind := strings.ToUpper(c.probe.Type[:1]) + c.probe.Type[1:]
				add := func(e evidence.Event, after time.Duration) {
					if at := run.StartedAt.Add(after); after != none {
						e.LastSeen = &at
						p.Events = append(p.Events, e)
					}
				}
				add(killing("app", c.probe.Type, sidecar), c.kill)
				add(warning("Unhealthy", kind+" probe failed: dial tcp 10.0.0.9:8080: connect: connection refused"), c.failed)
				fs := Run(p, en)
				if got := codes(fs); !slices.Equal(got, c.want) {
					t.Fatalf("hypotheses = %v, want %v", got, c.want)
				}
				last := fs[len(fs)-1]
				if !strings.Contains(last.Text, c.text) || strings.Contains(last.Text, "; or the kubelet stopped it") != (len(c.want) == 2) {
					t.Errorf("text without %q: %s", c.text, last.Text)
				}
				if len(c.want) == 2 && !strings.Contains(last.Text, "exits on its own") {
					t.Errorf("only one of the two causes: %s", last.Text)
				}
			})
		}
	}
}

// Two containers or two probes, and only one of them explains the restarts.
func TestProbeOfWhichContainer(t *testing.T) {
	liveness := evidence.Probe{Type: "liveness", Action: "httpGet http :8080/health", Period: 10, FailureThreshold: 3}
	startup := evidence.Probe{Type: "startup", Action: "httpGet http :8080/started", InitialDelay: 5, Period: 10, FailureThreshold: 3}
	loop := evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}
	unhealthy := func(kind string) evidence.Event {
		return warning("Unhealthy", kind+" probe failed: dial tcp 10.0.0.9:8080: connect: connection refused")
	}
	oom := ran(40*time.Second, 137)
	oom.Reason = "OOMKilled"
	oomChild := ran(40*time.Second, 1)
	oomChild.Reason = "OOMKilled"
	failedNow := unhealthy("Liveness")
	failedNow.LastSeen = oomChild.FinishedAt
	ended := func(code int32) evidence.State {
		run := ran(2*time.Second, code)
		return evidence.State{Type: "terminated", Reason: run.Reason, Termination: run}
	}
	for _, c := range []struct {
		name       string
		containers []evidence.Container
		events     []evidence.Event
		want       []string
	}{
		{"only one of two containers has the probe", []evidence.Container{
			{Name: "app", State: loop, LastTermination: ran(36*time.Second, 143), Probes: []evidence.Probe{startup}},
			{Name: "side", State: loop, LastTermination: ran(36*time.Second, 143)}},
			[]evidence.Event{unhealthy("Startup")}, []string{"StartupProbeFailing/app", "ContainerCrashing/side"}},
		{"the startup probe passed long ago, and the kill is for liveness", []evidence.Container{
			{Name: "app", State: loop, LastTermination: ran(20*time.Minute, 143), Probes: []evidence.Probe{startup, liveness}}},
			[]evidence.Event{unhealthy("Startup"), unhealthy("Liveness"), killing("app", "liveness", false)}, []string{"LivenessProbeFailing/app"}},
		{"out of memory, and a kill before", []evidence.Container{
			{Name: "app", State: loop, LastTermination: oom, Probes: []evidence.Probe{startup}}},
			[]evidence.Event{unhealthy("Startup"), killing("app", "startup", false)}, []string{"MemoryLimitExceeded/app", "StartupProbeFailing/app"}},
		{"out of memory in a child process, just after a failed check", []evidence.Container{
			{Name: "app", State: loop, LastTermination: oomChild, Probes: []evidence.Probe{liveness}}},
			[]evidence.Event{failedNow}, []string{"MemoryLimitExceeded/app"}},
		{"killed in the run before, and the one that just ended crashed", []evidence.Container{
			{Name: "app", State: ended(1), LastTermination: ran(40*time.Second, 1), Probes: []evidence.Probe{startup}}},
			[]evidence.Event{unhealthy("Startup"), killing("app", "startup", false)}, []string{"StartupProbeFailing/app", "ContainerCrashing/app"}},
		{"no kill, and the run that just ended was too short for one", []evidence.Container{
			{Name: "app", State: ended(137), LastTermination: ran(40*time.Second, 137), Probes: []evidence.Probe{liveness}}},
			[]evidence.Event{unhealthy("Liveness")}, []string{"ContainerCrashing/app"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			for i := range c.containers {
				c.containers[i].RestartCount = 4
			}
			p := pod(c.containers...)
			p.Events = c.events
			fs := Run(p, en)
			if got := codes(fs); !slices.Equal(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			for _, f := range fs {
				if f.Code == evidence.FindingStartupProbeFailing && c.containers[0].LastTermination == oom && strings.Contains(f.Text, "its last termination") {
					t.Errorf("the lack of memory is told as a stop by the kubelet: %s", f.Text)
				}
			}
		})
	}
}

// nodeWith returns a node package of n1 with the conditions and taints.
func nodeWith(conds []evidence.Condition, taints ...string) *evidence.Package {
	p := evidence.NewPackage("node", "n1", evidenceTime)
	p.Node = &evidence.Node{Name: "n1", Conditions: conds, Taints: taints, Allocatable: map[string]string{"memory": "128Mi"}}
	return p
}

var memoryPressure = evidence.Condition{Type: "MemoryPressure", Status: "True", Reason: "KubeletHasInsufficientMemory", Message: "kubelet has insufficient memory available"}

// crashed is a pod whose container has just ended with code now, after a run that
// ended with code before, and one log file with an error line.
func crashed(now, before int32, phase, log string) *evidence.Package {
	p := pod(evidence.Container{Name: "app", RestartCount: 3,
		State:           evidence.State{Type: "terminated", Reason: "Error", Termination: &evidence.Termination{Reason: "Error", ExitCode: now}},
		LastTermination: &evidence.Termination{Reason: "Error", ExitCode: before}})
	p.Pod.Phase = phase
	p.AddFile(log, []byte("2026-12-16T11:59:00Z error: DB_URL variable is missing\n"))
	return p
}

// initializing is a Pending pod whose app waits for its init containers; the
// last one, migrate, has been running for the given time.
func initializing(running time.Duration, cs ...evidence.Container) *evidence.Package {
	started := evidenceTime.Add(-running)
	cs = append(cs,
		evidence.Container{Name: "migrate", Init: true, State: evidence.State{Type: "running", StartedAt: &started}},
		evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "PodInitializing"}})
	p := pod(cs...)
	p.Pod.Phase = "Pending"
	p.Pod.Conditions = []evidence.Condition{{Type: "Initialized", Status: "False", Reason: "ContainersNotInitialized", Message: "containers with incomplete status: [migrate]"}}
	return p
}

// completedLoop is a container in CrashLoopBackOff whose last run ended with
// code 0 after lasting d.
func completedLoop(name string, d time.Duration) evidence.Container {
	start := evidenceTime.Add(-time.Minute)
	end := start.Add(d)
	return evidence.Container{Name: name, RestartCount: 5, State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"},
		LastTermination: &evidence.Termination{Reason: "Completed", ExitCode: 0, StartedAt: &start, FinishedAt: &end}}
}

// ran is the end of a run that lasted d, with the reason "Error".
func ran(d time.Duration, exitCode int32) *evidence.Termination {
	start := evidenceTime.Add(-10 * time.Minute)
	end := start.Add(d)
	return &evidence.Termination{Reason: "Error", ExitCode: exitCode, StartedAt: &start, FinishedAt: &end}
}

func TestRules(t *testing.T) {
	crashLoop := evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}
	// The kubelet can only kill for this probe after 20 s.
	liveness := []evidence.Probe{{Type: "liveness", Action: "httpGet http :8080/health", Period: 10, FailureThreshold: 3}}
	cases := []struct {
		name  string
		p     func() *evidence.Package
		want  []string
		check func(t *testing.T, fs []evidence.Finding)
	}{
		{"pod without an owner ends with 0 in a loop", func() *evidence.Package {
			p := pod(completedLoop("app", 0))
			p.AddFile("logs/app.previous.log", []byte("2026-12-16T11:59:00Z report sent\n"))
			return p
		}, []string{"ContainerCompletesInLoop/app"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.HasSuffix(f.Text, "the last line of the previous run is: report sent") || !hasCitation(f, "evidence.json", "CrashLoopBackOff") ||
				!hasStep(f, "--previous") || !hasStep(f, "restartPolicy OnFailure or Never") || hasStep(f, "the pods of a") {
				t.Errorf("bare pod: %+v", f)
			}
		}},
		{"StatefulSet container that just ended with 0 again, without logs", func() *evidence.Package {
			c := completedLoop("app", 0)
			c.State = evidence.State{Type: "terminated", Reason: "Completed", Termination: &evidence.Termination{Reason: "Completed", ExitCode: 0}}
			p := pod(c)
			p.Pod.Phase = "Running"
			p.Pod.Owners = []evidence.Owner{{Kind: "StatefulSet", Name: "db"}}
			return p
		}, []string{"ContainerCompletesInLoop/app"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.HasSuffix(f.Text, "the package has no log line from it") || !hasStep(f, "the pods of a StatefulSet") || !hasStep(f, "logs x -c app`") {
				t.Errorf("StatefulSet: %+v", f)
			}
		}},
		{"native sidecar ends with 0 in a loop", func() *evidence.Package {
			c := completedLoop("proxy", 0)
			c.Init, c.Sidecar = true, true
			return pod(c, evidence.Container{Name: "app", State: evidence.State{Type: "running"}})
		}, []string{"ContainerCompletesInLoop/proxy"}, func(t *testing.T, fs []evidence.Finding) {
			if !hasStep(fs[0], "regular init container") || hasStep(fs[0], "a pod without restartPolicy") {
				t.Errorf("sidecar step: %v", fs[0].NextSteps)
			}
		}},
		{"liveness probe, but the run ended before any kill was possible", func() *evidence.Package {
			c := completedLoop("app", 2*time.Second)
			c.Probes = []evidence.Probe{{Type: "liveness", Action: "httpGet http :80/healthz", InitialDelay: 3, Period: 5, FailureThreshold: 2}}
			return pod(c)
		}, []string{"ContainerCompletesInLoop/app"}, nil},
		{"liveness kill with its event, and a last run too short for one", func() *evidence.Package {
			c := completedLoop("web", time.Second)
			c.Probes = []evidence.Probe{{Type: "liveness", Action: "httpGet http :80/healthz", InitialDelay: 3, Period: 5, FailureThreshold: 2}}
			p := pod(c)
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: HTTP probe failed with statuscode: 404"),
				{Object: "Pod/x", Type: "Normal", Reason: "Killing", Message: "Container web failed liveness probe, will be restarted", Count: 2}}
			return p
		}, []string{"LivenessProbeFailing/web", "ContainerCompletesInLoop/web"}, nil},
		{"liveness check failed, but the run ended before any kill was possible", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop, LastTermination: ran(5*time.Second, 1), Probes: liveness})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: dial tcp 10.0.0.9:8080: connect: connection refused")}
			return p
		}, []string{"ContainerCrashing/app"}, nil},
		{"liveness check failed, and the run that just ended was too short for a kill", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 4, LastTermination: ran(time.Minute, 1), Probes: liveness,
				State: evidence.State{Type: "terminated", Reason: "Error", Termination: ran(5*time.Second, 1)}})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: dial tcp 10.0.0.9:8080: connect: connection refused")}
			return p
		}, []string{"ContainerCrashing/app"}, nil},
		{"startup probe killed one container, the other exits on its own", func() *evidence.Package {
			startup := []evidence.Probe{{Type: "startup", Action: "tcpSocket :5432", Period: 5, FailureThreshold: 3}}
			p := pod(evidence.Container{Name: "api", RestartCount: 4, State: crashLoop, LastTermination: ran(12*time.Second, 1), Probes: startup},
				evidence.Container{Name: "worker", RestartCount: 4, State: crashLoop, LastTermination: ran(2*time.Second, 1), Probes: startup})
			p.Events = []evidence.Event{warning("Unhealthy", "Startup probe failed: dial tcp 10.0.0.9:5432: connect: connection refused"),
				{Object: "Pod/x", Type: "Normal", Reason: "Killing", Message: "Container api failed startup probe, will be restarted", Count: 2}}
			return p
		}, []string{"StartupProbeFailing/api", "ContainerCrashing/worker"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "its last termination (Error, code 1) is the kubelet stopping it") {
				t.Errorf("a kill of an app that ends with 1: %s", fs[0].Text)
			}
		}},
		{"startup probe killed it before, but not in the last run", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", RestartCount: 4, State: crashLoop, LastTermination: ran(2*time.Second, 1),
				Probes: []evidence.Probe{{Type: "startup", Action: "tcpSocket :5432", Period: 5, FailureThreshold: 3}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Startup probe failed: dial tcp 10.0.0.9:5432: connect: connection refused"),
				{Object: "Pod/x", Type: "Normal", Reason: "Killing", Message: "Container api failed startup probe, will be restarted", Count: 1}}
			return p
		}, []string{"StartupProbeFailing/api", "ContainerCrashing/api"}, func(t *testing.T, fs []evidence.Finding) {
			if strings.Contains(fs[0].Text, "last termination") {
				t.Errorf("the last run was too short for a kill: %s", fs[0].Text)
			}
		}},
		{"liveness probe, a run long enough for a kill and no event left", func() *evidence.Package {
			c := completedLoop("app", 8*time.Second)
			c.Probes = []evidence.Probe{{Type: "liveness", Action: "httpGet http :80/healthz", InitialDelay: 3, Period: 5, FailureThreshold: 2}}
			return pod(c)
		}, []string{}, nil},
		{"startup probe and a run of unknown duration", func() *evidence.Package {
			c := completedLoop("app", 0)
			c.LastTermination.FinishedAt = nil
			c.Probes = []evidence.Probe{{Type: "startup", Action: "tcpSocket :5432", Period: 5, FailureThreshold: 3}}
			return pod(c)
		}, []string{}, nil},
		{"regular init container that ended with 0", func() *evidence.Package {
			c := completedLoop("setup", 0)
			c.Init = true
			return pod(c)
		}, []string{}, nil},
		{"ended with 0 once, not restarted", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", State: evidence.State{Type: "terminated", Reason: "Completed", Termination: &evidence.Termination{Reason: "Completed", ExitCode: 0}}})
		}, []string{}, nil},
		{"failed before, ended with 0 now", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 1,
				State:           evidence.State{Type: "terminated", Reason: "Completed", Termination: &evidence.Termination{Reason: "Completed", ExitCode: 0}},
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1}})
			p.Pod.Phase = "Running"
			return p
		}, []string{}, nil},
		{"startup probe kills an app that ends with 143, still in its first back-off", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", RestartCount: 2, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 143},
				Probes:          []evidence.Probe{{Type: "readiness", Action: "httpGet http :8080/ready"}, {Type: "startup", Action: "httpGet http :8080/started", InitialDelay: 10, Period: 10, FailureThreshold: 6}}})
			p.Events = []evidence.Event{
				warning("Unhealthy", "Startup probe failed: HTTP probe failed with statuscode: 503"),
				{Object: "Pod/x", Type: "Normal", Reason: "Killing", Message: "Container api failed startup probe, will be restarted", Count: 2},
			}
			p.AddFile("logs/api.previous.log", []byte("2026-12-16T11:59:00Z ERROR: still loading the cache\n"))
			return p
		}, []string{"StartupProbeFailing/api"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "gives it 70 s to start (initialDelaySeconds 10 + failureThreshold 6 × periodSeconds 10)") ||
				!strings.Contains(f.Text, "(Error, code 143) is the kubelet stopping it") || !hasCitation(f, "evidence.json", "143") ||
				!hasCitation(f, "evidence.json", "httpGet http :8080/started") || hasCitation(f, "evidence.json", "httpGet http :8080/ready") {
				t.Errorf("kill with 143: %+v", f)
			}
		}},
		{"startup probe failing, the Killing event already expired", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", RestartCount: 9, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Completed", ExitCode: 0},
				Probes:          []evidence.Probe{{Type: "startup", Action: "tcpSocket :5432", Period: 5, FailureThreshold: 3}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Startup probe failed: dial tcp 10.0.0.9:5432: connect: connection refused")}
			return p
		}, []string{"StartupProbeFailing/api"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if strings.Contains(f.Text, "last termination") || !strings.HasSuffix(f.Text, "or the probe's port or path is wrong") {
				t.Errorf("without the Killing event, nothing about the last termination: %+v", f)
			}
		}},
		{"startup probe errored only because the container had exited", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", RestartCount: 3, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1},
				Probes:          []evidence.Probe{{Type: "startup", Action: "httpGet http :8080/started", Period: 10, FailureThreshold: 30}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Startup probe errored: rpc error: code = NotFound desc = failed to exec in container: container is in CONTAINER_EXITED state")}
			return p
		}, []string{"ContainerCrashing/api"}, nil},
		{"startup probe failing before the first kill", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", State: evidence.State{Type: "running"},
				Probes: []evidence.Probe{{Type: "startup", Action: "httpGet http :8080/started", Period: 10, FailureThreshold: 30}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Startup probe failed: HTTP probe failed with statuscode: 503")}
			return p
		}, []string{}, nil},
		{"second init container running for two hours, after the first ended", func() *evidence.Package {
			done := evidence.Container{Name: "wait-db", Init: true, State: evidence.State{Type: "terminated", Reason: "Completed",
				Termination: &evidence.Termination{Reason: "Completed"}}}
			p := initializing(2*time.Hour+5*time.Minute+40*time.Second, done)
			p.Pod.Owners = []evidence.Owner{{Kind: "ReplicaSet", Name: "app-1"}, {Kind: "Deployment", Name: "app"}}
			p.AddFile("logs/migrate.log", []byte("2026-12-16T09:55:00Z applying 0041_orders\n2026-12-16T09:55:01Z applying 0042_invoices\n\n"))
			return p
		}, []string{"InitContainerNotFinishing/migrate"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "migrate has been running for 2 h 5 min") || !strings.HasSuffix(f.Text, "is: applying 0042_invoices") ||
				!hasCitation(f, "raw/logs/migrate.log", "0042_invoices") || !hasStep(f, "rollout history deployment/app") {
				t.Errorf("long migration: %+v", f)
			}
			for _, c := range f.Evidence {
				if c.Path == "L3" {
					t.Errorf("cited the empty line: %+v", c)
				}
			}
		}},
		{"init container running without a log", func() *evidence.Package {
			return initializing(3 * time.Minute)
		}, []string{"InitContainerNotFinishing/migrate"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "the package has no log line from it") || hasCitation(f, "raw/logs/migrate.log", "") || hasStep(f, "rollout history") {
				t.Errorf("no log, no Deployment: %+v", f)
			}
		}},
		{"init container last seen running on a node that lost contact", func() *evidence.Package {
			p := initializing(8 * time.Minute)
			p.Node = &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "Unknown", Reason: "NodeStatusUnknown"}}}
			return p
		}, []string{"NodeNotReady/"}, nil},
		{"init container running on a node that is not ready but still reports", func() *evidence.Package {
			p := initializing(8 * time.Minute)
			p.Node = &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "Ready", Status: "False", Reason: "KubeletNotReady"}}}
			return p
		}, []string{"NodeNotReady/", "InitContainerNotFinishing/migrate"}, nil},
		{"init container running for less than a minute", func() *evidence.Package {
			return initializing(50 * time.Second)
		}, []string{}, nil},
		{"native sidecar running for an hour while the pod is Pending", func() *evidence.Package {
			started := evidenceTime.Add(-time.Hour)
			p := pod(evidence.Container{Name: "proxy", Init: true, Sidecar: true, State: evidence.State{Type: "running", StartedAt: &started}},
				evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
			p.Pod.Phase = "Pending"
			return p
		}, []string{}, nil},
		{"init container running in a pod that is not Pending", func() *evidence.Package {
			p := initializing(time.Hour)
			p.Pod.Phase = "Failed"
			return p
		}, []string{}, nil},
		{"missing key of a Secret, cited in env", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", State: evidence.State{Type: "waiting", Reason: "CreateContainerConfigError",
				Message: "couldn't find key password in Secret lab/db"},
				Env: []evidence.EnvRef{{Name: "DB_USER", Source: "secret db/user"}, {Name: "DB_PASSWORD", Source: "secret db/password"}}})
			p.Events = []evidence.Event{warning("Failed", "Error: couldn't find key password in Secret lab/db")}
			return p
		}, []string{"ConfigMapOrSecretMissing/api"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "key password of Secret db") || !hasCitation(f, "evidence.json", "secret db/password") ||
				hasCitation(f, "evidence.json", "secret db/user") || !hasStep(f, "describe secret db") {
				t.Errorf("missing key: %+v", f)
			}
		}},
		{"missing ConfigMap in envFrom, known only from the event", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", State: evidence.State{Type: "waiting", Reason: "CreateContainerConfigError"},
				Env: []evidence.EnvRef{{Name: "*", Source: "envFrom configMap settings"}}})
			p.Events = []evidence.Event{warning("Failed", `Error: configmap "settings" not found`)}
			return p
		}, []string{"ConfigMapOrSecretMissing/api"}, func(t *testing.T, fs []evidence.Finding) {
			if !hasCitation(fs[0], "evidence.json", "envFrom configMap settings") || !strings.Contains(fs[0].Text, "ConfigMap settings") {
				t.Errorf("envFrom: %+v", fs[0])
			}
		}},
		{"another configuration error raises nothing", func() *evidence.Package {
			p := pod(evidence.Container{Name: "api", State: evidence.State{Type: "waiting", Reason: "CreateContainerConfigError",
				Message: "container has runAsNonRoot and image will run as root (pod: \"x_lab\", container: api)"}})
			p.Events = []evidence.Event{warning("Failed", "Error: container has runAsNonRoot and image will run as root")}
			return p
		}, []string{}, nil},
		{"a volume of a missing ConfigMap and Secret", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
			p.Events = []evidence.Event{warning("FailedMount", `MountVolume.SetUp failed for volume "cfg" : [configmap "a" not found, secret "b" not found]`)}
			return p
		}, []string{"ConfigMapOrSecretMissing/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "volume cfg references ConfigMap a, Secret b, none of them found") || !hasStep(fs[0], "get configmap a") || !hasStep(fs[0], "get secret b") {
				t.Errorf("projected volume: %+v", fs[0])
			}
		}},
		{"an old FailedMount once the containers run raises nothing", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running"}})
			p.Events = []evidence.Event{warning("FailedMount", `MountVolume.SetUp failed for volume "tls" : secret "app-tls" not found`)}
			return p
		}, []string{}, nil},
		{"a FailedMount of another cause is not about a ConfigMap", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
			p.Events = []evidence.Event{warning("FailedMount", "MountVolume.MountDevice failed for volume \"pvc-1\" : rpc error: code = DeadlineExceeded")}
			return p
		}, []string{"VolumeNotMounting/"}, nil},
		{"healthy pod", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running"}})
		}, []string{}, nil},
		{"node package", func() *evidence.Package {
			p := evidence.NewPackage("node", "n1", evidenceTime)
			p.Node = &evidence.Node{Name: "n1"}
			return p
		}, []string{}, nil},
		{"OOM without a limit points to the node", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 2, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}})
		}, []string{"MemoryLimitExceeded/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "no memory limit") || !hasCitation(fs[0], "evidence.json", "n1") || !hasStep(fs[0], "describe node n1") {
				t.Errorf("no-limit variant: %+v", fs[0])
			}
		}},
		{"OOM in the current state, without a restart (Job)", func() *evidence.Package {
			return pod(evidence.Container{Name: "job", State: evidence.State{Type: "terminated",
				Termination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}}, Limits: map[string]string{"memory": "1Gi"}})
		}, []string{"MemoryLimitExceeded/job"}, func(t *testing.T, fs []evidence.Finding) {
			if fs[0].Evidence[0].Path != "/pod/containers/0/state/termination/reason" {
				t.Errorf("path = %s", fs[0].Evidence[0].Path)
			}
		}},
		{"liveness explains the crash loop", func() *evidence.Package {
			p := pod(evidence.Container{Name: "web", RestartCount: 5, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 137},
				Probes:          []evidence.Probe{{Type: "liveness", Action: "httpGet http :8080/health"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: Get \"http://10.0.0.1:8080/health\": context deadline exceeded")}
			return p
		}, []string{"LivenessProbeFailing/web"}, nil},
		{"liveness failing before any restart is not raised yet", func() *evidence.Package {
			p := pod(evidence.Container{Name: "web", State: evidence.State{Type: "running"},
				Probes: []evidence.Probe{{Type: "liveness", Action: "httpGet http :8080/health"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: timeout")}
			return p
		}, []string{}, nil},
		{"readiness errored because the container exited is not raised", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 3, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1},
				Probes:          []evidence.Probe{{Type: "readiness", Action: "exec true"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state")}
			return p
		}, []string{"ContainerCrashing/app"}, nil},
		{"liveness errored because the container exited does not hide the crash", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 3, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1},
				Probes:          []evidence.Probe{{Type: "liveness", Action: "exec true"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe errored: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state")}
			return p
		}, []string{"ContainerCrashing/app"}, nil},
		{"liveness errored on a task already gone does not hide the crash", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 3, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1},
				Probes:          []evidence.Probe{{Type: "liveness", Action: "exec true"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task 1e90 not found")}
			return p
		}, []string{"ContainerCrashing/app"}, nil},
		{"readiness of a container that is not running is not raised", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 3, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1},
				Probes:          []evidence.Probe{{Type: "readiness", Action: "httpGet http :8080/ready"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Readiness probe failed: Get \"http://10.0.0.1:8080/ready\": connect: connection refused")}
			return p
		}, []string{"ContainerCrashing/app"}, nil},
		{"readiness errored on a running container is raised", func() *evidence.Package {
			p := pod(evidence.Container{Name: "web", State: evidence.State{Type: "running"},
				Probes: []evidence.Probe{{Type: "readiness", Action: "exec /check"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Readiness probe errored: rpc error: code = DeadlineExceeded desc = failed to exec in container: timeout 1s exceeded: context deadline exceeded")}
			return p
		}, []string{"ReadinessProbeFailing/web"}, nil},
		{"readiness passing again", func() *evidence.Package {
			p := pod(evidence.Container{Name: "web", Ready: true, State: evidence.State{Type: "running"},
				Probes: []evidence.Probe{{Type: "readiness", Action: "exec cat /tmp/ready"}}})
			p.Events = []evidence.Event{warning("Unhealthy", "Readiness probe failed: no such file")}
			return p
		}, []string{}, nil},
		{"one past crash, running now", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", Ready: true, RestartCount: 1, State: evidence.State{Type: "running"},
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1}})
		}, []string{}, nil},
		{"crash loop with command not found", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "ContainerCannotRun", ExitCode: 127}})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "not found in the image") {
				t.Errorf("text: %s", fs[0].Text)
			}
		}},
		{"SIGKILL with a memory limit points to memory, without OOMKilled", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 137},
				Limits:          map[string]string{"memory": "64Mi"},
				Env:             []evidence.EnvRef{{Name: "DB_URL", Source: "secret db/url"}}})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if strings.Contains(f.Text, "exits on its own") || !strings.Contains(f.Text, "SIGKILL (code 137)") ||
				!strings.Contains(f.Text, "more memory than its limit (64Mi)") || strings.Contains(f.Text, "kubelet") {
				t.Errorf("text: %s", f.Text)
			}
			if !hasCitation(f, "evidence.json", "64Mi") || !hasStep(f, "top pod") || !hasStep(f, "Killing") || !hasStep(f, "--previous") || hasStep(f, "/env") {
				t.Errorf("citations or steps: %+v", f)
			}
		}},
		{"SIGKILL after a run too short for a probe kill does not blame the probe", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: ran(5*time.Second, 137), Limits: map[string]string{"memory": "64Mi"}, Probes: liveness})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if strings.Contains(fs[0].Text, "kubelet") {
				t.Errorf("text: %s", fs[0].Text)
			}
		}},
		{"SIGKILL after a run long enough for a probe kill gives both causes", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: ran(time.Minute, 137), Limits: map[string]string{"memory": "64Mi"}, Probes: liveness})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "liveness or startup probe") || !strings.Contains(fs[0].Text, "limit (64Mi)") {
				t.Errorf("text: %s", fs[0].Text)
			}
		}},
		{"SIGKILL again, with a probe and no limit: the last run decides", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: evidence.State{Type: "terminated", Termination: ran(time.Minute, 137)},
				LastTermination: ran(5*time.Second, 137), Probes: liveness})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "liveness or startup probe") || !strings.Contains(fs[0].Text, "the node may have run out of memory") {
				t.Errorf("text: %s", fs[0].Text)
			}
		}},
		{"SIGKILL without a limit or a probe points to the node", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 137}})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "no memory limit") || !hasCitation(f, "evidence.json", "n1") || !hasStep(f, "describe node n1") || hasStep(f, "top pod") {
				t.Errorf("no-limit variant: %+v", f)
			}
		}},
		{"an OOMKilled run after a SIGKILL reported as Error is memory", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: evidence.State{Type: "terminated",
				Termination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}},
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 137}, Limits: map[string]string{"memory": "64Mi"}})
		}, []string{"MemoryLimitExceeded/app"}, nil},
		{"SIGTERM after a run long enough for a probe kill points to the probe", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: ran(time.Minute, 143), Limits: map[string]string{"memory": "64Mi"},
				Probes: append([]evidence.Probe{{Type: "readiness", Action: "exec true"}}, liveness...),
				Env:    []evidence.EnvRef{{Name: "DB_URL", Source: "secret db/url"}}})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "SIGTERM (code 143)") || !strings.Contains(f.Text, "failing liveness probe (httpGet http :8080/health)") ||
				strings.Contains(f.Text, "memory") || strings.Contains(f.Text, "exits on its own") {
				t.Errorf("text: %s", f.Text)
			}
			if !slices.ContainsFunc(f.Evidence, func(c evidence.Citation) bool { return c.Path == "/pod/containers/0/probes/1/action" }) ||
				!hasStep(f, "Killing") || !hasStep(f, "--previous") || hasStep(f, "/env") {
				t.Errorf("citations or steps: %+v", f)
			}
		}},
		{"SIGTERM after a run too short for a probe kill points to the container", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: ran(5*time.Second, 143), Probes: liveness})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "comes from the container itself") || !hasStep(fs[0], "command and arguments") || hasStep(fs[0], "Killing") {
				t.Errorf("finding: %+v", fs[0])
			}
		}},
		{"SIGTERM with the liveness event is only the probe", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop, LastTermination: ran(time.Minute, 143), Probes: liveness})
			p.Events = []evidence.Event{warning("Unhealthy", "Liveness probe failed: HTTP probe failed with statuscode: 503")}
			return p
		}, []string{"LivenessProbeFailing/app"}, nil},
		{"crash loop without log points to configuration", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", RestartCount: 4, State: crashLoop,
				LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 2},
				Env:             []evidence.EnvRef{{Name: "DB_URL", Source: "secret db/url"}}})
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "no log line from it") || !hasStep(fs[0], "/pod/containers/0/env") {
				t.Errorf("no-log variant: %+v", fs[0])
			}
		}},
		{"just crashed again, before CrashLoopBackOff", func() *evidence.Package {
			return crashed(1, 1, "Running", "logs/app.log")
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if f.Evidence[0].Path != "/pod/containers/0/state/termination/exitCode" || !hasCitation(f, "raw/logs/app.log", "DB_URL") ||
				!strings.Contains(f.Text, "last run is: error: DB_URL") || hasStep(f, "--previous") {
				t.Errorf("terminated variant: %+v", f)
			}
		}},
		{"just crashed again, only the previous log", func() *evidence.Package {
			return crashed(1, 1, "Running", "logs/app.previous.log")
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !hasCitation(fs[0], "raw/logs/app.previous.log", "DB_URL") || !strings.Contains(fs[0].Text, "previous run is: error: DB_URL") {
				t.Errorf("previous log not used: %+v", fs[0])
			}
		}},
		{"crash loop whose previous log is gone", func() *evidence.Package {
			p := crashed(1, 1, "Running", "logs/app.log")
			p.Pod.Containers[0].State = crashLoop
			return p
		}, []string{"ContainerCrashing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !hasCitation(fs[0], "raw/logs/app.log", "DB_URL") {
				t.Errorf("current log not used: %+v", fs[0])
			}
		}},
		{"crashed before, ended now by a deletion", func() *evidence.Package {
			return crashed(143, 1, "Running", "logs/app.log")
		}, []string{}, nil},
		{"finished well after a crash", func() *evidence.Package {
			return crashed(0, 1, "Running", "logs/app.log")
		}, []string{}, nil},
		{"failed for good, no more restarts", func() *evidence.Package {
			return crashed(1, 1, "Failed", "logs/app.log")
		}, []string{}, nil},
		{"registry refuses the pull", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", Image: "registry.example/app:1", State: evidence.State{Type: "waiting", Reason: "ErrImagePull",
				Message: "failed to authorize: 401 Unauthorized"}})
			p.Pod.Owners = []evidence.Owner{{Kind: "ReplicaSet", Name: "app-1"}}
			return p
		}, []string{"ImagePullFailing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !hasStep(fs[0], "imagePullSecrets") || hasStep(fs[0], "rollout history") {
				t.Errorf("auth variant, without a deployment: %v", fs[0].NextSteps)
			}
		}},
		{"registry unreachable", func() *evidence.Package {
			return pod(evidence.Container{Name: "app", Image: "registry.internal/app:1", State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff",
				Message: `dial tcp: lookup registry.internal: no such host`}})
		}, []string{"ImagePullFailing/app"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "could not reach the registry") {
				t.Errorf("network variant: %s", fs[0].Text)
			}
		}},
		{"claim with a StorageClass that does not exist explains the scheduler", func() *evidence.Package {
			p := pendingOn("0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found",
				evidence.Claim{Name: "data", Volume: "data", Phase: "Pending", StorageClass: "fast"})
			p.Events = []evidence.Event{{Object: "PersistentVolumeClaim/data", Type: "Warning", Reason: "ProvisioningFailed",
				Message: `storageclass.storage.k8s.io "fast" not found`, Count: 4}}
			return p
		}, []string{"VolumeClaimNotBound/"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if f.Object != "PersistentVolumeClaim/data" || !strings.Contains(f.Text, "StorageClass fast, which does not exist") {
				t.Errorf("class variant: %+v", f)
			}
			if !hasCitation(f, "evidence.json", "unbound immediate") || !hasStep(f, "kubectl get storageclass") || !hasStep(f, "describe pvc data") {
				t.Errorf("should cite the scheduler and point to the classes: %+v", f)
			}
		}},
		{"claim that does not exist", func() *evidence.Package {
			return pendingOn(`0/3 nodes are available: persistentvolumeclaim "data" not found. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.`,
				evidence.Claim{Name: "data", Volume: "storage", Missing: true})
		}, []string{"VolumeClaimNotBound/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "does not exist in namespace lab") || fs[0].Evidence[0].Path != "/pod/claims/0/missing" {
				t.Errorf("missing variant: %+v", fs[0])
			}
		}},
		{"claim without class and no default", func() *evidence.Package {
			p := pendingOn("0/3 nodes are available: pod has unbound immediate PersistentVolumeClaims.",
				evidence.Claim{Name: "data", Volume: "data", Phase: "Pending"})
			p.Events = []evidence.Event{{Object: "PersistentVolumeClaim/data", Type: "Normal", Reason: "FailedBinding",
				Message: "no persistent volumes available for this claim and no storage class is set", Count: 9}}
			return p
		}, []string{"VolumeClaimNotBound/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "has no StorageClass") || !hasStep(fs[0], "kubectl get pv") {
				t.Errorf("no-class variant: %+v", fs[0])
			}
		}},
		{"claim lost its volume", func() *evidence.Package {
			p := pod(evidence.Container{Name: "db", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
			p.Pod.Claims = []evidence.Claim{{Name: "data", Volume: "data", Phase: "Lost", VolumeName: "pvc-123"}}
			return p
		}, []string{"VolumeClaimNotBound/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "lost its PersistentVolume pvc-123") || !hasStep(fs[0], "kubectl get pv pvc-123") {
				t.Errorf("lost variant: %+v", fs[0])
			}
		}},
		{"claim waiting for its first consumer is not raised", func() *evidence.Package {
			p := pendingOn("0/3 nodes are available: 3 Insufficient memory.",
				evidence.Claim{Name: "data", Volume: "data", Phase: "Pending", StorageClass: "standard"})
			p.Pod.Containers[0].Requests = map[string]string{"memory": "64Gi"}
			p.Events = []evidence.Event{{Object: "PersistentVolumeClaim/data", Type: "Normal", Reason: "WaitForFirstConsumer",
				Message: "waiting for first consumer to be created before binding", Count: 2}}
			return p
		}, []string{"PodUnschedulable/"}, nil},
		{"claim and resources: both hypotheses", func() *evidence.Package {
			p := pendingOn("0/3 nodes are available: 1 Insufficient cpu, 2 pod has unbound immediate PersistentVolumeClaims.",
				evidence.Claim{Name: "data", Volume: "data", Phase: "Pending", StorageClass: "standard"})
			p.Events = []evidence.Event{{Object: "PersistentVolumeClaim/data", Type: "Warning", Reason: "ProvisioningFailed",
				Message: "failed to provision volume with StorageClass \"standard\": rpc error: code = Unavailable", Count: 1}}
			return p
		}, []string{"VolumeClaimNotBound/", "PodUnschedulable/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "provisioner of StorageClass standard failed") || !hasStep(fs[0], "CSI driver") {
				t.Errorf("provisioner variant: %+v", fs[0])
			}
		}},
		{"rejected by a node under memory pressure", func() *evidence.Package {
			return evicted("Pod was rejected: The node had condition: [MemoryPressure]. ", memoryPressure)
		}, []string{"PodEvicted/"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "rejected the pod on arrival") || !strings.Contains(f.Text, "MemoryPressure") {
				t.Errorf("admission variant: %s", f.Text)
			}
			if !hasCitation(f, "evidence.json", "MemoryPressure") || !hasStep(f, "describe node n1") || !hasStep(f, "not recreated") {
				t.Errorf("should cite the node condition and say nothing recreates a bare pod: %+v", f)
			}
		}},
		{"evicted for node memory, pressure already gone", func() *evidence.Package {
			p := evicted("The node was low on resource: memory. Threshold quantity: 100Mi, available: 80Mi. Container app was using 900Mi, request is 100Mi, has larger consumption of memory.",
				evidence.Condition{Type: "MemoryPressure", Status: "False"})
			p.Pod.Owners = []evidence.Owner{{Kind: "ReplicaSet", Name: "app-1"}}
			return p
		}, []string{"PodEvicted/"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if !strings.Contains(f.Text, "ran low on memory") || hasCitation(f, "evidence.json", "MemoryPressure") || !hasStep(f, "creates a replacement") {
				t.Errorf("pressure variant: %+v", f)
			}
		}},
		{"evicted for the ephemeral-storage limit", func() *evidence.Package {
			return evicted("Pod ephemeral local storage usage exceeds the total limit of containers 10Mi.")
		}, []string{"PodEvicted/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "ephemeral-storage limit") || !hasCitation(fs[0], "evidence.json", "10Mi") {
				t.Errorf("ephemeral variant: %+v", fs[0])
			}
		}},
		{"node package with disk pressure", func() *evidence.Package {
			return nodeWith([]evidence.Condition{{Type: "Ready", Status: "True"}, {Type: "DiskPressure", Status: "True", Message: "kubelet has disk pressure"}},
				"node.kubernetes.io/disk-pressure:NoSchedule")
		}, []string{"NodeUnderPressure/"}, func(t *testing.T, fs []evidence.Finding) {
			f := fs[0]
			if f.Object != "Node/n1" || !strings.Contains(f.Text, "DiskPressure") || !hasCitation(f, "evidence.json", "disk-pressure:NoSchedule") {
				t.Errorf("disk variant: %+v", f)
			}
			if !hasStep(f, "evictionHard") || !hasStep(f, "spec.nodeName=n1") {
				t.Errorf("steps: %v", f.NextSteps)
			}
		}},
		{"node package with memory pressure", func() *evidence.Package {
			return nodeWith([]evidence.Condition{memoryPressure}, "node.kubernetes.io/memory-pressure:NoSchedule")
		}, []string{"NodeUnderPressure/"}, func(t *testing.T, fs []evidence.Finding) {
			if !hasCitation(fs[0], "evidence.json", "128Mi") || !hasStep(fs[0], "top pods -A --sort-by=memory") {
				t.Errorf("memory variant: %+v", fs[0])
			}
		}},
		{"running pod on a node under pressure", func() *evidence.Package {
			p := pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running"}})
			p.Node = &evidence.Node{Name: "n1", Conditions: []evidence.Condition{{Type: "PIDPressure", Status: "True"}}}
			return p
		}, []string{"NodeUnderPressure/"}, func(t *testing.T, fs []evidence.Finding) {
			if fs[0].Object != "Node/n1" || !strings.Contains(fs[0].Text, "PIDPressure") {
				t.Errorf("pid variant: %+v", fs[0])
			}
		}},
		{"pending on a PVC, only the event left", func() *evidence.Package {
			p := pod(evidence.Container{Name: "db"})
			p.Pod.NodeName = ""
			p.Events = []evidence.Event{warning("FailedScheduling", "0/3 nodes are available: 3 pod has unbound immediate PersistentVolumeClaims. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.")}
			return p
		}, []string{"PodUnschedulable/"}, func(t *testing.T, fs []evidence.Finding) {
			if !strings.Contains(fs[0].Text, "PersistentVolumeClaim of the pod is not bound") || !hasStep(fs[0], "get pvc") {
				t.Errorf("volume variant: %+v", fs[0])
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := c.p()
			fs := Run(p, en)
			if got := codes(fs); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("hypotheses = %v, want %v", got, c.want)
			}
			// The citations resolve in the package as it would be written.
			dir := t.TempDir()
			data, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, evidence.EvidenceFile), data, 0o600); err != nil {
				t.Fatal(err)
			}
			for _, f := range p.Files {
				file := filepath.Join(dir, evidence.RawDir, f.Name)
				if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, f.Content, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			checkCitations(t, dir, fs)
			if c.check != nil {
				c.check(t, fs)
			}
		})
	}
}

func TestParseScheduler(t *testing.T) {
	cases := map[string][]string{
		"0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.": {"taint", "resource/memory"},
		"0/5 nodes are available: 2 Insufficient cpu, 3 node(s) didn't match Pod's node affinity/selector.":                                                                    {"resource/cpu", "nodeAffinity"},
		"0/2 nodes are available: 1 Too many pods, 1 node(s) were unschedulable.":                                                                                              {"resource/pods", "cordon"},
		"0/4 nodes are available: 4 node(s) didn't match pod anti-affinity rules.":                                                                                             {"podAffinity"},
		"0/1 nodes are available: 1 node(s) had volume node affinity conflict.":                                                                                                {"volume"},
		"0/4 nodes are available: 1 node(s) had untolerated taint(s), 3 node(s) didn't match PersistentVolume's node affinity.":                                                {"taint", "volume"},
		"0/3 nodes are available: 1 node(s) didn't find available persistent volumes to bind, 2 node(s) had no available volume zone.":                                         {"volume", "volume"},
		"0/1 nodes are available: 1 node(s) didn't have free ports for the requested pod ports.":                                                                               {"ports"},
		"0/1 nodes are available: 1 Insufficient nvidia.com/gpu.":                                                                                                              {"resource/nvidia.com/gpu"},
		"no nodes available to schedule pods": nil,
	}
	for m, want := range cases {
		var got []string
		for _, it := range parseScheduler(m) {
			k := it.class
			if it.resource != "" {
				k += "/" + it.resource
			}
			got = append(got, k)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("parseScheduler(%q) = %v, want %v", m, got, want)
		}
	}
}

func TestPointerEscapes(t *testing.T) {
	if got := pointer("pod", "containers", 0, "requests", "nvidia.com/gpu", "a~b"); got != "/pod/containers/0/requests/nvidia.com~1gpu/a~0b" {
		t.Errorf("pointer = %s", got)
	}
	doc := map[string]any{"a/b": map[string]any{"c~d": []any{"x"}}}
	if v, err := walk(doc, "/a~1b/c~0d/0"); err != nil || v != "x" {
		t.Errorf("walk = %v, %v", v, err)
	}
}

// The volume exists, but only other nodes can use it: to look at the claim, which is
// Bound, does not help (exploratory lab of 2026-12-22).
func TestUnschedulableByItsVolume(t *testing.T) {
	const m = "0/4 nodes are available: 1 node(s) didn't match PersistentVolume's node affinity, 3 node(s) didn't match Pod's node affinity/selector."
	for phase, want := range map[string]struct{ text, step string }{
		"Bound":   {"volume pv-1 of the pod can only be used from some nodes, and none of them can take the pod", "get pv pv-1 -o jsonpath"},
		"Pending": {"is not bound, or its volume is tied to other nodes", "get pvc"},
	} {
		p := pod(evidence.Container{Name: "app"})
		p.Pod.NodeName, p.Pod.Phase = "", "Pending"
		p.Pod.Conditions = []evidence.Condition{{Type: "PodScheduled", Status: "False", Reason: "Unschedulable", Message: m}}
		p.Pod.Claims = []evidence.Claim{{Name: "data", Volume: "d", Phase: phase, VolumeName: "pv-1"}}
		for _, f := range Run(p, en) {
			if f.Code != evidence.FindingPodUnschedulable {
				continue
			}
			if !strings.Contains(f.Text, want.text) || !hasStep(f, want.step) || phase == "Bound" && !hasCitation(f, "evidence.json", "pv-1") {
				t.Errorf("%s: %s\n%q\n%+v", phase, f.Text, f.NextSteps, f.Evidence)
			}
		}
	}
}

// Kubernetes keeps the last termination for as long as the container runs: the text says
// how old it is.
func TestMemoryLimitSaysWhen(t *testing.T) {
	for ago, want := range map[time.Duration]string{
		2 * time.Minute: "than its limit (64Mi), 2 min ago: ",
		75 * time.Hour:  "than its limit (64Mi), 3 d 3 h ago: ",
		0:               "than its limit (64Mi): ",
	} {
		end := evidenceTime.Add(-ago)
		last := &evidence.Termination{Reason: "OOMKilled", ExitCode: 137, FinishedAt: &end}
		if ago == 0 {
			last.FinishedAt = nil
		}
		fs := Run(pod(evidence.Container{Name: "app", Limits: map[string]string{"memory": "64Mi"}, RestartCount: 1, State: evidence.State{Type: "running"}, LastTermination: last}), en)
		if len(fs) != 1 || !strings.Contains(fs[0].Text, want) || (ago > 0) != hasCitation(fs[0], "evidence.json", end.Format(time.RFC3339Nano)) {
			t.Errorf("%s: %+v", ago, fs)
		}
	}
}

// Which log has the run that was killed for memory, and whether there is a usage to see:
// a container that was not restarted, as the one of a Job, has no previous log.
func TestMemoryLimitSteps(t *testing.T) {
	oom, other := ran(time.Second, 137), ran(time.Second, 1)
	oom.Reason = "OOMKilled"
	const last, previous, top = "logs x -c app`", "logs x -c app --previous`", "top pod x --containers"
	terminated := evidence.State{Type: "terminated", Termination: oom}
	for _, c := range []struct {
		name   string
		phase  string
		state  evidence.State
		before *evidence.Termination
		steps  []string
	}{
		{"ended with its pod", "Failed", terminated, nil, []string{last, "raise the limit"}},
		{"not restarted, in a pod that goes on", "Running", terminated, nil, []string{last, "raise the limit"}},
		{"restarted, and the pod ended", "Failed", terminated, oom, []string{previous, "raise the limit"}},
		{"another error before", "Running", terminated, other, []string{top, last, "raise the limit"}},
		{"killed again", "Running", terminated, oom, []string{top, previous, "raise the limit"}},
		{"in back-off", "Running", backOff, oom, []string{top, previous, "raise the limit"}},
		{"running again", "Running", evidence.State{Type: "running"}, oom, []string{top, previous, "raise the limit"}},
	} {
		p := pod(evidence.Container{Name: "app", Limits: map[string]string{"memory": "24Mi"}, State: c.state, LastTermination: c.before})
		p.Pod.Phase = c.phase
		if f := only(t, p, evidence.FindingMemoryLimitExceeded); !slices.EqualFunc(f.NextSteps, c.steps, strings.Contains) {
			t.Errorf("%s: %q\nwant %q", c.name, f.NextSteps, c.steps)
		}
	}
}
