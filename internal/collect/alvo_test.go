package collect

import (
	"context"
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"

	"github.com/pcechetto/triagem/internal/evidencia"
)

func TestDeploymentDoPod(t *testing.T) {
	casos := map[string]string{
		"api-7c9f8d6b5-x2k4q":          "api",
		"loja-portal-6b8f9c7d4f-abcde": "loja-portal",
		"api":                          "",
		"redis-0":                      "", // StatefulSet não casa
		"api-7c9f8d6b5":                "",
	}
	for entrada, esperado := range casos {
		obtido, ok := DeploymentDoPod(entrada)
		if obtido != esperado || ok != (esperado != "") {
			t.Errorf("DeploymentDoPod(%q) = %q, %v; esperado %q", entrada, obtido, ok, esperado)
		}
	}
}

func TestColetarResolucao(t *testing.T) {
	eventoPodAntigo := evento("ev-antigo", "prod", "Pod", "api-7c9f8d6b5-zzzzz", "uid-antigo", "OOMKilling", "Memory cgroup out of memory", t0)
	objs := append(fixtureDeploy("prod"), eventoPodAntigo)

	casos := []struct {
		entrada, tipoPacote, resolvido string
		lacuna                         string
	}{
		{"prod/api-7c9f8d6b5-aaaaa", "pod", "Pod prod/api-7c9f8d6b5-aaaaa", ""},
		{"api-7c9f8d6b5-aaaaa", "pod", "Pod prod/api-7c9f8d6b5-aaaaa", ""},
		{"prod/api", "deploy", "Deployment prod/api", ""},
		{"api", "deploy", "Deployment prod/api", ""},
		{"api-7c9f8d6b5-zzzzz", "deploy", "Deployment prod/api (derivado do pod api-7c9f8d6b5-zzzzz)", evidencia.LacunaPodGone},
	}
	for _, cs := range casos {
		t.Run(cs.entrada, func(t *testing.T) {
			c, _ := coletorTeste(objs...)
			p, err := c.Coletar(context.Background(), Pedido{Entrada: cs.entrada, MaxPods: 5})
			if err != nil {
				t.Fatal(err)
			}
			if p.Tipo != cs.tipoPacote || p.Resolucao == nil || p.Resolucao.Resolvido != cs.resolvido {
				t.Fatalf("tipo %s, resolução %+v", p.Tipo, p.Resolucao)
			}
			if p.Resolucao.Entrada != cs.entrada || len(p.Resolucao.Caminho) == 0 {
				t.Errorf("resolução sem entrada ou caminho: %+v", p.Resolucao)
			}
			if cs.lacuna != "" {
				if !p.TemLacuna(cs.lacuna) || !p.TemLacuna(evidencia.LacunaLogsLostWithPod) {
					t.Errorf("lacuna %q ausente: %v", cs.lacuna, p.Lacunas)
				}
				achou := false
				for _, e := range p.Eventos {
					achou = achou || (e.Objeto == "Pod/api-7c9f8d6b5-zzzzz" && e.Reason == "OOMKilling")
				}
				if !achou {
					t.Error("eventos do pod substituído deveriam ser buscados por nome")
				}
			}
		})
	}
}

func TestColetarErros(t *testing.T) {
	ambos := append(fixtureDeploy("prod"), fixtureDeploy("hml")[0]) // deployment api também em hml
	casos := []struct {
		nome  string
		objs  []runtime.Object
		ped   Pedido
		trech string
	}{
		{"ambiguo", ambos, Pedido{Entrada: "api"}, "mais de um namespace"},
		{"inexistente", fixtureDeploy("prod"), Pedido{Entrada: "nada"}, "não encontrado"},
		{"conflito", fixtureDeploy("prod"), Pedido{Entrada: "prod/api", Namespace: "hml"}, "conflito"},
		{"tipo-deploy-com-pod", fixtureDeploy("prod"), Pedido{Entrada: "prod/api-7c9f8d6b5-aaaaa", Tipo: TipoDeploy}, "não encontrado"},
		{"tipo-invalido", nil, Pedido{Entrada: "x", Tipo: "statefulset"}, "tipo inválido"},
	}
	for _, cs := range casos {
		t.Run(cs.nome, func(t *testing.T) {
			c, _ := coletorTeste(cs.objs...)
			_, err := c.Coletar(context.Background(), cs.ped)
			if err == nil || !strings.Contains(err.Error(), cs.trech) {
				t.Fatalf("esperava erro contendo %q, obtido %v", cs.trech, err)
			}
		})
	}

	// Com --namespace a ambiguidade se resolve.
	c, _ := coletorTeste(ambos...)
	p, err := c.Coletar(context.Background(), Pedido{Entrada: "api", Namespace: "hml"})
	if err != nil || p.Deployment.Namespace != "hml" {
		t.Fatalf("--namespace deveria resolver a ambiguidade: %v", err)
	}
}

