# Evidence: deploy triagem-lab/rollout

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 17:49:55
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.17.0
- Target received: `triagem-lab/rollout`, resolved as Deployment triagem-lab/rollout
  - Pod triagem-lab/rollout does not exist
  - Deployment triagem-lab/rollout exists

## What was observed

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Deployment conditions: Available=True, Progressing=True
- Pods of the Deployment: 35; collected: 5
- Pods with a container in waiting (CrashLoopBackOff): 14; by node: triagem-worker (7), triagem-worker2 (7); revision 2
- Pods ready: 21, revision 1
- Pod `rollout-657959664b-52rhm`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 17:48:42
- Pod `rollout-657959664b-6d25p`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 17:48:38
- Pod `rollout-657959664b-6rqnl`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 17:48:49
- Pod `rollout-657959664b-77mvc`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 17:48:43
- Pod `rollout-657959664b-bjgs2`: Running, 0/1 ready, 5 restart(s); last termination: `app` Error, exit 1, end 2026-12-26 17:48:45
- Warning events: Unhealthy 5x on Pod/rollout-657959664b-52rhm, last at 2026-12-26 17:48:42; BackOff 12x on Pod/rollout-657959664b-52rhm, last at 2026-12-26 17:49:49; Unhealthy 6x on Pod/rollout-657959664b-6d25p, last at 2026-12-26 17:48:38; BackOff 12x on Pod/rollout-657959664b-6d25p, last at 2026-12-26 17:49:47; Unhealthy 5x on Pod/rollout-657959664b-6rqnl, last at 2026-12-26 17:48:49; BackOff 10x on Pod/rollout-657959664b-6rqnl, last at 2026-12-26 17:48:51; Unhealthy 6x on Pod/rollout-657959664b-77mvc, last at 2026-12-26 17:48:43; BackOff 10x on Pod/rollout-657959664b-77mvc, last at 2026-12-26 17:48:45; Unhealthy 6x on Pod/rollout-657959664b-bjgs2, last at 2026-12-26 17:48:45; BackOff 11x on Pod/rollout-657959664b-bjgs2, last at 2026-12-26 17:48:47
- Log of `app` (Pod/rollout-657959664b-52rhm): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-52rhm): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-6d25p): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-6d25p): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-6rqnl): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-6rqnl): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-77mvc): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-77mvc): 2 line(s) collected, 1 recognized as error lines
- Log of `app` (Pod/rollout-657959664b-bjgs2): 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/rollout-657959664b-bjgs2): 2 line(s) collected, 1 recognized as error lines

### Key facts

- deployment with 21 of 28 replicas ready
- 2026-12-26 17:45:45: current revision 2 created (app=busybox:1.36)
- 2026-12-26 17:48:42: pod rollout-657959664b-52rhm: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-52rhm: container app in waiting: CrashLoopBackOff
- 2026-12-26 17:48:42: Pod/rollout-657959664b-52rhm: Unhealthy 5x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:38: pod rollout-657959664b-6d25p: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-6d25p: container app in waiting: CrashLoopBackOff
- 2026-12-26 17:48:38: Pod/rollout-657959664b-6d25p: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:49: pod rollout-657959664b-6rqnl: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-6rqnl: container app in waiting: CrashLoopBackOff
- 2026-12-26 17:48:49: Pod/rollout-657959664b-6rqnl: Unhealthy 5x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:43: pod rollout-657959664b-77mvc: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-77mvc: container app in waiting: CrashLoopBackOff
- 2026-12-26 17:48:43: Pod/rollout-657959664b-77mvc: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 17:48:45: pod rollout-657959664b-bjgs2: container app: last termination Error, exit 1; 5 restart(s)
- pod rollout-657959664b-bjgs2: container app in waiting: CrashLoopBackOff
- 2026-12-26 17:48:45: Pod/rollout-657959664b-bjgs2: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: 5 pods, container app

Pods rollout-657959664b-52rhm, rollout-657959664b-6d25p, rollout-657959664b-6rqnl, rollout-657959664b-77mvc, rollout-657959664b-bjgs2: container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

The evidence and the next steps below are the ones of pod rollout-657959664b-52rhm; the other pods have theirs in `pods/<pod>/summary.md`.

Evidence:

- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/rollout-657959664b-52rhm/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/rollout-657959664b-52rhm/raw/logs/app.previous.log` `L2`: `2026-12-26T20:48:42.462944064Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-52rhm -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-52rhm`

## Deployment

- Replicas: desired 28, ready 21, updated 14, available 21, unavailable 14
- Current revision: 2
- Strategy: RollingUpdate
- Created at: 2026-12-26 17:45:21

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Available | True | MinimumReplicasAvailable | 2026-12-26 17:45:45 | Deployment has minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 17:45:22 | ReplicaSet "rollout-657959664b" is progressing. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| rollout-657959664b | 2 | true | 0/14 | app=busybox:1.36 | 2026-12-26 17:45:45 |
| rollout-79b87db4b8 | 1 | false | 21/21 | app=busybox:1.36 | 2026-12-26 17:45:22 |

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
| rollout-657959664b-52rhm | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-52rhm/summary.md](pods/rollout-657959664b-52rhm/summary.md) |
| rollout-657959664b-6d25p | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-6d25p/summary.md](pods/rollout-657959664b-6d25p/summary.md) |
| rollout-657959664b-6rqnl | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-6rqnl/summary.md](pods/rollout-657959664b-6rqnl/summary.md) |
| rollout-657959664b-77mvc | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-77mvc/summary.md](pods/rollout-657959664b-77mvc/summary.md) |
| rollout-657959664b-bjgs2 | Running | 0/1 | 5 | Error | [pods/rollout-657959664b-bjgs2/summary.md](pods/rollout-657959664b-bjgs2/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-26 17:45:22 | Deployment/rollout | condition Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 17:45:22 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-79b87db4b8 from 0 to 28 |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-ftl6n |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-n6dj4 |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-d6tlp |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-2xbbv |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-fmlwv |
| 2026-12-26 17:45:22 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-qmphg |
| 2026-12-26 17:45:23 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-5qxbd |
| 2026-12-26 17:45:23 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-pgr2t |
| 2026-12-26 17:45:23 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: Created pod: rollout-79b87db4b8-hgq4g |
| 2026-12-26 17:45:25 | ReplicaSet/rollout-79b87db4b8 | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-79b87db4b8-7mq4p (16x, first at 2026-12-26 17:45:25) |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | ReplicaSet created (revision 2: app=busybox:1.36) |
| 2026-12-26 17:45:45 | Deployment/rollout | condition Available=True (MinimumReplicasAvailable) |
| 2026-12-26 17:45:45 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 0 to 7 |
| 2026-12-26 17:45:45 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled down replica set rollout-79b87db4b8 from 28 to 21 |
| 2026-12-26 17:45:45 | Deployment/rollout | [Normal] ScalingReplicaSet: Scaled up replica set rollout-657959664b from 7 to 14 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-jf4vb |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-ll45p |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-dmpcg |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-52rhm |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-xglch |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bnsw4 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-77mvc |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-bjgs2 |
| 2026-12-26 17:45:45 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: Created pod: rollout-657959664b-t24xx |
| 2026-12-26 17:45:46 | ReplicaSet/rollout-657959664b | [Normal] SuccessfulCreate: (combined from similar events): Created pod: rollout-657959664b-s8x5n (5x, first at 2026-12-26 17:45:45) |

## Collection gaps

- pods rollout-657959664b-52rhm, rollout-657959664b-6d25p, rollout-657959664b-6rqnl, rollout-657959664b-77mvc, rollout-657959664b-bjgs2: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
