package report

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// The same key fact of many pods comes once in the texts, with the range of what differs.
// Another exit code, container or message stays apart, and evidence.json keeps them all.
func TestSameKeyFactOfManyPods(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.English, i18n.Portuguese} {
		msg := i18n.New(lang)
		at := func(sec int) *time.Time {
			v := time.Date(2026, 12, 14, 15, 0, sec, 0, time.UTC)
			return &v
		}
		// The texts, as the collection writes them.
		exit := func(pod, container string, code, restarts, sec int) evidence.Fact {
			return evidence.Fact{Code: evidence.FactContainerAbnormalTermination, Category: "container", Object: "Pod/" + pod, Container: container, Reason: "Error", At: at(sec),
				Text: msg.Tf("pod %s: %s", pod, msg.Tf("container %s: last termination %s, exit %d; %d restart(s)", container, "Error", code, restarts))}
		}
		waiting := func(pod string) evidence.Fact {
			return evidence.Fact{Code: evidence.FactContainerWaiting, Category: "container", Object: "Pod/" + pod, Container: "app", Reason: "CrashLoopBackOff",
				Text: msg.Tf("pod %s: %s", pod, msg.Tf("container %s in waiting: %s", "app", "CrashLoopBackOff"))}
		}
		event := func(object string, n, sec int, message string) evidence.Fact {
			return evidence.Fact{Code: evidence.FactWarningEvent, Category: "event", Object: object, Reason: "Unhealthy", At: at(sec),
				Text: msg.Tf("%s: %s %dx; last message: %s", object, "Unhealthy", n, message)}
		}
		p := evidence.NewPackage("deploy", "lab/web", time.Now())
		p.Language = string(lang)
		p.Deployment = &evidence.Deployment{Namespace: "lab", Name: "web"}
		p.KeyFacts = []evidence.Fact{
			{Code: evidence.FactDeploymentReplicasNotReady, Object: "Deployment/web", Text: "0 of 4"},
			exit("a", "app", 1, 5, 20), waiting("a"), event("Pod/a", 6, 9, "HTTP 503; 2x; 3 restart(s)"),
			exit("b", "app", 1, 4, 30), waiting("b"), event("Pod/b", 12, 9, "HTTP 503; 2x; 3 restart(s)"),
			exit("c", "app", 1, 5, 10), exit("c", "proxy", 1, 5, 10), event("Pod/c", 6, 9, "timeout"),
			exit("d", "app", 2, 5, 10), event("Pod/a", 6, 9, "HTTP 503; 2x; 3 restart(s)"),
			event("ReplicaSet/web-1", 3, 9, "quota"),
		}
		before := slices.Clone(p.KeyFacts)

		one := func(f evidence.Fact) string { return "2026-12-14 15:00:" + f.At.Format("05") + ": " + f.Text }
		to := map[i18n.Lang]string{i18n.English: " to ", i18n.Portuguese: " a "}[lang]
		last := map[i18n.Lang]string{i18n.English: "last termination", i18n.Portuguese: "último término"}[lang]
		want := []string{
			"0 of 4",
			"2026-12-14 15:00:10" + to + "2026-12-14 15:00:30: pods a, b, c: container app: " + last + " Error, exit 1; 4" + to + "5 restart(s)",
			msg.Tf("pods %s: %s", "a, b", msg.Tf("container %s in waiting: %s", "app", "CrashLoopBackOff")),
			"2026-12-14 15:00:09: pods a, b: " + strings.TrimPrefix(strings.Replace(event("Pod/a", 6, 9, "HTTP 503; 2x; 3 restart(s)").Text, "6x", "6"+to+"12x", 1), "Pod/a: "),
			one(p.KeyFacts[8]), one(p.KeyFacts[9]), one(p.KeyFacts[10]), one(p.KeyFacts[12]),
		}

		_, got, _ := strings.Cut(Terminal(p, time.UTC), msg.T("Key facts")+":\n")
		if got != "- "+strings.Join(want, "\n- ")+"\n" {
			t.Errorf("%s: terminal:\n%s\nwant\n%s", lang, got, strings.Join(want, "\n"))
		}
		if summary := string(Markdown(p, time.UTC)); !strings.Contains(summary, msg.T("Key facts")+"\n\n- "+strings.Join(want, "\n- ")+"\n\n") {
			t.Errorf("%s: summary.md:\n%s", lang, summary)
		}
		if !slices.Equal(p.KeyFacts, before) {
			t.Errorf("%s: the package changed: %+v", lang, p.KeyFacts)
		}
	}
}
