package evidencia

// Nomes de arquivo do pacote. Fazem parte do contrato, como as chaves do JSON.
const (
	ArquivoResumo     = "summary.md"
	ArquivoEvidencias = "evidence.json"
	DirBruto          = "raw"
)

// Códigos estáveis de fatos, notas e lacunas. Fazem parte do contrato
// (schemaVersion 3): um código não muda de significado; códigos novos podem
// surgir em versões menores. Todos aparecem em docs/evidencias.md.

// Fatos principais.
const (
	FatoPodUnscheduled               = "PodUnscheduled"
	FatoContainerAbnormalTermination = "ContainerAbnormalTermination"
	FatoContainerWaiting             = "ContainerWaiting"
	FatoContainerTerminated          = "ContainerTerminated"
	FatoPodConditionFalse            = "PodConditionFalse"
	FatoDeploymentReplicasNotReady   = "DeploymentReplicasNotReady"
	FatoDeploymentConditionFalse     = "DeploymentConditionFalse"
	FatoDeploymentCurrentRevision    = "DeploymentCurrentRevision"
	FatoNodeConditionAbnormal        = "NodeConditionAbnormal"
	FatoNodeUnschedulable            = "NodeUnschedulable"
	FatoWarningEvent                 = "WarningEvent"
	FatoLogErrorLines                = "LogErrorLines"
)

// Notas fixas de interpretação.
const (
	NotaTimestampsUTC       = "TimestampsUTC"
	NotaEventsExpire        = "EventsExpire"
	NotaLastTerminationOnly = "LastTerminationOnly"
	NotaValuesRedacted      = "ValuesRedacted"
	NotaReadOnlyNoDiagnosis = "ReadOnlyNoDiagnosis"
)

// Lacunas da coleta.
const (
	LacunaRawManifestFailed         = "RawManifestFailed"
	LacunaEventsNotListed           = "EventsNotListed"
	LacunaEventsExpired             = "EventsExpired"
	LacunaInvalidSelector           = "InvalidSelector"
	LacunaReplicaSetsNotListed      = "ReplicaSetsNotListed"
	LacunaOwnerNotRead              = "OwnerNotRead"
	LacunaPodsNotListed             = "PodsNotListed"
	LacunaPodNotCollected           = "PodNotCollected"
	LacunaNodeNotRead               = "NodeNotRead"
	LacunaMetricsUnavailable        = "MetricsUnavailable"
	LacunaLogUnavailable            = "LogUnavailable"
	LacunaPodGone                   = "PodGone"
	LacunaLogsLostWithPod           = "LogsLostWithPod"
	LacunaClusterVersionUnavailable = "ClusterVersionUnavailable"
)

// Codigos lista todos os códigos por grupo (fatos, notas, lacunas).
var Codigos = map[string][]string{
	"fatos": {
		FatoPodUnscheduled, FatoContainerAbnormalTermination, FatoContainerWaiting, FatoContainerTerminated,
		FatoPodConditionFalse, FatoDeploymentReplicasNotReady, FatoDeploymentConditionFalse,
		FatoDeploymentCurrentRevision, FatoNodeConditionAbnormal, FatoNodeUnschedulable,
		FatoWarningEvent, FatoLogErrorLines,
	},
	"notas": {
		NotaTimestampsUTC, NotaEventsExpire, NotaLastTerminationOnly, NotaValuesRedacted, NotaReadOnlyNoDiagnosis,
	},
	"lacunas": {
		LacunaRawManifestFailed, LacunaEventsNotListed, LacunaEventsExpired, LacunaInvalidSelector,
		LacunaReplicaSetsNotListed, LacunaOwnerNotRead, LacunaPodsNotListed, LacunaPodNotCollected,
		LacunaNodeNotRead, LacunaMetricsUnavailable, LacunaLogUnavailable, LacunaPodGone,
		LacunaLogsLostWithPod, LacunaClusterVersionUnavailable,
	},
}
