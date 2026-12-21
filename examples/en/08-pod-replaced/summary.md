# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-21 19:49:23
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.7.0
- Target received: `triagem-lab/oomkill-7df4bd888d-2tddb`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-2tddb)
  - Pod triagem-lab/oomkill-7df4bd888d-2tddb does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-2tddb does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-9d4s4, container app

Pod oomkill-7df4bd888d-9d4s4: container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-9d4s4/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-9d4s4 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-9d4s4 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-21 19:49:23: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-21 19:45:04: current revision 1 created (app=python:3.12-alpine)
- 2026-12-21 19:49:13: Pod/oomkill-7df4bd888d-2tddb: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-2tddb_triagem-lab(507d6541-dd11-40dd-9e09-66b59e40a462)
- 2026-12-21 19:49:21: pod oomkill-7df4bd888d-9d4s4: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-21 19:49:22: pod oomkill-7df4bd888d-9d4s4: container app terminated: OOMKilled, exit 137

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-21 19:45:04

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-21 19:45:04 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-21 19:49:23 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-21 19:45:04 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-9d4s4 | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-9d4s4/summary.md](pods/oomkill-7df4bd888d-9d4s4/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-21 19:45:04 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-21 19:45:04 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-21 19:45:04 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-21 19:45:04 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-2tddb |
| 2026-12-21 19:45:04 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-2tddb to triagem-worker2 |
| 2026-12-21 19:48:08 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (6x, first at 2026-12-21 19:45:04) |
| 2026-12-21 19:48:08 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Created: Container created (6x, first at 2026-12-21 19:45:04) |
| 2026-12-21 19:48:08 | Pod/oomkill-7df4bd888d-2tddb | [Normal] Started: Container started (6x, first at 2026-12-21 19:45:05) |
| 2026-12-21 19:49:13 | Pod/oomkill-7df4bd888d-2tddb | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-2tddb_triagem-lab(507d6541-dd11-40dd-9e09-66b59e40a462) (6x, first at 2026-12-21 19:45:06) |
| 2026-12-21 19:49:16 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-9d4s4 |
| 2026-12-21 19:49:23 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-2tddb no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-2tddb were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
