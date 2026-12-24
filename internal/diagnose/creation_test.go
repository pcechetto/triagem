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
	quotaMessage    = `pods "web-1-a" is forbidden: exceeded quota: compute, requested: pods=1,requests.memory=64Mi, used: pods=4,requests.memory=256Mi, limited: pods=4,requests.memory=256Mi`
	noAccount       = `pods "web-1-" is forbidden: error looking up service account lab/missing: serviceaccount "missing" not found`
	noRequest       = `pods "norequest-759f65d8d9-5kwqw" is forbidden: failed quota: mem: must specify limits.memory for: app; requests.memory for: app`
	restrictedLevel = `pods "root-5d45cdc59c-qgqhp" is forbidden: violates PodSecurity "restricted:latest": allowPrivilegeEscalation != false (container "app" must set securityContext.allowPrivilegeEscalation=false), unrestricted capabilities (container "app" must set securityContext.capabilities.drop=["ALL"]), runAsNonRoot != true (pod or container "app" must set securityContext.runAsNonRoot=true), seccompProfile (pod or container "app" must set securityContext.seccompProfile.type to "RuntimeDefault" or "Localhost")`
)

// notCreated is a Deployment of three replicas with one ready, whose newest ReplicaSet
// cannot create the others for the reason in the message.
func notCreated(message string) *evidence.Package {
	p := evidence.NewPackage("deploy", "lab/web", evidenceTime)
	p.Deployment = &evidence.Deployment{Namespace: "lab", Name: "web", Desired: 3, Ready: 1, PodsTotal: 1,
		Conditions:  []evidence.Condition{{Type: "Available", Status: "False"}, {Type: "ReplicaFailure", Status: "True", Reason: "FailedCreate", Message: message}},
		ReplicaSets: []evidence.ReplicaSetSummary{{Name: "web-1", Current: true, Desired: 3, Ready: 1}}}
	p.Events = []evidence.Event{refusal("web-1", time.Minute, message)}
	return p
}

func refusal(replicaSet string, ago time.Duration, message string) evidence.Event {
	last := evidenceTime.Add(-ago)
	return evidence.Event{Object: "ReplicaSet/" + replicaSet, Type: "Warning", Reason: "FailedCreate", Message: "Error creating: " + message, Count: 15, LastSeen: &last}
}

func TestPodCreationCauses(t *testing.T) {
	const cited = "/deployment/conditions/1/reason /events/0/message /events/0/count /events/0/lastSeen /deployment/ready /deployment/desired"
	for _, c := range []struct {
		name, message, text string
		next                []string // a part of each step
	}{
		{"quota", quotaMessage, "ResourceQuota compute of namespace lab has no room for them (requested pods=1,requests.memory=64Mi, used pods=4,requests.memory=256Mi, limit pods=4,requests.memory=256Mi)",
			[]string{"`kubectl -n lab describe resourcequota compute`", "raise the quota"}},
		{"quota that requires a request", noRequest, "ResourceQuota mem of namespace lab only accepts pods that declare what it counts: limits.memory for: app; requests.memory for: app",
			[]string{"`kubectl -n lab describe resourcequota mem`", "LimitRange"}},
		{"PodSecurity", restrictedLevel, "the PodSecurity level restricted:latest of namespace lab does not accept them: allowPrivilegeEscalation != false, unrestricted capabilities, runAsNonRoot != true, seccompProfile",
			[]string{"`kubectl get namespace lab --show-labels`", "securityContext", "`kubectl -n lab describe replicaset web-1`"}},
		// The API server cuts a long message in the event.
		{"PodSecurity cut", restrictedLevel[:strings.Index(restrictedLevel, "runAsNonRoot=true")], "does not accept them: allowPrivilegeEscalation != false, unrestricted capabilities, runAsNonRoot != true",
			[]string{"--show-labels", "securityContext", "describe replicaset web-1"}},
		{"ServiceAccount", noAccount, "ServiceAccount missing does not exist in namespace lab",
			[]string{"`kubectl -n lab get serviceaccounts`", "serviceAccountName"}},
		{"LimitRange", `pods "web-1-a" is forbidden: maximum memory usage per Container is 1Gi, but limit is 2Gi`, ": maximum memory usage per Container is 1Gi, but limit is 2Gi",
			[]string{"`kubectl -n lab describe replicaset web-1`"}},
		{"webhook", `admission webhook "policy.example" denied the request: exceeded quota: x, requested: y, used: z, limited: w`, `: admission webhook "policy.example" denied the request: exceeded quota: x, requested: y, used: z, limited: w`,
			[]string{"`kubectl -n lab describe replicaset web-1`"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := only(t, notCreated(c.message), evidence.FindingPodCreationFailing)
			if f.Object != "Deployment/web" || !strings.HasPrefix(f.Text, "Kubernetes refuses to create pods of Deployment web (1 of 3 ready, last refusal 1 min ago): ") || !strings.HasSuffix(f.Text, c.text) {
				t.Errorf("%s: %s\nwant %s", f.Object, f.Text, c.text)
			}
			if got := paths(f); got != cited {
				t.Errorf("evidence %s\nwant     %s", got, cited)
			}
			if !slices.EqualFunc(f.NextSteps, c.next, strings.Contains) {
				t.Errorf("next steps %q\nwant       %q", f.NextSteps, c.next)
			}
			if pt := Run(notCreated(c.message), i18n.New(i18n.Portuguese)); pt[0].Text == f.Text {
				t.Errorf("not translated: %s", f.Text)
			}
		})
	}
}

func paths(f evidence.Finding) string {
	var ps []string
	for _, c := range f.Evidence {
		ps = append(ps, c.Path)
	}
	return strings.Join(ps, " ")
}

