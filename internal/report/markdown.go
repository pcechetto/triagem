package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/pcechetto/triagem/internal/evidence"
)

// Markdown gera o summary.md legível. Horários no fuso loc (America/Sao_Paulo por
// padrão), com o offset explícito no cabeçalho. Só fatos; nenhuma interpretação.
func Markdown(p *evidence.Package, loc *time.Location) []byte {
	m := &md{loc: loc}
	m.cabecalho(p)
	m.fatos(p.KeyFacts)
	if p.Pod != nil {
		m.pod(p.Pod)
	}
	if p.Deployment != nil {
		m.deployment(p.Deployment, p.SubpackageDirs)
	}
	if p.Node != nil {
		m.no(p.Node, p.Kind == "pod")
	}
	m.linhaDoTempo(p)
	m.logs(p.Logs)
	m.lacunas(p.Gaps)
	m.notas(p.Notes)
	return []byte(m.b.String())
}

type md struct {
	b   strings.Builder
	loc *time.Location
}

func (m *md) f(formato string, args ...any) { fmt.Fprintf(&m.b, formato, args...) }

func (m *md) hora(t *time.Time) string {
	if t == nil || t.IsZero() {
		return "-"
	}
	return t.In(m.loc).Format("2006-01-02 15:04:05")
}

func (m *md) cabecalho(p *evidence.Package) {
	m.f("# Evidências: %s %s\n\n", p.Kind, p.Target)
	m.f("> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.\n\n")
	offset := p.CollectedAt.In(m.loc).Format("-07:00")
	m.f("- Coletado em: %s\n", m.hora(&p.CollectedAt))
	m.f("- Fuso dos horários: %s (UTC%s)\n", m.loc.String(), offset)
	if p.Context != "" {
		m.f("- Contexto: `%s`\n", p.Context)
	}
	if p.ClusterVersion != "" {
		m.f("- Versão do cluster: %s\n", p.ClusterVersion)
	}
	if p.CLIVersion != "" {
		m.f("- Versão do triagem: %s\n", p.CLIVersion)
	}
	if r := p.Resolution; r != nil {
		m.f("- Alvo recebido: `%s`, resolvido como %s\n", r.Input, r.Resolved)
		for _, passo := range r.Steps {
			m.f("  - %s\n", passo)
		}
	}
	m.f("\n")
}

func (m *md) deployment(d *evidence.Deployment, subdirs []string) {
	m.f("## Deployment\n\n")
	m.f("- Réplicas: desejadas %d, prontas %d, atualizadas %d, disponíveis %d, indisponíveis %d\n",
		d.Desired, d.Ready, d.Updated, d.Available, d.Unavailable)
	m.f("- Revisão atual: %s\n", vazio(d.Revision, "-"))
	if d.Strategy != "" {
		m.f("- Estratégia: %s\n", d.Strategy)
	}
	m.f("- Criado em: %s\n\n", m.hora(&d.CreatedAt))
	m.condicoes("Condições do deployment", d.Conditions)

	if len(d.ReplicaSets) > 0 {
		m.f("### ReplicaSets (revisão mais recente primeiro)\n\n| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |\n|---|---|---|---|---|---|\n")
		for _, rs := range d.ReplicaSets {
			m.f("| %s | %s | %t | %d/%d | %s | %s |\n", rs.Name, vazio(rs.Revision, "-"), rs.Current,
				rs.Ready, rs.Desired, celula(strings.Join(rs.Images, ", ")), m.hora(&rs.CreatedAt))
		}
		m.f("\n")
	}

	m.f("### Pods coletados\n\n%s.\n\n", d.PodSelection)
	if len(d.SelectedPods) == 0 {
		return
	}
	pacotes := map[string]bool{}
	for _, dir := range subdirs {
		pacotes[dir] = true
	}
	m.f("| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |\n|---|---|---|---|---|---|\n")
	for _, pd := range d.SelectedPods {
		link := "não coletado"
		if dir := "pods/" + pd.Name; pacotes[dir] {
			link = "[" + dir + "/" + evidence.SummaryFile + "](" + dir + "/" + evidence.SummaryFile + ")"
		}
		m.f("| %s | %s | %s | %d | %s | %s |\n", pd.Name, pd.Phase, pd.Ready, pd.Restarts, vazio(pd.LastReason, "-"), link)
	}
	m.f("\n")
}

