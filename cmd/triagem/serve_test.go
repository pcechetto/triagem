package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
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

// serving is a triagem serve in execution, against the API of fakeCluster and the reviews
// of authorizer.
type serving struct {
	t       *testing.T
	args    []string // the ones that start it
	secrets string   // the folder of the tokens
	out     string   // the folder of the packages
	address string
	stop    context.CancelFunc
	ended   chan error
	lines   chan logLine
	seen    []string // messages of the log
}

type logLine struct{ Msg, Address, Context, Package string }

// serve starts it. more answers a request before fakeCluster, and says whether it did.
func serve(t *testing.T, more func(http.ResponseWriter, *http.Request) bool, flags ...string) *serving {
	t.Helper()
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
		if !more(w, r) {
			objects.ServeHTTP(w, r)
		}
	}))
	t.Cleanup(api.Close)

	s := &serving{t: t, secrets: t.TempDir(), out: t.TempDir(), ended: make(chan error, 1), lines: make(chan logLine, 100)}
	for _, name := range []string{"alert", "read"} {
		if err := os.WriteFile(filepath.Join(s.secrets, name), []byte(serveToken(name)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s.args = append([]string{"serve", "--kubeconfig", userConfig(t, api.URL, "{token: x}"), "--listen", "127.0.0.1:0", "--output-dir", s.out,
		"--alert-token-file", filepath.Join(s.secrets, "alert"), "--read-token-file", filepath.Join(s.secrets, "read")}, flags...)
	logs, stderr := io.Pipe()
	ctx, stop := context.WithCancel(t.Context())
	t.Cleanup(stop)
	s.stop = stop
	go func() {
		root := newRoot(i18n.Printer{})
		root.SetErr(stderr)
		root.SetOut(io.Discard)
		root.SetArgs(s.args)
		err := root.ExecuteContext(ctx)
		stderr.CloseWithError(io.EOF)
		s.ended <- err
	}()
	go func() {
		defer close(s.lines)
		for sc := bufio.NewScanner(logs); sc.Scan(); {
			var l logLine
			if json.Unmarshal(sc.Bytes(), &l) == nil {
				s.lines <- l
			}
		}
	}()
	return s
}

// serveToken is the token in the file with that name: alert or read.
func serveToken(name string) string { return strings.Repeat(name[:1], 64) }

// wait reads the log until the message.
func (s *serving) wait(msg string) logLine {
	s.t.Helper()
	limit := time.After(20 * time.Second)
	for {
		select {
		case l, open := <-s.lines:
			if !open {
				s.t.Fatalf("ended (%v) before %q: %q", <-s.ended, msg, s.seen)
			}
			if s.seen = append(s.seen, l.Msg); l.Msg == msg {
				return l
			}
		case <-limit:
			s.t.Fatalf("no %q in the log: %q", msg, s.seen)
		}
	}
}

// send sends an alert. The log says the address before the first one.
func (s *serving) send(body string) {
	s.t.Helper()
	if s.address == "" {
		s.address = s.wait("listening").Address
	}
	req, _ := http.NewRequestWithContext(s.t.Context(), "POST", "http://"+s.address+"/v1/collect", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+serveToken("alert"))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	answer, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		s.t.Fatalf("%s: %d %s", body, resp.StatusCode, answer)
	}
}

// collect sends an alert and returns the folder of its package.
func (s *serving) collect(body string) string {
	s.t.Helper()
	s.send(body)
	return filepath.Join(s.out, s.wait("package written").Package)
}

func readFile(t *testing.T, elem ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(elem...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func nothingMore(http.ResponseWriter, *http.Request) bool { return false }

// triagem serve from the flags to the package: an alert about a pod and one about a node.
func TestServeCommand(t *testing.T) {
	s := serve(t, nothingMore, "--cluster-name", "prod")
	listening := s.wait("listening")
	if listening.Context != "prod" || !strings.Contains(strings.Join(s.seen, "\n"), "serving without TLS") {
		t.Errorf("start: %+v, %q", listening, s.seen)
	}
	s.address = listening.Address
	for _, c := range []struct{ body, kind, target string }{
		{`{"target":"lab/app","alert":"Down"}`, "pod", "lab/app"},
		{`{"target":"n1","kind":"node","alert":"NodeDown"}`, "node", "n1"},
	} {
		var p struct{ Kind, Target, Context, ClusterVersion string }
		if err := json.Unmarshal([]byte(readFile(t, s.collect(c.body), "evidence.json")), &p); err != nil || p.Kind != c.kind || p.Target != c.target || p.Context != "prod" || p.ClusterVersion != "v1.37.0" {
			t.Errorf("%s: %+v, %v", c.body, p, err)
		}
	}
	s.stop()
	select {
	case err := <-s.ended:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("did not stop")
	}

	// What stops the start.
	for name, change := range map[string][]string{
		"timezone": {"--timezone", "Mars/Olympus"}, "tokens": {"--read-token-file", filepath.Join(s.secrets, "alert")}, "address": {"--listen", "127.0.0.1:-1"},
		"kubeconfig": {"--kubeconfig", filepath.Join(s.secrets, "none")},
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second) // a server that starts would stay on
		root := newRoot(i18n.Printer{})
		root.SetErr(io.Discard)
		root.SetOut(io.Discard)
		root.SetArgs(slices.Concat(s.args, change))
		if err := root.ExecuteContext(ctx); err == nil || ctx.Err() != nil {
			t.Errorf("%s: started (%v)", name, err)
		}
		cancel()
	}
}

// The flags of the collection and of the folder reach the package.
func TestServeOptions(t *testing.T) {
	pod := func(name, more string) string {
		return `{"kind":"Pod","apiVersion":"v1","metadata":{"name":"` + name + `","namespace":"lab","uid":"` + name + `","creationTimestamp":"2026-12-20T00:00:00Z",
			"ownerReferences":[{"apiVersion":"apps/v1","kind":"ReplicaSet","name":"shop-1","uid":"rs1","controller":true}]},` + more + `}`
	}
	pending := `"spec":{"containers":[{"name":"app","image":"busybox:1.36"}]},"status":{"phase":"Pending"}`
	onLostNode := `"spec":{"nodeName":"n2","containers":[{"name":"app","image":"busybox:1.36"}]},
		"status":{"phase":"Running","containerStatuses":[{"name":"app","ready":true,"state":{"running":{"startedAt":"2026-12-20T00:00:00Z"}}}]}`
	answers := map[string]string{
		"/apis/apps/v1/namespaces/lab/deployments/shop": `{"kind":"Deployment","apiVersion":"apps/v1","metadata":{"name":"shop","namespace":"lab","uid":"d2"},
			"spec":{"replicas":2,"selector":{"matchLabels":{"app":"shop"}}}}`,
		"/apis/apps/v1/namespaces/lab/replicasets": `{"kind":"ReplicaSetList","apiVersion":"apps/v1","items":[{"metadata":{"name":"shop-1","namespace":"lab","uid":"rs1",
			"ownerReferences":[{"apiVersion":"apps/v1","kind":"Deployment","name":"shop","uid":"d2","controller":true}]}}]}`,
		"/api/v1/namespaces/lab/pods":        `{"kind":"PodList","apiVersion":"v1","items":[` + pod("shop-a", pending) + `,` + pod("shop-b", pending) + `]}`,
		"/api/v1/namespaces/lab/pods/shop-a": pod("shop-a", pending),
		"/api/v1/namespaces/lab/pods/shop-b": pod("shop-b", pending),
		"/api/v1/namespaces/lab/pods/early":  pod("early", onLostNode),
		"/api/v1/namespaces/lab/pods/stuck":  pod("stuck", onLostNode),
		"/api/v1/nodes/n2": `{"kind":"Node","apiVersion":"v1","metadata":{"name":"n2","uid":"n2"},
			"status":{"conditions":[{"type":"Ready","status":"Unknown","reason":"NodeStatusUnknown"}]}}`,
	}
	var mu sync.Mutex
	var read []string
	s := serve(t, func(w http.ResponseWriter, r *http.Request) bool {
		mu.Lock()
		defer mu.Unlock()
		read = append(read, r.URL.Path)
		answer, ok := answers[r.URL.Path]
		if ok {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, answer)
		}
		return ok
	}, "--timezone", "Asia/Tokyo", "--max-pods=1", "--max-size=1", "--lang", "en")

	first := s.collect(`{"target":"lab/shop","kind":"deploy"}`)
	if summary := readFile(t, first, "summary.md"); !strings.Contains(summary, "Asia/Tokyo") {
		t.Errorf("--timezone: not in the summary:\n%s", summary)
	}
	if pods, err := os.ReadDir(filepath.Join(first, "pods")); err != nil || len(pods) != 1 {
		t.Errorf("--max-pods=1: %d pods, %v", len(pods), err)
	}

	// The size of the folder: only the newest stays.
	node := s.collect(`{"target":"n2","kind":"node","alert":"NodeDown"}`)
	s.wait("old packages removed")
	if _, err := os.Stat(first); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("--max-size=1: the first package is still there (%v)", err)
	}

	// The alert of a pod of the lost node goes into the package of the node, and the pod
	// is not collected. The server knows that the node is lost a little after the log of its
	// package, so the first pod may still be collected.
	for _, pod := range []string{"early", "stuck"} {
		s.send(`{"target":"lab/` + pod + `","kind":"pod","alert":"PodDown"}`)
		s.wait("alert added to the package of its node, which lost contact")
	}
	if alerts := readFile(t, node, "alerts.json"); !strings.Contains(alerts, "PodDown") {
		t.Errorf("alerts of the node: %s", alerts)
	}
	mu.Lock()
	defer mu.Unlock()
	if !slices.Contains(read, "/api/v1/namespaces/lab/pods/stuck") || slices.Contains(read, "/api/v1/namespaces/lab/pods/stuck/log") {
		t.Errorf("the pod of the lost node was collected: %q", read)
	}
}

// --timeout ends a collection whose events never come, and the package says so.
func TestServeTimeout(t *testing.T) {
	s := serve(t, nothingMore, "--timeout", "1s")
	dir := s.collect(`{"target":"lab/partial","kind":"pod"}`)
	if data := readFile(t, dir, "evidence.json"); !strings.Contains(data, "--timeout of 1s reached") {
		t.Errorf("without the limit in the package:\n%s", data)
	}
}
