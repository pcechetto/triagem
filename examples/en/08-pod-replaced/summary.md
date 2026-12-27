# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:13
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `triagem-lab/oomkill-7df4bd888d-ntdtc`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-ntdtc)
  - Pod triagem-lab/oomkill-7df4bd888d-ntdtc does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-ntdtc does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Progressing=True, Available=False
- Pods of the Deployment: 1; collected: 1
- Pods not ready, with restarts: 1, on node triagem-worker2, revision 1
- Pod `oomkill-7df4bd888d-x7qs2`: Running, 0/1 ready, 1 restart(s); last termination: `app` OOMKilled, exit 137, end 2026-12-26 23:32:11
- Warning events: BackOff 8x on Pod/oomkill-7df4bd888d-ntdtc, last at 2026-12-26 23:32:08; BackOff 1x on Pod/oomkill-7df4bd888d-x7qs2, last at 2026-12-26 23:32:12
- Log of `app` (Pod/oomkill-7df4bd888d-x7qs2): empty
- Log of the previous run of `app` (Pod/oomkill-7df4bd888d-x7qs2): could not be read

### Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-26 23:32:12: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-26 23:23:22: current revision 1 created (app=python:3.12-alpine)
- 2026-12-26 23:32:08: Pod/oomkill-7df4bd888d-ntdtc: BackOff 8x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-ntdtc_triagem-lab(d5e79377-ca19-408c-bb7b-a6e89ab9702d)
- 2026-12-26 23:32:11: pod oomkill-7df4bd888d-x7qs2: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-26 23:32:11: pod oomkill-7df4bd888d-x7qs2: container app terminated: OOMKilled, exit 137

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-x7qs2, container app

Pod oomkill-7df4bd888d-x7qs2: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-27T02:32:11Z`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-x7qs2/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-x7qs2 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-x7qs2 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-26 23:23:22

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 23:23:22 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 23:32:12 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-26 23:23:22 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| Not ready, with restarts | 1 | triagem-worker2 | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-x7qs2 | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-x7qs2/summary.md](pods/oomkill-7df4bd888d-x7qs2/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:22 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-26 23:23:22 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 23:23:22 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 23:23:22 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-6h5dw |
| 2026-12-26 23:27:54 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-ntdtc |
| 2026-12-26 23:27:54 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-ntdtc to triagem-worker |
| 2026-12-26 23:27:54 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 23:27:59 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.38s (4.38s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 23:30:53 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Created: Container created (6x, first at 2026-12-26 23:27:59) |
| 2026-12-26 23:30:53 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Started: Container started (6x, first at 2026-12-26 23:27:59) |
| 2026-12-26 23:30:53 | Pod/oomkill-7df4bd888d-ntdtc | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 23:28:00) |
| 2026-12-26 23:32:08 | Pod/oomkill-7df4bd888d-ntdtc | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-ntdtc_triagem-lab(d5e79377-ca19-408c-bb7b-a6e89ab9702d) (8x, first at 2026-12-26 23:28:01) |
| 2026-12-26 23:32:11 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-x7qs2 |
| 2026-12-26 23:32:12 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-ntdtc no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-ntdtc were lost when the pod was removed
- pod oomkill-7df4bd888d-x7qs2: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- pod oomkill-7df4bd888d-x7qs2: previous log of container app unavailable: unable to retrieve container logs for containerd://e1706acd59da4c7c6b72b4056241070ecb59f504533f0ac61c602cb8342fbddf

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
