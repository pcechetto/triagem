package report

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/pcechetto/triagem/internal/diagnose"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

func tp(t time.Time) *time.Time { return &t }

// The fixtures build the texts through the catalog, as the collection does: the
// pt-BR golden checks the translation, and the English one the default.
func oomPackage(msg i18n.Printer) *evidence.Package {
	t0 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidence.NewPackage("pod", "lab/oomkill-abc", t0.Add(10*time.Minute))
	p.Language = string(msg.Lang())
	p.Context, p.ClusterVersion, p.CLIVersion = "kind-triagem", "v1.35.0", "teste"
	p.Pod = &evidence.Pod{
		Namespace: "lab", Name: "oomkill-abc", UID: "pod-uid", Phase: "Running", Ready: "0/1",
		NodeName: "worker-1", QoS: "Burstable", CreatedAt: t0,
		Owners: []evidence.Owner{
			{Kind: "ReplicaSet", Name: "oomkill-rs", Detail: msg.Tf("replicas ready %d/%d", 0, 1), Revision: "3", CreatedAt: tp(t0)},
			{Kind: "Deployment", Name: "oomkill", Detail: msg.Tf("replicas ready %d/%d, updated %d", 0, 1, 1)},
		},
		Conditions: []evidence.Condition{{Type: "ContainersReady", Status: "False", Reason: "ContainersNotReady", Message: "containers with unready status: [app]", LastTransition: tp(t0.Add(2 * time.Minute))}},
		Containers: []evidence.Container{{
			Name: "app", Image: "python:3.12-alpine", RestartCount: 3,
			State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"},
			LastTermination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137,
				StartedAt: tp(t0.Add(2 * time.Minute)), FinishedAt: tp(t0.Add(2*time.Minute + 3*time.Second))},
			Requests: map[string]string{"cpu": "50m", "memory": "32Mi"},
			Limits:   map[string]string{"memory": "64Mi"},
			ImageID:  "docker.io/library/python@sha256:0123456789abcdef0123456789abcdef",
			Probes:   []evidence.Probe{{Type: "liveness", Action: "httpGet http :8080/actuator/health", InitialDelay: 30, Period: 10, Timeout: 1, SuccessThreshold: 1, FailureThreshold: 3}},
			Env:      []evidence.EnvRef{{Name: "FAKE_PASSWORD", Source: "literal, redacted"}, {Name: "DB_URL", Source: "secret db/url"}},
			LogNote:  msg.T("current log empty"),
		}},
		Claims: []evidence.Claim{{Name: "oomkill-cache", Volume: "cache", Phase: "Bound", StorageClass: "standard",
			AccessModes: []string{"ReadWriteOnce"}, Requested: "1Gi", Capacity: "1Gi", VolumeName: "pvc-0a1b2c"}},
	}
	p.Node = &evidence.Node{
		Name:         "worker-1",
		Info:         &evidence.NodeInfo{Kernel: "6.8.0", OS: "Debian GNU/Linux 13", Kubelet: "v1.37.0", Runtime: "containerd://2.3.4", Architecture: "arm64"},
		Conditions:   []evidence.Condition{{Type: "Ready", Status: "True", Reason: "KubeletReady"}},
		Allocation:   []evidence.Allocation{{Resource: "memory", Allocatable: "6053288Ki", Requests: "2Gi", PctRequests: 34.6, Limits: "3Gi", PctLimits: 52}},
		Pods:         []evidence.PodSummary{{Namespace: "lab", Name: "oomkill-abc", Phase: "Running", Ready: "0/1", Restarts: 3, LastReason: "OOMKilled", MemoryRequest: "32Mi"}},
		PodSelection: msg.Tf("pods in namespace %s, pods with restarts or not ready, those of the network plugin, and the %d largest by memory request", "lab", 5),
		PodsOmitted:  41,
	}
	p.Events = []evidence.Event{{
		Object: "Pod/oomkill-abc", Type: "Warning", Reason: "BackOff", Message: "Back-off restarting failed container app | pipe",
		Count: 5, FirstSeen: tp(t0.Add(3 * time.Minute)), LastSeen: tp(t0.Add(9 * time.Minute)),
	}}
	p.Logs = []evidence.Log{{Container: "app", Previous: true, File: "raw/logs/app.previous.log", Bytes: 40, Lines: 52,
		ErrorLines: []string{"L3: 2026-12-14T15:01:00Z ERROR falha ao conectar com password=[MASKED]"},

		ErrorLineCount: 1,
		Excerpt:        []string{"2026-12-14T15:01:30Z GET /healthz 200  [repeated 48 times]", "2026-12-14T15:02:01Z alocando memória"}}}
	p.KeyFacts = []evidence.Fact{
		{Code: evidence.FactContainerAbnormalTermination, Category: "container", Object: "Pod/oomkill-abc", Container: "app", Reason: "OOMKilled",
			Text: msg.Tf("container %s: last termination %s, exit %d; %d restart(s)", "app", "OOMKilled", 137, 3), At: tp(t0.Add(2*time.Minute + 3*time.Second))},
		{Code: evidence.FactContainerWaiting, Category: "container", Object: "Pod/oomkill-abc", Container: "app", Reason: "CrashLoopBackOff",
			Text: msg.Tf("container %s in waiting: %s", "app", "CrashLoopBackOff")},
	}
	p.Notes = []evidence.Item{{Code: evidence.NoteTimestampsUTC, Text: msg.T("Timestamps in the JSON are in UTC.")}}
	p.Gap(evidence.GapLogUnavailable, msg.Tf("current log of container %s unavailable: %v", "app", "waiting"))
	p.Gap(evidence.GapMetricsUnavailable, msg.Tf("real CPU and memory usage unavailable (%s); only configured requests and limits", msg.T("metrics-server missing or without data")))
	p.AddFile("pod.yaml", []byte("kind: Pod\n"))
	p.AddFile("logs/app.previous.log", []byte("2026-12-14T15:02:01Z alocando memória\n"))
	p.Findings = diagnose.Run(p, msg)
	return p
}

