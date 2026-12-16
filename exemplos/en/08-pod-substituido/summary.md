# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:59
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-6-g0feff32-dirty
- Target received: `triagem-lab/oomkill-6bfff64ccd-cpztk`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-6bfff64ccd-cpztk)
  - Pod triagem-lab/oomkill-6bfff64ccd-cpztk does not exist
  - Deployment triagem-lab/oomkill-6bfff64ccd-cpztk does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-16 12:41:59: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-16 12:41:38: current revision 1 created (app=python:3.12-alpine)
- 2026-12-16 12:41:57: Pod/oomkill-6bfff64ccd-cpztk: BackOff 3x; last message: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b)
- 2026-12-16 12:41:58: pod oomkill-6bfff64ccd-qxmlh: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 12:41:58: pod oomkill-6bfff64ccd-qxmlh: container app terminated: OOMKilled, exit 137

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-16 12:41:38

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 12:41:38 | ReplicaSet "oomkill-6bfff64ccd" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-16 12:41:59 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-16 12:41:38 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-6bfff64ccd-qxmlh | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-6bfff64ccd-qxmlh/summary.md](pods/oomkill-6bfff64ccd-qxmlh/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-16 12:41:38 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 12:41:38 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-6bfff64ccd from 0 to 1 |
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-cpztk |
| 2026-12-16 12:41:38 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-cpztk to triagem-worker2 |
| 2026-12-16 12:41:39 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.412s (5.412s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Created: Container created (3x, first at 2026-12-16 12:41:44) |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Started: Container started (3x, first at 2026-12-16 12:41:44) |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, first at 2026-12-16 12:41:44) |
| 2026-12-16 12:41:57 | Pod/oomkill-6bfff64ccd-cpztk | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b) (3x, first at 2026-12-16 12:41:45) |
| 2026-12-16 12:41:58 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-qxmlh |
| 2026-12-16 12:41:59 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-6bfff64ccd-cpztk no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-6bfff64ccd-cpztk were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
