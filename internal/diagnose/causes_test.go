package diagnose

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pcechetto/triagem/internal/evidence"
)

// The cases of this file come from a sweep of the rules, on 2026-12-24: each one led to a
// cause that was not the one of the pod, or hid the one that the package had.

// wants are the parts that a text must have, and the ones that it must not have, after a "!".
func wants(t *testing.T, name, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if not, found := strings.CutPrefix(part, "!"); found == strings.Contains(text, not) {
			t.Errorf("%s: %q in the text is wrong: %s", name, part, text)
		}
	}
}

// citations resolves every citation of the hypotheses in the package.
func citations(t *testing.T, name string, p *evidence.Package, fs []evidence.Finding) {
	t.Helper()
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for _, f := range fs {
		for _, c := range f.Evidence {
			if got := cited(t, p, doc, c); got != c.Value {
				t.Errorf("%s: %s %s is %q, and not %q", name, c.File, c.Path, got, c.Value)
			}
		}
	}
}

// loop is a container in CrashLoopBackOff, with the log of its last run.
func loop(code int32, reason, log string) *evidence.Package {
	t := ran(5*time.Second, code)
	t.Reason = reason
	p := pod(evidence.Container{Name: "app", RestartCount: 4, State: evidence.State{Type: "waiting", Reason: "CrashLoopBackOff"}, LastTermination: t})
	p.Pod.Phase = "Running"
	if log != "" {
		p.AddFile("logs/app.previous.log", []byte(log))
	}
	return p
}

func TestCrashWords(t *testing.T) {
	long := "sh: psqlx: not found\n" + strings.Repeat("cleaning up\n", 30)
	for name, tt := range map[string]struct {
		p    *evidence.Package
		want []string
	}{
		"no line of error, but a last line": {loop(1, "Error", "starting\nDB_URL is required\n"),
			[]string{"none of the collected lines of its log was recognized as an error, and the last one is: DB_URL is required"}},
		"no log at all": {loop(1, "Error", ""), []string{"the package has no log line from it", "!last one is"}},
		"127, and the shell says what": {loop(127, "Error", "start\n/run.sh: line 2: psqlx: command not found\nbye\n"),
			[]string{": a command that it ran was not found; its log says: /run.sh: line 2: psqlx: command not found"}},
		"127 of an app": {loop(127, "Error", "error: license expired\nbye\n"),
			[]string{"code 127 usually means that a command that it ran was not found; the last error line of its log is: error: license expired"}},
		"127, with the line of the shell far from the end": {loop(127, "Error", long), []string{"code 127 usually means", "the last line of its log is: cleaning up"}},
		"127 without a log": {loop(127, "Error", ""), []string{"code 127 usually means", "!its log"}},
		"127 of a library": {loop(127, "Error", "app: error while loading shared libraries: libpq.so.5: cannot open shared object file: No such file or directory\n"),
			[]string{"a library of a program that it ran is missing", "!a command that it ran was not found"}},
		"126, and the shell says what": {loop(126, "Error", "sh: /app/run.sh: Permission denied\n"), []string{": a command that it ran is not executable; its log says: sh: /app/run.sh: Permission denied"}},
		"126 of an app":                {loop(126, "Error", "bye\n"), []string{"code 126 usually means", "the last line of its log is: bye"}},
		"127 of the runtime":           {loop(127, "ContainerCannotRun", ""), []string{": its command was not found in the image"}},
		"another architecture":         {loop(1, "Error", "exec /app: exec format error\n"), []string{"usually means a program built for another architecture"}},
		"the status was lost":          {loop(255, "Unknown", "error: x\n"), []string{"how its last run ended is not known", "code 255 only fills the field", "it does not tell why the earlier restarts happened", "!does not point to the app", "!exits on its own"}},
	} {
		f := only(t, tt.p, evidence.FindingContainerCrashing)
		wants(t, name, f.Text, tt.want...)
		citations(t, name, tt.p, []evidence.Finding{f})
	}
	// The event of the node confirms the reboot.
	p := loop(255, "Unknown", "")
	p.Events = []evidence.Event{{Object: "Node/n1", Type: "Warning", Reason: "Rebooted", Message: "Node n1 has been rebooted, boot id: x"}}
	f := only(t, p, evidence.FindingContainerCrashing)
	wants(t, "reboot", f.Text, "node n1 has an event of a reboot")
	if !hasCitation(f, evidence.EvidenceFile, "Node n1 has been rebooted, boot id: x") {
		t.Errorf("without the event: %+v", f.Evidence)
	}
}