func (m *md) pod(pod *evidence.Pod) {
	m.f("## Pod\n\n")
	m.f("- Fase: %s", pod.Phase)
	if pod.Reason != "" {
		m.f(" (%s)", pod.Reason)
	}
	m.f("\n- Containers prontos: %s\n", pod.Ready)
	m.f("- Nó: %s\n", vazio(pod.NodeName, "não agendado"))
	if pod.QoS != "" {
		m.f("- QoS: %s\n", pod.QoS)
	}
	m.f("- Criado em: %s\n", m.hora(&pod.CreatedAt))
	if len(pod.Owners) > 0 {
		var cadeia []string
		for i := len(pod.Owners) - 1; i >= 0; i-- {
			o := pod.Owners[i]
			s := o.Kind + "/" + o.Name
			var det []string
			if o.Revision != "" {
				det = append(det, "revisão "+o.Revision)
			}
			if o.CreatedAt != nil {
				det = append(det, "criado em "+m.hora(o.CreatedAt))
			}
			if o.Detail != "" {
				det = append(det, o.Detail)
			}
			if len(det) > 0 {
				s += " (" + strings.Join(det, ", ") + ")"
			}
			cadeia = append(cadeia, s)
		}
		m.f("- Owner: %s → Pod\n", strings.Join(cadeia, " → "))
	}
	if pod.Message != "" {
		m.f("- Mensagem: %s\n", celula(pod.Message))
	}
	m.f("\n### Containers\n\n")
	m.f("| Container | Estado | Ready | Restarts | Último término | Requests | Limits |\n")
	m.f("|---|---|---|---|---|---|---|\n")
	for _, c := range pod.Containers {
		nome := c.Name
		if c.Init {
			nome += " (init)"
		}
		m.f("| %s | %s | %t | %d | %s | %s | %s |\n",
			celula(nome), celula(m.estado(c.State)), c.Ready, c.RestartCount,
			celula(m.termino(c.LastTermination)), mapa(c.Requests), mapa(c.Limits))
	}
	m.f("\n")
	m.configContainers(pod.Containers)
	m.condicoes("Condições do pod", pod.Conditions)
	if pod.Metrics != nil {
		m.f("### Uso atual (metrics-server, %s)\n\n", m.hora(&pod.Metrics.Timestamp))
		for _, nome := range chaves(pod.Metrics.Containers) {
			m.f("- %s: %s\n", nome, mapa(pod.Metrics.Containers[nome]))
		}
		m.f("\n")
	}
}

func (m *md) fatos(fs []evidence.Fact) {
	m.f("## Fatos principais\n\n")
	if len(fs) == 0 {
		m.f("Nenhum término anormal, condição ruim ou evento Warning registrado.\n\n")
		return
	}
	for _, f := range fs {
		if f.At != nil {
			m.f("- %s: %s\n", m.hora(f.At), f.Text)
		} else {
			m.f("- %s\n", f.Text)
		}
	}
	m.f("\n")
}

func (m *md) configContainers(cs []evidence.Container) {
	m.f("### Configuração dos containers\n\n")
	for _, c := range cs {
		m.f("- **%s**: imagem `%s`", c.Name, c.Image)
		if c.ImageID != "" {
			m.f(" (digest `%s`)", digestCurto(c.ImageID))
		}
		m.f("\n")
		for _, pr := range c.Probes {
			m.f("  - %s: %s (início %ds, período %ds, timeout %ds, falhas %d)\n",
				pr.Type, pr.Action, pr.InitialDelay, pr.Period, pr.Timeout, pr.FailureThreshold)
		}
		if len(c.Probes) == 0 && !c.Init {
			m.f("  - sem probes\n")
		}
		if len(c.Env) > 0 {
			var es []string
			for _, e := range c.Env {
				es = append(es, "`"+e.Name+"` ("+e.Source+")")
			}
			m.f("  - env: %s\n", strings.Join(es, ", "))
		}
		if c.LogNote != "" {
			m.f("  - logs: %s\n", c.LogNote)
		}
	}
	m.f("\n")
}

// digestCurto mostra só o início do sha256; o completo fica no JSON.
func digestCurto(id string) string {
	if i := strings.Index(id, "sha256:"); i >= 0 && len(id) >= i+7+12 {
		return id[i : i+7+12]
	}
	return id
}

