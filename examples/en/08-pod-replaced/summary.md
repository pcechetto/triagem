# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:53
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/oomkill-7df4bd888d-dfj5s`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-dfj5s)
  - Pod triagem-lab/oomkill-7df4bd888d-dfj5s does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-dfj5s does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-thg4p, container app

Pod oomkill-7df4bd888d-thg4p: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-thg4p/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-thg4p/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-thg4p/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-22T16:55:51Z`
- `pods/oomkill-7df4bd888d-thg4p/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-thg4p/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-thg4p --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-thg4p -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-22 13:55:52: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-22 13:29:39: current revision 1 created (app=python:3.12-alpine)
- 2026-12-22 13:55:48: Pod/oomkill-7df4bd888d-dfj5s: BackOff 5x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-dfj5s_triagem-lab(5756a909-402a-4901-b081-e2a67a1baf88)
- 2026-12-22 13:55:51: pod oomkill-7df4bd888d-thg4p: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-22 13:55:51: pod oomkill-7df4bd888d-thg4p: container app terminated: OOMKilled, exit 137

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-22 13:29:39

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-22 13:29:39 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-22 13:55:52 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-22 13:29:39 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-thg4p | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-thg4p/summary.md](pods/oomkill-7df4bd888d-thg4p/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:39 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-22 13:29:39 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-22 13:29:39 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-22 13:29:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-dxwc9 |
| 2026-12-22 13:50:11 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-qp42x |
| 2026-12-22 13:53:22 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-dfj5s |
| 2026-12-22 13:53:22 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-dfj5s to triagem-worker2 |
| 2026-12-22 13:54:42 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 13:53:22) |
| 2026-12-22 13:54:42 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Created: Container created (5x, first at 2026-12-22 13:53:22) |
| 2026-12-22 13:54:42 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Started: Container started (5x, first at 2026-12-22 13:53:22) |
| 2026-12-22 13:55:48 | Pod/oomkill-7df4bd888d-dfj5s | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-dfj5s_triagem-lab(5756a909-402a-4901-b081-e2a67a1baf88) (5x, first at 2026-12-22 13:53:24) |
| 2026-12-22 13:55:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-thg4p |
| 2026-12-22 13:55:52 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-dfj5s no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-dfj5s were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
