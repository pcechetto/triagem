package evidence

// Package file names. They are part of the contract, like the JSON keys.
const (
	SummaryFile  = "summary.md"
	EvidenceFile = "evidence.json"
	RawDir       = "raw"
)

// Stable codes of facts, notes and gaps. They are part of the contract
// (schemaVersion 3): a code never changes meaning; new codes may appear in
// minor versions. All of them are listed in docs/evidence.md.

// Key facts.
const (
	FactPodUnscheduled               = "PodUnscheduled"
	FactContainerAbnormalTermination = "ContainerAbnormalTermination"
	FactContainerWaiting             = "ContainerWaiting"
	FactContainerTerminated          = "ContainerTerminated"
	FactPodConditionFalse            = "PodConditionFalse"
	FactDeploymentReplicasNotReady   = "DeploymentReplicasNotReady"
	FactDeploymentConditionFalse     = "DeploymentConditionFalse"
	FactDeploymentCurrentRevision    = "DeploymentCurrentRevision"
	FactNodeConditionAbnormal        = "NodeConditionAbnormal"
	FactNodeUnschedulable            = "NodeUnschedulable"
	FactWarningEvent                 = "WarningEvent"
	FactLogErrorLines                = "LogErrorLines"
)

// Hypotheses of the rules in internal/diagnose.
const (
	FindingMemoryLimitExceeded   = "MemoryLimitExceeded"
	FindingLivenessProbeFailing  = "LivenessProbeFailing"
	FindingReadinessProbeFailing = "ReadinessProbeFailing"
	FindingImagePullFailing      = "ImagePullFailing"
	FindingContainerCrashing     = "ContainerCrashing"
	FindingPodUnschedulable      = "PodUnschedulable"
)

// Fixed interpretation notes.
const (
	NoteTimestampsUTC       = "TimestampsUTC"
	NoteEventsExpire        = "EventsExpire"
	NoteLastTerminationOnly = "LastTerminationOnly"
	NoteValuesRedacted      = "ValuesRedacted"
	// Retired in v0.4.0, when the rules arrived; no longer emitted.
	NoteReadOnlyNoDiagnosis   = "ReadOnlyNoDiagnosis"
	NoteFindingsAreHypotheses = "FindingsAreHypotheses"
)

// Collection gaps.
const (
	GapRawManifestFailed         = "RawManifestFailed"
	GapEventsNotListed           = "EventsNotListed"
	GapEventsExpired             = "EventsExpired"
	GapInvalidSelector           = "InvalidSelector"
	GapReplicaSetsNotListed      = "ReplicaSetsNotListed"
	GapOwnerNotRead              = "OwnerNotRead"
	GapPodsNotListed             = "PodsNotListed"
	GapPodNotCollected           = "PodNotCollected"
	GapNodeNotRead               = "NodeNotRead"
	GapMetricsUnavailable        = "MetricsUnavailable"
	GapLogUnavailable            = "LogUnavailable"
	GapPodGone                   = "PodGone"
	GapLogsLostWithPod           = "LogsLostWithPod"
	GapClusterVersionUnavailable = "ClusterVersionUnavailable"
)

// Codes lists all codes by group (facts, findings, notes, gaps).
var Codes = map[string][]string{
	"facts": {
		FactPodUnscheduled, FactContainerAbnormalTermination, FactContainerWaiting, FactContainerTerminated,
		FactPodConditionFalse, FactDeploymentReplicasNotReady, FactDeploymentConditionFalse,
		FactDeploymentCurrentRevision, FactNodeConditionAbnormal, FactNodeUnschedulable,
		FactWarningEvent, FactLogErrorLines,
	},
	"findings": {
		FindingMemoryLimitExceeded, FindingLivenessProbeFailing, FindingReadinessProbeFailing,
		FindingImagePullFailing, FindingContainerCrashing, FindingPodUnschedulable,
	},
	"notes": {
		NoteTimestampsUTC, NoteEventsExpire, NoteLastTerminationOnly, NoteValuesRedacted,
		NoteReadOnlyNoDiagnosis, NoteFindingsAreHypotheses,
	},
	"gaps": {
		GapRawManifestFailed, GapEventsNotListed, GapEventsExpired, GapInvalidSelector,
		GapReplicaSetsNotListed, GapOwnerNotRead, GapPodsNotListed, GapPodNotCollected,
		GapNodeNotRead, GapMetricsUnavailable, GapLogUnavailable, GapPodGone,
		GapLogsLostWithPod, GapClusterVersionUnavailable,
	},
}
