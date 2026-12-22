# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:57:42
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `triagem-lab/oomkill-7df4bd888d-h96kf`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-h96kf)
  - Pod triagem-lab/oomkill-7df4bd888d-h96kf does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-h96kf does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-rp2cj, container app

Pod oomkill-7df4bd888d-rp2cj: container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-rp2cj/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-rp2cj --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-rp2cj -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-22 00:57:42: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-22 00:18:52: current revision 1 created (app=python:3.12-alpine)
- 2026-12-22 00:56:50: Pod/oomkill-7df4bd888d-h96kf: BackOff 34x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-h96kf_triagem-lab(9156098d-4a35-477b-bdd6-73bd38167964)
- 2026-12-22 00:57:40: pod oomkill-7df4bd888d-rp2cj: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-22 00:57:41: pod oomkill-7df4bd888d-rp2cj: container app terminated: OOMKilled, exit 137

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-22 00:18:52

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-22 00:18:52 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-22 00:57:42 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-22 00:18:52 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-rp2cj | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-rp2cj/summary.md](pods/oomkill-7df4bd888d-rp2cj/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 00:18:52 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2026-12-22 00:18:52 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-22 00:18:52 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-22 00:18:52 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-h96kf |
| 2026-12-22 00:18:52 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-h96kf to triagem-worker2 |
| 2026-12-22 00:18:52 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 00:21:05 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 2m13.331s (2m13.331s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 00:37:24 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Created: Container created (9x, first at 2026-12-22 00:21:05) |
| 2026-12-22 00:37:24 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Started: Container started (9x, first at 2026-12-22 00:21:05) |
| 2026-12-22 00:51:43 | Pod/oomkill-7df4bd888d-h96kf | [Normal] TaintManagerEviction: Cancelling deletion of Pod triagem-lab/oomkill-7df4bd888d-h96kf (5x, first at 2026-12-22 00:21:12) |
| 2026-12-22 00:53:01 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (11x, first at 2026-12-22 00:21:06) |
| 2026-12-22 00:56:50 | Pod/oomkill-7df4bd888d-h96kf | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-h96kf_triagem-lab(9156098d-4a35-477b-bdd6-73bd38167964) (34x, first at 2026-12-22 00:21:07) |
| 2026-12-22 00:57:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-rp2cj |
| 2026-12-22 00:57:42 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-h96kf no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-h96kf were lost when the pod was removed

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
