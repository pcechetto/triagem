package diagnose

import (
	"strings"
	"testing"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

const badInterpreter = "2026-12-24T15:22:30.956402268Z exec /scripts/run.sh: no such file or directory\n"

// crun under CRI-O, and under containerd.
const (
	crunText = "2026-12-24T18:37:59.413245614Z exec container process (missing dynamic library?) `/scripts/run.sh`: No such file or directory\n"
	crunJSON = "2026-12-24T18:38:04.163535347Z   \"msg\": \"exec container process (missing dynamic library?) `/scripts/run.sh`: No such file or directory\",\n" +
		"2026-12-24T18:38:04.163538055Z   \"level\": \"error\",\n2026-12-24T18:38:04.163540723Z }\n"
)

// The program is there and what runs it is not: the runtime starts the container, and the
// only sign is the line that it writes in the log.
func TestInterpreterThatIsNotThere(t *testing.T) {
	const cause = ": /scripts/run.sh is in the container, but what runs it is not"
	for _, c := range []struct {
		name, log string
		code      int32
		want      bool
	}{
		{"script", badInterpreter, 255, true},
		{"another code", badInterpreter, 1, false},
		{"crun and CRI-O", crunText, 1, true},
		{"crun and containerd", crunJSON, 1, true},
		{"the app wrote more", badInterpreter + "2026-12-24T15:22:31Z bye\n", 255, false},
		{"a line of the app", "2026-12-24T15:22:30Z cannot exec /scripts/run.sh: no such file or directory\n", 255, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, file := range []string{"logs/app.log", "logs/app.previous.log"} {
				loop := pod(evidence.Container{Name: "app", RestartCount: 4, State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"},
					LastTermination: &evidence.Termination{Reason: "Error", ExitCode: c.code}})
				loop.AddFile(file, []byte(c.log))
				check(t, loop, evidence.FindingContainerCrashing, file, cause, c.want)
			}
			once := pod(evidence.Container{Name: "app", State: evidence.State{Type: "terminated", Termination: &evidence.Termination{Reason: "Error", ExitCode: c.code}}})
			once.Pod.Phase = "Failed"
			once.AddFile("logs/app.log", []byte(c.log))
			check(t, once, evidence.FindingContainerExitedWithError, "logs/app.log", cause, c.want)
		})
	}
}

func check(t *testing.T, p *evidence.Package, code, file, cause string, want bool) {
	t.Helper()
	f := only(t, p, code)
	cited := false
	for _, e := range f.Evidence {
		cited = cited || e.File == "raw/"+file && e.Path == "L1" && strings.Contains(e.Value, "exec ")
	}
	if strings.Contains(f.Text, cause) != want || want && !cited || hasStep(f, "#!") || hasStep(f, "CRLF") != want || hasStep(f, "glibc") != want {
		t.Errorf("%s: %s\n%+v\n%q", code, f.Text, f.Evidence, f.NextSteps)
	}
	if pt := Run(p, i18n.New(i18n.Portuguese)); want && !strings.Contains(pt[0].Text, "/scripts/run.sh está no container, mas falta o que o executa") {
		t.Errorf("translation: %s", pt[0].Text)
	}
}
