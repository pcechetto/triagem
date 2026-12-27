package evidence

// Package file names. They are part of the contract, like the JSON keys.
const (
	SummaryFile  = "summary.md"
	EvidenceFile = "evidence.json"
	AlertsFile   = "alerts.json"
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
	FactPodStatusReason              = "PodStatusReason"
	FactClaimNotBound                = "ClaimNotBound"
	FactDeploymentReplicasNotReady   = "DeploymentReplicasNotReady"
	FactDeploymentConditionFalse     = "DeploymentConditionFalse"
	FactDeploymentCurrentRevision    = "DeploymentCurrentRevision"
	FactNodeConditionAbnormal        = "NodeConditionAbnormal"
	FactNodeUnschedulable            = "NodeUnschedulable"
	FactWarningEvent                 = "WarningEvent"
	FactLogErrorLines                = "LogErrorLines"
	FactLivenessProbeNotRun          = "LivenessProbeNotRun"
)

// Hypotheses of the rules in internal/diagnose.
const (
	FindingMemoryLimitExceeded       = "MemoryLimitExceeded"
	FindingLivenessProbeFailing      = "LivenessProbeFailing"
	FindingReadinessProbeFailing     = "ReadinessProbeFailing"
	FindingImagePullFailing          = "ImagePullFailing"
	FindingContainerCrashing         = "ContainerCrashing"
	FindingPodUnschedulable          = "PodUnschedulable"
	FindingVolumeClaimNotBound       = "VolumeClaimNotBound"
	FindingPodEvicted                = "PodEvicted"
	FindingNodeUnderPressure         = "NodeUnderPressure"
	FindingConfigMapOrSecretMissing  = "ConfigMapOrSecretMissing"
	FindingInitContainerNotFinishing = "InitContainerNotFinishing"
	FindingStartupProbeFailing       = "StartupProbeFailing"
	FindingContainerCompletesInLoop  = "ContainerCompletesInLoop"
	FindingNodeNotReady              = "NodeNotReady"
	FindingVolumeNotMounting         = "VolumeNotMounting"
	FindingPodSandboxFailing         = "PodSandboxFailing"
	FindingPodCreationFailing        = "PodCreationFailing"
	FindingContainerNotStarting      = "ContainerNotStarting"
	FindingContainerExitedWithError  = "ContainerExitedWithError"
	FindingSidecarNotStarted         = "SidecarNotStarted"
	FindingReadinessGateNotMet       = "ReadinessGateNotMet"
	FindingRemovalHeldByFinalizer    = "RemovalHeldByFinalizer"
)

// Fixed interpretation notes.
const (
	NoteTimestampsUTC       = "TimestampsUTC"
	NoteEventsExpire        = "EventsExpire"
	NoteLastTerminationOnly = "LastTerminationOnly"
	NoteValuesRedacted      = "ValuesRedacted"
	NotePodStatusStale      = "PodStatusStale" // only when a node lost contact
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
	GapClaimNotRead              = "ClaimNotRead"
	GapVolumeHolderNotRead       = "VolumeHolderNotRead"
	GapMetricsUnavailable        = "MetricsUnavailable"
	GapLogUnavailable            = "LogUnavailable"
	GapLogStartOmitted           = "LogStartOmitted"
	GapLogEndMissing             = "LogEndMissing"
	GapEphemeralContainerOmitted = "EphemeralContainerOmitted"
	GapPodGone                   = "PodGone"
	GapLogsLostWithPod           = "LogsLostWithPod"
	GapClusterVersionUnavailable = "ClusterVersionUnavailable"
)

// Why a container has no log, in pod.containers[].logNoteCodes. It is not a gap: there was
// nothing to collect.
const (
	LogNoteNeverStarted     = "ContainerNeverStarted"
	LogNotePostStartRunning = "PostStartHookRunning"
	LogNoteCurrentEmpty     = "CurrentLogEmpty"
	LogNotePreviousEmpty    = "PreviousLogEmpty"
)

// States of the pods of a Deployment, in deployment.podGroups. A pod has only one: the first
// that applies, in the order of severity() in internal/collect.
const (
	PodStateWaiting           = "Waiting"
	PodStatePending           = "Pending"
	PodStateNotReady          = "NotReady"
	PodStateNotReadyRestarted = "NotReadyRestarted"
	PodStateDeletionStuck     = "DeletionStuck"
	PodStateRestarted         = "Restarted"
	PodStateEnded             = "Ended"
	PodStateDeleting          = "Deleting"
	PodStateReady             = "Ready"
)

// PodStates is the order of the states in deployment.podGroups: the problems of now first.
var PodStates = []string{
	PodStateWaiting, PodStatePending, PodStateNotReady, PodStateNotReadyRestarted, PodStateDeletionStuck,
	PodStateRestarted, PodStateEnded, PodStateDeleting, PodStateReady,
}

// Codes lists all codes by group.
var Codes = map[string][]string{
	"podStates": PodStates,
	"logNotes":  {LogNoteNeverStarted, LogNotePostStartRunning, LogNoteCurrentEmpty, LogNotePreviousEmpty},
	"facts": {
		FactPodUnscheduled, FactContainerAbnormalTermination, FactContainerWaiting, FactContainerTerminated,
		FactPodConditionFalse, FactPodStatusReason, FactClaimNotBound, FactDeploymentReplicasNotReady,
		FactDeploymentConditionFalse, FactDeploymentCurrentRevision, FactNodeConditionAbnormal, FactNodeUnschedulable,
		FactWarningEvent, FactLogErrorLines, FactLivenessProbeNotRun,
	},
	"findings": {
		FindingMemoryLimitExceeded, FindingLivenessProbeFailing, FindingReadinessProbeFailing,
		FindingImagePullFailing, FindingContainerCrashing, FindingPodUnschedulable,
		FindingVolumeClaimNotBound, FindingPodEvicted, FindingNodeUnderPressure,
		FindingConfigMapOrSecretMissing, FindingInitContainerNotFinishing, FindingStartupProbeFailing,
		FindingContainerCompletesInLoop, FindingNodeNotReady, FindingVolumeNotMounting,
		FindingPodSandboxFailing, FindingPodCreationFailing, FindingContainerNotStarting,
		FindingContainerExitedWithError, FindingSidecarNotStarted, FindingReadinessGateNotMet,
		FindingRemovalHeldByFinalizer,
	},
	"notes": {
		NoteTimestampsUTC, NoteEventsExpire, NoteLastTerminationOnly, NoteValuesRedacted, NotePodStatusStale,
		NoteReadOnlyNoDiagnosis, NoteFindingsAreHypotheses,
	},
	"gaps": {
		GapRawManifestFailed, GapEventsNotListed, GapEventsExpired, GapInvalidSelector,
		GapReplicaSetsNotListed, GapOwnerNotRead, GapPodsNotListed, GapPodNotCollected,
		GapNodeNotRead, GapClaimNotRead, GapVolumeHolderNotRead, GapMetricsUnavailable, GapLogUnavailable,
		GapLogStartOmitted, GapLogEndMissing, GapEphemeralContainerOmitted, GapPodGone, GapLogsLostWithPod, GapClusterVersionUnavailable,
	},
}
