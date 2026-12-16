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

	"github.com/pcechetto/triagem/internal/evidence"
)

var atualizar = flag.Bool("update", false, "regrava os golden files em testdata/")

func tp(t time.Time) *time.Time { return &t }

func pacoteOOM() *evidence.Package {
	t0 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidence.NewPackage("pod", "lab/oomkill-abc", t0.Add(10*time.Minute))
	p.Context, p.ClusterVersion, p.CLIVersion = "kind-triagem", "v1.35.0", "teste"
	p.Pod = &evidence.Pod{
		Namespace: "lab", Name: "oomkill-abc", UID: "pod-uid", Phase: "Running", Ready: "0/1",
		NodeName: "worker-1", QoS: "Burstable", CreatedAt: t0,
		Owners: []evidence.Owner{
			{Kind: "ReplicaSet", Name: "oomkill-rs", Detail: "réplicas prontas 0/1", Revision: "3", CreatedAt: tp(t0)},
			{Kind: "Deployment", Name: "oomkill", Detail: "réplicas prontas 0/1, atualizadas 1"},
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
			Env:      []evidence.EnvRef{{Name: "SENHA_FAKE", Source: "literal, valor redigido"}, {Name: "DB_URL", Source: "secret db/url"}},
			LogNote:  "log atual vazio",
		}},
	}
	p.Node = &evidence.Node{
		Name:         "worker-1",
		Info:         &evidence.NodeInfo{Kernel: "6.8.0", OS: "Debian GNU/Linux 13", Kubelet: "v1.37.0", Runtime: "containerd://2.3.4", Architecture: "arm64"},
		Conditions:   []evidence.Condition{{Type: "Ready", Status: "True", Reason: "KubeletReady"}},
		Allocation:   []evidence.Allocation{{Resource: "memory", Allocatable: "6053288Ki", Requests: "2Gi", PctRequests: 34.6, Limits: "3Gi", PctLimits: 52}},
		Pods:         []evidence.PodSummary{{Namespace: "lab", Name: "oomkill-abc", Phase: "Running", Ready: "0/1", Restarts: 3, LastReason: "OOMKilled", MemoryRequest: "32Mi"}},
		PodSelection: "pods do namespace lab, pods com restarts ou não prontos e os 5 maiores em request de memória",
		PodsOmitted:  41,
	}
	p.Events = []evidence.Event{{
		Object: "Pod/oomkill-abc", Type: "Warning", Reason: "BackOff", Message: "Back-off restarting failed container app | pipe",
		Count: 5, FirstSeen: tp(t0.Add(3 * time.Minute)), LastSeen: tp(t0.Add(9 * time.Minute)),
	}}
	p.Logs = []evidence.Log{{Container: "app", Previous: true, File: "raw/logs/app.previous.log", Bytes: 40, Lines: 52,
		ErrorLines: []string{"L3: 2026-12-14T15:01:00Z ERROR falha ao conectar com password=[MASCARADO]"},
		Excerpt:    []string{"2026-12-14T15:01:30Z GET /healthz 200  [repetida 48 vezes]", "2026-12-14T15:02:01Z alocando memória"}}}
	p.KeyFacts = []evidence.Fact{
		{Code: evidence.FactContainerAbnormalTermination, Category: "container", Object: "Pod/oomkill-abc", Container: "app", Reason: "OOMKilled",
			Text: "container app: último término OOMKilled, exit 137; 3 restart(s)", At: tp(t0.Add(2*time.Minute + 3*time.Second))},
		{Code: evidence.FactContainerWaiting, Category: "container", Object: "Pod/oomkill-abc", Container: "app", Reason: "CrashLoopBackOff",
			Text: "container app em waiting: CrashLoopBackOff"},
	}
	p.Notes = []evidence.Item{{Code: evidence.NoteTimestampsUTC, Text: "Horários do JSON em UTC."}}
	p.Gap(evidence.GapLogUnavailable, "log atual do container app indisponível: waiting")
	p.Gap(evidence.GapMetricsUnavailable, "uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados")
	p.AddFile("pod.yaml", []byte("kind: Pod\n"))
	p.AddFile("logs/app.previous.log", []byte("2026-12-14T15:02:01Z alocando memória\n"))
	return p
}

