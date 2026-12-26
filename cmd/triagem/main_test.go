package main

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/i18n"
)

const (
	shopReplicaSet = `{"kind":"ReplicaSet","apiVersion":"apps/v1","metadata":{"name":"api-5d4","namespace":"shop","uid":"r2",
		"ownerReferences":[{"apiVersion":"apps/v1","kind":"Deployment","name":"api","uid":"d2","controller":true}]}}`
	shopPod = `{"kind":"Pod","apiVersion":"v1","metadata":{"name":"api-5d4-x2k4q","namespace":"shop","uid":"p2",
		"ownerReferences":[{"apiVersion":"apps/v1","kind":"ReplicaSet","name":"api-5d4","uid":"r2","controller":true}]},
		"spec":{"containers":[{"name":"app","image":"busybox:1.36"}]},"status":{"phase":"Pending"}}`
)

// fakeCluster serves a fake API that knows the pod lab/app, the pod and the
// Deployment lab/web (same name), and the node n1, and
// returns the kubeconfig that points to it. Anything else is not found, which
// becomes a gap in the package, not a failure.
func fakeCluster(t *testing.T) string {
	t.Helper()
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/version":
			fmt.Fprint(w, `{"major":"1","minor":"37","gitVersion":"v1.37.0"}`)
		case "/api/v1/namespaces/lab/pods/app":
			fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1",
				"metadata":{"name":"app","namespace":"lab","uid":"u1","creationTimestamp":"2026-12-20T00:00:00Z"},
				"spec":{"containers":[{"name":"app","image":"busybox:1.36"}]},
				"status":{"phase":"Pending"}}`)
		case "/api/v1/namespaces/lab/pods/web":
			fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1",
				"metadata":{"name":"web","namespace":"lab","uid":"u2","creationTimestamp":"2026-12-20T00:00:00Z"},
				"spec":{"containers":[{"name":"web","image":"nginx:1.27-alpine"}]},
				"status":{"phase":"Running"}}`)
		case "/apis/apps/v1/namespaces/lab/deployments/web":
			fmt.Fprint(w, `{"kind":"Deployment","apiVersion":"apps/v1",
				"metadata":{"name":"web","namespace":"lab","uid":"d1","creationTimestamp":"2026-12-20T00:00:00Z"}}`)
		case "/api/v1/namespaces/lab/pods/slow": // an API that does not answer in time
			<-r.Context().Done()
			return
		case "/api/v1/namespaces/lab/pods/partial":
			fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1",
				"metadata":{"name":"partial","namespace":"lab","uid":"u3","creationTimestamp":"2026-12-20T00:00:00Z"},
				"spec":{"containers":[{"name":"app","image":"busybox:1.36"}]},
				"status":{"phase":"Pending"}}`)
		// A Deployment read whole, whose pod has no metrics.
		case "/apis/apps/v1/namespaces/shop/deployments/api":
			fmt.Fprint(w, `{"kind":"Deployment","apiVersion":"apps/v1",
				"metadata":{"name":"api","namespace":"shop","uid":"d2","creationTimestamp":"2026-12-20T00:00:00Z"},
				"spec":{"selector":{"matchLabels":{"app":"api"}}}}`)
		case "/apis/apps/v1/namespaces/shop/replicasets":
			fmt.Fprint(w, `{"kind":"ReplicaSetList","apiVersion":"apps/v1","items":[`+shopReplicaSet+`]}`)
		case "/apis/apps/v1/namespaces/shop/replicasets/api-5d4":
			fmt.Fprint(w, shopReplicaSet)
		case "/api/v1/namespaces/shop/pods":
			fmt.Fprint(w, `{"kind":"PodList","apiVersion":"v1","items":[`+shopPod+`]}`)
		case "/api/v1/namespaces/shop/pods/api-5d4-x2k4q":
			fmt.Fprint(w, shopPod)
		case "/api/v1/namespaces/shop/events":
			fmt.Fprint(w, `{"kind":"EventList","apiVersion":"v1","items":[]}`)
		case "/api/v1/namespaces/lab/events": // the events of pod partial take too long
			if strings.Contains(r.URL.Query().Get("fieldSelector"), "u3") {
				<-r.Context().Done()
				return
			}
			fmt.Fprint(w, `{"kind":"EventList","apiVersion":"v1","items":[]}`)
		case "/api/v1/nodes/n1":
			fmt.Fprint(w, `{"kind":"Node","apiVersion":"v1",
				"metadata":{"name":"n1","uid":"n1","creationTimestamp":"2026-12-20T00:00:00Z"},
				"status":{"conditions":[{"type":"Ready","status":"True"}]}}`)
		case "/api/v1/pods": // search by name and pods of a node: none
			fmt.Fprint(w, `{"kind":"PodList","apiVersion":"v1","items":[]}`)
		case "/apis/apps/v1/deployments":
			fmt.Fprint(w, `{"kind":"DeploymentList","apiVersion":"apps/v1","items":[]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"kind":"Status","apiVersion":"v1","status":"Failure","reason":"NotFound","code":404}`)
		}
	}))
	t.Cleanup(api.Close)

	kubeconfig := filepath.Join(t.TempDir(), "config")
	config := fmt.Sprintf(`apiVersion: v1
