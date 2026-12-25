# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 09:38:36
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.1
- Target received: `triagem-lab/oomkill-7df4bd888d-z6c5b`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-z6c5b)
  - Pod triagem-lab/oomkill-7df4bd888d-z6c5b does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-z6c5b does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Progressing=True, Available=False
- Pods of the Deployment: 1; collected: 1
- Pod `oomkill-7df4bd888d-2mqbf`: Running, 0/1 ready, 1 restart(s); last termination: `app` OOMKilled, exit 137, end 2026-12-25 09:38:34
- Warning events: BackOff 8x on Pod/oomkill-7df4bd888d-z6c5b, last at 2026-12-25 09:38:05; BackOff 1x on Pod/oomkill-7df4bd888d-2mqbf, last at 2026-12-25 09:38:35
- Log of `app` (Pod/oomkill-7df4bd888d-2mqbf): empty
- Log of the previous run of `app` (Pod/oomkill-7df4bd888d-2mqbf): could not be read

### Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-25 09:38:35: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-25 09:33:50: current revision 1 created (app=python:3.12-alpine)
- 2026-12-25 09:38:05: Pod/oomkill-7df4bd888d-z6c5b: BackOff 8x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-z6c5b_triagem-lab(49fcbaf0-a74f-4b2c-b7ec-2f3de901cf14)
- 2026-12-25 09:38:34: pod oomkill-7df4bd888d-2mqbf: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-25 09:38:34: pod oomkill-7df4bd888d-2mqbf: container app terminated: OOMKilled, exit 137

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-2mqbf, container app

Pod oomkill-7df4bd888d-2mqbf: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-2mqbf/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-2mqbf/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-2mqbf/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-25T12:38:34Z`
- `pods/oomkill-7df4bd888d-2mqbf/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-2mqbf/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-2mqbf --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-2mqbf -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-25 09:33:50

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-25 09:33:50 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-25 09:38:35 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-25 09:33:50 |

### Collected pods

problematic pods (not ready, with restarts, Pending, being deleted or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-2mqbf | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-2mqbf/summary.md](pods/oomkill-7df4bd888d-2mqbf/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 09:33:50 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-25 09:33:50 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-25 09:33:50 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-25 09:33:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-z6c5b |
| 2026-12-25 09:33:50 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-z6c5b to triagem-worker |
| 2026-12-25 09:33:50 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-25 09:33:55 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.766s (4.766s including waiting). Image size: 18585591 bytes. |
| 2026-12-25 09:36:45 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Created: Container created (6x, first at 2026-12-25 09:33:55) |
| 2026-12-25 09:36:45 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-25 09:33:55) |
| 2026-12-25 09:36:46 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Started: Container started (6x, first at 2026-12-25 09:33:55) |
| 2026-12-25 09:38:05 | Pod/oomkill-7df4bd888d-z6c5b | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-z6c5b_triagem-lab(49fcbaf0-a74f-4b2c-b7ec-2f3de901cf14) (8x, first at 2026-12-25 09:33:56) |
| 2026-12-25 09:38:28 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-2mqbf |
| 2026-12-25 09:38:35 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-z6c5b no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-z6c5b were lost when the pod was removed
- pod oomkill-7df4bd888d-2mqbf: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- pod oomkill-7df4bd888d-2mqbf: previous log of container app unavailable: unable to retrieve container logs for containerd://17a405a68ec6d6d5f55c440f1af98a3aaa0fc0bc56427fe668676ca697e276d2

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
