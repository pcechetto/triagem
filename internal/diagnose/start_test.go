package diagnose

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

const (
	runc      = "failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: "
	noProgram = runc + `error during container init: exec: "/app/server": stat /app/server: no such file or directory`
	crun      = "failed to create containerd task: failed to create shim task: OCI runtime create failed: "
	kubelet   = "/var/lib/kubelet/pods/5d0f8a52-0000-4000-8000-000000000000"
)

// notStarted is a container in back-off whose last start failed with the message.
func notStarted(message string) *evidence.Package {
	return pod(evidence.Container{Name: "app", RestartCount: 4, State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"},
		LastTermination: &evidence.Termination{Reason: "StartError", ExitCode: 128, Message: message}})
}

func TestContainerNotStartingCauses(t *testing.T) {
	const (
		cites    = "/pod/containers/0/state/reason /pod/containers/0/lastTermination/reason /pod/containers/0/lastTermination/exitCode /pod/containers/0/lastTermination/message /pod/containers/0/restartCount"
		describe = "`kubectl -n lab describe pod x`"
	)
	for _, c := range []struct {
		name, message, text string
		next                []string // a part of each step
	}{
		{"path that is not there", noProgram, `the program "/app/server" is not in the container`, []string{describe, "sh -c"}},
		{"not in the PATH", runc + `error during container init: exec: "server": executable file not found in $PATH`, `there is no executable file named "server" in the PATH of the container: it may be missing, be in another directory or have no execute permission`, []string{describe, "sh -c", "chmod +x"}},
		{"not executable", runc + `error during container init: exec: "/scripts/run.sh": permission denied`, `"/scripts/run.sh" cannot be executed`, []string{describe, "chmod +x"}},
		{"directory", runc + `error during container init: exec: "/app": is a directory`, `"/app" cannot be executed`, []string{describe, "chmod +x"}},
		{"file of a volume over a directory", runc + `error during container init: error mounting "` + kubelet + `/volume-subpaths/ca/app/0" to rootfs at "/etc/passwd": mount src=` + kubelet + `/volume-subpaths/ca/app/0, dst=/etc/passwd, dstFd=/proc/thread-self/fd/14, flags=MS_RDONLY|MS_BIND|MS_REC: not a directory`,
			"volume ca cannot be mounted at /etc/passwd: one of the two is a file and the other a directory", []string{"get pod x -o jsonpath='{.spec.containers[?(@.name==\"app\")].volumeMounts}'`", "subPath"}},
		{"volume over a file", runc + `error during container init: error mounting "` + kubelet + `/volumes/kubernetes.io~configmap/conf" to rootfs at "/etc/app.conf": mount src=x, dst=/etc/app.conf, flags=MS_BIND|MS_REC: not a directory: Are you trying to mount a directory onto a file (or vice-versa)?`,
			"a volume cannot be mounted at /etc/app.conf: one of the two is a file and the other a directory", []string{"volumeMounts", "subPath"}},
		{"another mount error", runc + `error during container init: error mounting "proc" to rootfs at "/proc": operation not permitted`,
			`error mounting "proc" to rootfs at "/proc": operation not permitted`, []string{describe}},
		// The directory of workingDir is not a program.
		{"working directory", runc + `error during container init: chdir to cwd ("/srv") set in config.json failed: no such file or directory`,
			`app does not start: chdir to cwd ("/srv") set in config.json failed: no such file or directory`, []string{describe}},
		// Not a file against a directory: a file is in the middle of the path.
		{"mount below a file", runc + `error during container init: error mounting "` + kubelet + `/volumes/kubernetes.io~configmap/conf" to rootfs at "/etc/passwd/x": create mountpoint for /etc/passwd/x mount: make mountpoint "/etc/passwd/x": mkdirat /etc/passwd/x: not a directory`,
			`mkdirat /etc/passwd/x: not a directory`, []string{describe}},
		{"crun, path that is not there", crun + "executable file `/app/server` not found: No such file or directory", `the program "/app/server" is not in the container`, []string{describe, "sh -c"}},
		{"old crun, path that is not there", crun + "executable file `/app/server` not found in $PATH: No such file or directory", `the program "/app/server" is not in the container`, []string{describe, "sh -c"}},
		{"crun, not in the PATH", crun + "executable file `server` not found in $PATH: No such file or directory", `there is no executable file named "server" in the PATH`, []string{describe, "sh -c", "chmod +x"}},
		{"crun, not executable", crun + "the path `/scripts/run.sh` exists but it is not executable: Operation not permitted", `"/scripts/run.sh" cannot be executed`, []string{describe, "chmod +x"}},
		{"crun, directory", crun + "the path `/etc` is not a regular file: Operation not permitted", `"/etc" cannot be executed`, []string{describe, "chmod +x"}},
		{"crun, file of a volume over a directory", crun + "mount `" + kubelet + "/volume-subpaths/ca/app/0` to `etc/passwd`: Not a directory",
			"volume ca cannot be mounted at /etc/passwd: one of the two is a file and the other a directory", []string{"volumeMounts", "subPath"}},
		// The cause is at the end.
		{"long message", "OCI runtime create failed: " + strings.Repeat("a", 300) + ` caused: exec: "servr": executable file not found in $PATH: unknown`,
			`app does not start: …` + strings.Repeat("a", 133) + ` caused: exec: "servr": executable file not found in $PATH: unknown`, []string{describe}},
		{"another runtime", "something new", "app does not start: something new", []string{describe}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := only(t, notStarted(c.message), evidence.FindingContainerNotStarting)
			if f.Container != "app" || !strings.HasPrefix(f.Text, "container app does not start: ") || !strings.Contains(f.Text, c.text) {
				t.Errorf("%s\nwant %s", f.Text, c.text)
			}
			if got := paths(f); got != cites {
				t.Errorf("evidence %s\nwant     %s", got, cites)
			}
			if !slices.EqualFunc(f.NextSteps, c.next, strings.Contains) {
				t.Errorf("next steps %q\nwant       %q", f.NextSteps, c.next)
			}
			if pt := Run(notStarted(c.message), i18n.New(i18n.Portuguese)); pt[0].Text == f.Text {
				t.Errorf("not translated: %s", f.Text)
			}
		})
	}
}

