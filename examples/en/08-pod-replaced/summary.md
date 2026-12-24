# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-23 22:05:56
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.1
- Target received: `triagem-lab/oomkill-7df4bd888d-kpbgn`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-kpbgn)
  - Pod triagem-lab/oomkill-7df4bd888d-kpbgn does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-kpbgn does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-jtjn7, container app

Pod oomkill-7df4bd888d-jtjn7: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-jtjn7/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-jtjn7/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-jtjn7/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T01:05:53Z`
- `pods/oomkill-7df4bd888d-jtjn7/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-jtjn7/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-jtjn7 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-jtjn7 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-23 22:05:54: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-23 22:01:24: current revision 1 created (app=python:3.12-alpine)
- 2026-12-23 22:04:28: Pod/oomkill-7df4bd888d-kpbgn: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-kpbgn_triagem-lab(2d48f8e9-b813-4cfe-b156-71c6bbb27471)
- 2026-12-23 22:05:53: pod oomkill-7df4bd888d-jtjn7: container app: last termination OOMKilled, exit 137; 1 restart(s)
- pod oomkill-7df4bd888d-jtjn7: container app in waiting: CrashLoopBackOff

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-23 22:01:24

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-23 22:01:24 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-23 22:05:54 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-23 22:01:24 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-jtjn7 | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-jtjn7/summary.md](pods/oomkill-7df4bd888d-jtjn7/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-23 22:01:24 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-23 22:01:24 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-23 22:01:24 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-23 22:01:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-kpbgn |
| 2026-12-23 22:01:24 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-kpbgn to triagem-worker |
| 2026-12-23 22:01:25 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-23 22:01:30 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.372s (5.372s including waiting). Image size: 18585591 bytes. |
| 2026-12-23 22:04:28 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Created: Container created (6x, first at 2026-12-23 22:01:30) |
| 2026-12-23 22:04:28 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Started: Container started (6x, first at 2026-12-23 22:01:30) |
| 2026-12-23 22:04:28 | Pod/oomkill-7df4bd888d-kpbgn | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-23 22:01:31) |
| 2026-12-23 22:04:28 | Pod/oomkill-7df4bd888d-kpbgn | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-kpbgn_triagem-lab(2d48f8e9-b813-4cfe-b156-71c6bbb27471) (7x, first at 2026-12-23 22:01:32) |
| 2026-12-23 22:05:48 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-jtjn7 |
| 2026-12-23 22:05:54 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-kpbgn no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-kpbgn were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
