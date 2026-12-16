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

	"github.com/pcechetto/triagem/internal/evidencia"
)

var atualizar = flag.Bool("update", false, "regrava os golden files em testdata/")

func tp(t time.Time) *time.Time { return &t }

func pacoteOOM() *evidencia.Pacote {
	t0 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidencia.NovoPacote("pod", "lab/oomkill-abc", t0.Add(10*time.Minute))
	p.Contexto, p.VersaoCluster, p.VersaoCLI = "kind-triagem", "v1.35.0", "teste"
	p.Pod = &evidencia.Pod{
		Namespace: "lab", Nome: "oomkill-abc", UID: "pod-uid", Fase: "Running", Prontos: "0/1",
		NomeNo: "worker-1", QoS: "Burstable", CriadoEm: t0,
		Owners: []evidencia.Owner{
			{Tipo: "ReplicaSet", Nome: "oomkill-rs", Detalhe: "réplicas prontas 0/1", Revisao: "3", CriadoEm: tp(t0)},
			{Tipo: "Deployment", Nome: "oomkill", Detalhe: "réplicas prontas 0/1, atualizadas 1"},
		},
		Condicoes: []evidencia.Condicao{{Tipo: "ContainersReady", Status: "False", Reason: "ContainersNotReady", Message: "containers with unready status: [app]", UltimaTransicao: tp(t0.Add(2 * time.Minute))}},
		Containers: []evidencia.Container{{
			Nome: "app", Imagem: "python:3.12-alpine", RestartCount: 3,
			Estado: evidencia.Estado{Tipo: "waiting", Reason: "CrashLoopBackOff"},
			UltimoTermino: &evidencia.Termino{Reason: "OOMKilled", ExitCode: 137,
				IniciadoEm: tp(t0.Add(2 * time.Minute)), FinalizadoEm: tp(t0.Add(2*time.Minute + 3*time.Second))},
			Requests: map[string]string{"cpu": "50m", "memory": "32Mi"},
			Limits:   map[string]string{"memory": "64Mi"},
			ImagemID: "docker.io/library/python@sha256:0123456789abcdef0123456789abcdef",
			Probes:   []evidencia.Probe{{Tipo: "liveness", Acao: "httpGet http :8080/actuator/health", InitialDelay: 30, Periodo: 10, Timeout: 1, SuccessThreshold: 1, FailureThreshold: 3}},
			Env:      []evidencia.EnvRef{{Nome: "SENHA_FAKE", Fonte: "literal, valor redigido"}, {Nome: "DB_URL", Fonte: "secret db/url"}},
			ObsLogs:  "log atual vazio",
		}},
	}
	p.No = &evidencia.No{
		Nome:         "worker-1",
		Info:         &evidencia.NodeInfo{Kernel: "6.8.0", OS: "Debian GNU/Linux 13", Kubelet: "v1.37.0", Runtime: "containerd://2.3.4", Arquitetura: "arm64"},
		Condicoes:    []evidencia.Condicao{{Tipo: "Ready", Status: "True", Reason: "KubeletReady"}},
		Alocacao:     []evidencia.Alocacao{{Recurso: "memory", Alocavel: "6053288Ki", Requests: "2Gi", PctRequests: 34.6, Limits: "3Gi", PctLimits: 52}},
		Pods:         []evidencia.PodDoNo{{Namespace: "lab", Nome: "oomkill-abc", Fase: "Running", Prontos: "0/1", Restarts: 3, ReasonRecente: "OOMKilled", ReqMemoria: "32Mi"}},
		CriterioPods: "pods do namespace lab, pods com restarts ou não prontos e os 5 maiores em request de memória",
		PodsOmitidos: 41,
	}
	p.Eventos = []evidencia.Evento{{
		Objeto: "Pod/oomkill-abc", Tipo: "Warning", Reason: "BackOff", Message: "Back-off restarting failed container app | pipe",
		Contagem: 5, Primeiro: tp(t0.Add(3 * time.Minute)), Ultimo: tp(t0.Add(9 * time.Minute)),
	}}
	p.Logs = []evidencia.Log{{Container: "app", Previous: true, Arquivo: "raw/logs/app.previous.log", Bytes: 40, Linhas: 52,
		Erros:  []string{"L3: 2026-12-14T15:01:00Z ERROR falha ao conectar com password=[MASCARADO]"},
		Trecho: []string{"2026-12-14T15:01:30Z GET /healthz 200  [repetida 48 vezes]", "2026-12-14T15:02:01Z alocando memória"}}}
	p.FatosPrincipais = []evidencia.Fato{
		{Code: evidencia.FatoContainerAbnormalTermination, Categoria: "container", Object: "Pod/oomkill-abc", Container: "app", Reason: "OOMKilled",
			Texto: "container app: último término OOMKilled, exit 137; 3 restart(s)", Quando: tp(t0.Add(2*time.Minute + 3*time.Second))},
		{Code: evidencia.FatoContainerWaiting, Categoria: "container", Object: "Pod/oomkill-abc", Container: "app", Reason: "CrashLoopBackOff",
			Texto: "container app em waiting: CrashLoopBackOff"},
	}
	p.Notas = []evidencia.Item{{Code: evidencia.NotaTimestampsUTC, Texto: "Horários do JSON em UTC."}}
	p.Lacuna(evidencia.LacunaLogUnavailable, "log atual do container app indisponível: waiting")
	p.Lacuna(evidencia.LacunaMetricsUnavailable, "uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados")
	p.AdicionarArquivo("pod.yaml", []byte("kind: Pod\n"))
	p.AdicionarArquivo("logs/app.previous.log", []byte("2026-12-14T15:02:01Z alocando memória\n"))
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

func pacoteDeploy() *evidencia.Pacote {
	t0 := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	p := evidencia.NovoPacote("deploy", "lab/crashloop", t0.Add(10*time.Minute))
	p.Contexto, p.VersaoCLI = "kind-triagem", "teste"
	p.Resolucao = &evidencia.Resolucao{
		Entrada:   "crashloop-79d86df4bc-zzzzz",
		Resolvido: "Deployment lab/crashloop (derivado do pod crashloop-79d86df4bc-zzzzz)",
		Caminho:   []string{"namespace lab encontrado buscando \"crashloop-79d86df4bc-zzzzz\" em todos os namespaces", "Pod lab/crashloop-79d86df4bc-zzzzz não existe"},
	}
	p.Deployment = &evidencia.Deployment{
		Namespace: "lab", Nome: "crashloop", Revisao: "2", Estrategia: "RollingUpdate", CriadoEm: t0,
		Desejadas: 1, Atualizadas: 1, Indisponiveis: 1,
		Condicoes: []evidencia.Condicao{{Tipo: "Available", Status: "False", Reason: "MinimumReplicasUnavailable", UltimaTransicao: tp(t0.Add(time.Minute))}},
		ReplicaSets: []evidencia.ReplicaSetResumo{
			{Nome: "crashloop-79d86df4bc", Revisao: "2", Atual: true, Imagens: []string{"app=busybox:1.36"}, Desejadas: 1, CriadoEm: t0.Add(5 * time.Minute)},
			{Nome: "crashloop-5c7d9f8b6a", Revisao: "1", Imagens: []string{"app=busybox:1.35"}, CriadoEm: t0},
		},
		PodsTotal:        1,
		CriterioPods:     "pods problemáticos (não prontos, com restarts ou Pending): 1 de 1",
		PodsSelecionados: []evidencia.PodDoNo{{Namespace: "lab", Nome: "crashloop-79d86df4bc-q8w2e", Fase: "Running", Prontos: "0/1", Restarts: 6, ReasonRecente: "Error"}},
	}
	p.Lacuna(evidencia.LacunaPodGone, "pod lab/crashloop-79d86df4bc-zzzzz não existe mais no cluster; coletado o Deployment crashloop derivado do nome")
	sub := evidencia.NovoPacote("pod", "lab/crashloop-79d86df4bc-q8w2e", t0.Add(10*time.Minute))
	sub.AdicionarArquivo("pod.yaml", []byte("kind: Pod\n"))
	p.AdicionarSubpacote("pods/crashloop-79d86df4bc-q8w2e", sub)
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
	p.Subpacotes[0].Dir = "../fuga"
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
