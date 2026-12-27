// Package evidence defines the evidence package produced by a collection.
// It is the single data source for evidence.json and summary.md. It holds
// observed facts and, apart from them, the hypotheses of fixed rules (Findings),
// each citing the facts it rests on.
package evidence

import (
	"path"
	"regexp"
	"slices"
	"time"
)

// SchemaVersion changes when the evidence.json format breaks compatibility.
// 3: keys and file names in English; code in facts, notes and gaps.
// Additions that old readers can ignore (such as findings, in v0.4.0) keep the version.
const SchemaVersion = 3

// Package is the result of a collection. All times are in UTC.
type Package struct {
	SchemaVersion  int         `json:"schemaVersion"`
	Language       string      `json:"language"` // language of the text fields, e.g. en, pt-BR
	Kind           string      `json:"kind"`     // "pod", "deploy" or "node"
	Target         string      `json:"target"`
	CollectedAt    time.Time   `json:"collectedAt"`
	Context        string      `json:"context,omitempty"`
	ClusterVersion string      `json:"clusterVersion,omitempty"`
	CLIVersion     string      `json:"cliVersion,omitempty"`
	Resolution     *Resolution `json:"resolution,omitempty"`
	Trigger        *Trigger    `json:"trigger,omitempty"` // only in packages collected by triagem serve
	Parameters     *Parameters `json:"parameters,omitempty"`
	Notes          []Item      `json:"notes,omitempty"`
	KeyFacts       []Fact      `json:"keyFacts"`
	Findings       []Finding   `json:"findings"`
	Pod            *Pod        `json:"pod,omitempty"`
	Deployment     *Deployment `json:"deployment,omitempty"`
	Node           *Node       `json:"node,omitempty"`
	Events         []Event     `json:"events"`
	Logs           []Log       `json:"logs,omitempty"`
	Gaps           []Item      `json:"gaps"`
	RawFiles       []string    `json:"rawFiles"`
	SubpackageDirs []string    `json:"subpackages,omitempty"`

	// Raw files to write under raw/, in the order they were collected.
	Files []File `json:"-"`
	// Child packages (e.g. one per pod of a deployment), written to Dir.
	Subpackages []Subpackage `json:"-"`
	// The API server stopped answering during the collection, besides logs and metrics,
	// which fail for other reasons. The gaps say what is missing.
	Interrupted bool `json:"-"`
}

// Fact is a selection of what is already in the package (abnormal termination,
// bad condition, aggregated Warning event), put at the top for the reader. It is
// not a diagnosis. Code is stable (see codes.go): automation and rules use Code
// and the structured fields; Text is for reading and may change wording or language.
type Fact struct {
	Code      string     `json:"code"`
	Category  string     `json:"category"`            // container, pod, deployment, node, event, log
	Object    string     `json:"object,omitempty"`    // Kind/name, e.g. Pod/api-1, Node/n1
	Container string     `json:"container,omitempty"` // container and log facts
	Condition string     `json:"condition,omitempty"` // condition type, e.g. Ready
	Reason    string     `json:"reason,omitempty"`    // Kubernetes reason, e.g. OOMKilled
	Text      string     `json:"text"`
	At        *time.Time `json:"at,omitempty"`
}

// Finding is a hypothesis raised by a fixed rule (internal/diagnose) from the
// package data. It is not a confirmed root cause: Evidence cites every value it
// rests on, so a person can check it. Code is stable (see codes.go); Text and
// NextSteps are for reading and may change wording or language.
type Finding struct {
	Code      string     `json:"code"`
	Object    string     `json:"object"`              // Kind/name, e.g. Pod/api-1
	Container string     `json:"container,omitempty"` // when the rule is about one container
	Text      string     `json:"text"`
	Evidence  []Citation `json:"evidence"`
	NextSteps []string   `json:"nextSteps"` // read-only checks, e.g. kubectl get, describe, logs
}

// Citation points to one value in the package that supports a finding.
type Citation struct {
	File  string `json:"file"`           // relative to the package: evidence.json or raw/...
	Path  string `json:"path,omitempty"` // JSON pointer (RFC 6901) in evidence.json, or L<n> in a raw text file
	Value string `json:"value"`          // the value as it appears there (long texts truncated)
}

// Item is a note or a gap: a stable code plus text for reading.
type Item struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// Parameters records the collection limits, so the reader knows what may be missing.
type Parameters struct {
	TailLines    int64  `json:"tailLines"`
	LogByteLimit int64  `json:"logByteLimit"`
	ExcerptLines int    `json:"excerptLines"`
	MaxPods      int    `json:"maxPods,omitempty"`
	Access       string `json:"access"`
}