func saoPaulo(t *testing.T) *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// checkGolden compares got with testdata/name; with -update, it rewrites the file.
func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	golden := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden missing; run go test ./internal/report -update: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs from the golden (run with -update if the change is intended)\n--- got ---\n%s", name, got)
	}
}

func TestMarkdownGolden(t *testing.T) {
	en, pt := i18n.New(i18n.English), i18n.New(i18n.Portuguese)
	checkGolden(t, "summary_oom.golden.md", Markdown(oomPackage(en), saoPaulo(t)))
	checkGolden(t, "summary_oom.pt-BR.golden.md", Markdown(oomPackage(pt), saoPaulo(t)))
	checkGolden(t, "summary_deploy.golden.md", Markdown(deployPackage(en), saoPaulo(t)))
	checkGolden(t, "summary_deploy.pt-BR.golden.md", Markdown(deployPackage(pt), saoPaulo(t)))
}

func TestMarkdownTimezoneAndEscape(t *testing.T) {
	s := string(Markdown(oomPackage(i18n.Printer{}), saoPaulo(t)))
	// 15:02:03 UTC = 12:02:03 in America/Sao_Paulo (UTC-3, no daylight saving time since 2019).
	for _, want := range []string{"UTC-03:00", "OOMKilled, exit 137, end 2026-12-14 12:02:03", `app \| pipe`, "Deployment/oomkill"} {
		if !strings.Contains(s, want) {
			t.Errorf("summary should contain %q", want)
		}
	}
}

