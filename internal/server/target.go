package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/pcechetto/triagem/internal/collect"
	"github.com/pcechetto/triagem/internal/evidence"
)

// KindNode complements collect.KindAuto, KindPod and KindDeploy.
const KindNode = "node"

// Target is what an alert asks to collect. Namespace may be empty: the
// collection then searches all namespaces.
type Target struct{ Kind, Namespace, Name string }

func (t Target) String() string {
	if t.Namespace == "" {
		return t.Kind + " " + t.Name
	}
	return t.Kind + " " + t.Namespace + "/" + t.Name
}

// workload groups targets that would produce nearly the same package: the pods
// of a Deployment (derived from the name) and the Deployment itself.
func (t Target) workload() string {
	if t.Kind == KindNode {
		return "node/" + t.Name
	}
	name := t.Name
	if t.Kind != collect.KindDeploy {
		if o, ok := collect.DigitsOwner(name); ok {
			name = o // probably the Job of a CronJob, which may have the name of a Deployment
		} else if d, ok := collect.DeploymentFromPod(name); ok {
			name = d
		} else if base, ok := collect.TruncatedPodBase(name); ok {
			name = base // a long Deployment name: the pods of one ReplicaSet share it
		}
	}
	return "ns/" + t.Namespace + "/" + name
}

// validate accepts only names that can exist in Kubernetes. The values come from
// outside, and a macro the monitoring tool did not expand ({HOST.NAME}) stops here.
func (t Target) validate() error {
	switch t.Kind {
	case collect.KindAuto, collect.KindPod, collect.KindDeploy, KindNode:
	default:
		return errors.New("invalid kind: use auto, pod, deploy or node")
	}
	if t.Name == "" {
		return errors.New("empty target")
	}
	if len(validation.IsDNS1123Subdomain(t.Name)) > 0 {
		return errors.New("the target is not a valid Kubernetes name")
	}
	if t.Namespace != "" && len(validation.IsDNS1123Label(t.Namespace)) > 0 {
		return errors.New("the namespace is not a valid Kubernetes name")
	}
	return nil
}

// alert is one request to collect, already independent of the source format.
type alert struct {
	target  Target
	trigger evidence.Trigger
	skip    string // reason not to collect; empty: collect
	tries   int    // collections of it that failed
	partial int    // gaps of its package, if the collection was interrupted
}

// firingID identifies the alert while it keeps firing. Without the time it started,
// the same alert may be a new problem, so it has none.
func (a alert) firingID() (id firingID, ok bool) {
	if a.trigger.StartsAt == nil {
		return firingID{}, false
	}
	return firingID{a.target, a.trigger.Alert, a.trigger.StartsAt.UnixNano()}, true
}

// aboutPod is the alert once its target is known to be this pod: the generic format may
// not say the kind nor the namespace. What happens to the copy does not change a.
func (a alert) aboutPod(target string) *alert {
	ns, name, _ := strings.Cut(target, "/")
	a.target, a.partial = Target{collect.KindPod, ns, name}, 0
	return &a
}

// amPayload is the webhook format of Alertmanager (version 4), with the fields used here.
// https://prometheus.io/docs/alerting/latest/configuration/#webhook_config
type amPayload struct {
	Version string    `json:"version"`
	Alerts  []amAlert `json:"alerts"`
}

type amAlert struct {
	Status      string            `json:"status"`
	Labels      map[string]string `json:"labels"`
	StartsAt    time.Time         `json:"startsAt"`
	Fingerprint string            `json:"fingerprint"`
}

func parseAlertmanager(body []byte, now time.Time) ([]alert, error) {
	var p amPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return nil, errors.New("invalid JSON")
	}
	if p.Version != "4" {
		return nil, fmt.Errorf("unsupported Alertmanager payload version %q: expected 4", collect.SafeText(p.Version))
	}
	out := make([]alert, 0, len(p.Alerts))
	for _, a := range p.Alerts {
		al := alert{trigger: evidence.Trigger{
			Source: "alertmanager", Alert: collect.SafeText(a.Labels["alertname"]), ID: collect.SafeText(a.Fingerprint),
			ReceivedAt: now.UTC(), Labels: collect.SafeLabels(a.Labels),
		}}
		if !a.StartsAt.IsZero() {
			s := a.StartsAt.UTC()
			al.trigger.StartsAt = &s
		}
		t, reason := targetFromLabels(a.Labels)
		al.target = t
		switch {
		case a.Status != "firing":
			al.skip = "alert is not firing"
		case reason != "":
			al.skip = reason
		default:
			if err := t.validate(); err != nil {
				al.skip = err.Error()
			}
		}
		out = append(out, al)
	}
	return out, nil
}