kind: Config
clusters: [{name: fake, cluster: {server: %s}}]
users: [{name: fake, user: {token: fake}}]
contexts: [{name: fake, context: {cluster: fake, user: fake}}]
current-context: fake
`, api.URL)
	if err := os.WriteFile(kubeconfig, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	return kubeconfig
}

// triagem runs the CLI in the current directory and returns stdout, stderr and the error.
func triagem(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	root := newRoot(i18n.Printer{})
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs(args)
	err := root.ExecuteContext(t.Context())
	return stdout.String(), stderr.String(), err
}

// TestCollectDefaultOutputDir runs collect as most people do, without
// --output-dir. v0.6.0 and v0.6.1 failed here: the writer refused every file
// under the default ./triagem-out.
func TestCollectDefaultOutputDir(t *testing.T) {
	kubeconfig := fakeCluster(t)
	work := t.TempDir()
	t.Chdir(work)
	stdout, _, err := triagem(t, "collect", "lab/app", "--kubeconfig", kubeconfig, "--timezone", "UTC")
	if err != nil {
		t.Fatalf("collect without --output-dir: %v", err)
	}

	written, _ := filepath.Glob(filepath.Join(work, "triagem-out", "*_pod_lab_app"))
	if len(written) != 1 {
		t.Fatalf("expected one package in ./triagem-out, found %v\nstdout: %s", written, stdout)
	}
	for _, f := range []string{"summary.md", "evidence.json", "raw/pod.yaml"} {
		if _, err := os.Stat(filepath.Join(written[0], f)); err != nil {
			t.Errorf("file %s missing: %v", f, err)
		}
	}
	if !strings.Contains(stdout, "package written: ") {
		t.Errorf("stdout without the package path: %q", stdout)
	}
}

// kubectl's <type>/<name> form, and the hint when a target is not found
// (exploratory lab of 2026-12-20, situations A11, B3 and B7).
func TestKubectlForm(t *testing.T) {
	kubeconfig := fakeCluster(t)
	out := t.TempDir()
	flags := []string{"--kubeconfig", kubeconfig, "--output-dir", out, "--timezone", "UTC"}

	for _, args := range [][]string{{"collect", "node/n1"}, {"node", "node/n1"}, {"collect", "pod/app", "-n", "lab"}} {
		if _, _, err := triagem(t, append(args, flags...)...); err != nil {
			t.Errorf("%v: %v", args, err)
		}
	}
	for pattern, want := range map[string]int{"*_node_n1*": 2, "*_pod_lab_app*": 1} {
		if got, _ := filepath.Glob(filepath.Join(out, pattern)); len(got) != want {
			t.Errorf("%s: %d packages, want %d", pattern, len(got), want)
		}
	}

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"node", "pod/app"}, `conflicting type: the target "pod/app" is not a node`},
		{[]string{"pod", "node/n1"}, `conflicting type: the target "node/n1" is not a pod`},
		{[]string{"collect", "db"}, "not found as a pod or deployment in any namespace (check the context)\n  -> triagem collects pods, Deployments and nodes; for a StatefulSet, DaemonSet, Job or CronJob, pass the name of one of its pods\n  -> for a node, use: triagem node db"},
		{[]string{"collect", "statefulset/db"}, `-> "statefulset/db" was read as <namespace>/<name>; triagem collects pods, Deployments and nodes, not a StatefulSet`},
	} {
		if _, _, err := triagem(t, append(c.args, flags...)...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: error %v, want %q", c.args, err, c.want)
		}
	}
	if _, _, err := triagem(t, append([]string{"collect", "statefulset/db"}, flags...)...); err == nil || strings.Contains(err.Error(), "triagem node") {
		t.Errorf("a StatefulSet is not a node: %v", err)
	}
}

// What people type wrong, and the command that each answer gives.
func TestWrongCommands(t *testing.T) {
	kubeconfig := fakeCluster(t)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"api-7c9f8d6b5-x2k4q"}, "unknown command \"api-7c9f8d6b5-x2k4q\"\n  -> to collect from it, use: triagem collect api-7c9f8d6b5-x2k4q"},
		{[]string{"colect", "lab/app"}, "did you mean triagem collect lab/app?"},
		{[]string{"-n", "lab", "app"}, "the command comes first: triagem collect <target> -n <namespace>"},
		{[]string{"collect", "app", "--ns", "lab"}, "for the flags, use: triagem collect --help"},
		{[]string{"collect"}, "the target is missing\n  -> use: triagem collect [<namespace>/]<target>"},
		{[]string{"collect", "pod", "app"}, "one target at a time (got 2: pod app)\n  -> if pod is the type or the namespace, use: triagem collect pod/app"},
		{[]string{"deploy", "lab", "web"}, "use: triagem deploy lab/web"},
		{[]string{"node", "n1", "n2"}, "one target at a time (got 2: n1 n2)"},
		{[]string{"collect", "a", "b", "c"}, "one target at a time (got 3: a b c)"},
		{[]string{"collect", "lab/app", "--context", "other", "--kubeconfig", kubeconfig}, "contexts of the kubeconfig: fake"},
		{[]string{"collect", "db", "--context", "fake", "--kubeconfig", kubeconfig}, "triagem node db --context fake --kubeconfig " + kubeconfig},
	} {
		_, _, err := triagem(t, c.args...)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: error %v, want %q", c.args, err, c.want)
		}
	}
	if _, _, err := triagem(t, "node", "n1", "n2"); err == nil || strings.Contains(err.Error(), "->") {
		t.Errorf("two nodes are not a type and a name: %v", err)
	}
	if stdout, _, err := triagem(t); err != nil || !strings.Contains(stdout, "Available Commands") {
		t.Errorf("without a command: %v\n%s", err, stdout)
	}
}

// The terminal says what was collected and from which cluster, before anyone opens the package.
func TestSaysWhatWasCollected(t *testing.T) {
	kubeconfig := fakeCluster(t)
	flags := []string{"--kubeconfig", kubeconfig, "--output-dir", t.TempDir(), "--timezone", "UTC"}
	_, stderr, err := triagem(t, append([]string{"collect", "lab/web-7c9f8d6b5-x2k4q"}, flags...)...)
	if err != nil || !strings.Contains(stderr, "collected: Deployment lab/web (derived from pod web-7c9f8d6b5-x2k4q), context fake\n") ||
		!strings.Contains(stderr, "note: pod web-7c9f8d6b5-x2k4q is not in this cluster") {
		t.Errorf("error %v, stderr %q", err, stderr)
	}
	stdout, stderr, err := triagem(t, append([]string{"node", "\"N1\""}, flags...)...)
	if err != nil || !strings.HasPrefix(stdout, "package written: ") || !strings.HasPrefix(stderr, "collecting n1, context fake (up to 1m0s)...\ncollected: Node n1, context fake\n") {
		t.Errorf("a pasted node name: %v, %q, %q", err, stdout, stderr)
	}
}

// The result goes to the terminal, and stdout keeps only the line with the path.
func TestShowsTheResult(t *testing.T) {
	kubeconfig := fakeCluster(t)
	stdout, stderr, err := triagem(t, "collect", "'shop/api'", "--kubeconfig", kubeconfig, "--output-dir", t.TempDir(), "--timezone", "UTC")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stdout, "package written: ") || strings.Count(stdout, "\n") != 1 {
		t.Errorf("stdout %q", stdout)
	}
	rest := stderr
	for _, want := range []string{
		"collecting shop/api, context fake (up to 1m0s)...\n",
		"collecting pod 1 of 1: api-5d4-x2k4q\n",
		"collected: Deployment shop/api, context fake\n",
		"\nWhat was observed:\n- Replicas: desired 1, ready 0",
		"\nNo rule matched the collected data.\nKey facts:\n- ",
		"gap(s) recorded",
	} {
		_, after, ok := strings.Cut(rest, want)
		if !ok {
			t.Fatalf("without %q, or out of order:\n%s", want, stderr)
		}
		rest = after
	}
}

func TestClusterFlags(t *testing.T) {
	o := options{kubeContext: "arn:aws:eks:us-east-1:1:cluster/shop", kubeconfig: "/tmp/my config", impersonate: true}
	if got := o.clusterFlags(); got != " --context arn:aws:eks:us-east-1:1:cluster/shop --kubeconfig '/tmp/my config' --impersonate" {
		t.Errorf("got %q", got)
	}
}

// A pod and a Deployment with the same name: the pod is collected, and the
// terminal says the Deployment was left out (exploratory lab, situation B5).
func TestSameNameNote(t *testing.T) {
	kubeconfig := fakeCluster(t)
	flags := []string{"--kubeconfig", kubeconfig, "--output-dir", t.TempDir(), "--timezone", "UTC"}
	want := "note: Deployment lab/web has the same name and was not collected; to collect it, use --type deploy"

	_, stderr, err := triagem(t, append([]string{"collect", "lab/web"}, flags...)...)
	if err != nil || !strings.Contains(stderr, want) {
		t.Errorf("collect lab/web: error %v, stderr %q", err, stderr)
	}
	_, stderr, err = triagem(t, append([]string{"pod", "lab/web"}, flags...)...)
	if err != nil || strings.Contains(stderr, "note:") {
		t.Errorf("triagem pod asks for the pod, no note expected: error %v, stderr %q", err, stderr)
	}
}

// The Deployment has no gap of its own, and what is missing in its pod was only said in the
// package of the pod.
func TestGapsOfThePods(t *testing.T) {
	kubeconfig, out := fakeCluster(t), t.TempDir()
	_, stderr, err := triagem(t, "deploy", "shop/api", "--kubeconfig", kubeconfig, "--output-dir", out, "--timezone", "UTC")
	if err != nil || !strings.Contains(stderr, `1 gap(s) recorded; see the "Collection gaps" section in summary.md`) {
		t.Errorf("%v, stderr %q", err, stderr)
	}
	files, _ := filepath.Glob(filepath.Join(out, "*_deploy_shop_api", "summary.md"))
	if len(files) != 1 {
		t.Fatalf("package: %v", files)
	}
	b, err := os.ReadFile(files[0])
	if err != nil || !strings.Contains(string(b), "## Collection gaps\n\n- pod api-5d4-x2k4q: real CPU and memory usage unavailable") {
		t.Errorf("%v\n%s", err, b)
	}
}

// A short --timeout (exploratory lab of 2026-12-20, situation C7): the error
// and the gaps said only "context deadline exceeded".
func TestTimeoutMessages(t *testing.T) {
	kubeconfig := fakeCluster(t)
	out := t.TempDir()
	flags := []string{"--kubeconfig", kubeconfig, "--output-dir", out, "--timeout", "300ms", "--timezone", "UTC"}

	_, _, err := triagem(t, append([]string{"collect", "lab/slow"}, flags...)...)
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") ||
		!strings.Contains(err.Error(), "-> the collection reached --timeout (300ms) before finishing: check VPN and proxy") {
		t.Errorf("collect lab/slow: %v", err)
	}

	// The pod is read, its events are not: a partial package.
	_, stderr, err := triagem(t, append([]string{"collect", "lab/partial"}, flags...)...)
	if err != nil {
		t.Fatalf("collect lab/partial: %v", err)
	}
	if !strings.Contains(stderr, "What was observed:\n- Phase: Pending") {
		t.Errorf("a partial package without its result: %q", stderr)
	}
	if !strings.Contains(stderr, "note: the collection reached --timeout (300ms) before finishing, and the package is partial") {
		t.Errorf("stderr: %q", stderr)
	}
	files, _ := filepath.Glob(filepath.Join(out, "*_pod_lab_partial", "evidence.json"))
	if len(files) != 1 {
		t.Fatalf("package: %v", files)
	}
	b, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "--timeout of 300ms reached") || strings.Contains(string(b), "context deadline exceeded") {
		t.Errorf("gaps of the partial package:\n%s", b)
	}

	// Within the time, no note.
	_, stderr, err = triagem(t, "collect", "lab/app", "--kubeconfig", kubeconfig, "--output-dir", out, "--timezone", "UTC")
	if err != nil || strings.Contains(stderr, "--timeout") {
		t.Errorf("collect lab/app: %v, %q", err, stderr)
	}
}

// Ctrl-C while the events of the pod are read: main cancels this context.
func TestInterrupted(t *testing.T) {
	kubeconfig, out := fakeCluster(t), t.TempDir()
	for _, target := range []string{"lab/partial", "lab/slow"} { // slow: the pod itself was not read
		root := newRoot(i18n.New(i18n.English))
		var stdout, stderr bytes.Buffer
		root.SetOut(&stdout)
		root.SetErr(&stderr)
		root.SetArgs([]string{"collect", target, "--kubeconfig", kubeconfig, "--output-dir", out, "--timezone", "UTC"})
		ctx, cancel := context.WithCancel(t.Context())
		time.AfterFunc(300*time.Millisecond, cancel)
		err := root.ExecuteContext(ctx)
		if err == nil || !strings.Contains(err.Error(), "interrupted") {
			t.Errorf("%s: %v", target, err)
		}
		if written := strings.Contains(stdout.String(), "package written: "); written != (target == "lab/partial") {
			t.Errorf("%s: stdout %q", target, stdout.String())
		}
	}
	if files, _ := filepath.Glob(filepath.Join(out, "*", "summary.md")); len(files) != 1 {
		t.Errorf("packages: %v", files)
	}
}

// Flags and configuration (exploratory lab of 2026-12-20, situation C8): a
// negative --tail reached the API, --max-pods 0 collected no pod in silence,
// and without a kubeconfig client-go pointed to KUBERNETES_MASTER.
func TestFlagsAndMissingKubeconfig(t *testing.T) {
	kubeconfig := fakeCluster(t)
	for _, c := range []struct {
		flag, want string
	}{
		{"--tail=-5", "--tail must be at least 1 (got -5)"},
		{"--tail=0", "--tail must be at least 1 (got 0)"},
		{"--max-pods=0", "--max-pods must be at least 1 (got 0)"},
		{"--max-pods=-1", "--max-pods must be at least 1 (got -1)"},
		{"--timeout=0s", "--timeout must be greater than zero (got 0s)"},
	} {
		_, _, err := triagem(t, "collect", "lab/app", c.flag, "--kubeconfig", kubeconfig, "--output-dir", t.TempDir())
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: %v", c.flag, err)
		}
	}

	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "none"))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	for _, args := range [][]string{{"collect", "lab/app"}, {"doctor"}} {
		_, _, err := triagem(t, append(args, "--output-dir", t.TempDir())...)
		if err == nil || !strings.HasPrefix(err.Error(), "no kubeconfig found: pass --kubeconfig, set KUBECONFIG or create ~/.kube/config") ||
			strings.Contains(err.Error(), "KUBERNETES_MASTER") {
			t.Errorf("%v without a kubeconfig: %v", args, err)
		}
	}
}