// An app that ended a few times while its database started is not in a loop for the next hour.
func TestContainerThatRecovered(t *testing.T) {
	for name, tt := range map[string]struct {
		code int32
		up   time.Duration
		took time.Duration
		over bool
	}{
		"for 10 minutes":                       {1, 10 * time.Minute, 5 * time.Second, true},
		"code 0":                               {0, 10 * time.Minute, 5 * time.Second, true},
		"SIGKILL":                              {137, 10 * time.Minute, 5 * time.Second, true},
		"SIGTERM":                              {143, 10 * time.Minute, 5 * time.Second, true},
		"runs of about 6 minutes":              {1, 6*time.Minute + 30*time.Second, 6 * time.Minute, false},
		"for more than twice its last run":     {1, 13 * time.Minute, 6 * time.Minute, true},
		"for 1 minute":                         {1, time.Minute, 5 * time.Second, false},
		"not for longer than its last run":     {1, 10 * time.Minute, 20 * time.Minute, false},
		"code 0, not longer than its last run": {0, 10 * time.Minute, 20 * time.Minute, false},
	} {
		started := evidenceTime.Add(-tt.up)
		end := started.Add(-time.Second)
		start := end.Add(-tt.took)
		p := pod(evidence.Container{Name: "app", Ready: true, RestartCount: 3, State: evidence.State{Type: "running", StartedAt: &started},
			LastTermination: &evidence.Termination{Reason: "Error", ExitCode: tt.code, StartedAt: &start, FinishedAt: &end}})
		p.Pod.Phase, p.Pod.Conditions[0].Status = "Running", "True"
		fs := Run(p, en)
		if len(fs) != 1 {
			t.Errorf("%s: %v", name, codes(fs))
			continue
		}
		if tt.over {
			wants(t, name, fs[0].Text, "was restarted 3 times", "so this may be over", "!in a loop")
		} else {
			wants(t, name, fs[0].Text, "in a loop", "it is running now", "!may be over")
		}
		citations(t, name, p, fs)
	}
}

func TestImagePullCausesOfTheNode(t *testing.T) {
	const image = "registry.acme.example:5000/app:1"
	for name, tt := range map[string]struct {
		reason, message string
		want            []string
		step            string
	}{
		"a CA that the node does not trust": {"ErrImagePull", `failed to do request: Head "https://registry.acme.example:5000/v2/app/manifests/1": tls: failed to verify certificate: x509: certificate signed by unknown authority`,
			[]string{"refused the TLS certificate", "does not trust the CA", "!could not reach"}, "openssl s_client -connect registry.acme.example:5000"},
		"an expired certificate": {"ErrImagePull", `tls: failed to verify certificate: x509: certificate has expired or is not yet valid: current time 2026-12-16T12:00:00Z is after 2026-12-01T00:00:00Z`,
			[]string{"refused the TLS certificate", "it expired or is not valid yet, or the clock of the node is wrong"}, "openssl"},
		"a certificate of another name": {"ErrImagePull", `tls: failed to verify certificate: x509: certificate is valid for a.example, not registry.acme.example`,
			[]string{"refused the TLS certificate", "is valid for a.example"}, "openssl"},
		"HTTP": {"ErrImagePull", `failed to do request: Head "https://registry.acme.example:5000/v2/app/manifests/1": http: server gave HTTP response to HTTPS client`,
			[]string{"answers in HTTP", "!could not reach"}, "hosts.toml"},
		"Never": {"ErrImageNeverPull", `Container image "registry.acme.example:5000/app:1" is not present with pull policy of Never`,
			[]string{"is not on the node, and imagePullPolicy Never forbids pulling it"}, "load the image on the node"},
	} {
		p := pod(evidence.Container{Name: "app", Image: image, State: evidence.State{Type: "waiting", Reason: tt.reason, Message: tt.message}})
		f := only(t, p, evidence.FindingImagePullFailing)
		wants(t, name, f.Text, tt.want...)
		if !hasStep(f, tt.step) {
			t.Errorf("%s: steps %q", name, f.NextSteps)
		}
		citations(t, name, p, []evidence.Finding{f})
	}

	// The Secret counts when the registry refuses, and not when the image is not there.
	secret := warning("FailedToRetrieveImagePullSecret", "Unable to retrieve some image pull secrets (regcred, other); attempting to pull the image may not succeed.")
	for message, want := range map[string]string{
		"pull access denied, 401 Unauthorized": "could not read the pull Secret that the pod names (regcred, other)",
		image + ": not found":                  "!pull Secret",
	} {
		p := pod(evidence.Container{Name: "app", Image: image, State: evidence.State{Type: "waiting", Reason: "ErrImagePull", Message: message}})
		p.Events = []evidence.Event{secret}
		f := only(t, p, evidence.FindingImagePullFailing)
		wants(t, message, f.Text, want)
		if hasStep(f, "get secret regcred other") == strings.HasPrefix(want, "!") {
			t.Errorf("%s: steps %q", message, f.NextSteps)
		}
	}
}

