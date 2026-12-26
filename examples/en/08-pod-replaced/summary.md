# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:08
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/oomkill-7df4bd888d-95fvc`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-95fvc)
  - Pod triagem-lab/oomkill-7df4bd888d-95fvc does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-95fvc does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## What was observed

- Replicas: desired 1, ready 1, updated 1, available 1, unavailable 0
- Deployment conditions: Progressing=True, Available=True
- Pods of the Deployment: 1; collected: 1
- Pods ready, with restarts: 1, on node triagem-worker2, revision 1
- Pod `oomkill-7df4bd888d-22blk`: Running, 1/1 ready, 1 restart(s); last termination: `app` OOMKilled, exit 137, end 2026-12-26 16:08:08
- Warning events: BackOff 7x on Pod/oomkill-7df4bd888d-95fvc, last at 2026-12-26 16:07:49
- Log of `app` (Pod/oomkill-7df4bd888d-22blk): empty
- Log of the previous run of `app` (Pod/oomkill-7df4bd888d-22blk): empty

### Key facts

- 2026-12-26 16:03:30: current revision 1 created (app=python:3.12-alpine)
- 2026-12-26 16:07:49: Pod/oomkill-7df4bd888d-95fvc: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-95fvc_triagem-lab(ee8b4e69-b330-4f24-a833-6b4e338c6912)
- 2026-12-26 16:08:08: pod oomkill-7df4bd888d-22blk: container app: last termination OOMKilled, exit 137; 1 restart(s)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-22blk, container app

Pod oomkill-7df4bd888d-22blk: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T19:08:08Z`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-22blk/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-22blk --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-22blk -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Deployment

- Replicas: desired 1, ready 1, updated 1, available 1, unavailable 0
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-26 16:03:30

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 16:03:30 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-26 16:08:08 | Deployment has minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-26 16:03:30 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| Ready, with restarts | 1 | triagem-worker2 | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-22blk | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-22blk/summary.md](pods/oomkill-7df4bd888d-22blk/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:30 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-26 16:03:30 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 16:03:30 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 16:03:30 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-95fvc |
| 2026-12-26 16:03:30 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-95fvc to triagem-worker2 |
| 2026-12-26 16:03:31 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 16:03:35 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.35s (4.35s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 16:06:29 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Created: Container created (6x, first at 2026-12-26 16:03:35) |
| 2026-12-26 16:06:29 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Started: Container started (6x, first at 2026-12-26 16:03:35) |
| 2026-12-26 16:06:29 | Pod/oomkill-7df4bd888d-95fvc | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 16:03:36) |
| 2026-12-26 16:07:49 | Pod/oomkill-7df4bd888d-95fvc | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-95fvc_triagem-lab(ee8b4e69-b330-4f24-a833-6b4e338c6912) (7x, first at 2026-12-26 16:03:37) |
| 2026-12-26 16:08:07 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-22blk |
| 2026-12-26 16:08:08 | Deployment/oomkill | condition Available=True (MinimumReplicasAvailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-95fvc no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-95fvc were lost when the pod was removed
- pod oomkill-7df4bd888d-22blk: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
