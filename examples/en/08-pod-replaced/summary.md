# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 23:09:05
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.0
- Target received: `triagem-lab/oomkill-7df4bd888d-gwbqz`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-gwbqz)
  - Pod triagem-lab/oomkill-7df4bd888d-gwbqz does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-gwbqz does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-grlkk, container app

Pod oomkill-7df4bd888d-grlkk: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-23T02:09:03Z`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-grlkk --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-grlkk -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-22 23:04:36: current revision 1 created (app=python:3.12-alpine)
- 2026-12-22 23:08:42: Pod/oomkill-7df4bd888d-gwbqz: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-gwbqz_triagem-lab(8242ec4f-32c5-44d9-85b3-6d701e64a142)
- 2026-12-22 23:09:03: pod oomkill-7df4bd888d-grlkk: container app: last termination OOMKilled, exit 137; 1 restart(s)

## Deployment

- Replicas: desired 1, ready 1, updated 1, available 1, unavailable 0
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-22 23:04:36

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-22 23:04:36 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-22 23:09:04 | Deployment has minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-22 23:04:36 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-grlkk | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-grlkk/summary.md](pods/oomkill-7df4bd888d-grlkk/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 23:04:36 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-22 23:04:36 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-22 23:04:36 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-22 23:04:36 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gwbqz |
| 2026-12-22 23:04:36 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-gwbqz to triagem-worker2 |
| 2026-12-22 23:04:36 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 23:04:41 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.283s (4.283s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 23:07:31 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Created: Container created (6x, first at 2026-12-22 23:04:41) |
| 2026-12-22 23:07:31 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Started: Container started (6x, first at 2026-12-22 23:04:41) |
| 2026-12-22 23:07:31 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 23:04:41) |
| 2026-12-22 23:08:42 | Pod/oomkill-7df4bd888d-gwbqz | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-gwbqz_triagem-lab(8242ec4f-32c5-44d9-85b3-6d701e64a142) (7x, first at 2026-12-22 23:04:42) |
| 2026-12-22 23:08:58 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-grlkk |
| 2026-12-22 23:09:04 | Deployment/oomkill | condition Available=True (MinimumReplicasAvailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-gwbqz no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-gwbqz were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