func TestSchedulerCauses(t *testing.T) {
	rwop := evidence.Claim{Name: "data", Phase: "Bound", VolumeName: "pv-1", AccessModes: []string{"ReadWriteOncePod"}}
	for message, tt := range map[string]struct {
		claims []evidence.Claim
		want   []string
	}{
		"0/2 nodes are available: 2 node(s) had untolerated taint(s).":                                        {nil, []string{"have taints the pod does not tolerate, and the scheduler does not say which ones", "!control plane"}},
		"0/1 nodes are available: 1 node(s) had untolerated taint {node-role.kubernetes.io/control-plane: }.": {nil, []string{"expected on control plane nodes"}},
		"0/1 nodes are available: 1 node(s) had untolerated taint {node.kubernetes.io/disk-pressure: }.":      {nil, []string{"node.kubernetes.io/disk-pressure, which Kubernetes sets when the node has a problem"}},
		"0/1 nodes are available: 1 node(s) had untolerated taint {node.kubernetes.io/unschedulable: }.":      {nil, []string{"some nodes are cordoned", "!has a problem"}},
		"0/1 nodes are available: 1 node(s) had untolerated taint {team: data}.":                              {nil, []string{"have the taint team, which the pod does not tolerate"}},
		"0/1 nodes are available: 1 node has pod using PersistentVolumeClaim with the same name and ReadWriteOncePod access mode.": {[]evidence.Claim{rwop},
			[]string{"PersistentVolumeClaim data is ReadWriteOncePod, and another pod already uses it", "!not bound"}},
		"0/3 nodes are available: 3 node(s) didn't match pod topology spread constraints.":                          {nil, []string{"the topologySpreadConstraints of the pod rule out some nodes"}},
		"0/3 nodes are available: 3 node(s) didn't match pod topology spread constraints (missing required label).": {nil, []string{"do not have the label"}},
		"0/3 nodes are available: 3 node(s) didn't satisfy existing pods anti-affinity rules.":                      {nil, []string{"the anti-affinity of pods that already run", "!the pod's affinity"}},
		`0/3 nodes are available: persistentvolumeclaim "data" not found.`:                                          {nil, []string{"PersistentVolumeClaim data does not exist in namespace lab"}},
	} {
		p := pendingOn(message, tt.claims...)
		fs := Run(p, en)
		k := slices.IndexFunc(fs, func(f evidence.Finding) bool { return f.Code == evidence.FindingPodUnschedulable })
		if k < 0 {
			t.Errorf("%s: %v", message, codes(fs))
			continue
		}
		wants(t, message, fs[k].Text, tt.want...)
		citations(t, message, p, fs)
	}
}

func TestVolumesTogether(t *testing.T) {
	failure := func(volume, what string, ago time.Duration) evidence.Event {
		when := evidenceTime.Add(-ago)
		e := warning("FailedMount", `MountVolume.SetUp failed for volume "`+volume+`" : `+what)
		e.LastSeen = &when
		return e
	}
	creating := func(events ...evidence.Event) *evidence.Package {
		p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
		p.Pod.Phase, p.Events = "Pending", events
		return p
	}
	conf, cred := `configmap "conf" not found`, `secret "cred" not found`

	p := creating(failure("a", conf, time.Second), failure("b", cred, 2*time.Second))
	f := only(t, p, evidence.FindingConfigMapOrSecretMissing)
	wants(t, "both", f.Text, "volumes a, b reference", "conf", "cred", "none of them found")
	citations(t, "both", p, []evidence.Finding{f})

	p = creating(failure("a", conf, 10*time.Minute), failure("b", cred, time.Second))
	f = only(t, p, evidence.FindingConfigMapOrSecretMissing)
	wants(t, "one may have been created since", f.Text, "volumes a, b reference", "cred", "; the last failure of ConfigMap conf was 10 min ago, so it may have been created since", "!failure of Secret")
	citations(t, "one may have been created since", p, []evidence.Finding{f})

	// The newest failure is of another cause, and counts the same.
	p = creating(failure("a", conf, 10*time.Minute), failure("pv-1", "rpc error: code = DeadlineExceeded desc = context deadline exceeded", time.Second))
	fs := Run(p, en)
	if !slices.Equal(codes(fs), []string{evidence.FindingConfigMapOrSecretMissing + "/", evidence.FindingVolumeNotMounting + "/"}) {
		t.Fatalf("another volume fails now: %v", codes(fs))
	}
	wants(t, "another volume fails now", fs[0].Text, "volume a references", "was 10 min ago, so it may have been created since")

	p = creating(failure("a", conf, 10*time.Minute), failure("b", cred, 10*time.Minute), failure("c", `secret "tls" not found`, time.Second))
	wants(t, "two", only(t, p, evidence.FindingConfigMapOrSecretMissing).Text, "; the last failures of ConfigMap conf, Secret cred were 10 min ago, so they may have been created since", "!it may have")

	p = creating(failure("a", conf, 10*time.Minute), failure("b", conf, time.Second))
	wants(t, "the same one fails now", only(t, p, evidence.FindingConfigMapOrSecretMissing).Text, "volumes a, b reference ConfigMap conf", "!may have been created")

	// Alone, there is nothing newer to compare with.
	f = only(t, creating(failure("a", conf, 10*time.Minute)), evidence.FindingConfigMapOrSecretMissing)
	wants(t, "alone", f.Text, "conf", "!may have been created")

	// The kubelet pulls the image only after it mounts the volumes.
	p = creating(failure("a", conf, time.Minute), evidence.Event{Object: "Pod/x", Type: "Normal", Reason: "Pulling", Message: `Pulling image "app:1"`, LastSeen: &evidenceTime})
	if fs := Run(p, en); len(fs) != 0 {
		t.Errorf("the volume was mounted later: %v", codes(fs))
	}
}

