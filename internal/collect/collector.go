// Package collect reads the cluster state (get and list only) and builds the evidence package.
package collect

import (
	"context"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/pcechetto/triagem/internal/diagnose"
	"github.com/pcechetto/triagem/internal/evidence"
	"github.com/pcechetto/triagem/internal/i18n"
)

// Injectable sources: logs and metrics.k8s.io do not go through the fake
// clientset reactors, so tests replace these functions.
type (
	LogSource         func(ctx context.Context, ns, pod string, opts *corev1.PodLogOptions) ([]byte, error)
	PodMetricsSource  func(ctx context.Context, ns, pod string) (*evidence.PodMetrics, error)
	NodeMetricsSource func(ctx context.Context, node string) (*evidence.NodeMetrics, error)
)

type Collector struct {
	CS          kubernetes.Interface
	Logs        LogSource
	PodMetrics  PodMetricsSource
	NodeMetrics NodeMetricsSource

	TailLines    int64         // lines requested from the kubelet per log
	LogByteLimit int64         // byte cap per log
	ExcerptLines int           // distinct log lines copied to the summary and the JSON
	MaxNodePods  int           // pods from other namespaces listed on the pod's node, by memory request
	Access       string        // how the collection authenticated (AccessPersonal, AccessImpersonated or AccessSession); translated into parameters.access
	Timeout      time.Duration // the deadline the caller sets (--timeout), named by MarkTimeout
	Now          func() time.Time
	Msg          i18n.Printer // language of the package text; the zero value is English

	// Progress, when set, is called before each pod of a Deployment is collected.
	Progress func(n, total int, pod string)

	silentMu sync.Mutex
	silent   map[string]time.Time // by node that lost contact: when its kubelet did not answer
}

// New creates a collector with the real API sources.
func New(cs kubernetes.Interface) *Collector {
	return &Collector{
		CS:           cs,
		Logs:         logsViaAPI(cs),
		PodMetrics:   podMetricsViaAPI(cs),
		NodeMetrics:  nodeMetricsViaAPI(cs),
		TailLines:    500,
		LogByteLimit: 5 << 20,
		ExcerptLines: 30,
		MaxNodePods:  5,
		Now:          time.Now,
	}
}

// Fixed notes for whoever reads the package, especially an AI: what missing data means.
// The texts are translated in newRun.
var packageNotes = []evidence.Item{
	{Code: evidence.NoteTimestampsUTC, Text: i18n.N("Timestamps in the JSON are in UTC.")},
	{Code: evidence.NoteEventsExpire, Text: i18n.N("Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.")},
	{Code: evidence.NoteLastTerminationOnly, Text: i18n.N("Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.")},
	{Code: evidence.NoteValuesRedacted, Text: i18n.N("Environment variable values were redacted and known credentials were masked in the logs.")},
	{Code: evidence.NoteFindingsAreHypotheses, Text: i18n.N("Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.")},
}

// Texts for parameters.access, in English; newRun translates them.
var (
	AccessPersonal     = i18n.N("kubeconfig credential, with a client-side read-only guard: GET and HEAD only; no secrets, configmaps, exec, attach, portforward or proxy")
	AccessImpersonated = i18n.N("impersonating triagem (group triagem:read, --impersonate): RBAC get, list and watch on pods, pods/log, events, nodes, persistentvolumeclaims, replicasets and deployments, plus the client-side guard")
	AccessSession      = i18n.N("Rancher session of the person who collected, in the browser, with a client-side read-only guard: GET and HEAD only; no secrets, configmaps, exec, attach, portforward or proxy")
)

// collectRun accumulates what is collected in one call to CollectPod, CollectDeployment or CollectNode.
type collectRun struct {
	p     *evidence.Package
	msg   i18n.Printer
	reads reads
}

func (c *Collector) newRun(kind, target string) *collectRun {
	p := evidence.NewPackage(kind, target, c.Now())
	p.Language = string(c.Msg.Lang())
	access := c.Access
	if access == "" {
		access = AccessPersonal
	}
	p.Parameters = &evidence.Parameters{
		TailLines:    c.TailLines,
		LogByteLimit: c.LogByteLimit,
		ExcerptLines: c.ExcerptLines,
		Access:       c.Msg.T(access),
	}
	for _, n := range packageNotes {
		p.Notes = append(p.Notes, evidence.Item{Code: n.Code, Text: c.Msg.T(n.Text)})
	}
	return &collectRun{p: p, msg: c.Msg, reads: reads{}}
}

func (e *collectRun) addEvents(evs []corev1.Event) {
	for _, ev := range evs {
		e.p.Events = append(e.p.Events, eventFrom(ev))
	}
}

// unread records what could not be read. If the API server did not answer, a later
// collection may read it.
func (e *collectRun) unread(code string, err error, text string) {
	e.p.Gap(code, text)
	e.p.Interrupted = e.p.Interrupted || Temporary(err)
}

// addLogNote records on the container a fact about its logs (empty, never started), with its code.
func (e *collectRun) addLogNote(container, code, note string) {
	if e.p.Pod == nil {
		return
	}
	for i := range e.p.Pod.Containers {
		if e.p.Pod.Containers[i].Name == container {
			if e.p.Pod.Containers[i].LogNote != "" {
				note = e.p.Pod.Containers[i].LogNote + "; " + note
			}
			e.p.Pod.Containers[i].LogNote = note
			e.p.Pod.Containers[i].LogNoteCodes = append(e.p.Pod.Containers[i].LogNoteCodes, code)
		}
	}
}

// finish sorts the events, selects the key facts and applies the rules.
func (e *collectRun) finish() {
	sortEvents(e.p.Events)
	if e.p.Node.LostContact() {
		e.p.Notes = append(e.p.Notes, evidence.Item{Code: evidence.NotePodStatusStale, Text: e.msg.Tf("Node %s lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.", e.p.Node.Name)})
	}
	e.p.KeyFacts = keyFacts(e.p, e.msg)
	e.p.Findings = diagnose.Run(e.p, e.msg)
}

func ptr[T any](v T) *T { return &v }
