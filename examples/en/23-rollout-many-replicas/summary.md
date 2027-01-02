# Evidence: deploy triagem-lab/rollout

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:43:09
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/rollout`, resolved as Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout does not exist
  - Deployment triagem-lab/rollout exists

## What was observed

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Deployment conditions: Available=True, Progressing=True
- Pods of the Deployment: 35; collected: 5
- Pods with a container in waiting (CrashLoopBackOff): 14; by node: triagem-worker (7), triagem-worker2 (7); revision 2
- Pods ready: 21, revision 1
- Pod `rollout-657959664b-4k4ts`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2027-01-01 22:41:54
- Pod `rollout-657959664b-7bn9d`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2027-01-01 22:42:02
- Pod `rollout-657959664b-7crb8`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2027-01-01 22:42:03
- Pod `rollout-657959664b-7wnw6`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2027-01-01 22:41:48
- Pod `rollout-657959664b-7xsn7`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2027-01-01 22:42:02
- Warning events: Unhealthy 5x on Pod/rollout-657959664b-4k4ts, last at 2027-01-01 22:41:54; BackOff 13x on Pod/rollout-657959664b-4k4ts, last at 2027-01-01 22:43:01; Unhealthy 6x on Pod/rollout-657959664b-7bn9d, last at 2027-01-01 22:42:02; BackOff 10x on Pod/rollout-657959664b-7bn9d, last at 2027-01-01 22:42:04; Unhealthy 6x on Pod/rollout-657959664b-7crb8, last at 2027-01-01 22:42:03; BackOff 10x on Pod/rollout-657959664b-7crb8, last at 2027-01-01 22:42:05; Unhealthy 6x on Pod/rollout-657959664b-7wnw6, last at 2027-01-01 22:41:48; BackOff 12x on Pod/rollout-657959664b-7wnw6, last at 2027-01-01 22:43:05; Unhealthy 6x on Pod/rollout-657959664b-7xsn7, last at 2027-01-01 22:42:02; BackOff 10x on Pod/rollout-657959664b-7xsn7, last at 2027-01-01 22:42:04
- Log of `app` (Pod/rollout-657959664b-4k4ts): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-4k4ts): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-7bn9d): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-7bn9d): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-7crb8): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-7crb8): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-7wnw6): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-7wnw6): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-7xsn7): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-7xsn7): 2 line(s) collected, 1 recognized as error lines

### Key facts

- deployment with 21 of 28 replicas ready
- 2027-01-01 22:39:02: current revision 2 created (app=busybox:1.36)
- 2027-01-01 22:41:48 to 2027-01-01 22:42:03: pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: container app: last termination Error, exit 1; 5 restart(s)
- pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: container app in waiting: CrashLoopBackOff
- 2027-01-01 22:41:48 to 2027-01-01 22:42:03: pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: Unhealthy 5 to 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

The evidence and the next steps below are the ones of pod rollout-657959664b-4k4ts; the other pods have theirs in `pods/<pod>/summary.md`.

Evidence:

- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-4k4ts/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/rollout-657959664b-4k4ts/raw/logs/app.previous.log` `L2`: `2027-01-02T01:41:54.860864765Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-4k4ts -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-4k4ts`

## Deployment

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Current revision: 2
- Strategy: RollingUpdate
- Created at: 2027-01-01 22:38:39

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2027-01-01 22:39:02 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2027-01-01 22:38:40 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2027-01-01 22:39:02 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2027-01-01 22:38:40 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| With a container in waiting (CrashLoopBackOff) | 2 | triagem-worker | 7 |
| With a container in waiting (CrashLoopBackOff) | 2 | triagem-worker2 | 7 |
| Ready | 1 | 2 nodes | 21 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 14 of 35; collected 5, the most severe of each state first, then of each revision and node (--max-pods).

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| rollout-657959664b-4k4ts | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-4k4ts/summary.md](pods/rollout-657959664b-4k4ts/summary.md) |
| rollout-657959664b-7bn9d | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7bn9d/summary.md](pods/rollout-657959664b-7bn9d/summary.md) |
| rollout-657959664b-7crb8 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7crb8/summary.md](pods/rollout-657959664b-7crb8/summary.md) |
| rollout-657959664b-7wnw6 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7wnw6/summary.md](pods/rollout-657959664b-7wnw6/summary.md) |
| rollout-657959664b-7xsn7 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-7xsn7/summary.md](pods/rollout-657959664b-7xsn7/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2027-01-01 22:38:40 | Deployment/rollout | condition Progressing=True (ReplicaSetUpdated) |
| 2027-01-01 22:38:40 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-4b8rk |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-kn5mc |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-9v48h |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-6dbnq |
| 2027-01-01 22:38:40 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-h4k75 |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-cflcq |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-lwlns |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-qjrwq |
| 2027-01-01 22:38:41 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-rpqc4 |
| 2027-01-01 22:38:43 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-gsbmb (16x, first at 2027-01-01 22:38:43) |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | ReplicaSet created (revision 2: app=busybox:1.36) |
| 2027-01-01 22:39:02 | Deployment/rollout | condition Available=True (MinimumReplicasAvailable) |
| 2027-01-01 22:39:02 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2027-01-01 22:39:02 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 21 |
| 2027-01-01 22:39:02 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-4k4ts |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-zttfq |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-w7pgf |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7xsn7 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7bn9d |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-x7np4 |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-j66jn |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-gvbxp |
| 2027-01-01 22:39:02 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-twmr8 |
| 2027-01-01 22:39:03 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-7wnw6 (5x, first at 2027-01-01 22:39:02) |

## Collection gaps

- pods rollout-657959664b-4k4ts, rollout-657959664b-7bn9d, rollout-657959664b-7crb8, rollout-657959664b-7wnw6, rollout-657959664b-7xsn7: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