func TestWhoseMemory(t *testing.T) {
	oom := func(limit string) *evidence.Package {
		p := loop(137, "OOMKilled", "")
		if limit != "" {
			p.Pod.Containers[0].Limits = map[string]string{"memory": limit}
		}
		return p
	}
	end := *oom("").Pod.Containers[0].LastTermination.FinishedAt
	systemOOM := func(after time.Duration) evidence.Event {
		when := end.Add(after)
		return evidence.Event{Object: "Node/n1", Type: "Warning", Reason: "SystemOOM", Message: "System OOM encountered, victim process: app, pid: 1", LastSeen: &when}
	}

	p := oom("64Mi")
	p.Events = []evidence.Event{systemOOM(5 * time.Second)}
	f := only(t, p, evidence.FindingMemoryLimitExceeded)
	wants(t, "the node too", f.Text, "either it went over its limit (64Mi), or the node ran out of memory")
	citations(t, "the node too", p, []evidence.Finding{f})

	p = oom("64Mi")
	p.Events = []evidence.Event{systemOOM(-time.Hour)}
	f = only(t, p, evidence.FindingMemoryLimitExceeded)
	wants(t, "another time", f.Text, "for using more memory than its limit (64Mi)", "!SystemOOM")

	p = oom("")
	p.Pod.Limits = map[string]string{"memory": "128Mi"}
	f = only(t, p, evidence.FindingMemoryLimitExceeded)
	wants(t, "limit of the pod", f.Text, "the pod has one for all its containers (128Mi)", "!the node likely")
	if !hasCitation(f, evidence.EvidenceFile, "128Mi") {
		t.Errorf("without the limit of the pod: %+v", f.Evidence)
	}

	f = only(t, oom(""), evidence.FindingMemoryLimitExceeded)
	wants(t, "no limit", f.Text, "has no memory limit", "the node likely ran out of memory")
}

func TestProbeThatDoesNotRun(t *testing.T) {
	const noCurl = ` probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: failed to start exec "x": OCI runtime exec failed: exec failed: unable to start container process: exec: "curl": executable file not found in $PATH`
	started := evidenceTime.Add(-10 * time.Minute)
	running := func(kind string, ago time.Duration, message string) *evidence.Package {
		when := evidenceTime.Add(-ago)
		e := about("app", warning("Unhealthy", message))
		e.LastSeen = &when
		p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "running", StartedAt: &started}, Probes: []evidence.Probe{{Type: kind, Action: "exec curl localhost"}}})
		p.Pod.Phase, p.Events = "Running", []evidence.Event{e}
		return p
	}
	for name, tt := range map[string]struct {
		p    *evidence.Package
		code string
		want []string
	}{
		"readiness": {running("readiness", time.Second, "Readiness"+noCurl), evidence.FindingReadinessProbeFailing,
			[]string{"does not run: the program", "curl", "is not in the PATH", "!wrong port"}},
		"startup": {running("startup", time.Second, "Startup"+noCurl), evidence.FindingStartupProbeFailing,
			[]string{"does not run: the program", "it does not restart the container"}},
		"a readiness that fails": {running("readiness", time.Second, "Readiness probe failed: HTTP probe failed with statuscode: 503"), evidence.FindingReadinessProbeFailing,
			[]string{"its readiness probe fails (HTTP probe failed with statuscode: 503)"}},
	} {
		f := only(t, tt.p, tt.code)
		wants(t, name, f.Text, tt.want...)
		citations(t, name, tt.p, []evidence.Finding{f})
	}
	// A check of the run before, also with the second in which this one started.
	for _, ago := range []time.Duration{10 * time.Minute, 11 * time.Minute} {
		if fs := Run(running("readiness", ago, "Readiness probe failed: HTTP probe failed with statuscode: 503"), en); len(fs) != 0 {
			t.Errorf("a check of %s ago: %v", ago, codes(fs))
		}
	}
}

// Nobody requests inodes or process IDs: to compare the usage with the requests leads nowhere.
func TestEvictionByWhatNobodyRequests(t *testing.T) {
	for resource, counted := range map[string]bool{"inodes": true, "pids": true, "memory": false, "ephemeral-storage": false} {
		f := only(t, evicted("The node was low on resource: "+resource+". "), evidence.FindingPodEvicted)
		if hasStep(f, "usage with its requests") == counted || strings.Contains(f.Text, "more than they request") == counted {
			t.Errorf("%s: %s %q", resource, f.Text, f.NextSteps)
		}
	}
}

// The cases from here on come from the second sweep, on 2026-12-25.

func ago(d time.Duration) *time.Time { t := evidenceTime.Add(-d); return &t }

