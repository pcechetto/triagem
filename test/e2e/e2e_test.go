//go:build e2e

// Teste ponta a ponta contra o cluster kind. Autentica como a ServiceAccount do
// laboratório (TRIAGEM_KUBECONFIG, gerado por hack/kubeconfig-sa.sh), que não tem
// leitura própria, só impersonation: a coleta impersona triagem/triagem:leitura
// (--impersonate), o que prova o RBAC mínimo da coleta e da fase 3. A trava do
// cliente vale nos dois modos. O teste confere a evidência que caracteriza cada
// cenário de scenarios/.
// Pré-requisito: make rbac cenarios kubeconfig-sa (o alvo make e2e já faz isso).
package e2e

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidencia"
	"github.com/pcechetto/triagem/internal/kube"
	"github.com/pcechetto/triagem/internal/report"
)

const ns = "triagem-lab"

type cenario struct {
	app   string
	prova func(p *evidencia.Pacote) bool
}

var cenarios = []cenario{
	{"oomkill", func(p *evidencia.Pacote) bool {
		for _, c := range p.Pod.Containers {
			if t := c.UltimoTermino; t != nil && t.Reason == "OOMKilled" && t.ExitCode == 137 {
				return true
			}
		}
		return false
	}},
	{"liveness", func(p *evidencia.Pacote) bool {
		probeOK := false
		for _, c := range p.Pod.Containers {
			for _, pr := range c.Probes {
				probeOK = probeOK || (pr.Tipo == "liveness" && strings.HasSuffix(pr.Acao, "/nao-existe"))
			}
		}
		return probeOK && temEvento(p, "Unhealthy", "Liveness probe failed")
	}},
	{"readiness", func(p *evidencia.Pacote) bool {
		for _, c := range p.Pod.Condicoes {
			if c.Tipo == "ContainersReady" && c.Status == "False" {
				return p.Pod.Prontos == "1/2"
			}
		}
		return false
	}},
	{"imagepull", func(p *evidencia.Pacote) bool {
		for _, c := range p.Pod.Containers {
			if c.Estado.Reason == "ImagePullBackOff" || c.Estado.Reason == "ErrImagePull" {
				return true
			}
		}
		return false
	}},
	{"crashloop", func(p *evidencia.Pacote) bool {
		var exit1, linha bool
		for _, c := range p.Pod.Containers {
			if t := c.UltimoTermino; t != nil && t.ExitCode == 1 {
				exit1 = true
			}
		}
		for _, l := range p.Logs {
			if l.Previous && strings.Contains(strings.Join(l.Trecho, "\n"), "DB_URL ausente") {
				linha = true
			}
		}
		return exit1 && linha
	}},
	{"pending", func(p *evidencia.Pacote) bool {
		return temEvento(p, "FailedScheduling", "Insufficient memory")
	}},
}

func temEvento(p *evidencia.Pacote, reason, trecho string) bool {
	for _, e := range p.Eventos {
		if e.Reason == reason && strings.Contains(e.Message, trecho) {
			return true
		}
	}
	return false
}

func TestCenarios(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("defina TRIAGEM_KUBECONFIG com o kubeconfig da ServiceAccount (make kubeconfig-sa)")
	}
	cs, _, err := kube.NovoCliente(kube.Opcoes{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonar: true})
	if err != nil {
		t.Fatal(err)
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	saida := t.TempDir()

	for _, c := range cenarios {
		t.Run(c.app, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()

			var ultimo *evidencia.Pacote
			var err error
			for {
				var p *evidencia.Pacote
				p, err = coletarPorApp(ctx, cs, c.app)
				if err == nil {
					ultimo = p
					if c.prova(p) {
						break
					}
				}
				select {
				case <-ctx.Done():
					t.Fatalf("evidência de %s não apareceu a tempo; último pacote: %+v, erro: %v", c.app, ultimo, err)
				case <-time.After(10 * time.Second):
				}
			}

			dir, err := report.Escrever(saida, ultimo, loc)
			if err != nil {
				t.Fatal(err)
			}
			verificarSemVazamento(t, dir)
			t.Logf("pacote de %s: %s (%d lacunas)", c.app, dir, len(ultimo.Lacunas))
		})
	}
}