func saoPaulo(t *testing.T) *time.Location {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestMarkdownGolden(t *testing.T) {
	obtido := Markdown(pacoteOOM(), saoPaulo(t))
	golden := filepath.Join("testdata", "summary_oom.golden.md")
	if *atualizar {
		if err := os.WriteFile(golden, obtido, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	esperado, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden ausente; rode go test ./internal/report -update: %v", err)
	}
	if string(obtido) != string(esperado) {
		t.Errorf("summary.md difere do golden (rode com -update se a mudança for intencional)\n--- obtido ---\n%s", obtido)
	}
}

func TestMarkdownFusoEEscape(t *testing.T) {
	s := string(Markdown(pacoteOOM(), saoPaulo(t)))
	// 15:02:03 UTC = 12:02:03 em America/Sao_Paulo (UTC-3, sem horário de verão desde 2019).
	for _, esperado := range []string{"UTC-03:00", "OOMKilled, exit 137, fim 2026-12-14 12:02:03", `app \| pipe`, "Deployment/oomkill"} {
		if !strings.Contains(s, esperado) {
			t.Errorf("resumo deveria conter %q", esperado)
		}
	}
}

func TestEscrever(t *testing.T) {
	base := t.TempDir()
	p := pacoteOOM()
	dir, err := Escrever(base, p, saoPaulo(t))
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(dir) != "20261214T151000Z_pod_lab_oomkill-abc" {
		t.Errorf("nome de diretório inesperado: %s", filepath.Base(dir))
	}
	for _, f := range []string{"summary.md", "evidence.json", "raw/pod.yaml", "raw/logs/app.previous.log"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("arquivo %s ausente: %v", f, err)
		}
	}
	var js map[string]any
	dados, _ := os.ReadFile(filepath.Join(dir, "evidence.json"))
	if err := json.Unmarshal(dados, &js); err != nil {
		t.Fatal(err)
	}
	if js["schemaVersion"] != float64(3) || js["collectedAt"] != "2026-12-14T15:10:00Z" {
		t.Errorf("json inesperado: schemaVersion=%v collectedAt=%v", js["schemaVersion"], js["collectedAt"])
	}
	entradas, _ := os.ReadDir(base)
	if len(entradas) != 1 {
		t.Errorf("diretório temporário ficou para trás: %v", entradas)
	}
	// EscreverEm grava num caminho exato e não sobrescreve (Escrever escolhe um
	// nome livre; ver TestEscreverColisao).
	if err := EscreverEm(dir, p, saoPaulo(t)); err == nil {
		t.Error("EscreverEm num diretório existente deveria falhar")
	}
}

func pacoteDeploy() *evidence.Package {
	t0 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidence.NewPackage("deploy", "lab/crashloop", t0.Add(10*time.Minute))
	p.Context, p.CLIVersion = "kind-triagem", "teste"
	p.Resolution = &evidence.Resolution{
		Input:    "crashloop-79d86df4bc-zzzzz",
		Resolved: "Deployment lab/crashloop (derivado do pod crashloop-79d86df4bc-zzzzz)",
		Steps:    []string{"namespace lab encontrado buscando \"crashloop-79d86df4bc-zzzzz\" em todos os namespaces", "Pod lab/crashloop-79d86df4bc-zzzzz não existe"},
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
		PodSelection: "pods problemáticos (não prontos, com restarts ou Pending): 1 de 1",
		SelectedPods: []evidence.PodSummary{{Namespace: "lab", Name: "crashloop-79d86df4bc-q8w2e", Phase: "Running", Ready: "0/1", Restarts: 6, LastReason: "Error"}},
	}
	p.Gap(evidence.GapPodGone, "pod lab/crashloop-79d86df4bc-zzzzz não existe mais no cluster; coletado o Deployment crashloop derivado do nome")
	sub := evidence.NewPackage("pod", "lab/crashloop-79d86df4bc-q8w2e", t0.Add(10*time.Minute))
	sub.AddFile("pod.yaml", []byte("kind: Pod\n"))
	p.AddSubpackage("pods/crashloop-79d86df4bc-q8w2e", sub)
	return p
}

func TestMarkdownDeployGolden(t *testing.T) {
	obtido := Markdown(pacoteDeploy(), saoPaulo(t))
	golden := filepath.Join("testdata", "summary_deploy.golden.md")
	if *atualizar {
		if err := os.WriteFile(golden, obtido, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	esperado, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden ausente; rode go test ./internal/report -update: %v", err)
	}
	if string(obtido) != string(esperado) {
		t.Errorf("summary.md de deployment difere do golden\n--- obtido ---\n%s", obtido)
	}
}

func TestEscreverSubpacotes(t *testing.T) {
	dir, err := Escrever(t.TempDir(), pacoteDeploy(), saoPaulo(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"summary.md", "evidence.json", "pods/crashloop-79d86df4bc-q8w2e/summary.md",
		"pods/crashloop-79d86df4bc-q8w2e/evidence.json", "pods/crashloop-79d86df4bc-q8w2e/raw/pod.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("arquivo %s ausente: %v", f, err)
		}
	}

	p := pacoteDeploy()
	p.Subpackages[0].Dir = "../fuga"
	base := t.TempDir()
	if _, err := Escrever(base, p, saoPaulo(t)); err == nil {
		t.Error("subpacote fora do diretório do pacote deveria falhar")
	}
	if entradas, _ := os.ReadDir(base); len(entradas) != 0 {
		t.Errorf("escrita com erro deixou resíduo: %v", entradas)
	}
}

// Duas coletas do mesmo alvo no mesmo segundo geram o mesmo nome: a segunda não
// pode falhar depois de coletar, nem sobrescrever a primeira.
func TestEscreverColisao(t *testing.T) {
	base := t.TempDir()
	loc := saoPaulo(t)
	var dirs []string
	for i := 0; i < 3; i++ {
		dir, err := Escrever(base, pacoteOOM(), loc)
		if err != nil {
			t.Fatalf("coleta %d: %v", i+1, err)
		}
		dirs = append(dirs, filepath.Base(dir))
	}
	esperado := []string{"20261214T151000Z_pod_lab_oomkill-abc", "20261214T151000Z_pod_lab_oomkill-abc-2", "20261214T151000Z_pod_lab_oomkill-abc-3"}
	for i := range esperado {
		if dirs[i] != esperado[i] {
			t.Errorf("coleta %d em %s, esperado %s", i+1, dirs[i], esperado[i])
		}
		if _, err := os.Stat(filepath.Join(base, esperado[i], "summary.md")); err != nil {
			t.Errorf("pacote %s incompleto: %v", esperado[i], err)
		}
	}
	sobras, _ := filepath.Glob(filepath.Join(base, ".parcial-*"))
	if len(sobras) > 0 {
		t.Errorf("diretórios temporários sobraram: %v", sobras)
	}
}

// O golden do JSON é o teste do contrato: qualquer mudança de chave, de valor de
// enum ou de código aparece no diff e pede nota no CHANGELOG.
func TestJSONGolden(t *testing.T) {
	obtido, err := JSON(pacoteOOM())
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "evidence_oom.golden.json")
	if *atualizar {
		if err := os.WriteFile(golden, obtido, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	esperado, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("golden ausente; rode go test ./internal/report -update: %v", err)
	}
	if string(obtido) != string(esperado) {
		t.Errorf("evidence.json difere do golden (mudança de contrato? rode com -update e registre no CHANGELOG)\n--- obtido ---\n%s", obtido)
	}
}
