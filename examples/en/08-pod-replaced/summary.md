# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 13:46:51
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-16-gcd2e5a5-dirty
- Target received: `triagem-lab/oomkill-7df4bd888d-wcng8`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-wcng8)
  - Pod triagem-lab/oomkill-7df4bd888d-wcng8 does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-wcng8 does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-16 13:46:50: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-16 13:39:44: current revision 1 created (app=python:3.12-alpine)
- 2026-12-16 13:46:47: Pod/oomkill-7df4bd888d-wcng8: BackOff 5x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-wcng8_triagem-lab(f9226c2a-8447-47d9-9254-df4fcabda432)
- 2026-12-16 13:46:49: pod oomkill-7df4bd888d-7cfw6: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 13:46:49: pod oomkill-7df4bd888d-7cfw6: container app terminated: OOMKilled, exit 137

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-16 13:39:44

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 13:39:44 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-16 13:46:50 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-16 13:39:44 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-7cfw6 | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-7cfw6/summary.md](pods/oomkill-7df4bd888d-7cfw6/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 13:39:44 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-16 13:39:44 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 13:39:44 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-16 13:39:44 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-pgfmz |
| 2026-12-16 13:44:05 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-wcng8 |
| 2026-12-16 13:44:05 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-wcng8 to triagem-worker2 |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 13:44:06) |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Created: Container created (5x, first at 2026-12-16 13:44:06) |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Started: Container started (5x, first at 2026-12-16 13:44:06) |
| 2026-12-16 13:46:47 | Pod/oomkill-7df4bd888d-wcng8 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-wcng8_triagem-lab(f9226c2a-8447-47d9-9254-df4fcabda432) (5x, first at 2026-12-16 13:44:07) |
| 2026-12-16 13:46:48 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7cfw6 |
| 2026-12-16 13:46:50 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-wcng8 no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-wcng8 were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