type Subpackage struct {
	Dir     string // relative to the parent package, e.g. pods/<pod>
	Package *Package
}

// Alerts is the content of alerts.json, which triagem serve adds to the package of a
// node that lost contact: the alerts about its pods that have no package of their own.
type Alerts struct {
	Alerts []CoveredAlert `json:"alerts"`
}

type CoveredAlert struct {
	Kind       string     `json:"kind"`   // of the target
	Target     string     `json:"target"` // <namespace>/<name>, or the name of a node
	Source     string     `json:"source"`
	Alert      string     `json:"alert,omitempty"`
	ID         string     `json:"id,omitempty"`
	StartsAt   *time.Time `json:"startsAt,omitempty"`
	ReceivedAt time.Time  `json:"receivedAt"`
}

// Trigger is the alert that started the collection, when it came from the
// webhook (triagem serve). Its values come from outside the cluster: they are
// masked, truncated and never used as evidence by the rules.
type Trigger struct {
	Source     string            `json:"source"`          // alertmanager or webhook
	Alert      string            `json:"alert,omitempty"` // alert name
	ID         string            `json:"id,omitempty"`    // alert id at the source, e.g. the Alertmanager fingerprint
	StartsAt   *time.Time        `json:"startsAt,omitempty"`
	ReceivedAt time.Time         `json:"receivedAt"`
	Labels     map[string]string `json:"labels,omitempty"`
}

// Resolution records how the input (e.g. the alert text) became the collected target.
type Resolution struct {
	Input    string   `json:"input"`
	Resolved string   `json:"resolved"`
	Steps    []string `json:"steps"`
	// NotCollected names other objects with the target's name in the same
	// namespace, left out because the pod comes first: "Deployment shop/web".
	NotCollected []string `json:"notCollected,omitempty"`
}

// AddSubpackage attaches a child package to be written to dir.
func (p *Package) AddSubpackage(dir string, sp *Package) {
	p.Subpackages = append(p.Subpackages, Subpackage{Dir: dir, Package: sp})
	p.SubpackageDirs = append(p.SubpackageDirs, dir)
}

type Deployment struct {
	Namespace    string              `json:"namespace"`
	Name         string              `json:"name"`
	UID          string              `json:"uid"`
	Revision     string              `json:"revision,omitempty"`
	Strategy     string              `json:"strategy,omitempty"`
	CreatedAt    time.Time           `json:"createdAt"`
	Desired      int32               `json:"desired"`
	Ready        int32               `json:"ready"`
	Updated      int32               `json:"updated"`
	Available    int32               `json:"available"`
	Unavailable  int32               `json:"unavailable"`
	Conditions   []Condition         `json:"conditions"`
	ReplicaSets  []ReplicaSetSummary `json:"replicaSets"` // newest revision first
	PodsTotal    int                 `json:"podsTotal"`
	PodsActive   int                 `json:"podsActive"` // that did not end and are not being deleted
	PodGroups    []PodGroup          `json:"podGroups,omitempty"`
	PodSelection string              `json:"podSelection"`
	SelectedPods []PodSummary        `json:"selectedPods"`
}

// PodGroup counts the pods of the Deployment, collected or not, that are in the same state, by
// the same reason, in the same revision and on the same node.
type PodGroup struct {
	State    string `json:"state"`              // one of PodStates
	Reason   string `json:"reason,omitempty"`   // from Kubernetes, e.g. CrashLoopBackOff, Unschedulable, Evicted
	Revision string `json:"revision,omitempty"` // empty when the ReplicaSets were not listed
	Node     string `json:"node,omitempty"`     // empty when the pod was not scheduled
	Count    int    `json:"count"`
}

type ReplicaSetSummary struct {
	Name      string    `json:"name"`
	Revision  string    `json:"revision,omitempty"`
	Current   bool      `json:"current"`
	Images    []string  `json:"images"`
	Desired   int32     `json:"desired"`
	Ready     int32     `json:"ready"`
	CreatedAt time.Time `json:"createdAt"`
}

// File is a raw artifact; Name is relative to the raw/ directory.
type File struct {
	Name    string
	Content []byte
}

// NewPackage creates an empty package with the collection time normalized to UTC.
func NewPackage(kind, target string, collectedAt time.Time) *Package {
	return &Package{
		SchemaVersion: SchemaVersion,
		Kind:          kind,
		Target:        target,
		CollectedAt:   collectedAt.UTC().Truncate(time.Second),
		Findings:      []Finding{},
		Events:        []Event{},
		Gaps:          []Item{},
	}
}

