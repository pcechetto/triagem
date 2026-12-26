# Evidence: pod triagem-lab/rollout-657959664b-52rhm

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 17:49:55
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` Error, exit 1, end 2026-12-26 17:48:42
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 5x on Pod/rollout-657959664b-52rhm, last at 2026-12-26 17:48:42; BackOff 12x on Pod/rollout-657959664b-52rhm, last at 2026-12-26 17:49:49
- Log of `app`: 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app`: 2 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-26 17:48:42: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 17:45:45: condition Ready=False (ContainersNotReady)
- 2026-12-26 17:45:45: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:49:49: Pod/rollout-657959664b-52rhm: BackOff 12x; last message: Back-off restarting failed container app in pod rollout-657959664b-52rhm_triagem-lab(5abef01b-3b33-4b19-a2d2-f86ff6976f23)
- 2026-12-26 17:48:42: Pod/rollout-657959664b-52rhm: Unhealthy 5x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/rollout-657959664b-52rhm, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L2`: `2026-12-26T20:48:42.462944064Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-52rhm -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-52rhm`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 17:45:45
- Owner: Deployment/rollout (revision 2, replicas ready 21/28, updated 14) → ReplicaSet/rollout-657959664b (revision 2, created at 2026-12-26 17:45:45, replicas ready 0/14) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-26 17:48:42 | cpu=5m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:46 |  |
| Initialized | True |  | 2026-12-26 17:45:45 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:45:45 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:45:45 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 17:45:45 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 274 Mi | 4.6% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 26 | 23.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-ssths | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-kxtsp | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p8fr8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-9p7rh | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-52rhm | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6d25p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6rqnl | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-77mvc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-dmpcg | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jf4vb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xlrhp | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-4k5vt | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5nh9p | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5qxbd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9dnf7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bcbzn | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cxts7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d6tlp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-fmlwv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftl6n | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gwrs4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-hgq4g | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-jcxs5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-s8hn7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-trd7j | Running | 1/1 | 0 | - | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 17:45:45 | Pod/rollout-657959664b-52rhm | pod created |
| 2026-12-26 17:45:45 | Pod/rollout-657959664b-52rhm | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-52rhm to triagem-worker2 |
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
| 2026-12-26 17:45:47 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to create exec "03e228c80c12ac916ee480dc16798da36ed6de90b531099d90d8a7ad98194190": task f3ca33a72dde69cfa868bddc006ccd88bdd4ae86336b1eaf6945e077b3cb53cc not found |
| 2026-12-26 17:45:48 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task 4de23dd2844402fcca300781c67d7acd1d96b57f77fd4aeec7f8622d9c29bcd1 not found |
| 2026-12-26 17:46:22 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task 0df56173e64b40918dbb108cda0ad3b4d38dca31488a617af28d6d2c04ac30a3 not found |
| 2026-12-26 17:48:42 | container/app | previous run started |
| 2026-12-26 17:48:42 | container/app | previous run ended: Error, exit 1, end 2026-12-26 17:48:42 |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, first at 2026-12-26 17:45:46) |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Normal] Created: Container created (6x, first at 2026-12-26 17:45:46) |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Normal] Started: Container started (6x, first at 2026-12-26 17:45:46) |
| 2026-12-26 17:48:42 | Pod/rollout-657959664b-52rhm | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (2x, first at 2026-12-26 17:47:21) |
| 2026-12-26 17:49:49 | Pod/rollout-657959664b-52rhm | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-52rhm_triagem-lab(5abef01b-3b33-4b19-a2d2-f86ff6976f23) (12x, first at 2026-12-26 17:45:48) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (118 bytes).

### app, previous run (previous)

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (118 bytes).

````
2026-12-26T20:48:42.462944689Z starting release 2
2026-12-26T20:48:42.462944064Z error: CACHE_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
