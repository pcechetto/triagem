# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:58:26
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0
- Target received: `triagem-lab/oomkill-7df4bd888d-6gpbp`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-6gpbp)
  - Pod triagem-lab/oomkill-7df4bd888d-6gpbp does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-6gpbp does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Progressing=True, Available=False
- Pods of the Deployment: 1; collected: 1
- Pod `oomkill-7df4bd888d-gqgkl`: Running, 0/1 ready, 1 restart(s); last termination: `app` OOMKilled, exit 137, end 2026-12-24 19:58:24
- Warning events: BackOff 7x on Pod/oomkill-7df4bd888d-6gpbp, last at 2026-12-24 19:57:22; BackOff 1x on Pod/oomkill-7df4bd888d-gqgkl, last at 2026-12-24 19:58:26
- Log of `app` (Pod/oomkill-7df4bd888d-gqgkl): empty
- Log of the previous run of `app` (Pod/oomkill-7df4bd888d-gqgkl): could not be read

### Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-24 19:58:26: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-24 19:53:08: current revision 1 created (app=python:3.12-alpine)
- 2026-12-24 19:57:22: Pod/oomkill-7df4bd888d-6gpbp: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-6gpbp_triagem-lab(ca22573d-4fdb-438f-9f46-bee3ae86e70c)
- 2026-12-24 19:58:24: pod oomkill-7df4bd888d-gqgkl: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-24 19:58:25: pod oomkill-7df4bd888d-gqgkl: container app terminated: OOMKilled, exit 137

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-gqgkl, container app

Pod oomkill-7df4bd888d-gqgkl: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T22:58:24Z`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-gqgkl --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-gqgkl -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-24 19:53:08

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-24 19:53:08 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-24 19:58:26 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-24 19:53:08 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-gqgkl/summary.md](pods/oomkill-7df4bd888d-gqgkl/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:53:08 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-24 19:53:08 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-24 19:53:08 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-24 19:53:08 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-6gpbp |
| 2026-12-24 19:53:08 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-6gpbp to triagem-worker |
| 2026-12-24 19:53:08 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 19:53:13 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.598s (4.598s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Created: Container created (6x, first at 2026-12-24 19:53:13) |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Started: Container started (6x, first at 2026-12-24 19:53:13) |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 19:53:14) |
| 2026-12-24 19:57:22 | Pod/oomkill-7df4bd888d-6gpbp | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-6gpbp_triagem-lab(ca22573d-4fdb-438f-9f46-bee3ae86e70c) (7x, first at 2026-12-24 19:53:15) |
| 2026-12-24 19:58:19 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gqgkl |
| 2026-12-24 19:58:26 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-6gpbp no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-6gpbp were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
