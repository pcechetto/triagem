package collect

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/evidencia"
)

// fatosPrincipais seleciona, do que já está no pacote, o que um leitor procura
// primeiro: términos anormais, containers parados, condições ruins, rollout
// incompleto, eventos Warning agregados e logs com linhas de erro.
// É seleção, não interpretação: cada fato remete a um dado do pacote.
func fatosPrincipais(p *evidencia.Pacote) []evidencia.Fato {
	fatos := []evidencia.Fato{}
	add := func(cat string, quando *time.Time, formato string, args ...any) {
		fatos = append(fatos, evidencia.Fato{Categoria: cat, Texto: fmt.Sprintf(formato, args...), Quando: quando})
	}

	if pod := p.Pod; pod != nil {
		if pod.NomeNo == "" {
			add("pod", nil, "pod sem nó atribuído (fase %s)", pod.Fase)
		}
		for _, c := range pod.Containers {
			if t := c.UltimoTermino; t != nil && (t.ExitCode != 0 || t.Reason != "Completed") {
				add("container", t.FinalizadoEm, "container %s: último término %s, exit %d; %d restart(s)",
					c.Nome, vazio(t.Reason, "sem reason"), t.ExitCode, c.RestartCount)
			}
			if c.Estado.Tipo == "waiting" && c.Estado.Reason != "" && c.Estado.Reason != "ContainerCreating" && c.Estado.Reason != "PodInitializing" {
				add("container", nil, "container %s em waiting: %s", c.Nome, c.Estado.Reason)
			}
			if t := c.Estado.Termino; t != nil && t.ExitCode != 0 {
				add("container", t.FinalizadoEm, "container %s terminado: %s, exit %d", c.Nome, vazio(t.Reason, "sem reason"), t.ExitCode)
			}
		}
		for _, cnd := range pod.Condicoes {
			if cnd.Status == "False" {
				add("pod", cnd.UltimaTransicao, "condição %s=False (%s)", cnd.Tipo, vazio(cnd.Reason, "sem reason"))
			}
		}
	}

	if d := p.Deployment; d != nil {
		if d.Prontas < d.Desejadas {
			add("deployment", nil, "deployment com %d de %d réplicas prontas", d.Prontas, d.Desejadas)
		}
		for _, cnd := range d.Condicoes {
			if cnd.Status == "False" {
				add("deployment", cnd.UltimaTransicao, "condição %s=False (%s)", cnd.Tipo, vazio(cnd.Reason, "sem reason"))
			}
		}
		for _, rs := range d.ReplicaSets {
			if rs.Atual {
				add("deployment", &rs.CriadoEm, "revisão atual %s criada (%s)", vazio(rs.Revisao, "-"), strings.Join(rs.Imagens, ", "))
			}
		}
	}

	if n := p.No; n != nil {
		for _, cnd := range n.Condicoes {
			ruim := (cnd.Tipo == "Ready" && cnd.Status != "True") || (cnd.Tipo != "Ready" && cnd.Status == "True")
			if ruim {
				add("no", cnd.UltimaTransicao, "nó %s: condição %s=%s (%s)", n.Nome, cnd.Tipo, cnd.Status, vazio(cnd.Reason, "sem reason"))
			}
		}
		if n.Unschedulable {
			add("no", nil, "nó %s marcado como unschedulable (cordon)", n.Nome)
		}
	}

	// Warning agregados por objeto e reason.
	type agg struct {
		objeto, reason, msg string
		n                   int32
		ultimo              time.Time
	}
	grupos := map[string]*agg{}
	var ordem []string
	for _, e := range p.Eventos {
		if e.Tipo != "Warning" {
			continue
		}
		k := e.Objeto + "|" + e.Reason
		g := grupos[k]
		if g == nil {
			g = &agg{objeto: e.Objeto, reason: e.Reason}
			grupos[k] = g
			ordem = append(ordem, k)
		}
		g.n += e.Contagem
		if q := e.Quando(); !q.Before(g.ultimo) {
			g.ultimo, g.msg = q, e.Message
		}
	}
	sort.SliceStable(ordem, func(i, j int) bool { return grupos[ordem[i]].n > grupos[ordem[j]].n })
	for _, k := range ordem {
		g := grupos[k]
		u := g.ultimo
		add("evento", &u, "%s: %s %dx; última mensagem: %s", g.objeto, g.reason, g.n, cortar(g.msg, 200))
	}

	for _, l := range p.Logs {
		if len(l.Erros) > 0 {
			tipo := "atual"
			if l.Previous {
				tipo = "anterior"
			}
			add("log", nil, "log %s do container %s: %d linha(s) de erro antes do trecho final", tipo, l.Container, len(l.Erros))
		}
	}
	return fatos
}

func vazio(s, padrao string) string {
	if s == "" {
		return padrao
	}
	return s
}

func cortar(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
