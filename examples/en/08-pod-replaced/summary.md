# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 18:19:51
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.0
- Target received: `triagem-lab/oomkill-7df4bd888d-ttppt`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-ttppt)
  - Pod triagem-lab/oomkill-7df4bd888d-ttppt does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-ttppt does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-kgxsq, container app

Pod oomkill-7df4bd888d-kgxsq: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-kgxsq/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-kgxsq/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-kgxsq/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-22T21:19:49Z`
- `pods/oomkill-7df4bd888d-kgxsq/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-kgxsq/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-kgxsq --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-kgxsq -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-22 18:16:54: current revision 1 created (app=python:3.12-alpine)
- 2026-12-22 18:19:42: Pod/oomkill-7df4bd888d-ttppt: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-ttppt_triagem-lab(7cf41490-776b-4a20-aba6-cccfee429431)
- 2026-12-22 18:19:49: pod oomkill-7df4bd888d-kgxsq: container app: last termination OOMKilled, exit 137; 1 restart(s)

## Deployment

- Replicas: desired 1, ready 1, updated 1, available 1, unavailable 0
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-22 18:16:54

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-22 18:16:54 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-22 18:19:51 | Deployment has minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-22 18:16:54 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-kgxsq | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-kgxsq/summary.md](pods/oomkill-7df4bd888d-kgxsq/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 18:16:54 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-22 18:16:54 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-22 18:16:54 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-22 18:16:54 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-ttppt |
| 2026-12-22 18:16:54 | Pod/oomkill-7df4bd888d-ttppt | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-ttppt to triagem-worker2 |
| 2026-12-22 18:16:54 | Pod/oomkill-7df4bd888d-ttppt | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 18:17:00 | Pod/oomkill-7df4bd888d-ttppt | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.275s (5.275s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 18:18:34 | Pod/oomkill-7df4bd888d-ttppt | [Normal] Created: Container created (5x, first at 2026-12-22 18:17:00) |
| 2026-12-22 18:18:34 | Pod/oomkill-7df4bd888d-ttppt | [Normal] Started: Container started (5x, first at 2026-12-22 18:17:00) |
| 2026-12-22 18:18:34 | Pod/oomkill-7df4bd888d-ttppt | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2026-12-22 18:17:00) |
| 2026-12-22 18:19:42 | Pod/oomkill-7df4bd888d-ttppt | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-ttppt_triagem-lab(7cf41490-776b-4a20-aba6-cccfee429431) (6x, first at 2026-12-22 18:17:01) |
| 2026-12-22 18:19:44 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-kgxsq |
| 2026-12-22 18:19:51 | Deployment/oomkill | condition Available=True (MinimumReplicasAvailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-ttppt no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-ttppt were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
