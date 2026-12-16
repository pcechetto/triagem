# Evidence: deploy triagem-lab/pending

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-6-g0feff32-dirty
- Target received: `triagem-lab/pending`, resolved as Deployment triagem-lab/pending
  - Pod triagem-lab/pending does not exist
  - Deployment triagem-lab/pending exists

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-16 12:41:38: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-16 12:41:38: current revision 1 created (app=busybox:1.36)

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-16 12:41:38

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-16 12:41:38 | Deployment does not have minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-16 12:41:38 | ReplicaSet "pending-98dbd8d9f" is progressing. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| pending-98dbd8d9f | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-16 12:41:38 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| pending-98dbd8d9f-vdz6b | Pending | 0/1 | 0 | - | [pods/pending-98dbd8d9f-vdz6b/summary.md](pods/pending-98dbd8d9f-vdz6b/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 12:41:38 | ReplicaSet/pending-98dbd8d9f | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-16 12:41:38 | Deployment/pending | condition Available=False (MinimumReplicasUnavailable) |
| 2026-12-16 12:41:38 | Deployment/pending | condition Progressing=True (ReplicaSetUpdated) |
| 2026-12-16 12:41:38 | Deployment/pending | [Normal] ScalingReplicaSet: Scaled up replica set pending-98dbd8d9f from 0 to 1 |
| 2026-12-16 12:41:38 | ReplicaSet/pending-98dbd8d9f | [Normal] SuccessfulCreate: Created pod: pending-98dbd8d9f-vdz6b |

## Collection gaps

None.

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
