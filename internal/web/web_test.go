package web

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

const prefix = "/k8s/clusters/c-m-abc12"

// rancher answers as Rancher in front of a cluster with the pod lab/app and the node
// n1. refuse, if not nil, may answer first. It returns the address and the requests.
func rancher(t *testing.T, refuse func(w http.ResponseWriter, path string) bool) (string, func() []string) {
	t.Helper()
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.Method+" "+r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		path := strings.TrimPrefix(r.URL.Path, prefix)
		if refuse != nil && refuse(w, path) {
			return
		}
		switch path {
		case "/version":
			fmt.Fprint(w, `{"major":"1","minor":"37","gitVersion":"v1.37.2+k3s1"}`)
		case "/api/v1/namespaces/lab/pods/app":
			fmt.Fprint(w, `{"kind":"Pod","apiVersion":"v1",
				"metadata":{"name":"app","namespace":"lab","uid":"u1","creationTimestamp":"2026-12-20T00:00:00Z"},
				"spec":{"nodeName":"n1","containers":[{"name":"app","image":"busybox:1.36","resources":{"limits":{"memory":"64Mi"}},"env":[{"name":"PASSWORD","value":"hunter2"}]}]},
				"status":{"phase":"Running","containerStatuses":[{"name":"app","restartCount":4,"state":{"waiting":{"reason":"CrashLoopBackOff"}},
					"lastState":{"terminated":{"reason":"OOMKilled","exitCode":137,"startedAt":"2026-12-20T00:01:00Z","finishedAt":"2026-12-20T00:02:00Z"}}}]}}`)
		case "/api/v1/nodes/n1":
			fmt.Fprint(w, `{"kind":"Node","apiVersion":"v1","metadata":{"name":"n1","uid":"n1","creationTimestamp":"2026-12-20T00:00:00Z"},
				"status":{"conditions":[{"type":"Ready","status":"True"}]}}`)
		case "/api/v1/pods":
			fmt.Fprint(w, `{"kind":"PodList","apiVersion":"v1","items":[]}`)
		case "/apis/apps/v1/deployments":
			fmt.Fprint(w, `{"kind":"DeploymentList","apiVersion":"apps/v1","items":[]}`)
		default:
			status(w, http.StatusNotFound, "NotFound", "not found")
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL + prefix, func() []string { mu.Lock(); defer mu.Unlock(); return got }
}

func status(w http.ResponseWriter, code int, reason, message string) {
	w.WriteHeader(code)
	b, _ := json.Marshal(map[string]any{"kind": "Status", "apiVersion": "v1", "status": "Failure", "reason": reason, "code": code, "message": message})
	w.Write(b)
}

func TestCollect(t *testing.T) {
	host, requests := rancher(t, nil)
	res, err := Collect(t.Context(), Request{Host: host, Cluster: "prod", Target: "app", Namespace: "lab", Language: "pt-BR", Timezone: "America/Sao_Paulo"}, "v0.0.0-test")
	if err != nil {
		t.Fatal(err)
	}
	var p evidence.Package
	if err := json.Unmarshal(res.Evidence, &p); err != nil {
		t.Fatal(err)
	}
	if p.Context != "prod" || p.CLIVersion != "v0.0.0-test" || p.ClusterVersion != "v1.37.2+k3s1" || p.Language != "pt-BR" {
		t.Errorf("origin: context %q, version %q, cluster %q, language %q", p.Context, p.CLIVersion, p.ClusterVersion, p.Language)
	}
	if len(p.Findings) != 1 || p.Findings[0].Code != evidence.FindingMemoryLimitExceeded {
		t.Errorf("findings: %+v", p.Findings)
	}
	if !strings.HasPrefix(p.Parameters.Access, "sessão do Rancher") {
		t.Errorf("access: %q", p.Parameters.Access)
	}
	for _, want := range []string{"## Hipóteses", "America/Sao_Paulo (UTC-03:00)", "`prod`"} {
		if !bytes.Contains(res.Summary, []byte(want)) {
			t.Errorf("summary without %q", want)
		}
	}
	if len(res.Observed) == 0 || res.Observed[0] != "Fase: Running, no nó n1" {
		t.Errorf("observed: %q", res.Observed)
	}
	for _, line := range res.Observed {
		if !bytes.Contains(res.Summary, []byte("- "+line+"\n")) {
			t.Errorf("the page shows %q, which the summary does not have", line)
		}
	}
	zr, err := zip.NewReader(bytes.NewReader(res.Zip), int64(len(res.Zip)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	for _, f := range []string{"evidence.json", "summary.md", "raw/pod.yaml"} {
		if !names[res.Name+"/"+f] {
			t.Errorf("the zip has no %s: %v", f, names)
		}
	}
	for _, b := range [][]byte{res.Evidence, res.Summary} {
		if bytes.Contains(b, []byte("hunter2")) {
			t.Error("value of an environment variable in the package")
		}
	}
	for _, r := range requests() {
		if !strings.HasPrefix(r, "GET "+prefix+"/") {
			t.Errorf("request that is not a read in the address of the cluster: %s", r)
		}
	}
}

// A member of one project cannot read the node of a pod. The Deployment itself has no gap, and
// the page must still say it.
func TestCollectDeploymentWithGapsOfThePod(t *testing.T) {
	const meta = `"namespace":"lab","creationTimestamp":"2026-12-20T00:00:00Z","labels":{"app":"web"}`
	host, _ := rancher(t, func(w http.ResponseWriter, path string) bool {
		switch path {
		case "/apis/apps/v1/namespaces/lab/deployments/web":
			fmt.Fprint(w, `{"kind":"Deployment","apiVersion":"apps/v1","metadata":{"name":"web","uid":"d1",`+meta+`},
				"spec":{"replicas":1,"selector":{"matchLabels":{"app":"web"}}},"status":{"replicas":1,"updatedReplicas":1}}`)
		case "/apis/apps/v1/namespaces/lab/replicasets":
			fmt.Fprint(w, `{"kind":"ReplicaSetList","apiVersion":"apps/v1","items":[{"metadata":{"name":"web-1","uid":"r1",`+meta+`,
				"ownerReferences":[{"apiVersion":"apps/v1","kind":"Deployment","name":"web","uid":"d1","controller":true}]},"spec":{"replicas":1},"status":{"replicas":1}}]}`)
		case "/api/v1/namespaces/lab/pods", "/api/v1/namespaces/lab/pods/web-1-a":
			pod := `{"kind":"Pod","apiVersion":"v1","metadata":{"name":"web-1-a","uid":"p1",` + meta + `,
				"ownerReferences":[{"apiVersion":"apps/v1","kind":"ReplicaSet","name":"web-1","uid":"r1","controller":true}]},
				"spec":{"nodeName":"n1","containers":[{"name":"app","image":"busybox:1.36"}]},"status":{"phase":"Running"}}`
			if strings.HasSuffix(path, "/pods") {
				pod = `{"kind":"PodList","apiVersion":"v1","items":[` + pod + `]}`
			}
			fmt.Fprint(w, pod)
		case "/api/v1/nodes/n1":
			status(w, http.StatusForbidden, "Forbidden", `nodes "n1" is forbidden`)
		case "/api/v1/namespaces/lab/events", "/api/v1/events":
			fmt.Fprint(w, `{"kind":"EventList","apiVersion":"v1","items":[]}`)
		default:
			return false
		}
		return true
	})
	res, err := Collect(t.Context(), Request{Host: host, Target: "web", Namespace: "lab", Kind: "deploy", Language: "pt-BR"}, "x")
	if err != nil {
		t.Fatal(err)
	}
	var p evidence.Package
	if err := json.Unmarshal(res.Evidence, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Gaps) != 0 {
		t.Errorf("gaps of the Deployment itself: %+v", p.Gaps)
	}
	if !slices.ContainsFunc(res.Gaps, func(g string) bool { return strings.HasPrefix(g, "pod web-1-a: nó n1 não lido") }) {
		t.Errorf("the page does not say that the node was not read: %q", res.Gaps)
	}
	for _, g := range res.Gaps {
		if !bytes.Contains(res.Summary, []byte("- "+g+"\n")) {
			t.Errorf("the page shows %q, which the summary does not have", g)
		}
	}
}

// The page has one field: the name of a node, as in the alert, is enough.
func TestCollectNodeByName(t *testing.T) {
	host, _ := rancher(t, nil)
	for _, target := range []string{"n1", " n1 ", "node/n1"} {
		res, err := Collect(t.Context(), Request{Host: host, Target: target}, "x")
		if err != nil || !strings.HasSuffix(res.Name, "_node_n1") {
			t.Errorf("%q: %v", target, err)
		}
	}
	for _, r := range []Request{{Target: "n1", Namespace: "lab"}, {Target: "lab/n1"}, {Target: "n1", Kind: "pod"}} {
		r.Host = host
		_, err := Collect(t.Context(), r, "x")
		var e *Error
		if !errors.As(err, &e) || e.Code != CodeNotFound {
			t.Errorf("%+v: got %v, want not found", r, err)
		}
	}
}

func TestCollectNode(t *testing.T) {
	host, _ := rancher(t, nil)
	res, err := Collect(t.Context(), Request{Host: host, Target: "n1", Kind: "node", Timezone: "Not/AZone"}, "x")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Name, "_node_n1") || !bytes.Contains(res.Summary, []byte("UTC")) {
		t.Errorf("name %q, or an unknown timezone that did not become UTC", res.Name)
	}
}

// What the person reads when it fails. The answers of Rancher are the ones seen in the
// lab with v2.16.0 (see TestAuthHintRancher in internal/doctor).
func TestErrors(t *testing.T) {
	deny := func(match, reason, message string, code int) func(http.ResponseWriter, string) bool {
		return func(w http.ResponseWriter, path string) bool {
			if strings.HasPrefix(path, match) {
				status(w, code, reason, message)
				return true
			}
			return false
		}
	}
	const noUser = `clusters.management.cattle.io "c-m-abc12" is forbidden: User "system:unauthenticated" cannot get resource "clusters" in API group "management.cattle.io" at the cluster scope`
	const notMember = `clusters.management.cattle.io "c-m-abc12" is forbidden: User "u-abc12" cannot get resource "clusters" in API group "management.cattle.io" at the cluster scope`
	const noPods = `pods is forbidden: User "u-abc12" cannot list resource "pods" in API group "" at the cluster scope`
	const noNodes = `nodes "n1" is forbidden: User "u-abc12" cannot get resource "nodes" in API group "" at the cluster scope`
	cases := []struct {
		name       string
		refuse     func(http.ResponseWriter, string) bool
		target, ns string
		code, text string
	}{
		{"session ended", deny("/", "Forbidden", noUser, 403), "app", "lab", CodeSession, "Your Rancher session has ended"},
		{"session ended, 401", deny("/", "Unauthorized", "Unauthorized", 401), "app", "lab", CodeSession, "Your Rancher session has ended"},
		{"not a member of the cluster", deny("/", "Forbidden", notMember, 403), "app", "lab", CodeAccess, "no access to this cluster"},
		{"project member, target without namespace", deny("/api/v1/pods", "Forbidden", noPods, 403), "app", "", CodeAccess, "<namespace>/<name>"},
		{"session ended, target without namespace", deny("/", "Forbidden", noUser, 403), "app", "", CodeSession, "Your Rancher session has ended"},
		{"not a member of the cluster, target without namespace", deny("/", "Forbidden", notMember, 403), "app", "", CodeAccess, "no access to this cluster"},
		{"another project", deny("/api/v1/namespaces/lab/", "Forbidden", `pods "app" is forbidden: User "u-abc12" cannot get resource "pods" in API group "" in the namespace "lab"`, 403), "lab/app", "", CodeAccess, "cannot read this target"},
		{"same name in two namespaces", func(w http.ResponseWriter, path string) bool {
			if path != "/api/v1/pods" {
				return false
			}
			fmt.Fprint(w, `{"kind":"PodList","apiVersion":"v1","items":[{"metadata":{"name":"app","namespace":"a"}},{"metadata":{"name":"app","namespace":"b"}}]}`)
			return true
		}, "app", "", CodeAmbiguous, "Found: Pod a/app, Pod b/app"},
		{"no such target", nil, "missing", "lab", CodeNotFound, "pass the name of one of its pods"},
		{"no such node", nil, "node/gone", "", CodeNotFound, "no node with this name"},
		{"name of a node, which the user cannot read", deny("/api/v1/nodes", "Forbidden", noNodes, 403), "n1", "", CodeAccess, "cannot read the nodes"},
		{"name of a StatefulSet, and the user cannot read nodes", deny("/api/v1/nodes", "Forbidden", noNodes, 403), "db", "", CodeAccess, "For a StatefulSet, DaemonSet, Job or CronJob, write the name of one of its pods"},
		{"not a member any more when the node was read", deny("/api/v1/nodes", "Forbidden", notMember, 403), "n1", "", CodeAccess, "no access to this cluster"},
		{"name of a node, and the cluster stops answering", deny("/api/v1/nodes", "ServiceUnavailable", "etcd timeout", 503), "n1", "", CodeUnreachable, "did not answer through Rancher"},
		{"session ended before the node was read", deny("/api/v1/nodes", "Forbidden", noUser, 403), "n1", "", CodeSession, "Your Rancher session has ended"},
		{"session ended before the node was read, 401", deny("/api/v1/nodes", "Unauthorized", "Unauthorized", 401), "n1", "", CodeSession, "Your Rancher session has ended"},
		{"name of nothing", nil, "missing", "", CodeNotFound, "pass the name of one of its pods"},
		// client-go refuses these names before it asks for the node.
		{"name copied from an address", nil, "app%20x", "", CodeNotFound, "pass the name of one of its pods"},
		{"name that is a path", nil, "..", "", CodeNotFound, "pass the name of one of its pods"},
		{"cluster disconnected", deny("/", "ServiceUnavailable", "cluster not found", 503), "app", "lab", CodeUnreachable, "did not answer through Rancher"},
		{"empty target", nil, "", "lab", CodeOther, "The name is missing. "},
		{"only a namespace", nil, "lab/", "", CodeOther, "Write the target as <namespace>/<name>, or only <name>."},
		{"name cut by Kubernetes, of two Deployments", func(w http.ResponseWriter, path string) bool {
			if path != "/apis/apps/v1/namespaces/lab/deployments" {
				return false
			}
			long := strings.Repeat("a", 60)
			fmt.Fprintf(w, `{"kind":"DeploymentList","apiVersion":"apps/v1","items":[{"metadata":{"name":"%s-x","namespace":"lab"}},{"metadata":{"name":"%s-y","namespace":"lab"}}]}`, long, long)
			return true
		}, "lab/" + strings.Repeat("a", 58) + "bcdfg", "", CodeAmbiguous, "Write the name of the Deployment. Found: " + strings.Repeat("a", 60) + "-x, "},
		{"two namespaces in the request", nil, "prod/app", "lab", CodeOther, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			host, _ := rancher(t, c.refuse)
			_, err := Collect(t.Context(), Request{Host: host, Target: c.target, Namespace: c.ns}, "x")
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("got %v", err)
			}
			if e.Code != c.code || !strings.Contains(e.Text, c.text) || (c.text == "") != (e.Text == "") || e.Detail == "" {
				t.Errorf("code %q text %q detail %q; want code %q and text with %q", e.Code, e.Text, e.Detail, c.code, c.text)
			}
			// No command and no kubeconfig: whoever reads this has neither.
			for _, word := range []string{"kubeconfig", "triagem doctor", "triagem node", "--"} {
				if strings.Contains(e.Text, word) {
					t.Errorf("text for the terminal: %q", e.Text)
				}
			}
		})
	}
	// The menu of a node, from an old list, or an address that was kept.
	t.Run("no such node, from the menu", func(t *testing.T) {
		host, _ := rancher(t, nil)
		_, err := Collect(t.Context(), Request{Host: host, Target: "gone", Kind: "node", Language: string(i18n.Portuguese)}, "x")
		var e *Error
		if !errors.As(err, &e) || e.Code != CodeNotFound || !strings.Contains(e.Text, "nenhum nó com este nome") || !strings.Contains(e.Detail, "nó gone não encontrado") {
			t.Errorf("got %+v", e)
		}
	})
	// The refusal tells who gave it, so nothing else is asked.
	t.Run("one request when the search is refused", func(t *testing.T) {
		for _, message := range []string{noPods, noUser, notMember} {
			var asked atomic.Int32
			host, _ := rancher(t, func(w http.ResponseWriter, _ string) bool {
				asked.Add(1)
				status(w, http.StatusForbidden, "Forbidden", message)
				return true
			})
			if _, err := Collect(t.Context(), Request{Host: host, Target: "app"}, "x"); err == nil || asked.Load() != 1 {
				t.Errorf("%d requests, got %v", asked.Load(), err)
			}
		}
	})
	t.Run("no network", func(t *testing.T) {
		srv := httptest.NewServer(nil)
		srv.Close()
		_, err := Collect(t.Context(), Request{Host: srv.URL + prefix, Target: "app", Namespace: "lab", Language: string(i18n.Portuguese)}, "x")
		var e *Error
		if !errors.As(err, &e) || e.Code != CodeUnreachable || !strings.Contains(e.Text, "rede ou VPN") {
			t.Errorf("got %+v", e)
		}
	})
}
