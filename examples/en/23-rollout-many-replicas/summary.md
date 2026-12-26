# Evidence: deploy triagem-lab/rollout

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:10
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/rollout`, resolved as Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout does not exist
  - Deployment triagem-lab/rollout exists

## What was observed

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Deployment conditions: Available=True, Progressing=True
- Pods of the Deployment: 35; collected: 5
- Pods with a container in waiting (CrashLoopBackOff): 14; by node: triagem-worker (7), triagem-worker2 (7); revision 2
- Pods ready: 21, revision 1
- Pod `rollout-657959664b-2b2kc`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 16:06:41
- Pod `rollout-657959664b-8mddt`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 16:06:58
- Pod `rollout-657959664b-95kns`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 16:06:44
- Pod `rollout-657959664b-bjr4f`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 16:06:42
- Pod `rollout-657959664b-c2994`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 16:06:43
- Warning events: Unhealthy 6x on Pod/rollout-657959664b-2b2kc, last at 2026-12-26 16:06:41; BackOff 12x on Pod/rollout-657959664b-2b2kc, last at 2026-12-26 16:07:50; Unhealthy 4x on Pod/rollout-657959664b-8mddt, last at 2026-12-26 16:06:58; BackOff 11x on Pod/rollout-657959664b-8mddt, last at 2026-12-26 16:07:00; Unhealthy 6x on Pod/rollout-657959664b-95kns, last at 2026-12-26 16:06:44; BackOff 11x on Pod/rollout-657959664b-95kns, last at 2026-12-26 16:08:09; Unhealthy 7x on Pod/rollout-657959664b-bjr4f, last at 2026-12-26 16:06:42; BackOff 11x on Pod/rollout-657959664b-bjr4f, last at 2026-12-26 16:08:06; Unhealthy 5x on Pod/rollout-657959664b-c2994, last at 2026-12-26 16:06:43; BackOff 11x on Pod/rollout-657959664b-c2994, last at 2026-12-26 16:06:45
- Log of `app` (Pod/rollout-657959664b-2b2kc): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-2b2kc): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-8mddt): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-8mddt): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-95kns): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-95kns): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-bjr4f): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-bjr4f): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-c2994): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-c2994): 2 line(s) collected, 1 recognized as error lines

### Key facts

- deployment with 21 of 28 replicas ready
- 2026-12-26 16:03:55: current revision 2 created (app=busybox:1.36)
- 2026-12-26 16:06:41: pod rollout-657959664b-2b2kc: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-2b2kc: container app in waiting: CrashLoopBackOff
- 2026-12-26 16:06:41: Pod/rollout-657959664b-2b2kc: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task b04a68eab060935ea9fc0645fc65323d3dc182221f2099ce08776606f0e15fde not found
- 2026-12-26 16:06:58: pod rollout-657959664b-8mddt: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-8mddt: container app in waiting: CrashLoopBackOff
- 2026-12-26 16:06:58: Pod/rollout-657959664b-8mddt: Unhealthy 4x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 16:06:44: pod rollout-657959664b-95kns: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-95kns: container app in waiting: CrashLoopBackOff
- 2026-12-26 16:06:44: Pod/rollout-657959664b-95kns: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 16:06:42: pod rollout-657959664b-bjr4f: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-bjr4f: container app in waiting: CrashLoopBackOff
- 2026-12-26 16:06:42: Pod/rollout-657959664b-bjr4f: Unhealthy 7x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 16:06:43: pod rollout-657959664b-c2994: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-c2994: container app in waiting: CrashLoopBackOff
- 2026-12-26 16:06:43: Pod/rollout-657959664b-c2994: Unhealthy 5x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task c3b05670b77220caa1615155e40c62740531f3bc5bec7bb387f97800f45304ea not found

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-2b2kc, rollout-657959664b-8mddt, rollout-657959664b-95kns, rollout-657959664b-bjr4f, rollout-657959664b-c2994: container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

The evidence and the next steps below are the ones of pod rollout-657959664b-2b2kc; the other pods have theirs in `pods/<pod>/summary.md`.

Evidence:

- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-2b2kc/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/rollout-657959664b-2b2kc/raw/logs/app.previous.log` `L2`: `2026-12-26T19:06:41.532433145Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-2b2kc -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-2b2kc`

## Deployment

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Current revision: 2
- Strategy: RollingUpdate
- Created at: 2026-12-26 16:03:30

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2026-12-26 16:03:55 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 16:03:32 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2026-12-26 16:03:55 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2026-12-26 16:03:32 |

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
| rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-2b2kc/summary.md](pods/rollout-657959664b-2b2kc/summary.md) |
| rollout-657959664b-8mddt | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-8mddt/summary.md](pods/rollout-657959664b-8mddt/summary.md) |
| rollout-657959664b-95kns | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-95kns/summary.md](pods/rollout-657959664b-95kns/summary.md) |
| rollout-657959664b-bjr4f | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-bjr4f/summary.md](pods/rollout-657959664b-bjr4f/summary.md) |
| rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-c2994/summary.md](pods/rollout-657959664b-c2994/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:32 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-26 16:03:32 | Deployment/rollout | condition Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 16:03:32 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2026-12-26 16:03:32 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-56qsh |
| 2026-12-26 16:03:32 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-dbmg4 |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-d5nx4 |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-vzncs |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-6jq7f |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-g7mfh |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-2xhjx |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-f7wvh |
| 2026-12-26 16:03:33 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-q9bl5 |
| 2026-12-26 16:03:36 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-nqx2z (16x, first at 2026-12-26 16:03:35) |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | ReplicaSet created (revision 2: app=busybox:1.36) |
| 2026-12-26 16:03:55 | Deployment/rollout | condition Available=True (MinimumReplicasAvailable) |
| 2026-12-26 16:03:55 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2026-12-26 16:03:55 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 21 |
| 2026-12-26 16:03:55 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-jdldt |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-hl76r |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-c2994 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-95kns |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-f7xrb |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-s86r5 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-kgr4p |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bjr4f |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-psd27 |
| 2026-12-26 16:03:55 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-d8bpn (5x, first at 2026-12-26 16:03:55) |

## Collection gaps

- pods rollout-657959664b-2b2kc, rollout-657959664b-8mddt, rollout-657959664b-95kns, rollout-657959664b-bjr4f, rollout-657959664b-c2994: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