// The warning about a node that lost contact goes next to the statuses it is about,
// and at the end with the other notes.
func TestMarkdownStaleStatus(t *testing.T) {
	const text = "Node worker-1 lost contact: statuses are the last ones reported."
	for name, c := range map[string]struct {
		p     *evidence.Package
		above string
	}{
		"pod":        {oomPackage(i18n.New(i18n.English)), "- Phase: "},
		"deployment": {deployPackage(i18n.New(i18n.English)), "| Pod | Phase | Ready | Restarts | Last reason | Package |"},
	} {
		t.Run(name, func(t *testing.T) {
			if strings.Contains(string(Markdown(c.p, time.UTC)), "> Node") {
				t.Error("warning without the note")
			}
			c.p.Notes = append(c.p.Notes, evidence.Item{Code: evidence.NotePodStatusStale, Text: text})
			got := string(Markdown(c.p, time.UTC))
			if !strings.Contains(got, "> "+text+"\n\n"+c.above) || !strings.Contains(got, "- "+text+"\n") {
				t.Errorf("warning not above %q, or not in the notes:\n%s", c.above, got)
			}
		})
	}
	p := oomPackage(i18n.New(i18n.English))
	p.Kind, p.Pod = "node", nil
	p.Node = &evidence.Node{Name: "worker-1", Pods: []evidence.PodSummary{{Namespace: "lab", Name: "web", Phase: "Running", Ready: "1/1"}}}
	p.Notes = append(p.Notes, evidence.Item{Code: evidence.NotePodStatusStale, Text: text})
	if got := string(Markdown(p, time.UTC)); !strings.Contains(got, "> "+text+"\n\n| Pod | Phase |") {
		t.Errorf("warning not above the node's pods:\n%s", got)
	}
}

func TestMarkdownDeletion(t *testing.T) {
	end := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	p := oomPackage(i18n.New(i18n.English))
	p.Pod.DeletionTimestamp, p.Pod.Finalizers = &end, []string{"example.com/a", "example.com/b"}
	if got := string(Markdown(p, time.UTC)); !strings.Contains(got, "- Being deleted (Terminating): grace period until 2026-12-14 12:00:00\n- Finalizers: `example.com/a`, `example.com/b`\n") {
		t.Errorf("deletion missing:\n%s", got)
	}
}

func TestWrite(t *testing.T) {
	base := t.TempDir()
	p := oomPackage(i18n.Printer{})
	dir, err := Write(base, p, saoPaulo(t))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dir) != "20261214T151000Z_pod_lab_oomkill-abc" {
		t.Errorf("unexpected directory name: %s", filepath.Base(dir))
	}
	for _, f := range []string{"summary.md", "evidence.json", "raw/pod.yaml", "raw/logs/app.previous.log"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("file %s missing: %v", f, err)
		}
	}
	var js map[string]any
	data, _ := os.ReadFile(filepath.Join(dir, "evidence.json"))
	if err := json.Unmarshal(data, &js); err != nil {
		t.Fatal(err)
	}
	if js["schemaVersion"] != float64(3) || js["collectedAt"] != "2026-12-14T15:10:00Z" {
		t.Errorf("unexpected json: schemaVersion=%v collectedAt=%v", js["schemaVersion"], js["collectedAt"])
	}
	// Every citation of the hypotheses resolves in the package as written.
	if len(p.Findings) == 0 {
		t.Fatal("the OOM fixture should raise a hypothesis")
	}
	for _, f := range p.Findings {
		for _, c := range f.Evidence {
			if got, err := diagnose.Resolve(dir, c); err != nil || got != c.Value {
				t.Errorf("%s: citation %s %s = %q, %v; want %q", f.Code, c.File, c.Path, got, err, c.Value)
			}
		}
	}
	entries, _ := os.ReadDir(base)
	if len(entries) != 1 {
		t.Errorf("temporary directory left behind: %v", entries)
	}
	// WriteAt writes to an exact path and does not overwrite (Write picks a free
	// name; see TestWriteCollision).
	if err := WriteAt(dir, p, saoPaulo(t)); err == nil {
		t.Error("WriteAt on an existing directory should fail")
	}
}

