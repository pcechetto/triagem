# Evidence: deploy triagem-lab/crashloop

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-6-g0feff32-dirty
- Target received: `crashloop`, resolved as Deployment triagem-lab/crashloop
  - namespace triagem-lab found by searching for "crashloop" in all namespaces
  - Pod triagem-lab/crashloop does not exist
  - Deployment triagem-lab/crashloop exists

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-16 12:41:48: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-16 12:41:38: current revision 1 created (app=busybox:1.36)
- 2026-12-16 12:41:47: pod crashloop-77bb5f6585-7mtch: container app: last termination Error, exit 1; 1 restart(s)
- pod crashloop-77bb5f6585-7mtch: container app in waiting: CrashLoopBackOff

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-16 12:41:38

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 12:41:38 | ReplicaSet "crashloop-77bb5f6585" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-16 12:41:48 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| crashloop-77bb5f6585 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-16 12:41:38 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| crashloop-77bb5f6585-7mtch | Running | 0/1 | 1 | Error | [pods/crashloop-77bb5f6585-7mtch/summary.md](pods/crashloop-77bb5f6585-7mtch/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 12:41:38 | ReplicaSet/crashloop-77bb5f6585 | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-16 12:41:38 | Deployment/crashloop | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 12:41:38 | Deployment/crashloop | [Normal] ScalingReplicaSet: Scaled up replica set crashloop-77bb5f6585 from 0 to 1 |
| 2026-12-16 12:41:38 | ReplicaSet/crashloop-77bb5f6585 | [Normal] SuccessfulCreate: Created pod: crashloop-77bb5f6585-7mtch |
| 2026-12-16 12:41:48 | Deployment/crashloop | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

None.

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
