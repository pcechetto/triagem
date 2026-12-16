package collect

import (
	"context"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/pcechetto/triagem/internal/evidence"
)

func TestMascararCredenciais(t *testing.T) {
	casos := map[string]string{
		"Authorization: Bearer abcdefgh12345678":                                        "Bearer [MASCARADO]",
		"token=eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0In0.abcdefghijk":                    "[MASCARADO",
		"jdbc:postgresql://app:hunter2@db:5432/x":                                       "app:[MASCARADO]@db",
		`{"password": "hunter2", "user": "app"}`:                                        `"password": "[MASCARADO]"`,
		"DB_SENHA=hunter2 iniciando":                                                    "DB_SENHA=[MASCARADO]",
		"chave AKIAABCDEFGHIJKLMNOP usada":                                              "[MASCARADO: chave aws]",
		"-----BEGIN RSA PRIVATE KEY-----\nMIIB\nhunter2\n-----END RSA PRIVATE KEY-----": "[MASCARADO: chave privada]",
	}
	for entrada, esperado := range casos {
		obtido := string(MascararCredenciais([]byte(entrada)))
		if !strings.Contains(obtido, esperado) || strings.Contains(obtido, "hunter2") || strings.Contains(obtido, "abcdefgh12345678") {
			t.Errorf("MascararCredenciais(%q) = %q; esperado conter %q", entrada, obtido, esperado)
		}
	}
	// Texto comum não pode ser alterado.
	comum := "GET /healthz 200; erro de conexão com o banco; token de cancelamento expirou"
	if string(MascararCredenciais([]byte(comum))) != comum {
		t.Errorf("texto sem credencial foi alterado: %q", MascararCredenciais([]byte(comum)))
	}
}

func TestCondensacaoELinhasDeErro(t *testing.T) {
	var linhas []string
	linhas = append(linhas, "2026-12-14T15:00:00.000000001Z ERROR java.lang.IllegalStateException: pool esgotado")
	for i := 0; i < 40; i++ {
		linhas = append(linhas, "2026-12-14T15:00:01.00000000"+string(rune('0'+i%10))+"Z 10.0.0.1 - - [14/Dec/2026:15:00:01 +0000] \"GET /healthz HTTP/1.1\" 200")
	}
	linhas = append(linhas, "2026-12-14T15:00:02Z aplicação encerrando")
	trecho, inicio := condensarFinal(linhas, 2)
	if len(trecho) != 2 || !strings.Contains(trecho[0], "[repetida 40 vezes]") || !strings.Contains(trecho[1], "encerrando") {
		t.Fatalf("condensação inesperada: %q", trecho)
	}
	erros := linhasDeErro(linhas[:inicio])
	if len(erros) != 1 || !strings.HasPrefix(erros[0], "L1: ") || !strings.Contains(erros[0], "IllegalStateException") {
		t.Errorf("linha de erro fora do trecho não selecionada: %q", erros)
	}
}

func TestLogVazioEMascaradoNoPacote(t *testing.T) {
	pod := podOOM()
	pod.Status.ContainerStatuses[0].State = corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(t0)}}
	pod.Spec.Containers[0].LivenessProbe = &corev1.Probe{
		ProbeHandler:  corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{Path: "/nao-existe", Port: intstr.FromInt32(80)}},
		PeriodSeconds: 5, FailureThreshold: 2,
	}
	pod.Spec.Containers[0].Env = append(pod.Spec.Containers[0].Env, corev1.EnvVar{Name: "DB", ValueFrom: &corev1.EnvVarSource{
		SecretKeyRef: &corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "db"}, Key: "senha"}}})
	pod.Status.ContainerStatuses[0].ImageID = "docker.io/library/python@sha256:0123456789abcdef"
	c, _ := coletorTeste(pod)
	c.Logs = func(_ context.Context, _, _ string, o *corev1.PodLogOptions) ([]byte, error) {
		if o.Previous {
			return []byte("2026-12-14T15:00:00Z conectando com password=hunter2\n"), nil
		}
		return []byte("\n"), nil
	}
	p, err := c.ColetarPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}
	ct := p.Pod.Containers[0]
	if !strings.Contains(ct.LogNote, "log atual vazio") || len(p.Logs) != 1 || !p.Logs[0].Previous {
		t.Errorf("log vazio deveria virar observação, sem arquivo: obs=%q logs=%+v", ct.LogNote, p.Logs)
	}
	for _, a := range p.Files {
		if strings.Contains(string(a.Content), "hunter2") {
			t.Errorf("credencial em claro em %s", a.Name)
		}
	}
	if len(ct.Probes) != 1 || ct.Probes[0].Action != "httpGet http :80/nao-existe" || ct.Probes[0].FailureThreshold != 2 {
		t.Errorf("probe não resumida: %+v", ct.Probes)
	}
	env := map[string]string{}
	for _, e := range ct.Env {
		env[e.Name] = e.Source
	}
	if env["SENHA_FAKE"] != "literal, valor redigido" || env["DB"] != "secret db/senha" {
		t.Errorf("fontes de env incorretas: %v", env)
	}
	if ct.ImageID == "" {
		t.Error("digest da imagem ausente")
	}
}

