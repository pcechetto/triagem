# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 15:37:14
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/oomkill-7df4bd888d-hpk9s`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-hpk9s)
  - Pod triagem-lab/oomkill-7df4bd888d-hpk9s does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-hpk9s does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## What was observed

- Replicas: desired 1, ready 1, updated 1, available 1, unavailable 0
- Deployment conditions: Progressing=True, Available=True
- Pods of the Deployment: 1; collected: 1
- Pods ready, with restarts: 1, on node triagem-worker2, revision 1
- Pod `oomkill-7df4bd888d-f7trb`: Running, 1/1 ready, 1 restart(s); last termination: `app` OOMKilled, exit 137, end 2026-12-26 15:37:13
- Warning events: BackOff 6x on Pod/oomkill-7df4bd888d-hpk9s, last at 2026-12-26 15:37:02
- Log of `app` (Pod/oomkill-7df4bd888d-f7trb): empty
- Log of the previous run of `app` (Pod/oomkill-7df4bd888d-f7trb): empty

### Key facts

- 2026-12-26 15:34:24: current revision 1 created (app=python:3.12-alpine)
- 2026-12-26 15:37:02: Pod/oomkill-7df4bd888d-hpk9s: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-hpk9s_triagem-lab(666d9fb9-1701-4d9c-bfa8-30bfb377b1eb)
- 2026-12-26 15:37:13: pod oomkill-7df4bd888d-f7trb: container app: last termination OOMKilled, exit 137; 1 restart(s)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-f7trb, container app

Pod oomkill-7df4bd888d-f7trb: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T18:37:13Z`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-f7trb/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-f7trb --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-f7trb -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Deployment

- Replicas: desired 1, ready 1, updated 1, available 1, unavailable 0
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-26 15:34:24

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 15:34:24 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-26 15:37:14 | Deployment has minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-26 15:34:24 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| Ready, with restarts | 1 | triagem-worker2 | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-f7trb | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-f7trb/summary.md](pods/oomkill-7df4bd888d-f7trb/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 15:34:24 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-26 15:34:24 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 15:34:24 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-26 15:34:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hpk9s |
| 2026-12-26 15:34:24 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-hpk9s to triagem-worker |
| 2026-12-26 15:34:25 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 15:34:31 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.865s (5.865s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Created: Container created (5x, first at 2026-12-26 15:34:31) |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Started: Container started (5x, first at 2026-12-26 15:34:31) |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2026-12-26 15:34:31) |
| 2026-12-26 15:37:02 | Pod/oomkill-7df4bd888d-hpk9s | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-hpk9s_triagem-lab(666d9fb9-1701-4d9c-bfa8-30bfb377b1eb) (6x, first at 2026-12-26 15:34:32) |
| 2026-12-26 15:37:09 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-f7trb |
| 2026-12-26 15:37:14 | Deployment/oomkill | condition Available=True (MinimumReplicasAvailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-hpk9s no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-hpk9s were lost when the pod was removed
- pod oomkill-7df4bd888d-f7trb: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