func deployPackage(msg i18n.Printer) *evidence.Package {
	t0 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidence.NewPackage("deploy", "lab/crashloop", t0.Add(10*time.Minute))
	p.Language = string(msg.Lang())
	p.Context, p.CLIVersion = "kind-triagem", "teste"
	p.Resolution = &evidence.Resolution{
		Input:    "crashloop-79d86df4bc-zzzzz",
		Resolved: msg.Tf("Deployment %s/%s (derived from pod %s)", "lab", "crashloop", "crashloop-79d86df4bc-zzzzz"),
		Steps: []string{msg.Tf("namespace %s found by searching for %q in all namespaces", "lab", "crashloop-79d86df4bc-zzzzz"),
			msg.Tf("Pod %s/%s does not exist", "lab", "crashloop-79d86df4bc-zzzzz")},
	}
	p.Deployment = &evidence.Deployment{
		Namespace: "lab", Name: "crashloop", Revision: "2", Strategy: "RollingUpdate", CreatedAt: t0,
		Desired: 1, Updated: 1, Unavailable: 1,
		Conditions: []evidence.Condition{{Type: "Available", Status: "False", Reason: "MinimumReplicasUnavailable", LastTransition: tp(t0.Add(time.Minute))}},
		ReplicaSets: []evidence.ReplicaSetSummary{
			{Name: "crashloop-79d86df4bc", Revision: "2", Current: true, Images: []string{"app=busybox:1.36"}, Desired: 1, CreatedAt: t0.Add(5 * time.Minute)},
			{Name: "crashloop-5c7d9f8b6a", Revision: "1", Images: []string{"app=busybox:1.35"}, CreatedAt: t0},
		},
		PodsTotal:    1,
		PodsActive:   1,
		PodGroups:    []evidence.PodGroup{{State: evidence.PodStateNotReadyRestarted, Revision: "2", Node: "worker-1", Count: 1}},
		PodSelection: msg.Tf("problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): %d of %d", 1, 1),
		SelectedPods: []evidence.PodSummary{{Namespace: "lab", Name: "crashloop-79d86df4bc-q8w2e", Phase: "Running", Ready: "0/1", Restarts: 6, LastReason: "Error"}},
	}
	p.Gap(evidence.GapPodGone, msg.Tf("pod %s/%s no longer exists in the cluster; collected Deployment %s, derived from the name", "lab", "crashloop-79d86df4bc-zzzzz", "crashloop"))
	// A hypothesis lifted from the pod, as CollectDeployment does.
	p.Findings = []evidence.Finding{{
		Code: evidence.FindingContainerCrashing, Object: "Pod/crashloop-79d86df4bc-q8w2e", Container: "app",
		Text: msg.Tf("pod %s: %s", "crashloop-79d86df4bc-q8w2e",
			msg.Tf("container %s exits on its own with code %d and is restarted in a loop", "app", 1)+msg.Tf("; the last error line of the previous run is: %s", "error: DB_URL variable is missing")),
		Evidence: []evidence.Citation{
			{File: "pods/crashloop-79d86df4bc-q8w2e/evidence.json", Path: "/pod/containers/0/lastTermination/exitCode", Value: "1"},
			{File: "pods/crashloop-79d86df4bc-q8w2e/raw/logs/app.previous.log", Path: "L1", Value: "2026-12-14T15:05:00Z error: DB_URL variable is missing"},
		},
		NextSteps: []string{msg.Tf("read the whole log of the previous run: %s", "`kubectl -n lab logs crashloop-79d86df4bc-q8w2e -c app --previous`")},
	}}
	sub := evidence.NewPackage("pod", "lab/crashloop-79d86df4bc-q8w2e", t0.Add(10*time.Minute))
	sub.Pod = &evidence.Pod{Namespace: "lab", Name: "crashloop-79d86df4bc-q8w2e", Phase: "Running", Ready: "0/1", CreatedAt: t0,
		Containers: []evidence.Container{{Name: "app", RestartCount: 6, LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 1, FinishedAt: tp(t0.Add(5 * time.Minute))}}}}
	sub.Logs = []evidence.Log{{Container: "app", Lines: 1, ErrorLineCount: 1, Excerpt: []string{}}, {Container: "app", Previous: true, Lines: 1, ErrorLineCount: 1, Excerpt: []string{}}}
	sub.Gap(evidence.GapLogUnavailable, msg.T("logs of this pod unavailable: no permission to get pods/log"))
	sub.AddFile("pod.yaml", []byte("kind: Pod\n"))
	p.AddSubpackage("pods/crashloop-79d86df4bc-q8w2e", sub)
	return p
}