// Gap records something that could not be collected. A gap is not a fatal error.
// code is one of the Gap* constants in codes.go; text is already in the package language.
func (p *Package) Gap(code, text string) {
	p.Gaps = append(p.Gaps, Item{Code: code, Text: text})
}

// PodGap is a gap of the packages of the pods of a Deployment, in podGaps[] of evidence.json.
type PodGap struct {
	Item
	Pods []string `json:"pods"`
}

// PodGaps returns the gaps of the subpackages, the same one of many pods only once. They are
// not in Gaps, where a code is about the Deployment: PodsNotListed of a pod is about its node.
func (p *Package) PodGaps() []PodGap {
	var gaps []PodGap
	for _, sp := range p.Subpackages {
		pod := path.Base(sp.Dir)
		for _, g := range sp.Package.Gaps {
			i := slices.IndexFunc(gaps, func(other PodGap) bool { return other.Item == g })
			if i < 0 {
				i = len(gaps)
				gaps = append(gaps, PodGap{Item: g})
			}
			if !slices.Contains(gaps[i].Pods, pod) {
				gaps[i].Pods = append(gaps[i].Pods, pod)
			}
		}
	}
	return gaps
}

// HasGap reports whether there is already a gap with the code.
func (p *Package) HasGap(code string) bool {
	for _, l := range p.Gaps {
		if l.Code == code {
			return true
		}
	}
	return false
}

// AddFile stores a raw artifact and records its path in the JSON.
func (p *Package) AddFile(name string, content []byte) {
	p.Files = append(p.Files, File{Name: name, Content: content})
	p.RawFiles = append(p.RawFiles, RawDir+"/"+name)
}

type Pod struct {
	Namespace         string            `json:"namespace"`
	Name              string            `json:"name"`
	UID               string            `json:"uid"`
	Phase             string            `json:"phase"`
	Reason            string            `json:"reason,omitempty"`
	Message           string            `json:"message,omitempty"`
	Ready             string            `json:"ready"` // ready containers, counted like kubectl's READY (regular ones and native sidecars), e.g. "1/2"
	NodeName          string            `json:"nodeName,omitempty"`
	QoS               string            `json:"qos,omitempty"`
	Limits            map[string]string `json:"limits,omitempty"` // of the pod as a whole (spec.resources), beside the ones of its containers
	CreatedAt         time.Time         `json:"createdAt"`
	DeletionTimestamp *time.Time        `json:"deletionTimestamp,omitempty"` // being deleted (Terminating in kubectl): when its grace period ends
	Finalizers        []string          `json:"finalizers,omitempty"`        // only while being deleted: the API server keeps the pod until they are taken out
	Owners            []Owner           `json:"owners,omitempty"`            // from the closest to the farthest
	Conditions        []Condition       `json:"conditions"`
	Containers        []Container       `json:"containers"`
	Claims            []Claim           `json:"claims,omitempty"` // PersistentVolumeClaims of the pod's volumes, in volume order
	Metrics           *PodMetrics       `json:"metrics,omitempty"`
}

// Claim is a PersistentVolumeClaim a pod volume uses (persistentVolumeClaim or
// ephemeral). Missing: the claim does not exist. When it could not be read, only
// Name and Volume are filled and a ClaimNotRead gap explains why.
type Claim struct {
	Name         string   `json:"name"`
	Volume       string   `json:"volume"` // name of the volume in the pod spec
	Missing      bool     `json:"missing,omitempty"`
	Phase        string   `json:"phase,omitempty"` // Pending, Bound or Lost
	StorageClass string   `json:"storageClass,omitempty"`
	AccessModes  []string `json:"accessModes,omitempty"`
	Requested    string   `json:"requested,omitempty"`  // spec.resources.requests.storage
	Capacity     string   `json:"capacity,omitempty"`   // status.capacity.storage, once bound
	VolumeName   string   `json:"volumeName,omitempty"` // bound PersistentVolume
	HeldBy       []Holder `json:"heldBy,omitempty"`     // pods the volume is still attached for, on another node
}

// Holder is a pod that keeps a volume attached to its node, so the volume cannot be
// attached to the node of the collected pod. Kubernetes names it in an event.
type Holder struct {
	Pod               string     `json:"pod"`
	Phase             string     `json:"phase"`
	Owner             string     `json:"owner,omitempty"` // Kind/name of its controller; the Deployment, for a ReplicaSet of one
	Node              string     `json:"node,omitempty"`
	NodeReady         string     `json:"nodeReady,omitempty"` // True, False or Unknown (lost contact)
	DeletionTimestamp *time.Time `json:"deletionTimestamp,omitempty"`
}