// The cause is the one of now: the message of the condition stays the first one for as
// long as the creation keeps failing, and the events of a ReplicaSet with all of its pods
// are of a problem that ended.
func TestPodCreationCauseOfNow(t *testing.T) {
	for _, c := range []struct {
		name  string
		p     func(p *evidence.Package)
		text  string
		cites string
	}{
		{"the cause changed", func(p *evidence.Package) {
			p.Events = []evidence.Event{refusal("web-1", time.Minute, noAccount), refusal("web-1", time.Hour, quotaMessage)}
		}, "ServiceAccount missing", "/events/0/message"},
		{"combined events", func(p *evidence.Package) {
			p.Events[0].Message = "(combined from similar events): Error creating: " + noAccount
		}, "ServiceAccount missing", "/events/0/message"},
		{"event of another ReplicaSet", func(p *evidence.Package) {
			p.Deployment.ReplicaSets = append(p.Deployment.ReplicaSets, evidence.ReplicaSetSummary{Name: "web-0"})
			p.Events = []evidence.Event{refusal("web-0", time.Second, noAccount), refusal("web-1", time.Minute, quotaMessage)}
		}, "ResourceQuota compute", "/events/1/message"},
		{"another reason", func(p *evidence.Package) {
			other := refusal("web-1", time.Second, noAccount)
			other.Reason = "FailedDelete"
			p.Events = append(p.Events, other)
		}, "ResourceQuota compute", "/events/0/message"},
		// The condition does not tell when it was.
		{"no event left", func(p *evidence.Package) { p.Events = nil }, "(1 of 3 ready): ResourceQuota compute", "/deployment/conditions/1/message"},
		{"event without a time", func(p *evidence.Package) { p.Events[0].LastSeen = nil }, "(1 of 3 ready): ResourceQuota compute", "/events/0/message"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := notCreated(quotaMessage)
			c.p(p)
			f := only(t, p, evidence.FindingPodCreationFailing)
			if !strings.Contains(f.Text, c.text) || !strings.Contains(paths(f), c.cites) {
				t.Errorf("%s\n%s", f.Text, paths(f))
			}
		})
	}
}

// A rollout needs a pod more than the replicas, which a full quota refuses while the pods
// of the revision before are all ready.
func TestPodCreationOfARollout(t *testing.T) {
	p := notCreated(quotaMessage)
	p.Deployment.Ready, p.Deployment.PodsTotal = 3, 3
	p.Deployment.ReplicaSets = []evidence.ReplicaSetSummary{{Name: "web-0", Desired: 3, Ready: 3}, {Name: "web-1", Desired: 1, Ready: 0}}
	f := only(t, p, evidence.FindingPodCreationFailing)
	if !strings.Contains(f.Text, "(3 of 3 ready, last refusal 1 min ago)") || !strings.HasSuffix(paths(f), " /deployment/replicaSets/1/ready /deployment/replicaSets/1/desired") {
		t.Errorf("%s\n%s", f.Text, paths(f))
	}
}

func TestPodCreationThatWorks(t *testing.T) {
	for name, change := range map[string]func(d *evidence.Deployment){
		"solved, with the events still there": func(d *evidence.Deployment) {
			d.Ready, d.ReplicaSets[0].Ready, d.Conditions = 3, 3, d.Conditions[:1]
		},
		"solved, and the new pods are not ready yet": func(d *evidence.Deployment) { d.Conditions = d.Conditions[:1] },
		"condition False":   func(d *evidence.Deployment) { d.Conditions[1].Status = "False" },
		"another condition": func(d *evidence.Deployment) { d.Conditions[1].Type = "Progressing" },
		// A paused Deployment does not refresh its conditions.
		"every pod is there":                                       func(d *evidence.Deployment) { d.Ready, d.ReplicaSets[0].Ready, d.PodsTotal = 3, 3, 3 },
		"every pod is there, and not all are ready":                func(d *evidence.Deployment) { d.PodsTotal = 3 },
		"every pod is ready, in a package without the ReplicaSets": func(d *evidence.Deployment) { d.Ready, d.ReplicaSets = 3, nil },
		"pods that cannot be deleted":                              func(d *evidence.Deployment) { d.Conditions[1].Reason = "FailedDelete" },
	} {
		p := notCreated(quotaMessage)
		change(p.Deployment)
		if fs := Run(p, en); len(fs) != 0 {
			t.Errorf("%s: %+v", name, fs)
		}
	}
}

// A pod that ended or is being deleted does not count for its ReplicaSet, which needs
// another in its place.
func TestPodCreationInThePlaceOfAPod(t *testing.T) {
	deleted := evidenceTime.Add(-time.Minute)
	for _, c := range []struct {
		name string
		pod  *evidence.Pod
		want []string
	}{
		{"not ready", &evidence.Pod{Phase: "Running"}, []string{}},
		{"failed", &evidence.Pod{Phase: "Failed", Reason: "Evicted"}, []string{"PodCreationFailing/"}},
		{"succeeded", &evidence.Pod{Phase: "Succeeded"}, []string{"PodCreationFailing/"}},
		{"being deleted", &evidence.Pod{Phase: "Running", DeletionTimestamp: &deleted}, []string{"PodCreationFailing/"}},
		{"package without the pod", nil, []string{}},
	} {
		p := notCreated(quotaMessage)
		p.Deployment.PodsTotal = 3
		p.AddSubpackage("pods/web-1-a", &evidence.Package{Kind: "pod", Pod: c.pod})
		if got := codes(Run(p, en)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}

	// Without the ReplicaSets, the number of pods tells nothing.
	p := notCreated(quotaMessage)
	p.Deployment.ReplicaSets, p.Deployment.PodsTotal = nil, 0
	only(t, p, evidence.FindingPodCreationFailing)
}