func TestWriteSubpackages(t *testing.T) {
	dir, err := Write(t.TempDir(), deployPackage(i18n.Printer{}), saoPaulo(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"summary.md", "evidence.json", "pods/crashloop-79d86df4bc-q8w2e/summary.md",
		"pods/crashloop-79d86df4bc-q8w2e/evidence.json", "pods/crashloop-79d86df4bc-q8w2e/raw/pod.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("file %s missing: %v", f, err)
		}
	}

	p := deployPackage(i18n.Printer{})
	p.Subpackages[0].Dir = "../fuga"
	base := t.TempDir()
	if _, err := Write(base, p, saoPaulo(t)); err == nil {
		t.Error("subpackage outside the package directory should fail")
	}
	if entries, _ := os.ReadDir(base); len(entries) != 0 {
		t.Errorf("failed write left residue: %v", entries)
	}
}

// The default --output-dir is ./triagem-out. A base that is relative or not
// clean (./, //, ..) must write like any other: since v0.6.0 the path check
// compared the temporary directory, which keeps the ./, with a cleaned path,
// and refused every file.
func TestWriteRelativeBase(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, base := range []string{"./triagem-out", "out", "out/", "a/../b", "./c//d"} {
		t.Run(base, func(t *testing.T) {
			dir, err := Write(base, oomPackage(i18n.Printer{}), saoPaulo(t))
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range []string{"summary.md", "evidence.json", "raw/pod.yaml", "raw/logs/app.previous.log"} {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Errorf("file %s missing: %v", f, err)
				}
			}
		})
	}
}

// Two collections of the same target in the same second produce the same name:
// the second must neither fail after collecting nor overwrite the first.
func TestWriteCollision(t *testing.T) {
	base := t.TempDir()
	loc := saoPaulo(t)
	var dirs []string
	for i := 0; i < 3; i++ {
		dir, err := Write(base, oomPackage(i18n.Printer{}), loc)
		if err != nil {
			t.Fatalf("collection %d: %v", i+1, err)
		}
		dirs = append(dirs, filepath.Base(dir))
	}
	want := []string{"20261214T151000Z_pod_lab_oomkill-abc", "20261214T151000Z_pod_lab_oomkill-abc-2", "20261214T151000Z_pod_lab_oomkill-abc-3"}
	for i := range want {
		if dirs[i] != want[i] {
			t.Errorf("collection %d in %s, expected %s", i+1, dirs[i], want[i])
		}
		if _, err := os.Stat(filepath.Join(base, want[i], "summary.md")); err != nil {
			t.Errorf("package %s incomplete: %v", want[i], err)
		}
	}
	leftovers, _ := filepath.Glob(filepath.Join(base, TempPrefix+"*"))
	if len(leftovers) > 0 {
		t.Errorf("temporary directories left over: %v", leftovers)
	}
}

// The JSON golden is the contract test: any change of key, enum value or code
// shows up in the diff and calls for a CHANGELOG entry.
func TestJSONGolden(t *testing.T) {
	got, err := JSON(oomPackage(i18n.Printer{}))
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "evidence_oom.golden.json")
	if *update {
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden missing; run go test ./internal/report -update: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("evidence.json differs from the golden (contract change? run with -update and record it in the CHANGELOG)\n--- got ---\n%s", got)
	}
}