func (m *md) estado(e evidence.State) string {
	switch e.Type {
	case "running":
		return "running desde " + m.hora(e.StartedAt)
	case "waiting":
		return "waiting (" + vazio(e.Reason, "sem reason") + ")"
	case "terminated":
		return "terminated: " + m.termino(e.Termination)
	}
	return e.Type
}

func (m *md) termino(t *evidence.Termination) string {
	if t == nil {
		return "-"
	}
	s := fmt.Sprintf("%s, exit %d", vazio(t.Reason, "sem reason"), t.ExitCode)
	if t.Signal != 0 {
		s += fmt.Sprintf(", sinal %d", t.Signal)
	}
	return s + ", fim " + m.hora(t.FinishedAt)
}

func (m *md) condicoes(titulo string, cs []evidence.Condition) {
	if len(cs) == 0 {
		return
	}
	m.f("### %s\n\n| Condição | Status | Reason | Desde | Mensagem |\n|---|---|---|---|---|\n", titulo)
	for _, c := range cs {
		m.f("| %s | %s | %s | %s | %s |\n", c.Type, c.Status, celula(c.Reason), m.hora(c.LastTransition), celula(c.Message))
	}
	m.f("\n")
}

func (m *md) no(no *evidence.Node, doPod bool) {
	if doPod {
		m.f("## Nó do pod: %s\n\n", no.Name)
	} else {
		m.f("## Nó %s\n\n", no.Name)
	}
	if no.Unschedulable {
		m.f("- Unschedulable: true (cordon)\n")
	}
	if len(no.Taints) > 0 {
		m.f("- Taints: %s\n", strings.Join(no.Taints, ", "))
	}
	if no.Unschedulable || len(no.Taints) > 0 {
		m.f("\n")
	}
	if i := no.Info; i != nil {
		m.f("- Kubelet %s, runtime %s, kernel %s, %s (%s)\n\n", i.Kubelet, i.Runtime, i.Kernel, i.OS, i.Architecture)
	}
	m.condicoes("Condições do nó", no.Conditions)
	if len(no.Allocation) > 0 {
		m.f("### Alocação (soma dos pods não terminados contra allocatable)\n\n")
		m.f("| Recurso | Allocatable | Requests | %% | Limits | %% |\n|---|---|---|---|---|---|\n")
		for _, a := range no.Allocation {
			lim, pctLim := "-", "-"
			if a.Limits != "" {
				lim, pctLim = legivel(a.Resource, a.Limits), fmt.Sprintf("%.1f%%", a.PctLimits)
			}
			m.f("| %s | %s | %s | %.1f%% | %s | %s |\n", a.Resource, legivel(a.Resource, a.Allocatable), legivel(a.Resource, a.Requests), a.PctRequests, lim, pctLim)
		}
		m.f("\n")
	}
	if no.Metrics != nil {
		m.f("- Uso atual (metrics-server, %s): %s\n\n", m.hora(&no.Metrics.Timestamp), mapa(no.Metrics.Usage))
	}
	if len(no.Pods) > 0 {
		m.f("### Pods do nó (por restarts)\n\n")
		if no.PodSelection != "" {
			m.f("Listados: %s. Omitidos: %d.\n\n", no.PodSelection, no.PodsOmitted)
		}
		m.f("| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |\n|---|---|---|---|---|---|\n")
		for _, pd := range no.Pods {
			m.f("| %s/%s | %s | %s | %d | %s | %s |\n", pd.Namespace, pd.Name, pd.Phase, pd.Ready, pd.Restarts,
				vazio(pd.LastReason, "-"), legivel("memory", vazio(pd.MemoryRequest, "0")))
		}
		m.f("\n")
	}
}

type fato struct {
	t      time.Time
	origem string
	texto  string
}