// The end that a reboot leaves says nothing of the restarts before it, whose cause may be in the log.
func TestEndWithoutCode(t *testing.T) {
	const log = "starting\nERROR cannot connect to db:5432\n"
	rebooted := evidence.Event{Object: "Node/n1", Type: "Warning", Reason: "Rebooted", Message: "Node n1 has been rebooted, boot id: x", LastSeen: ago(47 * time.Minute)}
	for name, tt := range map[string]struct {
		restarts int32
		log      string
		want     []string
	}{
		"many restarts": {41, log, []string{"was restarted 41 times", "it does not tell why the earlier restarts happened", "the last error line of the previous run is: ERROR cannot connect to db:5432", "!does not point to the app"}},
		"one restart":   {1, "ready\n", []string{"was restarted once", "it does not point to the app", "!earlier restarts", "!last error line", "!1 times"}},
		"no log":        {3, "", []string{"was restarted 3 times", "earlier restarts", "!log"}},
	} {
		p := loop(255, "Unknown", tt.log)
		p.Pod.Containers[0].RestartCount = tt.restarts
		p.Events = []evidence.Event{rebooted}
		f := only(t, p, evidence.FindingContainerCrashing)
		wants(t, name, f.Text, append(tt.want, "node n1 has an event of a reboot, 47 min ago")...)
		citations(t, name, p, []evidence.Finding{f})
		if hasCitation(f, "raw/logs/app.previous.log", "ERROR cannot connect to db:5432") != (tt.log == log) {
			t.Errorf("%s: %+v", name, f.Evidence)
		}
	}
}

// The kubelet does not send all the events of a long loop: the last one of a pull may be of a
// cause that is over, and the state of the container is of now.
func TestPullStateBeforeEvent(t *testing.T) {
	const (
		image   = "registry.acme.example:5000/app:1"
		badCert = `tls: failed to verify certificate: x509: certificate signed by unknown authority`
		noImage = `rpc error: code = NotFound desc = failed to pull and unpack image "` + image + `": failed to resolve reference "` + image + `": ` + image + `: not found`
		backOff = `Back-off pulling image "` + image + `"`
	)
	for name, tt := range map[string]struct {
		state, event string
		want         []string
		cited        bool
	}{
		"the certificate was fixed":          {backOff + ": ErrImagePull: " + noImage, badCert, []string{"does not have the image", "!certificate"}, false},
		"the tag was fixed":                  {backOff + ": ErrImagePull: " + badCert, noImage, []string{"refused the TLS certificate", "does not trust the CA", "!does not have"}, false},
		"the state does not tell":            {backOff, badCert, []string{"refused the TLS certificate", "does not trust the CA"}, true},
		"both tell the same":                 {backOff + ": ErrImagePull: " + noImage, noImage, []string{"does not have the image"}, true},
		"only the state has a cause":         {backOff + ": ErrImagePull: " + noImage, "canceled", []string{"does not have the image"}, false},
		"neither has a cause that is known":  {backOff, "canceled", []string{"cannot be pulled (ImagePullBackOff): canceled"}, true},
		"the state has another unknown text": {backOff + ": ErrImagePull: disk quota", "disk quota", []string{"cannot be pulled (ImagePullBackOff)", "disk quota"}, true},
	} {
		p := pod(evidence.Container{Name: "app", Image: image, State: evidence.State{Type: "waiting", Reason: "ImagePullBackOff", Message: tt.state}})
		p.Events = []evidence.Event{warning("Failed", `Failed to pull image "`+image+`": `+tt.event)}
		f := only(t, p, evidence.FindingImagePullFailing)
		wants(t, name, f.Text, tt.want...)
		if hasCitation(f, evidence.EvidenceFile, "Failed to pull image") != tt.cited {
			t.Errorf("%s: %+v", name, f.Evidence)
		}
		citations(t, name, p, []evidence.Finding{f})
	}
}

// A shell that runs, and does not find the program of the check, is not the app failing the check.
func TestProbeWithoutItsProgram(t *testing.T) {
	codes := map[string]string{"liveness": evidence.FindingLivenessProbeFailing, "startup": evidence.FindingStartupProbeFailing, "readiness": evidence.FindingReadinessProbeFailing}
	run := func(kind, action, output string) (*evidence.Package, evidence.Finding) {
		e := about("app", warning("Unhealthy", strings.ToUpper(kind[:1])+kind[1:]+" probe failed: "+output))
		e.LastSeen = ago(5 * time.Second)
		c := evidence.Container{Name: "app", State: evidence.State{Type: "running", StartedAt: ago(3 * time.Minute)},
			Probes: []evidence.Probe{{Type: kind, Action: action, Period: 10, FailureThreshold: 3}}}
		p := pod(c)
		p.Pod.Phase, p.Events = "Running", []evidence.Event{e}
		if kind != "readiness" {
			p.Pod.Containers[0].RestartCount = 4
			p.Pod.Containers[0].LastTermination = &evidence.Termination{Reason: "Error", ExitCode: 137, StartedAt: ago(4 * time.Minute), FinishedAt: ago(3*time.Minute + time.Second)}
			kill := killing("app", kind, false)
			kill.LastSeen = ago(3*time.Minute + 2*time.Second)
			p.Events = append(p.Events, kill)
		}
		return p, only(t, p, codes[kind])
	}
	const curl = "exec sh -c curl -f localhost:8080"
	for kind := range codes {
		for _, output := range []string{"sh: curl: not found\n", "/bin/sh: 1: curl: not found", "bash: line 1: curl: command not found"} {
			p, f := run(kind, curl, output)
			wants(t, kind, f.Text, ": the program curl, which the probe ("+curl+") calls, is not in the PATH of the container", "!wrong port", "!port or path", "!does not match what the app serves", "!needs more time")
			if hasStep(f, "logs x") {
				t.Errorf("%s: steps %q", kind, f.NextSteps)
			}
			citations(t, kind, p, []evidence.Finding{f})
		}
	}
	for name, tt := range map[string][2]string{
		"a file of the app":            {"exec cat /tmp/ready", "cat: can't open '/tmp/ready': No such file or directory"},
		"a program of the script":      {"exec /check.sh", "sh: jq: not found"},
		"part of another name":         {"exec sh -c curlie localhost", "sh: curl: not found"},
		"curl failed, and then logger": {"exec sh -c curl -f localhost || logger down", "curl: (7) Failed to connect to localhost port 80\nsh: logger: not found"},
	} {
		_, f := run("readiness", tt[0], tt[1])
		wants(t, name, f.Text, "likely checks a state the app has not reached", "!is not in the PATH")
	}
}

