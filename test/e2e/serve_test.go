//go:build e2e

package e2e

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/kube"
)

// TestServe runs the real binary in webhook mode with the lab ServiceAccount: an
// alert in the Alertmanager format becomes a package, which is then downloaded.
func TestServe(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("set TRIAGEM_KUBECONFIG to the ServiceAccount kubeconfig (make kubeconfig-sa)")
	}
	cs, _, err := kube.NewClient(kube.Options{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonate: true})
	if err != nil {
		t.Fatal(err)
	}
	// Waiting for another OOMKilled may take a whole back-off (up to 5 minutes).
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Minute)
	defer cancel()

	// Built before the wait: the collection follows the OOMKilled right away.
	dir := t.TempDir()
	bin := filepath.Join(dir, "triagem")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", bin, "../../cmd/triagem").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	var pod string
	for pod == "" { // the scenario may have just been applied: wait for an OOMKilled, as the runtime reports some OOM kills as Error
		pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: "app=oomkill"})
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range pods.Items {
			for _, c := range p.Status.ContainerStatuses {
				if end := c.LastTerminationState.Terminated; end != nil && end.Reason == "OOMKilled" {
					pod = p.Name
				}
			}
		}
		if pod == "" {
			time.Sleep(5 * time.Second)
		}
	}

	alertToken, readToken := strings.Repeat("a", 64), strings.Repeat("b", 64)
	alertFile, readFile := filepath.Join(dir, "alert"), filepath.Join(dir, "read")
	for f, v := range map[string]string{alertFile: alertToken, readFile: readToken} {
		if err := os.WriteFile(f, []byte(v), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, bin, "serve", "--kubeconfig", kc, "--listen", "127.0.0.1:0", "--output-dir", filepath.Join(dir, "out"),
		"--alert-token-file", alertFile, "--read-token-file", readFile, "--lang", "en")
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	address := make(chan string, 1)
	logEnded := make(chan string, 1)
	go func() {
		var all strings.Builder
		for sc := bufio.NewScanner(stderr); sc.Scan(); {
			all.WriteString(sc.Text() + "\n")
			var l struct{ Msg, Address string }
			if json.Unmarshal(sc.Bytes(), &l) == nil && l.Msg == "listening" {
				address <- l.Address
			}
		}
		logEnded <- all.String()
	}()
	var base string
	select {
	case a := <-address:
		base = "http://" + a
	case l := <-logEnded:
		t.Fatalf("the server did not start:\n%s", l)
	}

	call := func(method, path, token string, body []byte) (int, []byte) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, method, base+path, bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, b
	}

	body := fmt.Appendf(nil, `{"version":"4","status":"firing","alerts":[{"status":"firing","labels":{"alertname":"KubePodCrashLooping","namespace":%q,"pod":%q,"note":"password=fake-password-123"},"startsAt":%q,"fingerprint":"e2e"}]}`,
		ns, pod, time.Now().UTC().Format(time.RFC3339))
	if code, b := call("POST", "/v1/alertmanager", readToken, body); code != http.StatusUnauthorized {
		t.Fatalf("the read token started a collection: %d %s", code, b)
	}
	if code, b := call("POST", "/v1/alertmanager", alertToken, body); code != http.StatusAccepted || !strings.Contains(string(b), `"accepted":[{`) {
		t.Fatalf("alert: %d %s", code, b)
	}
	if code, b := call("POST", "/v1/alertmanager", alertToken, body); code != http.StatusAccepted || !strings.Contains(string(b), `"accepted":[]`) {
		t.Errorf("repeated alert should be skipped: %d %s", code, b)
	}

	var list struct {
		Packages []struct {
			Name     string
			Findings []string
		}
	}
	for len(list.Packages) == 0 {
		code, b := call("GET", "/v1/packages", readToken, nil)
		if code != http.StatusOK || json.Unmarshal(b, &list) != nil {
			t.Fatalf("list: %d %s", code, b)
		}
		time.Sleep(500 * time.Millisecond)
	}
	got := list.Packages[0]
	if !slices.Contains(got.Findings, evidence.FindingMemoryLimitExceeded) {
		t.Errorf("findings = %v", got.Findings)
	}

	if code, _ := call("GET", "/v1/packages/"+got.Name, alertToken, nil); code != http.StatusUnauthorized {
		t.Errorf("the alert token downloaded a package: %d", code)
	}
	code, archive := call("GET", "/v1/packages/"+got.Name, readToken, nil)
	if code != http.StatusOK {
		t.Fatalf("download: %d %s", code, archive)
	}
	dest := t.TempDir()
	extract(t, archive, dest)
	pkg := filepath.Join(dest, got.Name)
	b, err := os.ReadFile(filepath.Join(pkg, "evidence.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p evidence.Package
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	if p.Trigger == nil || p.Trigger.Alert != "KubePodCrashLooping" || p.Trigger.ID != "e2e" || p.ClusterVersion == "" {
		t.Errorf("trigger = %+v, cluster %q", p.Trigger, p.ClusterVersion)
	}
	checkNoLeak(t, pkg)
	checkCitations(t, pkg, &p)

	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	log := <-logEnded
	if err := cmd.Wait(); err != nil {
		t.Errorf("after SIGTERM: %v", err)
	}
	for _, secret := range []string{alertToken, readToken, "fake-password-123"} {
		if strings.Contains(log, secret) {
			t.Errorf("the server log has a credential")
		}
	}
	t.Logf("server log:\n%s", log)
}
