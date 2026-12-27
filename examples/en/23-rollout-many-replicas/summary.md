# Evidence: deploy triagem-lab/rollout

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:15
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `triagem-lab/rollout`, resolved as Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout does not exist
  - Deployment triagem-lab/rollout exists

## What was observed

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Deployment conditions: Available=True, Progressing=True
- Pods of the Deployment: 35; collected: 5
- Pods with a container in waiting (CrashLoopBackOff): 14; by node: triagem-worker (7), triagem-worker2 (7); revision 2
- Pods ready: 21, revision 1
- Pod `rollout-657959664b-2k9m8`: Running, 0/1 ready, 6 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 23:29:28
- Pod `rollout-657959664b-2x6xg`: Running, 0/1 ready, 6 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 23:29:37
- Pod `rollout-657959664b-67hh9`: Running, 0/1 ready, 6 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 23:29:54
- Pod `rollout-657959664b-6d85t`: Running, 0/1 ready, 6 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 23:29:17
- Pod `rollout-657959664b-7h82b`: Running, 0/1 ready, 6 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 23:29:24
- Warning events: Unhealthy 6x on Pod/rollout-657959664b-2k9m8, last at 2026-12-26 23:29:28; BackOff 16x on Pod/rollout-657959664b-2k9m8, last at 2026-12-26 23:31:44; Unhealthy 6x on Pod/rollout-657959664b-2x6xg, last at 2026-12-26 23:29:37; BackOff 15x on Pod/rollout-657959664b-2x6xg, last at 2026-12-26 23:30:56; Failed 1x on Pod/rollout-657959664b-67hh9, last at 2026-12-26 23:24:18; Unhealthy 6x on Pod/rollout-657959664b-67hh9, last at 2026-12-26 23:29:54; BackOff 14x on Pod/rollout-657959664b-67hh9, last at 2026-12-26 23:31:04; Unhealthy 7x on Pod/rollout-657959664b-6d85t, last at 2026-12-26 23:29:17; BackOff 17x on Pod/rollout-657959664b-6d85t, last at 2026-12-26 23:32:07; Unhealthy 7x on Pod/rollout-657959664b-7h82b, last at 2026-12-26 23:29:24; BackOff 15x on Pod/rollout-657959664b-7h82b, last at 2026-12-26 23:32:11
- Log of `app` (Pod/rollout-657959664b-2k9m8): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-2k9m8): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-2x6xg): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-2x6xg): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-67hh9): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-67hh9): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-6d85t): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-6d85t): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-7h82b): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-7h82b): 2 line(s) collected, 1 recognized as error lines

### Key facts

- deployment with 21 of 28 replicas ready
- 2026-12-26 23:23:47: current revision 2 created (app=busybox:1.36)
- 2026-12-26 23:29:17 to 2026-12-26 23:29:54: pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: container app: last termination Error, exit 1; 6 restart(s)
- pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: container app in waiting: CrashLoopBackOff
- 2026-12-26 23:29:28 to 2026-12-26 23:29:54: pods rollout-657959664b-2k9m8, rollout-657959664b-67hh9: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 23:29:37: Pod/rollout-657959664b-2x6xg: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task 1a7eb075ef7066b09ae33d62323a70bd5c92e4971baf4aecc8f863ae838b5878 not found
- 2026-12-26 23:29:17: Pod/rollout-657959664b-6d85t: Unhealthy 7x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task e48f690ab966ff238ae66da4a3266913e4741c05d277dafeaba819fb995f2170 not found
- 2026-12-26 23:29:24: Pod/rollout-657959664b-7h82b: Unhealthy 7x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task be26c9ad34e9bcbbef690a248d2f0df16d035e9b80bc956243b241c9803b90d5 not found

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

The evidence and the next steps below are the ones of pod rollout-657959664b-2k9m8; the other pods have theirs in `pods/<pod>/summary.md`.

Evidence:

- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-2k9m8/evidence.json` `/pod/containers/0/restartCount`: `6`
- `pods/rollout-657959664b-2k9m8/raw/logs/app.previous.log` `L2`: `2026-12-27T02:29:28.219869960Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-2k9m8 -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-2k9m8`

## Deployment

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Current revision: 2
- Strategy: RollingUpdate
- Created at: 2026-12-26 23:23:22

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2026-12-26 23:29:16 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 23:23:24 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2026-12-26 23:23:47 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2026-12-26 23:23:24 |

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
| rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-2k9m8/summary.md](pods/rollout-657959664b-2k9m8/summary.md) |
| rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-2x6xg/summary.md](pods/rollout-657959664b-2x6xg/summary.md) |
| rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-67hh9/summary.md](pods/rollout-657959664b-67hh9/summary.md) |
| rollout-657959664b-6d85t | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-6d85t/summary.md](pods/rollout-657959664b-6d85t/summary.md) |
| rollout-657959664b-7h82b | Running | 0/1 | 6 | Error | [pods/rollout-657959664b-7h82b/summary.md](pods/rollout-657959664b-7h82b/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-26 23:23:24 | Deployment/rollout | condition Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 23:23:24 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-vmw72 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-6fq77 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-5w9p2 |
| 2026-12-26 23:23:24 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-5vvv8 |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-9s4rh |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-ftld6 |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-n8twb |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-9swpp |
| 2026-12-26 23:23:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-v65qp |
| 2026-12-26 23:23:27 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-gqp7f (16x, first at 2026-12-26 23:23:26) |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | ReplicaSet created (revision 2: app=busybox:1.36) |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 22 |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 22 to 21 |
| 2026-12-26 23:23:47 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7h82b |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-sg9zv |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-7k2gg |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-mh65h |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-cqpwr |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-fbh2k |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-tzdkv |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-h7k56 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-2k9m8 |
| 2026-12-26 23:23:47 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-67hh9 (5x, first at 2026-12-26 23:23:47) |
| 2026-12-26 23:29:16 | Deployment/rollout | condition Available=True (MinimumReplicasAvailable) |

## Collection gaps

- pods rollout-657959664b-2k9m8, rollout-657959664b-2x6xg, rollout-657959664b-67hh9, rollout-657959664b-6d85t, rollout-657959664b-7h82b: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
