//go:build e2e

package e2e

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// webhookLab talks to the lab as its admin: the test plays Alertmanager's users
// and whoever handles the incident, never the webhook itself.
type webhookLab struct {
	t       *testing.T
	ctx     context.Context
	kubectx string
}

func (l webhookLab) kubectl(args ...string) string {
	l.t.Helper()
	out, err := exec.CommandContext(l.ctx, "kubectl", append([]string{"--context", l.kubectx}, args...)...).CombinedOutput()
	// "auth can-i" exits with 1 when the answer is no.
	if err != nil && !slices.Contains(args, "can-i") {
		l.t.Fatalf("kubectl %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// forward opens a port-forward to a target in the triagem namespace and returns its URL.
func (l webhookLab) forward(target, port string) string {
	l.t.Helper()
	cmd := exec.CommandContext(l.ctx, "kubectl", "--context", l.kubectx, "-n", "triagem", "port-forward", target, ":"+port)
	out, err := cmd.StdoutPipe()
	if err != nil {
		l.t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		l.t.Fatal(err)
	}
	l.t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	addr, _, ok := strings.Cut(strings.TrimPrefix(line, "Forwarding from "), " ")
	if err != nil || !ok {
		l.t.Fatalf("port-forward %s: %q %v", target, line, err)
	}
	return "http://" + addr
}

func (l webhookLab) call(method, url, token string, body []byte) (int, []byte) {
	l.t.Helper()
	req, err := http.NewRequestWithContext(l.ctx, method, url, bytes.NewReader(body))
	if err != nil {
		l.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		l.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		l.t.Fatal(err)
	}
	return resp.StatusCode, b
}

func (l webhookLab) packages(url, token string) []string {
	l.t.Helper()
	code, b := l.call("GET", url+"/v1/packages", token, nil)
	var list struct{ Packages []struct{ Name string } }
	if code != http.StatusOK || json.Unmarshal(b, &list) != nil {
		l.t.Fatalf("list: %d %s", code, b)
	}
	var names []string
	for _, p := range list.Packages {
		names = append(names, p.Name)
	}
	return names
}

// wait repeats check until it is true.
func (l webhookLab) wait(what string, check func() bool) {
	l.t.Helper()
	for !check() {
		select {
		case <-l.ctx.Done():
			l.t.Fatalf("%s: did not happen in time\n%s", what, l.kubectl("-n", "triagem", "logs", "deploy/triagem", "--tail=30"))
		case <-time.After(time.Second):
		}
	}
}

// TestWebhookInCluster covers the installed chart (make webhook): an alert created
// in Alertmanager becomes a package, which survives a new pod.
func TestWebhookInCluster(t *testing.T) {
	kubectx := os.Getenv("TRIAGEM_WEBHOOK_CONTEXT")
	if kubectx == "" {
		t.Skip("set TRIAGEM_WEBHOOK_CONTEXT to the lab context (make webhook-e2e)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	l := webhookLab{t, ctx, kubectx}

	const sa = "--as=system:serviceaccount:triagem:triagem"
	for _, c := range []struct{ want, args string }{
		{"no", "list pods -A"}, {"no", "get secrets -A"}, {"no", "create pods"},
		{"yes", "impersonate users/triagem"}, {"yes", "impersonate groups/triagem:read"}, {"no", "impersonate groups/system:masters"},
	} {
		out := l.kubectl(append([]string{"auth", "can-i", sa}, strings.Fields(c.args)...)...)
		if lines := strings.Split(out, "\n"); lines[len(lines)-1] != c.want {
			t.Errorf("ServiceAccount, %s: %q, want %s", c.args, out, c.want)
		}
	}

	token := func(key string) string {
		b, err := base64.StdEncoding.DecodeString(l.kubectl("-n", "triagem", "get", "secret", "triagem-tokens", "-o", "jsonpath={.data."+key+"}"))
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	alertToken, readToken := token("alert-token"), token("read-token")

	var pod string
	l.wait("an OOMKilled in the oomkill scenario", func() bool {
		pod = l.kubectl("-n", ns, "get", "pods", "-l", "app=oomkill", "-o",
			`jsonpath={.items[?(@.status.containerStatuses[0].lastState.terminated.reason=="OOMKilled")].metadata.name}`)
		return pod != ""
	})

	// A new pod also forgets the cooldown of an earlier run of this test.
	restart := func() string {
		l.kubectl("-n", "triagem", "delete", "pod", "-l", "app.kubernetes.io/name=triagem")
		l.kubectl("-n", "triagem", "rollout", "status", "deploy/triagem", "--timeout=120s")
		return l.forward("svc/triagem", "8080")
	}
	url := restart()
	before := l.packages(url, readToken)

	am := l.forward("deploy/alertmanager", "9093")
	fire := func(name, pod string, extra ...string) {
		t.Helper()
		labels := map[string]string{"alertname": name, "namespace": ns, "pod": pod, "run": time.Now().Format(time.RFC3339Nano)}
		for i := 0; i < len(extra); i += 2 {
			labels[extra[i]] = extra[i+1]
		}
		body, err := json.Marshal([]any{map[string]any{"labels": labels}})
		if err != nil {
			t.Fatal(err)
		}
		if code, b := l.call("POST", am+"/api/v2/alerts", "", body); code != http.StatusOK {
			t.Fatalf("Alertmanager: %d %s", code, b)
		}
	}
	fire("KubePodCrashLooping", pod)
	var name string
	l.wait("a package from the alert", func() bool {
		for _, n := range l.packages(url, readToken) {
			if !slices.Contains(before, n) {
				name = n
			}
		}
		return name != ""
	})

	// The same alert fires again, and is skipped. Another one about the same pod started
	// after the package: it is collected 5 minutes after it.
	fire("KubePodCrashLooping", pod)
	fire("KubePodNotReady", pod)
	// With the labels of kube-prometheus-stack, where pod is the one of kube-state-metrics.
	const exporter = "kps-kube-state-metrics-6d5f7b9c8d-x2k4q"
	fire("KubeStatefulSetReplicasMismatch", exporter, "statefulset", "db", "container", "kube-state-metrics", "job", "kube-state-metrics")
	fire("KubeJobFailed", exporter, "job_name", "report-29964254", "container", "kube-state-metrics", "job", "kube-state-metrics")
	later := regexp.MustCompile(`"msg":"collection queued","alert":"KubePodNotReady",.*"in":"[1-5]m`)
	var logs string
	l.wait("the other alerts skipped or left for later", func() bool {
		logs = l.kubectl("-n", "triagem", "logs", "deploy/triagem")
		return strings.Contains(logs, `"msg":"alert skipped","alert":"KubePodCrashLooping"`) && later.MatchString(logs) &&
			strings.Contains(logs, "not collected (StatefulSet)") && strings.Contains(logs, "not collected (Job)")
	})
	if strings.Contains(logs, "collection failed") {
		t.Errorf("a skipped alert started a collection:\n%s", logs)
	}
	if n := len(l.packages(url, readToken)); n != len(before)+1 {
		t.Errorf("%d packages after three alerts of the same pod, want %d", n, len(before)+1)
	}

	if code, _ := l.call("GET", url+"/v1/packages/"+name, alertToken, nil); code != http.StatusUnauthorized {
		t.Errorf("the alert token downloaded a package: %d", code)
	}
	if code, _ := l.call("POST", url+"/v1/collect", readToken, []byte(`{"target":"x"}`)); code != http.StatusUnauthorized {
		t.Errorf("the read token started a collection: %d", code)
	}

	url = restart()
	if !slices.Contains(l.packages(url, readToken), name) {
		t.Fatalf("package %s lost with the pod", name)
	}
	code, archive := l.call("GET", url+"/v1/packages/"+name, readToken, nil)
	if code != http.StatusOK {
		t.Fatalf("download: %d %s", code, archive)
	}
	dir := t.TempDir()
	extract(t, archive, dir)
	pkg := filepath.Join(dir, name)
	b, err := os.ReadFile(filepath.Join(pkg, evidence.EvidenceFile))
	if err != nil {
		t.Fatal(err)
	}
	var p evidence.Package
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	if tr := p.Trigger; tr == nil || tr.Source != "alertmanager" || tr.Alert != "KubePodCrashLooping" || tr.ID == "" || tr.StartsAt == nil {
		t.Errorf("trigger = %+v", p.Trigger)
	}
	if p.Context != kubectx { // the chart passes it as the cluster name
		t.Errorf("context = %q, want %q", p.Context, kubectx)
	}
	if cs := findingCodes(&p); !slices.Equal(cs, []string{evidence.FindingMemoryLimitExceeded}) {
		t.Errorf("findings = %v", cs)
	}
	checkNoLeak(t, pkg)
	checkCitations(t, pkg, &p)
	t.Logf("package %s, context %q, access %q", name, p.Context, p.Parameters.Access)
}

func extract(t *testing.T, archive []byte, dir string) {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeDir {
			err = root.MkdirAll(strings.TrimSuffix(h.Name, "/"), 0o700)
		} else {
			var b []byte
			if b, err = io.ReadAll(tr); err == nil {
				err = root.WriteFile(h.Name, b, 0o600)
			}
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}