func TestFormatUsage(t *testing.T) {
	got := formatUsage(map[string]string{"cpu": "24905430n", "memory": "151528Ki"})
	if got != "cpu=25m, memory=148 Mi" {
		t.Errorf("usage = %s", got)
	}
	if got := formatUsage(map[string]string{"cpu": "0", "memory": "348Ki"}); got != "cpu=0m, memory=348Ki" {
		t.Errorf("small usage = %s", got)
	}
}

// Details found by the exploratory lab of 2026-12-20: a container that never
// ran (A7) and a native sidecar (A5).
func TestMarkdownStartErrorAndSidecar(t *testing.T) {
	t0 := time.Date(2026, 12, 20, 23, 42, 15, 0, time.UTC)
	epoch := time.Unix(0, 0).UTC()
	msg := "failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: \"/app/server\": stat /app/server: no such file or directory: unknown"
	p := evidence.NewPackage("pod", "lab/no-command", t0)
	p.Pod = &evidence.Pod{Namespace: "lab", Name: "no-command", Phase: "Running", Ready: "0/2", CreatedAt: t0.Add(-time.Minute),
		Containers: []evidence.Container{
			{Name: "proxy", Init: true, Sidecar: true, State: evidence.State{Type: "running", StartedAt: tp(t0.Add(-time.Minute))}},
			{Name: "migrate", Init: true, State: evidence.State{Type: "terminated", Termination: &evidence.Termination{Reason: "Completed", FinishedAt: tp(t0.Add(-time.Minute))}}},
			{Name: "app", RestartCount: 4, State: evidence.State{Type: "waiting", Reason: "RunContainerError"},
				LastTermination: &evidence.Termination{Reason: "StartError", ExitCode: 128, Message: msg, StartedAt: &epoch, FinishedAt: tp(t0)}},
		},
	}
	s := string(Markdown(p, saoPaulo(t)))
	if strings.Contains(s, "1969") || strings.Contains(s, "1970") || strings.Contains(s, "previous run started") {
		t.Errorf("the epoch start of a container that never ran is shown:\n%s", s)
	}
	for _, want := range []string{
		"| proxy (sidecar) |", "| migrate (init) |",
		"- app, message of the last termination: failed to create containerd task:",
		`stat /app/server: no such file or directory: unknown`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
}

func TestClipMiddle(t *testing.T) {
	long := "start " + strings.Repeat("x", 300) + " the cause"
	got := clipMiddle(long, 100)
	if !strings.HasPrefix(got, "start ") || !strings.HasSuffix(got, " the cause") || !strings.Contains(got, " … ") || len([]rune(got)) > 103 {
		t.Errorf("clipMiddle = %q", got)
	}
	if got := clipMiddle("short\nline", 100); got != "short line" {
		t.Errorf("short: %q", got)
	}
}

// A volume held by a pod of another node: the summary says which, below the claims.
func TestMarkdownVolumeHolder(t *testing.T) {
	at := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidence.NewPackage("pod", "lab/new", at)
	p.Pod = &evidence.Pod{Namespace: "lab", Name: "new", Phase: "Pending", CreatedAt: at, Claims: []evidence.Claim{
		{Name: "data", Volume: "data", Phase: "Bound", VolumeName: "pv-1", HeldBy: []evidence.Holder{
			{Pod: "old", Phase: "Running", Node: "worker-1", NodeReady: "Unknown", DeletionTimestamp: &at},
			{Pod: "other", Phase: "Running", Node: "worker-1", NodeReady: "True"}}}}}
	out := string(Markdown(p, time.UTC))
	for _, want := range []string{
		"- Volume pv-1 is still attached to node worker-1 (Ready=Unknown), for pod old (Terminating)\n",
		"- Volume pv-1 is still attached to node worker-1 (Ready=True), for pod other (Running)\n\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("summary without %q", want)
		}
	}
	p.Pod.Claims[0].HeldBy = nil
	if strings.Contains(string(Markdown(p, time.UTC)), "still attached") {
		t.Error("holder shown without one")
	}
}
