# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 22:59:04
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0-dirty
- Target received: `triagem-lab/oomkill-7df4bd888d-mr9rh`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-mr9rh)
  - Pod triagem-lab/oomkill-7df4bd888d-mr9rh does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-mr9rh does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-f6vvc, container app

Pod oomkill-7df4bd888d-f6vvc: container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-f6vvc/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-f6vvc/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-f6vvc/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-f6vvc/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-f6vvc --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-f6vvc -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-16 22:59:04: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-16 22:54:39: current revision 1 created (app=python:3.12-alpine)
- 2026-12-16 22:58:55: Pod/oomkill-7df4bd888d-mr9rh: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-mr9rh_triagem-lab(179e2471-c62f-4ee6-94a5-af51e6cb2cd4)
- 2026-12-16 22:59:02: pod oomkill-7df4bd888d-f6vvc: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 22:59:03: pod oomkill-7df4bd888d-f6vvc: container app terminated: OOMKilled, exit 137

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-16 22:54:39

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 22:54:39 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-16 22:59:04 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-16 22:54:39 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-f6vvc | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-f6vvc/summary.md](pods/oomkill-7df4bd888d-f6vvc/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 22:54:39 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-16 22:54:39 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 22:54:39 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-16 22:54:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-mr9rh |
| 2026-12-16 22:54:39 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-mr9rh to triagem-worker2 |
| 2026-12-16 22:54:40 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 22:54:49 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.411s (8.91s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Created: Container created (6x, first at 2026-12-16 22:54:49) |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Started: Container started (6x, first at 2026-12-16 22:54:49) |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 22:54:50) |
| 2026-12-16 22:58:55 | Pod/oomkill-7df4bd888d-mr9rh | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-mr9rh_triagem-lab(179e2471-c62f-4ee6-94a5-af51e6cb2cd4) (6x, first at 2026-12-16 22:54:51) |
| 2026-12-16 22:58:57 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-f6vvc |
| 2026-12-16 22:59:04 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-mr9rh no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-mr9rh were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
