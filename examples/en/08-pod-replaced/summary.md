# Evidence: deploy triagem-lab/oomkill

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:41:45
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/oomkill-7df4bd888d-7hdfv`, resolved as Deployment triagem-lab/oomkill (derived from pod oomkill-7df4bd888d-7hdfv)
  - Pod triagem-lab/oomkill-7df4bd888d-7hdfv does not exist
  - Deployment triagem-lab/oomkill-7df4bd888d-7hdfv does not exist
  - name matches <deployment>-<hash>-<suffix>; derived Deployment triagem-lab/oomkill exists

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Progressing=True, Available=False
- Pods of the Deployment: 1; collected: 1
- Pods not ready, with restarts: 1, on node triagem-worker2, revision 1
- Pod `oomkill-7df4bd888d-926br`: Running, 0/1 ready, 1 restart(s); last termination: `app` OOMKilled, exit 137, end 2027-01-01 22:41:40
- Warning events: BackOff 7x on Pod/oomkill-7df4bd888d-7hdfv, last at 2027-01-01 22:41:34; BackOff 1x on Pod/oomkill-7df4bd888d-926br, last at 2027-01-01 22:41:41
- Log of `app` (Pod/oomkill-7df4bd888d-926br): empty
- Log of the previous run of `app` (Pod/oomkill-7df4bd888d-926br): could not be read

### Key facts

- deployment with 0 of 1 replicas ready
- 2027-01-01 22:41:41: condition Available=False (MinimumReplicasUnavailable)
- 2027-01-01 22:38:38: current revision 1 created (app=python:3.12-alpine)
- 2027-01-01 22:41:34: Pod/oomkill-7df4bd888d-7hdfv: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-7hdfv_triagem-lab(d14e5e3b-46c2-434c-ad0d-4ae552b3c007)
- 2027-01-01 22:41:40: pod oomkill-7df4bd888d-926br: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2027-01-01 22:41:40: pod oomkill-7df4bd888d-926br: container app terminated: OOMKilled, exit 137

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-926br, container app

Pod oomkill-7df4bd888d-926br: container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2027-01-02T01:41:40Z`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-926br/evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-926br --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-926br -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2027-01-01 22:38:38

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2027-01-01 22:38:38 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2027-01-01 22:41:41 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2027-01-01 22:38:38 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| Not ready, with restarts | 1 | triagem-worker2 | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-926br | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-926br/summary.md](pods/oomkill-7df4bd888d-926br/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:38 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet created (revision 1: app=python:3.12-alpine) |
| 2027-01-01 22:38:38 | Deployment/oomkill | condition Progressing=True (NewReplicaSetAvailable) |
| 2027-01-01 22:38:38 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2027-01-01 22:38:38 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7hdfv |
| 2027-01-01 22:38:38 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7hdfv to triagem-worker2 |
| 2027-01-01 22:38:39 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2027-01-01 22:38:43 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.578s (4.578s including waiting). Image size: 18585591 bytes. |
| 2027-01-01 22:41:33 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Created: Container created (6x, first at 2027-01-01 22:38:43) |
| 2027-01-01 22:41:33 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Started: Container started (6x, first at 2027-01-01 22:38:43) |
| 2027-01-01 22:41:33 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2027-01-01 22:38:44) |
| 2027-01-01 22:41:34 | Pod/oomkill-7df4bd888d-7hdfv | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7hdfv_triagem-lab(d14e5e3b-46c2-434c-ad0d-4ae552b3c007) (7x, first at 2027-01-01 22:38:45) |
| 2027-01-01 22:41:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-926br |
| 2027-01-01 22:41:41 | Deployment/oomkill | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod triagem-lab/oomkill-7df4bd888d-7hdfv no longer exists in the cluster; collected Deployment oomkill, derived from the name
- logs of pod oomkill-7df4bd888d-7hdfv were lost when the pod was removed
- pod oomkill-7df4bd888d-926br: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- pod oomkill-7df4bd888d-926br: previous log of container app unavailable: unable to retrieve container logs for containerd://5c5553156ca44416b265af34470efbd015801b335eca554c9c9649bec2e83fea

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