func (m *md) linhaDoTempo(p *evidence.Package) {
	var fatos []fato
	add := func(t *time.Time, origem, texto string) {
		if t != nil && !t.IsZero() {
			fatos = append(fatos, fato{*t, origem, texto})
		}
	}
	if p.Pod != nil {
		add(&p.Pod.CreatedAt, "Pod/"+p.Pod.Name, "pod criado")
		for _, c := range p.Pod.Containers {
			o := "container/" + c.Name
			if t := c.LastTermination; t != nil {
				add(t.StartedAt, o, "execução anterior iniciou")
				add(t.FinishedAt, o, "execução anterior terminou: "+m.termino(t))
			}
			add(c.State.StartedAt, o, "execução atual iniciou")
			if t := c.State.Termination; t != nil {
				add(t.FinishedAt, o, "terminou: "+m.termino(t))
			}
		}
	}
	if d := p.Deployment; d != nil {
		for _, rs := range d.ReplicaSets {
			add(&rs.CreatedAt, "ReplicaSet/"+rs.Name, fmt.Sprintf("ReplicaSet criado (revisão %s: %s)", vazio(rs.Revision, "-"), strings.Join(rs.Images, ", ")))
		}
		for _, cnd := range d.Conditions {
			add(cnd.LastTransition, "Deployment/"+d.Name, fmt.Sprintf("condição %s=%s (%s)", cnd.Type, cnd.Status, vazio(cnd.Reason, "sem reason")))
		}
	}
	for _, e := range p.Events {
		texto := fmt.Sprintf("[%s] %s: %s", e.Type, e.Reason, e.Message)
		if e.Count > 1 {
			texto += fmt.Sprintf(" (%dx, primeiro em %s)", e.Count, m.hora(e.FirstSeen))
		}
		q := e.At()
		add(&q, e.Object, texto)
	}
	sort.SliceStable(fatos, func(i, j int) bool { return fatos[i].t.Before(fatos[j].t) })

	m.f("## Linha do tempo\n\n")
	if len(fatos) == 0 {
		m.f("Nenhum fato com horário coletado.\n\n")
		return
	}
	m.f("| Horário | Origem | Fato |\n|---|---|---|\n")
	for _, ft := range fatos {
		m.f("| %s | %s | %s |\n", m.hora(&ft.t), celula(ft.origem), celula(ft.texto))
	}
	m.f("\n")
}

func (m *md) logs(logs []evidence.Log) {
	if len(logs) == 0 {
		return
	}
	m.f("## Logs\n\nAs linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.\n\n")
	for _, l := range logs {
		tipo := "execução atual"
		if l.Previous {
			tipo = "execução anterior (previous)"
		}
		if l.SameAsPrevious {
			m.f("### %s, %s\n\nMesmo conteúdo da execução anterior, ignorando horários. Completo em `%s` (%d bytes).\n\n", l.Container, tipo, l.File, l.Bytes)
			continue
		}
		m.f("### %s, %s\n\n%d linhas no total; abaixo as últimas %d distintas (repetidas condensadas). Completo em `%s` (%d bytes).\n\n",
			l.Container, tipo, l.Lines, len(l.Excerpt), l.File, l.Bytes)
		bloco := func(linhas []string) {
			m.f("````\n")
			for _, linha := range linhas {
				m.f("%s\n", strings.ReplaceAll(linha, "````", "` ` ` `"))
			}
			m.f("````\n\n")
		}
		if len(l.ErrorLines) > 0 {
			m.f("Linhas de erro antes desse trecho:\n\n")
			bloco(l.ErrorLines)
		}
		bloco(l.Excerpt)
	}
}

func (m *md) lacunas(ls []evidence.Item) {
	m.f("## Lacunas da coleta\n\n")
	if len(ls) == 0 {
		m.f("Nenhuma.\n")
		return
	}
	for _, l := range ls {
		m.f("- %s\n", l.Text)
	}
}

func (m *md) notas(ns []evidence.Item) {
	if len(ns) == 0 {
		return
	}
	m.f("\n## Notas\n\n")
	for _, n := range ns {
		m.f("- %s\n", n.Text)
	}
}

// legivel converte memória e disco para Gi/Mi; CPU e pods ficam como estão.
func legivel(recurso, valor string) string {
	if recurso != "memory" && recurso != "ephemeral-storage" {
		return valor
	}
	q, err := resource.ParseQuantity(valor)
	if err != nil {
		return valor
	}
	b := q.AsApproximateFloat64()
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1f Gi", b/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0f Mi", b/(1<<20))
	case b == 0:
		return "0"
	}
	return valor
}

func celula(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\r", "")
	return strings.ReplaceAll(s, "\n", " ")
}

func vazio(s, padrao string) string {
	if s == "" {
		return padrao
	}
	return s
}

func mapa(m map[string]string) string {
	if len(m) == 0 {
		return "-"
	}
	var partes []string
	for _, k := range chaves(m) {
		partes = append(partes, k+"="+m[k])
	}
	return strings.Join(partes, ", ")
}

func chaves[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}
