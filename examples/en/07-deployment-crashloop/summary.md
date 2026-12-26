# Evidence: deploy triagem-lab/crashloop

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:07
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `crashloop`, resolved as Deployment triagem-lab/crashloop
  - namespace triagem-lab found by searching for "crashloop" in all namespaces
  - Pod triagem-lab/crashloop does not exist
  - Deployment triagem-lab/crashloop exists

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Progressing=True, Available=False
- Pods of the Deployment: 1; collected: 1
- Pods with a container in waiting (CrashLoopBackOff): 1, on node triagem-worker, revision 1
- Pod `crashloop-7c6cd645cc-pxpbx`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 16:06:36
- Warning events: BackOff 8x on Pod/crashloop-7c6cd645cc-pxpbx, last at 2026-12-26 16:08:05
- Log of `app` (Pod/crashloop-7c6cd645cc-pxpbx): 4 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/crashloop-7c6cd645cc-pxpbx): 4 line(s) collected, 1 recognized as error lines

### Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-26 16:06:37: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-26 16:03:30: current revision 1 created (app=busybox:1.36)
- 2026-12-26 16:06:36: pod crashloop-7c6cd645cc-pxpbx: container app: last termination Error, exit 1; 5 restart(s)
- pod crashloop-7c6cd645cc-pxpbx: container app in waiting: CrashLoopBackOff

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-pxpbx, container app

Pod crashloop-7c6cd645cc-pxpbx: container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `pods/crashloop-7c6cd645cc-pxpbx/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/crashloop-7c6cd645cc-pxpbx/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/crashloop-7c6cd645cc-pxpbx/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/crashloop-7c6cd645cc-pxpbx/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/crashloop-7c6cd645cc-pxpbx/raw/logs/app.previous.log` `L4`: `2026-12-26T19:06:36.544968212Z error: DB_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-pxpbx -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-pxpbx`

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-26 16:03:30

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-26 16:03:30 | ReplicaSet "crashloop-7c6cd645cc" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 16:06:37 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| crashloop-7c6cd645cc | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-26 16:03:30 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| With a container in waiting (CrashLoopBackOff) | 1 | triagem-worker | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| crashloop-7c6cd645cc-pxpbx | Running | 0/1 | 5 | Error | [pods/crashloop-7c6cd645cc-pxpbx/summary.md](pods/crashloop-7c6cd645cc-pxpbx/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:30 | ReplicaSet/crashloop-7c6cd645cc | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-26 16:03:30 | Deployment/crashloop | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-26 16:03:30 | Deployment/crashloop | [Normal] ScalingReplicaSet: Scaled up replica set crashloop-7c6cd645cc from 0 to 1 |
| 2026-12-26 16:03:30 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-pxpbx |
| 2026-12-26 16:06:37 | Deployment/crashloop | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod crashloop-7c6cd645cc-pxpbx: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