type Owner struct {
	Kind      string     `json:"kind"`
	Name      string     `json:"name"`
	Detail    string     `json:"detail,omitempty"`
	Revision  string     `json:"revision,omitempty"`
	Images    []string   `json:"images,omitempty"`
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// Replicas of a ReplicaSet or Deployment that was read; Updated only of a Deployment.
	Desired *int32 `json:"desired,omitempty"`
	Ready   *int32 `json:"ready,omitempty"`
	Updated *int32 `json:"updated,omitempty"`
}

type Condition struct {
	Type           string     `json:"type"`
	Status         string     `json:"status"`
	Reason         string     `json:"reason,omitempty"`
	Message        string     `json:"message,omitempty"`
	LastTransition *time.Time `json:"lastTransition,omitempty"`
}

type Container struct {
	Name            string            `json:"name"`
	Init            bool              `json:"init,omitempty"`
	Sidecar         bool              `json:"sidecar,omitempty"` // native sidecar: an init container with restartPolicy Always
	Image           string            `json:"image"`
	ImageID         string            `json:"imageId,omitempty"` // digest actually running
	Ready           bool              `json:"ready"`
	RestartCount    int32             `json:"restartCount"`
	State           State             `json:"state"`
	LastTermination *Termination      `json:"lastTermination,omitempty"` // lastState.terminated
	Requests        map[string]string `json:"requests,omitempty"`
	Limits          map[string]string `json:"limits,omitempty"`
	Probes          []Probe           `json:"probes,omitempty"`
	Env             []EnvRef          `json:"env,omitempty"`          // names and sources; never values
	LogNote         string            `json:"logNote,omitempty"`      // e.g. never started, log empty
	LogNoteCodes    []string          `json:"logNoteCodes,omitempty"` // the LogNote* codes of logNote
}

type Probe struct {
	Type             string `json:"type"`   // liveness, readiness, startup
	Action           string `json:"action"` // e.g. httpGet :80/healthz, exec cat /tmp/ready
	InitialDelay     int32  `json:"initialDelaySeconds"`
	Period           int32  `json:"periodSeconds"`
	Timeout          int32  `json:"timeoutSeconds"`
	SuccessThreshold int32  `json:"successThreshold"`
	FailureThreshold int32  `json:"failureThreshold"`
}

type EnvRef struct {
	Name   string `json:"name"`
	Source string `json:"source"` // literal, redacted; literal, empty; secret <name>/<key>, configMap ..., fieldRef ..., resourceFieldRef ..., fileKeyRef <volume>/<path>/<key>; unknown
}

// State mirrors containerStatus.state. Type: running, waiting, terminated or unknown.
type State struct {
	Type        string       `json:"type"`
	Reason      string       `json:"reason,omitempty"`
	Message     string       `json:"message,omitempty"`
	StartedAt   *time.Time   `json:"startedAt,omitempty"`
	Termination *Termination `json:"termination,omitempty"`
}

type Termination struct {
	Reason     string     `json:"reason,omitempty"`
	Message    string     `json:"message,omitempty"`
	ExitCode   int32      `json:"exitCode"`
	Signal     int32      `json:"signal,omitempty"`
	StartedAt  *time.Time `json:"startedAt,omitempty"`
	FinishedAt *time.Time `json:"finishedAt,omitempty"`
}

type Event struct {
	Object string `json:"object"` // e.g. Pod/name, ReplicaSet/name, Node/name
	// Container is the container of the pod that the event is about. It is empty when the
	// event is about the whole pod, or does not tell which one.
	Container string     `json:"container,omitempty"`
	Type      string     `json:"type"` // Normal or Warning
	Reason    string     `json:"reason"`
	Message   string     `json:"message"`
	Source    string     `json:"source,omitempty"`
	Count     int32      `json:"count"`
	FirstSeen *time.Time `json:"firstSeen,omitempty"`
	LastSeen  *time.Time `json:"lastSeen,omitempty"`
}

// CombinedEvents starts the message of an event into which client-go writes many similar
// ones. The rest of the message is the one of the latest.
const CombinedEvents = "(combined from similar events): "

// At returns the latest known time of the event.
func (e Event) At() time.Time {
	if e.LastSeen != nil {
		return *e.LastSeen
	}
	if e.FirstSeen != nil {
		return *e.FirstSeen
	}
	return time.Time{}
}