func TestContainerNotStartingStates(t *testing.T) {
	failed := func() *evidence.Termination {
		return &evidence.Termination{Reason: "StartError", ExitCode: 128, Message: noProgram}
	}
	runError := evidence.State{Type: "waiting", Reason: "RunContainerError", Message: noProgram}
	const c0 = "/pod/containers/0/"
	for _, c := range []struct {
		name  string
		c     evidence.Container
		phase string
		cites string
	}{
		{"first try", evidence.Container{State: runError}, "Pending", c0 + "state/reason " + c0 + "state/message " + c0 + "restartCount"},
		{"after a run that crashed", evidence.Container{State: runError, RestartCount: 1, LastTermination: ran(time.Second, 1)}, "Running",
			c0 + "state/reason " + c0 + "state/message " + c0 + "restartCount"},
		{"RunContainerError", evidence.Container{State: runError, RestartCount: 2, LastTermination: failed()}, "Running",
			c0 + "state/reason " + c0 + "lastTermination/reason " + c0 + "lastTermination/exitCode " + c0 + "lastTermination/message " + c0 + "restartCount"},
		{"just ended again", evidence.Container{State: evidence.State{Type: "terminated", Reason: "StartError", Termination: failed()}, RestartCount: 2, LastTermination: failed()}, "Running",
			c0 + "state/termination/reason " + c0 + "state/termination/exitCode " + c0 + "state/termination/message " + c0 + "restartCount"},
		{"pod that is not restarted", evidence.Container{State: evidence.State{Type: "terminated", Reason: "StartError", Termination: failed()}}, "Failed",
			c0 + "state/termination/reason " + c0 + "state/termination/exitCode " + c0 + "state/termination/message " + c0 + "restartCount"},
		{"init container", evidence.Container{Init: true, State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}, RestartCount: 2, LastTermination: failed()}, "Pending",
			c0 + "state/reason " + c0 + "lastTermination/reason " + c0 + "lastTermination/exitCode " + c0 + "lastTermination/message " + c0 + "restartCount"},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.c.Name = "app"
			p := pod(c.c)
			p.Pod.Phase = c.phase
			p.Pod.Owners = []evidence.Owner{{Kind: "Deployment", Name: "web"}}
			f := only(t, p, evidence.FindingContainerNotStarting)
			if !strings.Contains(f.Text, `"/app/server"`) || paths(f) != c.cites || !hasStep(f, "rollout history deployment/web") {
				t.Errorf("%s\nevidence %s\nwant     %s\n%q", f.Text, paths(f), c.cites, f.NextSteps)
			}
		})
	}
}