func TestProbeThatIsOver(t *testing.T) {
	run := func(kind string, up, check time.Duration) evidence.Finding {
		e := about("app", warning("Unhealthy", strings.ToUpper(kind[:1])+kind[1:]+" probe failed: HTTP probe failed with statuscode: 500"))
		e.LastSeen = ago(check)
		kill := killing("app", kind, false)
		kill.LastSeen = ago(up + 2*time.Second)
		p := pod(evidence.Container{Name: "app", Ready: true, RestartCount: 3, State: evidence.State{Type: "running", StartedAt: ago(up)},
			Probes:          []evidence.Probe{{Type: kind, Action: "httpGet :80/", Period: 10, FailureThreshold: 3}},
			LastTermination: &evidence.Termination{Reason: "Error", ExitCode: 137, StartedAt: ago(up + 2*time.Minute), FinishedAt: ago(up + time.Second)}})
		p.Pod.Phase, p.Pod.Conditions[0].Status, p.Events = "Running", "True", []evidence.Event{e, kill}
		f := only(t, p, map[string]string{"liveness": evidence.FindingLivenessProbeFailing, "startup": evidence.FindingStartupProbeFailing}[kind])
		citations(t, kind, p, []evidence.Finding{f})
		return f
	}
	const long = 40 * time.Minute
	wants(t, "liveness", run("liveness", long, long+2*time.Second).Text, "the kubelet restarted container app because its liveness probe failed", "running and Ready for 40 min, so this may be over", "!restarts container")
	wants(t, "startup", run("startup", long, long+2*time.Second).Text, "the kubelet restarted container app because its startup probe failed", "running and Ready for 40 min, so this may be over", "!restarts container")
	wants(t, "liveness that still fails", run("liveness", long, 5*time.Second).Text, "the kubelet restarts container app", "!may be over")
	wants(t, "liveness of a moment ago", run("liveness", time.Minute, time.Minute+2*time.Second).Text, "the kubelet restarts container app", "!may be over")
}

func TestMemoryOfWhom(t *testing.T) {
	run := func(reason, own, whole string, system bool) (*evidence.Package, evidence.Finding) {
		p := loop(137, reason, "ok\n")
		if own != "" {
			p.Pod.Containers[0].Limits = map[string]string{"memory": own}
		}
		if whole != "" {
			p.Pod.Limits = map[string]string{"memory": whole}
		}
		if system {
			p.Events = append(p.Events, evidence.Event{Object: "Node/n1", Type: "Warning", Reason: "SystemOOM", Message: "System OOM encountered, victim process: java, pid: 10", LastSeen: p.Pod.Containers[0].LastTermination.FinishedAt})
		}
		code := evidence.FindingMemoryLimitExceeded
		if reason != "OOMKilled" {
			code = evidence.FindingContainerCrashing
		}
		return p, only(t, p, code)
	}
	const node = "the node ran out of memory, which reported SystemOOM at that time"
	for name, tt := range map[string]struct {
		reason, own, whole string
		system             bool
		want               []string
	}{
		"both limits":           {"OOMKilled", "256Mi", "512Mi", false, []string{"either it went over its limit (256Mi), or the containers of the pod together went over the limit of the pod (512Mi)", "!SystemOOM"}},
		"pod and node":          {"OOMKilled", "", "512Mi", true, []string{"either the containers of the pod together went over the limit of the pod (512Mi), or " + node}},
		"all":                   {"OOMKilled", "256Mi", "512Mi", true, []string{"(256Mi), or the containers", "(512Mi), or " + node}},
		"only the node":         {"OOMKilled", "", "", true, []string{"has no memory limit: " + node, "!likely"}},
		"137 and the pod":       {"Error", "", "512Mi", false, []string{"using more memory than the limit of the pod (512Mi)", "!no memory limit"}},
		"137 and both":          {"Error", "256Mi", "512Mi", false, []string{"using more memory than its limit (256Mi) or than the one of the pod (512Mi)"}},
		"137 and the node":      {"Error", "256Mi", "", true, []string{"it may have used more memory than its limit (256Mi)", "; or " + node, "!most likely"}},
		"137 and only the node": {"Error", "", "", true, []string{"it has no memory limit, so the node may have run out of memory", "; the node reported SystemOOM at that time"}},
		"137, as before":        {"Error", "256Mi", "", false, []string{"the most likely cause is using more memory than its limit (256Mi)", "!SystemOOM", "!of the pod ("}},
	} {
		p, f := run(tt.reason, tt.own, tt.whole, tt.system)
		wants(t, name, f.Text, tt.want...)
		for _, limit := range []string{tt.own, tt.whole} {
			if limit != "" && !hasCitation(f, evidence.EvidenceFile, limit) {
				t.Errorf("%s: %s is not cited: %+v", name, limit, f.Evidence)
			}
		}
		if hasStep(f, "limit of the pod: ") != (tt.whole != "") {
			t.Errorf("%s: steps %q", name, f.NextSteps)
		}
		citations(t, name, p, []evidence.Finding{f})
	}
}

