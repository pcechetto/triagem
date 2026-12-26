# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 17:48:25
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.17.0
- Target received: `triagem-lab/oomkill-7df4bd888d-jptrd`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-jptrd)
  - Pod triagem-lab/oomkill-7df4bd888d-jptrd does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-jptrd does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Progressing=True, Available=False
- Pods of the Deployment: 1; collected: 1
- Pods not ready, with restarts: 1, on node triagem-worker, revision 1
- Pod `oomkill-7df4bd888d-np86q`: Running, 0/1 ready, 1 restart(s); last termination: `app` OOMKilled, exit 137, end 2026-12-26 17:48:22
- Warning events: BackOff 6x on Pod/oomkill-7df4bd888d-jptrd, last at 2026-12-26 17:48:01; BackOff 1x on Pod/oomkill-7df4bd888d-np86q, last at 2026-12-26 17:48:24
- Log of `app` (Pod/oomkill-7df4bd888d-np86q): empty
- Log of the previous run of `app` (Pod/oomkill-7df4bd888d-np86q): could not be read

### Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-26 17:48:24: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-26 17:45:21: current revision 1 created (app=python:3.12-alpine)
- 2026-12-26 17:48:01: Pod/oomkill-7df4bd888d-jptrd: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-jptrd_triagem-lab(517c6630-22a9-4145-a4f3-75529cd27819)
- 2026-12-26 17:48:22: pod oomkill-7df4bd888d-np86q: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-26 17:48:23: pod oomkill-7df4bd888d-np86q: container app terminated: OOMKilled, exit 137

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-np86q, container app

Pod oomkill-7df4bd888d-np86q: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T20:48:22Z`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-np86q/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-np86q --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-np86q -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-26 17:45:21

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 17:45:21 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 17:48:24 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-26 17:45:21 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| Not ready, with restarts | 1 | triagem-worker | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-np86q | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-np86q/summary.md](pods/oomkill-7df4bd888d-np86q/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 17:45:21 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-26 17:45:21 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 17:45:21 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 17:45:21 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-jptrd |
| 2026-12-26 17:45:21 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-jptrd to triagem-worker |
| 2026-12-26 17:45:21 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 17:45:25 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 3.969s (3.969s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 17:48:00 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Created: Container created (6x, first at 2026-12-26 17:45:25) |
| 2026-12-26 17:48:00 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Started: Container started (6x, first at 2026-12-26 17:45:25) |
| 2026-12-26 17:48:00 | Pod/oomkill-7df4bd888d-jptrd | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 17:45:26) |
| 2026-12-26 17:48:01 | Pod/oomkill-7df4bd888d-jptrd | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-jptrd_triagem-lab(517c6630-22a9-4145-a4f3-75529cd27819) (6x, first at 2026-12-26 17:45:27) |
| 2026-12-26 17:48:22 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-np86q |
| 2026-12-26 17:48:24 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-jptrd no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-jptrd were lost when the pod was removed
- pod oomkill-7df4bd888d-np86q: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- pod oomkill-7df4bd888d-np86q: previous log of container app unavailable: unable to retrieve container logs for containerd://cebb78f7ae0f06c1d27367df91fee28b7a05c8388acd67184f1fb992f22b4c66

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