func TestContainerNotStartingSteps(t *testing.T) {
	p := notStarted(runc + `error mounting "` + kubelet + `/volume-subpaths/ca/app/0" to rootfs at "/etc/x": mount src=a, dst=/etc/x, flags=MS_BIND: not a directory`)
	p.Pod.Containers[0].Init = true
	if f := only(t, p, evidence.FindingContainerNotStarting); !hasStep(f, "{.spec.initContainers[?") {
		t.Errorf("steps of an init container: %q", f.NextSteps)
	}
}

func TestContainerNotStartingAmongOthers(t *testing.T) {
	failed := &evidence.Termination{Reason: "StartError", ExitCode: 128, Message: noProgram}
	for name, c := range map[string]struct {
		c    evidence.Container
		want []string
	}{
		"runs now":                {evidence.Container{State: evidence.State{Type: "running"}, RestartCount: 1, LastTermination: failed}, []string{}},
		"waits for the image now": {evidence.Container{State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff"}, Image: "a:1", LastTermination: failed}, []string{"ImagePullFailing/app"}},
		"started and ended":       {evidence.Container{State: evidence.State{Type: "terminated", Reason: "Error", Termination: ran(time.Second, 1)}, RestartCount: 1, LastTermination: failed}, []string{}},
		"killed for memory, and now it does not start": {evidence.Container{State: evidence.State{Type: "waiting", Reason: "RunContainerError", Message: noProgram}, RestartCount: 1,
			LastTermination: &evidence.Termination{Reason: "OOMKilled", ExitCode: 137}}, []string{"MemoryLimitExceeded/app", "ContainerNotStarting/app"}},
		"exits with 128": {evidence.Container{State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}, RestartCount: 1, LastTermination: ran(time.Second, 128)}, []string{"ContainerCrashing/app"}},
	} {
		c.c.Name = "app"
		if got := codes(Run(pod(c.c), en)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

// CRI-O fails before the container exists: it never ran, and the message, collected with
// CRI-O 1.36, has the one of crun as it is, and the one of runc in a line of its log.
func TestContainerNotStartingOnCRIO(t *testing.T) {
	const byRunc = `container create failed: time="2026-12-24T18:38:03Z" level=error msg="runc create failed: unable to start container process: error during container init: `
	for _, c := range []struct{ message, text string }{
		{"container create failed: executable file `/app/server` not found: No such file or directory\n", `the program "/app/server" is not in the container`},
		{"container create failed: executable file `server` not found in $PATH: No such file or directory\n", `no executable file named "server" in the PATH`},
		{"container create failed: the path `/scripts/run.sh` exists but it is not executable: Operation not permitted\n", `"/scripts/run.sh" cannot be executed`},
		{"container create failed: mount `" + kubelet + "/volume-subpaths/ca/app/0` to `etc/passwd`: Not a directory\n", "volume ca cannot be mounted at /etc/passwd"},
		{byRunc + `exec: \"/app/server\": stat /app/server: no such file or directory"` + "\n", `the program "/app/server" is not in the container`},
		{byRunc + `exec: \"server\": executable file not found in $PATH"` + "\n", `no executable file named "server" in the PATH`},
		{byRunc + `error mounting \"` + kubelet + `/volume-subpaths/ca/app/0\" to rootfs at \"/etc/passwd\": mount src=\"x\", dst=\"/etc/passwd\": not a directory"` + "\n", "volume ca cannot be mounted at /etc/passwd"},
		{"container create failed: something new\n", "app does not start: something new"},
	} {
		waits := evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "CreateContainerError", Message: c.message}}
		f := only(t, pod(waits), evidence.FindingContainerNotStarting)
		if !strings.Contains(f.Text, c.text) || paths(f) != "/pod/containers/0/state/reason /pod/containers/0/state/message /pod/containers/0/restartCount" {
			t.Errorf("%s\nwant %s\n%s", f.Text, c.text, paths(f))
		}
	}
	// Another cause, before the runtime: not about the program or a mount.
	waits := evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "CreateContainerError", Message: "context deadline exceeded"}}
	if fs := Run(pod(waits), en); len(fs) != 0 {
		t.Errorf("another cause: %+v", fs)
	}
}
