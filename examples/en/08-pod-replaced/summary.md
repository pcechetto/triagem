# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 21:17:50
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0
- Target received: `triagem-lab/oomkill-7df4bd888d-7wngw`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-7wngw)
  - Pod triagem-lab/oomkill-7df4bd888d-7wngw does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-7wngw does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-klfbj, container app

Pod oomkill-7df4bd888d-klfbj: container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-klfbj --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-klfbj -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-16 21:12:50: current revision 1 created (app=python:3.12-alpine)
- 2026-12-16 21:17:39: Pod/oomkill-7df4bd888d-7wngw: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-7wngw_triagem-lab(0f9fcfd4-16df-4c02-a892-a1c4599b70f4)
- 2026-12-16 21:12:50: Pod/oomkill-7df4bd888d-7wngw: FailedScheduling 1x; last message: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.
- 2026-12-16 21:17:48: pod oomkill-7df4bd888d-klfbj: container app: last termination OOMKilled, exit 137; 1 restart(s)

## Deployment

- Replicas: desired 1, ready 1, updated 1, available 1, unavailable 0
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-16 21:12:50

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 21:12:50 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-16 21:17:49 | Deployment has minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-16 21:12:50 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-klfbj | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-klfbj/summary.md](pods/oomkill-7df4bd888d-klfbj/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 21:12:50 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-16 21:12:50 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 21:12:50 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-16 21:12:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7wngw |
| 2026-12-16 21:12:50 | Pod/oomkill-7df4bd888d-7wngw | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 21:12:57 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7wngw to triagem-worker |
| 2026-12-16 21:12:58 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 21:13:11 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.427s (13.673s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Created: Container created (6x, first at 2026-12-16 21:13:11) |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Started: Container started (6x, first at 2026-12-16 21:13:11) |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 21:13:12) |
| 2026-12-16 21:17:39 | Pod/oomkill-7df4bd888d-7wngw | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7wngw_triagem-lab(0f9fcfd4-16df-4c02-a892-a1c4599b70f4) (7x, first at 2026-12-16 21:13:13) |
| 2026-12-16 21:17:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-klfbj |
| 2026-12-16 21:17:49 | Deployment/oomkill | condition Available=True (MinimumReplicasAvailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-7wngw no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-7wngw were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