func TestEventosENodePodsNoPacoteDePod(t *testing.T) {
	n := no("worker-1")
	objs := []runtimeObject{n, podOOM(),
		evento("rotina", "default", "Node", "worker-1", "worker-1", "NodeHasSufficientMemory", "ok", t0),
		evento("reboot", "default", "Node", "worker-1", "worker-1", "Rebooted", "Node rebooted", t0),
	}
	objs[2].(*corev1.Event).Type = corev1.EventTypeNormal
	objs[3].(*corev1.Event).Type = corev1.EventTypeWarning
	for i, ns := range []string{"outro", "outro", "outro", "outro", "outro", "outro", "outro"} {
		mem := []string{"64Mi", "128Mi", "256Mi", "512Mi", "1Gi", "2Gi", "32Mi"}[i]
		objs = append(objs, podNoNo("vizinho-"+string(rune('a'+i)), "worker-1", corev1.PodRunning, "10m", mem, 0))
		objs[len(objs)-1].(*corev1.Pod).Namespace = ns
	}
	c, _ := coletorTeste(objs...)
	p, err := c.ColetarPod(context.Background(), "lab", "oomkill-abc")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range p.Events {
		if e.Reason == "NodeHasSufficientMemory" {
			t.Error("evento de rotina do nó não deveria entrar no pacote de pod")
		}
	}
	// 1 do namespace lab + 5 maiores em memória de 7 vizinhos saudáveis.
	if len(p.Node.Pods) != 6 || p.Node.PodsOmitted != 2 || p.Node.Pods[0].Name != "oomkill-abc" {
		t.Errorf("seleção de pods do nó inesperada: %d listados, %d omitidos: %+v", len(p.Node.Pods), p.Node.PodsOmitted, p.Node.Pods)
	}
	if p.Node.Info == nil {
		t.Error("nodeInfo ausente")
	}

	cn, _ := coletorTeste(objs...)
	pn, err := cn.ColetarNo(context.Background(), "worker-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(pn.Events) != 2 || len(pn.Node.Pods) != 8 {
		t.Errorf("pacote do nó deve manter todos os eventos e pods: %d eventos, %d pods", len(pn.Events), len(pn.Node.Pods))
	}
}

func TestOmitirTrechoRepetido(t *testing.T) {
	logs := []evidence.Log{
		{Container: "app", Excerpt: []string{"2026-12-14T15:00:10Z iniciando", "2026-12-14T15:00:11Z erro X"}},
		{Container: "app", Previous: true, Excerpt: []string{"2026-12-14T14:59:10Z iniciando", "2026-12-14T14:59:11Z erro X"}},
		{Container: "side", Excerpt: []string{"a"}},
	}
	omitirTrechoRepetido(logs, "app")
	if !logs[0].SameAsPrevious || len(logs[0].Excerpt) != 0 || len(logs[1].Excerpt) != 2 {
		t.Errorf("trecho atual idêntico ao anterior deveria ser omitido: %+v", logs[:2])
	}
	logs[1].Excerpt[1] = "2026-12-14T14:59:11Z erro Y"
	logs[0] = evidence.Log{Container: "app", Excerpt: []string{"2026-12-14T15:00:10Z iniciando", "2026-12-14T15:00:11Z erro X"}}
	omitirTrechoRepetido(logs, "app")
	if logs[0].SameAsPrevious {
		t.Error("trechos diferentes não podem ser omitidos")
	}
}
