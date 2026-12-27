package collect

import (
	"sort"
	"strings"
	"time"

	"github.com/pcechetto/triagem/internal/diagnose"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// keyFacts selects, from what is already in the package, what a reader looks
// for first: abnormal terminations, stuck containers, bad conditions, incomplete
// rollouts, aggregated Warning events and logs with error lines.
// It is selection, not interpretation: each fact points to data in the package.
func keyFacts(p *evidence.Package, msg i18n.Printer) []evidence.Fact {
	facts := []evidence.Fact{}
	// add takes the fact with code, category and structured fields, plus the already translated text.
	add := func(f evidence.Fact, text string) {
		f.Text = text
		facts = append(facts, f)
	}
	noReason := msg.T("no reason")

	if pod := p.Pod; pod != nil {
		obj := "Pod/" + pod.Name
		if pod.NodeName == "" {
			add(evidence.Fact{Code: evidence.FactPodUnscheduled, Category: "pod", Object: obj},
				msg.Tf("pod without an assigned node (phase %s)", pod.Phase))
		}
		if pod.Reason != "" {
			add(evidence.Fact{Code: evidence.FactPodStatusReason, Category: "pod", Object: obj, Reason: pod.Reason},
				msg.Tf("pod in phase %s with reason %s: %s", pod.Phase, pod.Reason, orDefault(clipMiddle(pod.Message, 200), "-")))
		}
		for _, cl := range pod.Claims {
			switch {
			case cl.Missing:
				add(evidence.Fact{Code: evidence.FactClaimNotBound, Category: "volume", Object: "PersistentVolumeClaim/" + cl.Name},
					msg.Tf("PersistentVolumeClaim %s (volume %s) does not exist", cl.Name, cl.Volume))
			case cl.Phase != "" && cl.Phase != "Bound":
				add(evidence.Fact{Code: evidence.FactClaimNotBound, Category: "volume", Object: "PersistentVolumeClaim/" + cl.Name, Reason: cl.Phase},
					msg.Tf("PersistentVolumeClaim %s (volume %s) in phase %s", cl.Name, cl.Volume, cl.Phase))
			}
		}
		for _, c := range pod.Containers {
			if t := c.LastTermination; t != nil && (t.ExitCode != 0 || t.Reason != "Completed") {
				add(evidence.Fact{Code: evidence.FactContainerAbnormalTermination, Category: "container", Object: obj,
					Container: c.Name, Reason: t.Reason, At: t.FinishedAt},
					msg.Tf("container %s: last termination %s, exit %d; %d restart(s)",
						c.Name, orDefault(t.Reason, noReason), t.ExitCode, c.RestartCount))
			}
			if c.State.Type == "waiting" && c.State.Reason != "" && c.State.Reason != "ContainerCreating" && c.State.Reason != "PodInitializing" {
				text := msg.Tf("container %s in waiting: %s", c.Name, c.State.Reason)
				// The cause may be only here, as the events expire. The message of
				// CrashLoopBackOff only repeats the wait.
				if c.State.Message != "" && c.State.Reason != "CrashLoopBackOff" {
					text += ": " + clipMiddle(c.State.Message, 200)
				}
				add(evidence.Fact{Code: evidence.FactContainerWaiting, Category: "container", Object: obj,
					Container: c.Name, Reason: c.State.Reason}, text)
			}
			if t := c.State.Termination; t != nil && t.ExitCode != 0 {
				add(evidence.Fact{Code: evidence.FactContainerTerminated, Category: "container", Object: obj,
					Container: c.Name, Reason: t.Reason, At: t.FinishedAt},
					msg.Tf("container %s terminated: %s, exit %d", c.Name, orDefault(t.Reason, noReason), t.ExitCode))
			}
		}
		// The container shows as healthy, so no other fact tells it.
		names, causes := diagnose.LivenessNotRun(p, msg)
		for i, name := range names {
			add(evidence.Fact{Code: evidence.FactLivenessProbeNotRun, Category: "container", Object: obj, Container: name},
				msg.Tf("container %s: its liveness probe does not run: %s; the kubelet ignores that, and does not restart the container if the app hangs", name, causes[i]))
		}
		for _, cnd := range pod.Conditions {
			if cnd.Status == "False" {
				add(evidence.Fact{Code: evidence.FactPodConditionFalse, Category: "pod", Object: obj,
					Condition: cnd.Type, Reason: cnd.Reason, At: cnd.LastTransition},
					msg.Tf("condition %s=False (%s)", cnd.Type, orDefault(cnd.Reason, noReason)))
			}
		}
	}

	if d := p.Deployment; d != nil {
		obj := "Deployment/" + d.Name
		if d.Ready < d.Desired {
			add(evidence.Fact{Code: evidence.FactDeploymentReplicasNotReady, Category: "deployment", Object: obj},
				msg.Tf("deployment with %d of %d replicas ready", d.Ready, d.Desired))
		}
		for _, cnd := range d.Conditions {
			if cnd.Status == "False" {
				add(evidence.Fact{Code: evidence.FactDeploymentConditionFalse, Category: "deployment", Object: obj,
					Condition: cnd.Type, Reason: cnd.Reason, At: cnd.LastTransition},
					msg.Tf("condition %s=False (%s)", cnd.Type, orDefault(cnd.Reason, noReason)))
			}
		}
		for _, rs := range d.ReplicaSets {
			if rs.Current {
				add(evidence.Fact{Code: evidence.FactDeploymentCurrentRevision, Category: "deployment",
					Object: "ReplicaSet/" + rs.Name, At: &rs.CreatedAt},
					msg.Tf("current revision %s created (%s)", orDefault(rs.Revision, "-"), strings.Join(rs.Images, ", ")))
			}
		}
	}

	if n := p.Node; n != nil {
		obj := "Node/" + n.Name
		for _, cnd := range n.Conditions {
			// Besides Ready, agents add conditions that are good when True, such as the
			// NetworkingReady of EKS. The others, such as DiskPressure, are bad when True.
			if good := strings.HasSuffix(cnd.Type, "Ready"); good == (cnd.Status != "True") {
				add(evidence.Fact{Code: evidence.FactNodeConditionAbnormal, Category: "node", Object: obj,
					Condition: cnd.Type, Reason: cnd.Reason, At: cnd.LastTransition},
					msg.Tf("node %s: condition %s=%s (%s)", n.Name, cnd.Type, cnd.Status, orDefault(cnd.Reason, noReason)))
			}
		}
		if n.Unschedulable {
			add(evidence.Fact{Code: evidence.FactNodeUnschedulable, Category: "node", Object: obj},
				msg.Tf("node %s marked unschedulable (cordon)", n.Name))
		}
	}

	// Warning events aggregated by object and reason.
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
		var at *time.Time
		if !g.last.IsZero() {
			at = &g.last
		}
		add(evidence.Fact{Code: evidence.FactWarningEvent, Category: "event", Object: g.object, Reason: g.reason, At: at},
			msg.Tf("%s: %s %dx; last message: %s", g.object, g.reason, g.n, clipMiddle(g.msg, 200)))
	}

	logObj := ""
	if p.Pod != nil {
		logObj = "Pod/" + p.Pod.Name
	}
	for _, l := range p.Logs {
		if len(l.ErrorLines) > 0 {
			text := msg.Tf("current log of container %s: %d distinct error line(s) before the final excerpt", l.Container, len(l.ErrorLines))
			if l.Previous {
				text = msg.Tf("previous log of container %s: %d distinct error line(s) before the final excerpt", l.Container, len(l.ErrorLines))
			}
			add(evidence.Fact{Code: evidence.FactLogErrorLines, Category: "log", Object: logObj, Container: l.Container}, text)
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

// clipMiddle shortens a message to about n runes by cutting the middle: the
// start says what failed and the end usually says why, as in "failed to
// create containerd task: … exec: "/app/server": no such file or directory".
func clipMiddle(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	head := n * 2 / 5
	return string(r[:head]) + " … " + string(r[len(r)-(n-head):])
}
