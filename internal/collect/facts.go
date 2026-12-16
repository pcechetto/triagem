package collect

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// keyFacts seleciona, do que já está no pacote, o que um leitor procura
// primeiro: términos anormais, containers parados, condições ruins, rollout
// incompleto, eventos Warning agregados e logs com linhas de erro.
// É seleção, não interpretação: cada fato remete a um dado do pacote.
func keyFacts(p *evidence.Package) []evidence.Fact {
	facts := []evidence.Fact{}
	// add recebe o fato com code, categoria e campos estruturados; o texto vem do formato.
	add := func(f evidence.Fact, format string, args ...any) {
		f.Text = fmt.Sprintf(format, args...)
		facts = append(facts, f)
	}

	if pod := p.Pod; pod != nil {
		obj := "Pod/" + pod.Name
		if pod.NodeName == "" {
			add(evidence.Fact{Code: evidence.FactPodUnscheduled, Category: "pod", Object: obj},
				"pod sem nó atribuído (fase %s)", pod.Phase)
		}
		for _, c := range pod.Containers {
			if t := c.LastTermination; t != nil && (t.ExitCode != 0 || t.Reason != "Completed") {
				add(evidence.Fact{Code: evidence.FactContainerAbnormalTermination, Category: "container", Object: obj,
					Container: c.Name, Reason: t.Reason, At: t.FinishedAt},
					"container %s: último término %s, exit %d; %d restart(s)",
					c.Name, orDefault(t.Reason, "sem reason"), t.ExitCode, c.RestartCount)
			}
			if c.State.Type == "waiting" && c.State.Reason != "" && c.State.Reason != "ContainerCreating" && c.State.Reason != "PodInitializing" {
				add(evidence.Fact{Code: evidence.FactContainerWaiting, Category: "container", Object: obj,
					Container: c.Name, Reason: c.State.Reason},
					"container %s em waiting: %s", c.Name, c.State.Reason)
			}
			if t := c.State.Termination; t != nil && t.ExitCode != 0 {
				add(evidence.Fact{Code: evidence.FactContainerTerminated, Category: "container", Object: obj,
					Container: c.Name, Reason: t.Reason, At: t.FinishedAt},
					"container %s terminado: %s, exit %d", c.Name, orDefault(t.Reason, "sem reason"), t.ExitCode)
			}
		}
		for _, cnd := range pod.Conditions {
			if cnd.Status == "False" {
				add(evidence.Fact{Code: evidence.FactPodConditionFalse, Category: "pod", Object: obj,
					Condition: cnd.Type, Reason: cnd.Reason, At: cnd.LastTransition},
					"condição %s=False (%s)", cnd.Type, orDefault(cnd.Reason, "sem reason"))
			}
		}
	}

	if d := p.Deployment; d != nil {
		obj := "Deployment/" + d.Name
		if d.Ready < d.Desired {
			add(evidence.Fact{Code: evidence.FactDeploymentReplicasNotReady, Category: "deployment", Object: obj},
				"deployment com %d de %d réplicas prontas", d.Ready, d.Desired)
		}
		for _, cnd := range d.Conditions {
			if cnd.Status == "False" {
				add(evidence.Fact{Code: evidence.FactDeploymentConditionFalse, Category: "deployment", Object: obj,
					Condition: cnd.Type, Reason: cnd.Reason, At: cnd.LastTransition},
					"condição %s=False (%s)", cnd.Type, orDefault(cnd.Reason, "sem reason"))
			}
		}
		for _, rs := range d.ReplicaSets {
			if rs.Current {
				add(evidence.Fact{Code: evidence.FactDeploymentCurrentRevision, Category: "deployment",
					Object: "ReplicaSet/" + rs.Name, At: &rs.CreatedAt},
					"revisão atual %s criada (%s)", orDefault(rs.Revision, "-"), strings.Join(rs.Images, ", "))
			}
		}
	}

	if n := p.Node; n != nil {
		obj := "Node/" + n.Name
		for _, cnd := range n.Conditions {
			bad := (cnd.Type == "Ready" && cnd.Status != "True") || (cnd.Type != "Ready" && cnd.Status == "True")
			if bad {
				add(evidence.Fact{Code: evidence.FactNodeConditionAbnormal, Category: "node", Object: obj,
					Condition: cnd.Type, Reason: cnd.Reason, At: cnd.LastTransition},
					"nó %s: condição %s=%s (%s)", n.Name, cnd.Type, cnd.Status, orDefault(cnd.Reason, "sem reason"))
			}
		}
		if n.Unschedulable {
			add(evidence.Fact{Code: evidence.FactNodeUnschedulable, Category: "node", Object: obj},
				"nó %s marcado como unschedulable (cordon)", n.Name)
		}
	}

	// Warning agregados por objeto e reason.
	type agg struct {
		object, reason, msg string
		n                   int32
		last                time.Time
	}
	groups := map[string]*agg{}
	var order []string
	for _, e := range p.Events {
		if e.Type != "Warning" {
			continue
		}
		k := e.Object + "|" + e.Reason
		g := groups[k]
		if g == nil {
			g = &agg{object: e.Object, reason: e.Reason}
			groups[k] = g
			order = append(order, k)
		}
		g.n += e.Count
		if q := e.At(); !q.Before(g.last) {
			g.last, g.msg = q, e.Message
		}
	}
	sort.SliceStable(order, func(i, j int) bool { return groups[order[i]].n > groups[order[j]].n })
	for _, k := range order {
		g := groups[k]
		u := g.last
		add(evidence.Fact{Code: evidence.FactWarningEvent, Category: "event", Object: g.object, Reason: g.reason, At: &u},
			"%s: %s %dx; última mensagem: %s", g.object, g.reason, g.n, truncate(g.msg, 200))
	}

	logObj := ""
	if p.Pod != nil {
		logObj = "Pod/" + p.Pod.Name
	}
	for _, l := range p.Logs {
		if len(l.ErrorLines) > 0 {
			kind := "atual"
			if l.Previous {
				kind = "anterior"
			}
			add(evidence.Fact{Code: evidence.FactLogErrorLines, Category: "log", Object: logObj, Container: l.Container},
				"log %s do container %s: %d linha(s) de erro antes do trecho final", kind, l.Container, len(l.ErrorLines))
		}
	}
	return facts
}

func orDefault(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
