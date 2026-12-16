package evidence

// Nomes de arquivo do pacote. Fazem parte do contrato, como as chaves do JSON.
const (
	SummaryFile  = "summary.md"
	EvidenceFile = "evidence.json"
	RawDir       = "raw"
)

// Códigos estáveis de fatos, notas e lacunas. Fazem parte do contrato
// (schemaVersion 3): um código não muda de significado; códigos novos podem
// surgir em versões menores. Todos aparecem em docs/evidencias.md.

// Fatos principais.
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

// Notas fixas de interpretação.
const (
	NoteTimestampsUTC       = "TimestampsUTC"
	NoteEventsExpire        = "EventsExpire"
	NoteLastTerminationOnly = "LastTerminationOnly"
	NoteValuesRedacted      = "ValuesRedacted"
	NoteReadOnlyNoDiagnosis = "ReadOnlyNoDiagnosis"
)

// Lacunas da coleta.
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

// Codes lista todos os códigos por grupo (fatos, notas, lacunas).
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