type Log struct {
	Container  string   `json:"container"`
	Previous   bool     `json:"previous"`
	File       string   `json:"file"`
	Bytes      int      `json:"bytes"`
	Lines      int      `json:"lines"`
	Excerpt    []string `json:"excerpt"`              // last lines, repeats condensed
	ErrorLines []string `json:"errorLines,omitempty"` // error lines outside the excerpt, "L<n>: text"
	// ErrorLineCount counts the error lines of the whole collected log, those in the excerpt
	// and every repeat included.
	ErrorLineCount int `json:"errorLineCount"`
	// SameAsPrevious: the current excerpt and error lines repeat the previous run's
	// (ignoring timestamps) and were omitted; common in a restart loop.
	SameAsPrevious bool `json:"sameAsPrevious,omitempty"`
}

type Node struct {
	Name          string            `json:"name"`
	Unschedulable bool              `json:"unschedulable,omitempty"`
	Conditions    []Condition       `json:"conditions"`
	Capacity      map[string]string `json:"capacity,omitempty"`
	Allocatable   map[string]string `json:"allocatable,omitempty"`
	Taints        []string          `json:"taints,omitempty"`
	Info          *NodeInfo         `json:"info,omitempty"`
	Allocation    []Allocation      `json:"allocation,omitempty"`
	Pods          []PodSummary      `json:"pods,omitempty"` // sorted by restarts, descending
	PodSelection  string            `json:"podSelection,omitempty"`
	PodsOmitted   int               `json:"podsOmitted,omitempty"`
	Metrics       *NodeMetrics      `json:"metrics,omitempty"`
}

// LostContact tells whether the control plane stopped hearing from the node's
// kubelet (Ready=Unknown): the statuses of its pods are then the last ones
// reported. With Ready=False the kubelet still reports. A nil node did not.
func (n *Node) LostContact() bool {
	if n == nil {
		return false
	}
	for _, c := range n.Conditions {
		if c.Type == "Ready" {
			return c.Status == "Unknown"
		}
	}
	return false
}

type NodeInfo struct {
	Kernel       string `json:"kernel,omitempty"`
	OS           string `json:"os,omitempty"`
	Kubelet      string `json:"kubelet,omitempty"`
	Runtime      string `json:"runtime,omitempty"`
	Architecture string `json:"architecture,omitempty"`
}

// Allocation compares the sum of requests and limits of non-terminated pods with allocatable.
type Allocation struct {
	Resource    string  `json:"resource"`
	Allocatable string  `json:"allocatable"`
	Requests    string  `json:"requests"`
	PctRequests float64 `json:"pctRequests"`
	Limits      string  `json:"limits,omitempty"`
	PctLimits   float64 `json:"pctLimits,omitempty"`
}

type PodSummary struct {
	Namespace     string `json:"namespace"`
	Name          string `json:"name"`
	Phase         string `json:"phase"`
	Ready         string `json:"ready"`
	Restarts      int32  `json:"restarts"`
	LastReason    string `json:"lastReason,omitempty"`
	MemoryRequest string `json:"memoryRequest,omitempty"`
	// Deleting: the pod has a deletionTimestamp, which kubectl shows as Terminating.
	Deleting bool `json:"deleting,omitempty"`
}

// networkAgent matches the pods of the DaemonSets that keep the network plugin (CNI)
// working on a node: the name of the DaemonSet and the suffix of the pod. The operators
// and controllers of the same plugins run only once in the cluster and are left out.
var networkAgent = regexp.MustCompile(`^(?:aws-node|calico-node|canal|rke2-canal|cilium|kube-flannel(?:-ds)?|kindnet|weave-net|antrea-agent|kube-router|(?:kube-|rke2-)?multus(?:-ds)?)-[a-z0-9]{5}$`)

// NetworkPlugin tells whether the pod is the agent of a known network plugin on its
// node. The list of names is not complete: false does not mean that it is not one.
func (p PodSummary) NetworkPlugin() bool { return networkAgent.MatchString(p.Name) }

type PodMetrics struct {
	Timestamp  time.Time                    `json:"timestamp"`
	Window     string                       `json:"window,omitempty"`
	Containers map[string]map[string]string `json:"containers"` // container -> resource -> usage
}

type NodeMetrics struct {
	Timestamp time.Time         `json:"timestamp"`
	Window    string            `json:"window,omitempty"`
	Usage     map[string]string `json:"usage"`
}