func TestPullSecretOfAnOlderAttempt(t *testing.T) {
	const denied = `Failed to pull image "app:1": pull access denied, 401 Unauthorized`
	for name, tt := range map[string]struct {
		secret, pull time.Duration
		want         []string
	}{
		"same attempt":  {time.Minute, time.Minute, []string{"; the kubelet could not read the pull Secret that the pod names (regcred), so it asked without"}},
		"older attempt": {20 * time.Minute, time.Minute, []string{"; 20 min ago the kubelet could not read the pull Secret that the pod names (regcred): if that is still so, it asks without", "!so it asked"}},
	} {
		p := pod(evidence.Container{Name: "app", Image: "app:1", State: evidence.State{Type: "waiting", Reason: "ErrImagePull", Message: "pull access denied, 401 Unauthorized"}})
		secret, pull := warning("FailedToRetrieveImagePullSecret", "Unable to retrieve some image pull secrets (regcred); attempting to pull the image may not succeed."), about("app", warning("Failed", denied))
		secret.LastSeen, pull.LastSeen = ago(tt.secret), ago(tt.pull)
		p.Events = []evidence.Event{secret, pull}
		f := only(t, p, evidence.FindingImagePullFailing)
		wants(t, name, f.Text, tt.want...)
		citations(t, name, p, []evidence.Finding{f})
	}
}

func TestPullThatStopsBeforeTheRegistry(t *testing.T) {
	const image = "registry.acme.example/app:1"
	const start = `failed to pull and unpack image "` + image + `": failed to resolve reference "` + image + `": `
	for name, tt := range map[string]struct {
		message string
		want    []string
		step    string
	}{
		"proxy": {start + `failed to do request: Head "https://registry.acme.example/v2/app/manifests/1": Proxy Authentication Required`,
			[]string{"the proxy between the node and the registry", "asked for authentication", "!refused"}, "NO_PROXY"},
		"token": {start + `failed to authorize: failed to fetch anonymous token: unexpected status from GET request to https://registry.acme.example/token?service=x: 404 Not Found`,
			[]string{"the token server of the registry answered not found", "!does not exist"}, "docker manifest inspect"},
		"no image": {start + image + ": not found", []string{"!token server", "!proxy"}, "docker manifest inspect"},
	} {
		p := pod(evidence.Container{Name: "app", Image: image, State: evidence.State{Type: "waiting", Reason: "ErrImagePull", Message: tt.message}})
		f := only(t, p, evidence.FindingImagePullFailing)
		wants(t, name, f.Text, tt.want...)
		if !hasStep(f, tt.step) {
			t.Errorf("%s: steps %q", name, f.NextSteps)
		}
	}
	for image, host := range map[string]string{"nginx:1": "registry-1.docker.io", "docker.io/library/nginx:1": "registry-1.docker.io", "index.docker.io/acme/app:1": "registry-1.docker.io", "ghcr.io/acme/app:1": "ghcr.io"} {
		if got, _, _ := strings.Cut(registryOf(image), ":"); got != host {
			t.Errorf("registry of %s: %s", image, got)
		}
	}
}

