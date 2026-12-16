package evidence

// Package file names. They are part of the contract, like the JSON keys.
const (
	SummaryFile  = "summary.md"
	EvidenceFile = "evidence.json"
	RawDir       = "raw"
)

// Stable codes of facts, notes and gaps. They are part of the contract
// (schemaVersion 3): a code never changes meaning; new codes may appear in
// minor versions. All of them are listed in docs/evidencias.md.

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

// Fixed interpretation notes.
const (
	NoteTimestampsUTC       = "TimestampsUTC"
	NoteEventsExpire        = "EventsExpire"
	NoteLastTerminationOnly = "LastTerminationOnly"
	NoteValuesRedacted      = "ValuesRedacted"
	NoteReadOnlyNoDiagnosis = "ReadOnlyNoDiagnosis"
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

// Codes lists all codes by group (facts, notes, gaps).
var Codes = map[string][]string{
	"fatos": {
		FactPodUnscheduled, FactContainerAbnormalTermination, FactContainerWaiting, FactContainerTerminated,
		FactPodConditionFalse, FactDeploymentReplicasNotReady, FactDeploymentConditionFalse,
		FactDeploymentCurrentRevision, FactNodeConditionAbnormal, FactNodeUnschedulable,
		FactWarningEvent, FactLogErrorLines,
	},
	"notas": {
		NoteTimestampsUTC, NoteEventsExpire, NoteLastTerminationOnly, NoteValuesRedacted, NoteReadOnlyNoDiagnosis,
	},
	"lacunas": {
		GapRawManifestFailed, GapEventsNotListed, GapEventsExpired, GapInvalidSelector,
		GapReplicaSetsNotListed, GapOwnerNotRead, GapPodsNotListed, GapPodNotCollected,
		GapNodeNotRead, GapMetricsUnavailable, GapLogUnavailable, GapPodGone,
		GapLogsLostWithPod, GapClusterVersionUnavailable,
	},
}
