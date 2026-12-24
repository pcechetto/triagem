package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/i18n"
	"github.com/pcechetto/triagem/internal/kube"
)

func TestLangFlag(t *testing.T) {
	for in, want := range map[string]string{
		"":                             "",
		"collect lab/app":              "",
		"collect --lang pt-BR":         "pt-BR",
		"--lang pt-BR collect":         "pt-BR",
		"collect --lang=pt-BR lab/app": "pt-BR",
		"collect --lang":               "",
		"collect -- --lang pt-BR":      "",
		"collect -- --lang=pt-BR":      "",
		"--language pt-BR":             "",
		"--lang pt-BR --lang en":       "en",
		"--lang=en x --lang=pt-BR":     "pt-BR",
		"--lang pt-BR -- --lang en":    "pt-BR",
		"--lang pt-BR --lang":          "pt-BR",
		"--lang --lang=en":             "--lang=en", // the value of the first one
	} {
		if got := langFlag(strings.Fields(in)); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// What the person reads after a collection, and the values of the flags that are the
// smallest accepted.
func TestCollectOutput(t *testing.T) {
	kubeconfig := fakeCluster(t)
	t.Chdir(t.TempDir())
	stdout, stderr, err := triagem(t, "collect", "lab/app", "--kubeconfig", kubeconfig, "--output-dir", "out", "--tail=1", "--max-pods=1")
	if err != nil {
		t.Fatal(err)
	}
	dir := strings.TrimSpace(strings.TrimPrefix(stdout, "package written: "))
	if _, err := os.Stat(filepath.Join(dir, "summary.md")); err != nil || !filepath.IsAbs(dir) {
		t.Errorf("the path has to work from any folder: %q (%v)", stdout, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "evidence.json"))
	if err != nil {
		t.Fatal(err)
	}
	var p struct{ Gaps []any }
	if err := json.Unmarshal(data, &p); err != nil || len(p.Gaps) == 0 {
		t.Fatalf("gaps %v, %v", p.Gaps, err)
	}
	if !strings.Contains(stderr, `gap(s) recorded; see the "Collection gaps" section in summary.md`) {
		t.Errorf("stderr %q", stderr)
	}
}

// The namespace of the context counts in the doctor, and -n comes before it.
func TestDoctorNamespace(t *testing.T) {
	kubeconfig := authorizer(t, false)
	data, err := os.ReadFile(kubeconfig)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(kubeconfig, []byte(strings.Replace(string(data), "user: u}", "user: u, namespace: from-context}", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	for want, args := range map[string][]string{"from-context": nil, "chosen": {"-n", "chosen"}} {
		stdout, _, _ := triagem(t, append([]string{"doctor", "--impersonate", "--kubeconfig", kubeconfig}, args...)...)
		if !strings.Contains(stdout, "list pods in namespace "+want) {
			t.Errorf("without namespace %s in:\n%s", want, stdout)
		}
	}
}

// triagem serve from the flags to the package: an alert about a pod and one about a node.
func TestServeCommand(t *testing.T) {
	proxy := func(kubeconfig string) http.Handler {
		cfg, _, err := kube.Config(kube.Options{Kubeconfig: kubeconfig})
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(cfg.Host)
		if err != nil {
			t.Fatal(err)
		}
		return httputil.NewSingleHostReverseProxy(u)
	}
	objects, reviews := proxy(fakeCluster(t)), proxy(authorizer(t, false))
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/selfsubjectaccessreviews") {
			reviews.ServeHTTP(w, r)
			return
		}
		if user := r.Header.Get("Impersonate-User"); user != kube.ReadUser && strings.HasPrefix(r.URL.Path, "/api/v1/") {
			t.Errorf("%s read as %q", r.URL.Path, user)
		}
		objects.ServeHTTP(w, r)
	}))
	defer api.Close()

	secrets, out := t.TempDir(), t.TempDir()
	token := map[string]string{"alert": strings.Repeat("a", 64), "read": strings.Repeat("b", 64)}
	for name, v := range token {
		if err := os.WriteFile(filepath.Join(secrets, name), []byte(v), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"serve", "--kubeconfig", userConfig(t, api.URL, "{token: x}"), "--listen", "127.0.0.1:0", "--output-dir", out, "--cluster-name", "prod",
		"--alert-token-file", filepath.Join(secrets, "alert"), "--read-token-file", filepath.Join(secrets, "read")}
	logs, stderr := io.Pipe()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() {
		root := newRoot(i18n.Printer{})
		root.SetErr(stderr)
		root.SetOut(io.Discard)
		root.SetArgs(args)
		err := root.ExecuteContext(ctx)
		stderr.CloseWithError(io.EOF)
		ended <- err
	}()

	// The log says the address, then each package.
	type line struct{ Msg, Address, Context, Package string }
	lines := make(chan line, 100)
	go func() {
		defer close(lines)
		for sc := bufio.NewScanner(logs); sc.Scan(); {
			var l line
			if json.Unmarshal(sc.Bytes(), &l) == nil {
				lines <- l
			}
		}
	}()
	var seen []string
	wait := func(msg string) line {
		t.Helper()
		limit := time.After(20 * time.Second)
		for {
			select {
			case l, open := <-lines:
				if !open {
					t.Fatalf("ended (%v) before %q: %q", <-ended, msg, seen)
				}
				if seen = append(seen, l.Msg); l.Msg == msg {
					return l
				}
			case <-limit:
				t.Fatalf("no %q in the log: %q", msg, seen)
			}
		}
	}
	listening := wait("listening")
	if listening.Context != "prod" || !strings.Contains(strings.Join(seen, "\n"), "serving without TLS") {
		t.Errorf("start: %+v, %q", listening, seen)
	}
	for _, c := range []struct{ body, kind, target string }{
		{`{"target":"lab/app","alert":"Down"}`, "pod", "lab/app"},
		{`{"target":"n1","kind":"node","alert":"NodeDown"}`, "node", "n1"},
	} {
		req, _ := http.NewRequestWithContext(ctx, "POST", "http://"+listening.Address+"/v1/collect", strings.NewReader(c.body))
		req.Header.Set("Authorization", "Bearer "+token["alert"])
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		answer, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("%s: %d %s", c.body, resp.StatusCode, answer)
		}
		data, err := os.ReadFile(filepath.Join(out, wait("package written").Package, "evidence.json"))
		if err != nil {
			t.Fatal(err)
		}
		var p struct{ Kind, Target, Context, ClusterVersion string }
		if err := json.Unmarshal(data, &p); err != nil || p.Kind != c.kind || p.Target != c.target || p.Context != "prod" || p.ClusterVersion != "v1.37.0" {
			t.Errorf("%s: %+v, %v", c.body, p, err)
		}
	}
	stop()
	select {
	case err := <-ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("did not stop")
	}

	// What stops the start.
	for name, change := range map[string][]string{
		"timezone": {"--timezone", "Mars/Olympus"}, "tokens": {"--read-token-file", filepath.Join(secrets, "alert")}, "address": {"--listen", "127.0.0.1:-1"},
		"kubeconfig": {"--kubeconfig", filepath.Join(secrets, "none")},
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second) // a server that starts would stay on
		root := newRoot(i18n.Printer{})
		root.SetErr(io.Discard)
		root.SetOut(io.Discard)
		root.SetArgs(slices.Concat(args, change))
		if err := root.ExecuteContext(ctx); err == nil || ctx.Err() != nil {
			t.Errorf("%s: started (%v)", name, err)
		}
		cancel()
	}
}