// exporterPod recognizes the pod of the exporter that produced the metric.
// Prometheus adds the labels of the scraped pod to metrics that have none, so an
// alert about a Deployment or a node often arrives with
// pod="kube-state-metrics-...", which is not what the alert is about.
var exporterPod = regexp.MustCompile(`kube-state-metrics|node-exporter`)

// otherObjects are the labels with which kube-state-metrics names the objects that
// triagem does not collect, and their kinds. Alerts about their pods have the pod.
var otherObjects = [][2]string{
	{"statefulset", "StatefulSet"}, {"daemonset", "DaemonSet"}, {"job_name", "Job"}, {"cronjob", "CronJob"},
	{"horizontalpodautoscaler", "HorizontalPodAutoscaler"}, {"poddisruptionbudget", "PodDisruptionBudget"},
	{"replicaset", "ReplicaSet"}, {"replicationcontroller", "ReplicationController"},
	{"persistentvolumeclaim", "PersistentVolumeClaim"}, {"persistentvolume", "PersistentVolume"},
	{"resourcequota", "ResourceQuota"}, {"ingress", "Ingress"},
}

// targetFromLabels picks the target: the pod, the Deployment or the node. Without
// one, it returns the reason. The exported_ labels win: without honor_labels,
// Prometheus renames the labels of the metric to exported_* and keeps namespace and
// pod for the exporter, so exported_namespace never goes with pod.
func targetFromLabels(l map[string]string) (t Target, reason string) {
	other := ""
	for _, o := range otherObjects {
		if l[o[0]] != "" {
			other = o[1]
			break
		}
	}
	ns, pod, deploy, node := l["namespace"], l["pod"], l["deployment"], l["node"]
	if exporterPod.MatchString(pod) && (deploy != "" || node != "" || other != "") {
		pod = ""
	}
	if e := l["exported_namespace"]; e != "" {
		ns, pod = e, ""
	}
	if e := l["exported_pod"]; e != "" {
		pod = e
	}
	switch {
	case pod != "" && ns != "":
		return Target{collect.KindPod, ns, pod}, ""
	case deploy != "" && ns != "":
		return Target{collect.KindDeploy, ns, deploy}, ""
	case node != "":
		return Target{KindNode, "", node}, ""
	case other != "":
		return Target{}, "the alert is about an object that is not collected (" + other + "): only pods, Deployments and nodes are"
	}
	return Target{}, "no target in the labels: expected namespace and pod, namespace and deployment, or node"
}

// genericPayload is the format for tools where the user writes the JSON, such as
// Zabbix and Datadog.
type genericPayload struct {
	Target    string            `json:"target"` // <namespace>/<name> or <name>
	Namespace string            `json:"namespace"`
	Kind      string            `json:"kind"` // auto (default), pod, deploy or node
	Alert     string            `json:"alert"`
	ID        string            `json:"id"`
	Labels    map[string]string `json:"labels"`
}

func parseGeneric(body []byte, now time.Time) (alert, error) {
	var p genericPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return alert{}, errors.New("invalid JSON")
	}
	t := Target{Kind: p.Kind, Namespace: strings.TrimSpace(p.Namespace), Name: strings.TrimSpace(p.Target)}
	if t.Kind == "" {
		t.Kind = collect.KindAuto
	}
	if ns, name, ok := strings.Cut(t.Name, "/"); ok {
		if t.Namespace != "" && t.Namespace != ns {
			return alert{}, errors.New("conflicting namespace in target and namespace")
		}
		t.Namespace, t.Name = ns, name
	}
	if err := t.validate(); err != nil {
		return alert{}, err
	}
	if t.Kind == KindNode && t.Namespace != "" {
		return alert{}, errors.New("a node has no namespace")
	}
	return alert{target: t, trigger: evidence.Trigger{
		Source: "webhook", Alert: collect.SafeText(p.Alert), ID: collect.SafeText(p.ID),
		ReceivedAt: now.UTC(), Labels: collect.SafeLabels(p.Labels),
	}}, nil
}