func TestSchedulerWordsOfTheSweep(t *testing.T) {
	rwop := func(name string) evidence.Claim {
		return evidence.Claim{Name: name, Phase: "Bound", VolumeName: "pv-" + name, AccessModes: []string{"ReadWriteOncePod"}}
	}
	taint := func(key string) string {
		return "0/3 nodes are available: 3 node(s) had untolerated taint {" + key + "}."
	}
	for message, tt := range map[string]struct {
		claims []evidence.Claim
		want   []string
		step   string
	}{
		taint("node-role.kubernetes.io/controlplane: true"):                                                     {nil, []string{"(expected on control plane nodes)"}, "TAINTS"},
		taint("node-role.kubernetes.io/etcd: true"):                                                             {nil, []string{"(expected on control plane nodes)"}, "TAINTS"},
		taint("node-role.kubernetes.io/infra: "):                                                                {nil, []string{"node-role.kubernetes.io/infra, which the pod does not tolerate", "!control plane"}, "TAINTS"},
		taint("node.kubernetes.io/out-of-service: nodeshutdown"):                                                {nil, []string{"which someone puts by hand on a node that was shut down", "!Kubernetes sets"}, "TAINTS"},
		"0/3 nodes are available: 3 node(s) exceed max volume count.":                                           {nil, []string{"as many volumes attached as their CSI driver allows"}, "get csinode"},
		"0/3 nodes are available: 3 node(s) unavailable due to one or more pvc(s) bound to non-existent pv(s).": {nil, []string{"bound to a PersistentVolume that does not exist any more"}, "get pvc"},
		"0/3 nodes are available: 3 node(s) did not have enough free storage.":                                  {nil, []string{"has less free space than"}, "get csistoragecapacity"},
		`0/3 nodes are available: persistentvolumeclaim "gone" not found. not found`:                            {nil, []string{"PersistentVolumeClaim gone does not exist", "!not found. not found"}, "get pvc"},
		"0/3 nodes are available: 3 Insufficient cpu. still not schedulable, preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.": {nil, []string{"!still not schedulable"}, "describe nodes"},
		"0/1 nodes are available: 1 node(s) unavailable due to PersistentVolumeClaim with ReadWriteOncePod access mode already in-use by another pod.": {[]evidence.Claim{rwop("a"), rwop("b")},
			[]string{"the PersistentVolumeClaims a, b are ReadWriteOncePod, and another pod already uses at least one of them"}, "describe pvc a b"},
	} {
		p := pendingOn(message, tt.claims...)
		fs := Run(p, en)
		k := slices.IndexFunc(fs, func(f evidence.Finding) bool { return f.Code == evidence.FindingPodUnschedulable })
		if k < 0 {
			t.Errorf("%s: %v", message, codes(fs))
			continue
		}
		wants(t, message, fs[k].Text, tt.want...)
		if !hasStep(fs[k], tt.step) {
			t.Errorf("%s: steps %q", message, fs[k].NextSteps)
		}
		citations(t, message, p, fs)
	}
	f := only(t, pendingOn("0/3 nodes are available: 1 Insufficient cpu, 3 Insufficient nvidia.com/gpu."), evidence.FindingPodUnschedulable)
	for i, step := range f.NextSteps {
		if slices.Contains(f.NextSteps[:i], step) {
			t.Errorf("the step repeats: %q", step)
		}
	}
}

// The shell says what it did not find, and the lines after it may end with the same words.
func TestLineOfTheShell(t *testing.T) {
	for name, tt := range map[string]struct {
		code int32
		log  string
		want []string
	}{
		"cat after it":       {127, "sh: importar: not found\nstarting job\ncat: can't open '/var/run/importar.status': No such file or directory\n", []string{"its log says: sh: importar: not found"}},
		"with a path":        {127, "/entry.sh: line 3: psqlx: command not found\ncache of user 7: not found\n", []string{"/entry.sh: line 3: psqlx"}},
		"no line of a shell": {127, "plugin x: not found\nbye\n", []string{"its log says: plugin x: not found"}},
		"only information":   {127, "INFO cache for user 7: not found\nbye\n", []string{"!its log says"}},
		"another machine":    {126, "/bin/sh: 1: /app/run: Exec format error\n", []string{"Exec format error", "architecture"}},
	} {
		p := loop(tt.code, "Error", tt.log)
		f := only(t, p, evidence.FindingContainerCrashing)
		wants(t, name, f.Text, tt.want...)
		citations(t, name, p, []evidence.Finding{f})
	}
}

func TestLostClaim(t *testing.T) {
	claim := evidence.Claim{Name: "data", Volume: "data", Phase: "Lost"}
	p := pod(evidence.Container{Name: "app", State: evidence.State{Type: "waiting", Reason: "ContainerCreating"}})
	p.Pod.Phase, p.Pod.Claims = "Pending", []evidence.Claim{claim}
	fs := Run(p, en)
	if len(fs) == 0 {
		t.Fatal("no hypothesis")
	}
	wants(t, "waiting", fs[0].Text, "lost its PersistentVolume (deleted", "the pod cannot mount it", "!PersistentVolume -")
	claim.VolumeName = "pv-1"
	p = pod(evidence.Container{Name: "app", Ready: true, State: evidence.State{Type: "running", StartedAt: ago(time.Hour)}})
	p.Pod.Phase, p.Pod.Conditions[0].Status, p.Pod.Claims = "Running", "True", []evidence.Claim{claim}
	fs = Run(p, en)
	if len(fs) == 0 {
		t.Fatal("no hypothesis")
	}
	wants(t, "running", fs[0].Text, "lost its PersistentVolume pv-1 (deleted", "the pod is running, but a new one will not start", "!cannot mount")
	citations(t, "running", p, fs)
}