func TestColetarNamespaceDoContexto(t *testing.T) {
	ambos := append(fixtureDeploy("prod"), fixtureDeploy("hml")[0]) // deployment api também em hml
	casos := []struct {
		nome       string
		ped        Pedido
		nsEsperado string
		passo      string // trecho esperado no caminho da resolução
		semPasso   string // trecho que não pode aparecer
	}{
		{"contexto-resolve", Pedido{Entrada: "api", NamespaceContexto: "hml"}, "hml", "namespace hml do contexto", "buscando em todos"},
		{"contexto-desfaz-ambiguidade", Pedido{Entrada: "api", NamespaceContexto: "prod"}, "prod", "namespace prod do contexto", "buscando em todos"},
		{"alvo-prevalece", Pedido{Entrada: "prod/api", NamespaceContexto: "hml"}, "prod", "Deployment prod/api existe", "do contexto"},
		{"flag-prevalece", Pedido{Entrada: "api", Namespace: "prod", NamespaceContexto: "hml"}, "prod", "Deployment prod/api existe", "do contexto"},
	}
	for _, cs := range casos {
		t.Run(cs.nome, func(t *testing.T) {
			c, _ := coletorTeste(ambos...)
			p, err := c.Coletar(context.Background(), cs.ped)
			if err != nil {
				t.Fatal(err)
			}
			caminho := strings.Join(p.Resolucao.Caminho, "; ")
			if p.Deployment.Namespace != cs.nsEsperado || !strings.Contains(caminho, cs.passo) || strings.Contains(caminho, cs.semPasso) {
				t.Fatalf("namespace %s, caminho %q", p.Deployment.Namespace, caminho)
			}
		})
	}

	// Alvo fora do namespace do contexto: busca em todos e registra.
	c, _ := coletorTeste(fixtureDeploy("prod")...)
	p, err := c.Coletar(context.Background(), Pedido{Entrada: "api-7c9f8d6b5-aaaaa", Tipo: TipoPod, NamespaceContexto: "default"})
	if err != nil {
		t.Fatal(err)
	}
	caminho := strings.Join(p.Resolucao.Caminho, "; ")
	if p.Resolucao.Resolvido != "Pod prod/api-7c9f8d6b5-aaaaa" ||
		!strings.Contains(caminho, "não encontrado no namespace default do contexto") ||
		!strings.Contains(caminho, "namespace prod encontrado buscando") {
		t.Fatalf("resolução %q, caminho %q", p.Resolucao.Resolvido, caminho)
	}

	// Pod substituído pedido como pod: cai no deployment derivado, também via contexto.
	c, _ = coletorTeste(fixtureDeploy("prod")...)
	p, err = c.Coletar(context.Background(), Pedido{Entrada: "api-7c9f8d6b5-zzzzz", Tipo: TipoPod, NamespaceContexto: "prod"})
	if err != nil || p.Resolucao.Resolvido != "Deployment prod/api (derivado do pod api-7c9f8d6b5-zzzzz)" {
		t.Fatalf("esperava deployment derivado: %v %+v", err, p)
	}

	// Namespace explícito não tem fallback, mesmo com contexto.
	c, _ = coletorTeste(fixtureDeploy("prod")...)
	if _, err := c.Coletar(context.Background(), Pedido{Entrada: "api", Namespace: "hml", NamespaceContexto: "prod"}); err == nil ||
		!strings.Contains(err.Error(), "não encontrado no namespace hml") {
		t.Fatalf("esperava erro sem fallback, obtido %v", err)
	}

	// Não achou em lugar nenhum: o erro cita o namespace do contexto.
	c, _ = coletorTeste(fixtureDeploy("prod")...)
	if _, err := c.Coletar(context.Background(), Pedido{Entrada: "nada", NamespaceContexto: "loja"}); err == nil ||
		!strings.Contains(err.Error(), "o contexto aponta para o namespace loja") {
		t.Fatalf("esperava dica do contexto, obtido %v", err)
	}
}