func coletarPorApp(ctx context.Context, cs kubernetes.Interface, app string) (*evidencia.Pacote, error) {
	pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: "app=" + app})
	if err != nil {
		return nil, err
	}
	if len(pods.Items) == 0 {
		return nil, os.ErrNotExist
	}
	return collect.Novo(cs).ColetarPod(ctx, ns, pods.Items[0].Name)
}

func verificarSemVazamento(t *testing.T, dir string) {
	t.Helper()
	filepath.WalkDir(dir, func(caminho string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		dados, _ := os.ReadFile(caminho)
		for _, proibido := range []string{"valor-que-nao-pode-vazar", "senha-falsa-123", "tokenfalso1234567890"} {
			if strings.Contains(string(dados), proibido) {
				t.Errorf("credencial %q vazou em %s", proibido, caminho)
			}
		}
		return nil
	})
}

// TestSemImpersonacaoNaoLe prova que a leitura vem da identidade impersonada:
// a mesma credencial, sem impersonation, não lê nada.
func TestSemImpersonacaoNaoLe(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("defina TRIAGEM_KUBECONFIG com o kubeconfig da ServiceAccount (make kubeconfig-sa)")
	}
	cs, _, err := kube.NovoCliente(kube.Opcoes{Kubeconfig: kc, UserAgent: "triagem-e2e"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = collect.Novo(cs).Coletar(context.Background(), collect.Pedido{Entrada: ns + "/crashloop", MaxPods: 1})
	if err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("sem impersonation a SA não deveria ler; erro: %v", err)
	}
}

// TestColetar cobre as quatro formas em que o alvo chega da trigger do Zabbix.
func TestColetar(t *testing.T) {
	kc := os.Getenv("TRIAGEM_KUBECONFIG")
	if kc == "" {
		t.Skip("defina TRIAGEM_KUBECONFIG com o kubeconfig da ServiceAccount (make kubeconfig-sa)")
	}
	cs, _, err := kube.NovoCliente(kube.Opcoes{Kubeconfig: kc, UserAgent: "triagem-e2e", Impersonar: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: "app=crashloop"})
	if err != nil || len(pods.Items) == 0 {
		t.Fatalf("pod do cenário crashloop não encontrado: %v", err)
	}
	podCrash := pods.Items[0].Name

	casos := []struct {
		entrada, tipo, resolvido string
	}{
		{"crashloop", "deploy", "Deployment " + ns + "/crashloop"},
		{ns + "/oomkill", "deploy", "Deployment " + ns + "/oomkill"},
		{podCrash, "pod", "Pod " + ns + "/" + podCrash},
		{"crashloop-aaaaaaaaaa-zzzzz", "deploy", "Deployment " + ns + "/crashloop (derivado do pod crashloop-aaaaaaaaaa-zzzzz)"},
	}
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	for _, c := range casos {
		t.Run(c.entrada, func(t *testing.T) {
			p, err := collect.Novo(cs).Coletar(ctx, collect.Pedido{Entrada: c.entrada, MaxPods: 5})
			if err != nil {
				t.Fatal(err)
			}
			if p.Tipo != c.tipo || p.Resolucao.Resolvido != c.resolvido {
				t.Fatalf("tipo %s, resolvido %q", p.Tipo, p.Resolucao.Resolvido)
			}
			if p.Tipo == "deploy" && len(p.Subpacotes) == 0 {
				t.Error("deployment com pods problemáticos deveria ter subpacotes")
			}
			dir, err := report.Escrever(t.TempDir(), p, loc)
			if err != nil {
				t.Fatal(err)
			}
			verificarSemVazamento(t, dir)
		})
	}
}
