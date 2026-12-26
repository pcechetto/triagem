# Evidence: pod triagem-lab/rollout-657959664b-c2994

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:10
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` Error, exit 1, end 2026-12-26 16:06:43
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 5x on Pod/rollout-657959664b-c2994, last at 2026-12-26 16:06:43; BackOff 11x on Pod/rollout-657959664b-c2994, last at 2026-12-26 16:06:45
- Log of `app`: 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app`: 2 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-26 16:06:43: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 16:03:55: condition Ready=False (ContainersNotReady)
- 2026-12-26 16:03:55: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:06:45: Pod/rollout-657959664b-c2994: BackOff 11x; last message: Back-off restarting failed container app in pod rollout-657959664b-c2994_triagem-lab(e1aa66af-e83e-48d1-bac6-f897e0a9d629)
- 2026-12-26 16:06:43: Pod/rollout-657959664b-c2994: Unhealthy 5x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task c3b05670b77220caa1615155e40c62740531f3bc5bec7bb387f97800f45304ea not found

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/rollout-657959664b-c2994, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L2`: `2026-12-26T19:06:43.532317039Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-c2994 -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-c2994`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 16:03:55
- Owner: Deployment/rollout (revision 2, replicas ready 21/28, updated 14) → ReplicaSet/rollout-657959664b (revision 2, created at 2026-12-26 16:03:55, replicas ready 0/14) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-26 16:06:43 | cpu=5m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 16:03:55 |  |
| Initialized | True |  | 2026-12-26 16:03:55 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:03:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:03:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 16:03:55 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 265m | 6.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-2w492 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-j2vtg | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-pxpbx | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2pgm5 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-kqldv | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-d8bpn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jdldt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kgr4p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-psd27 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s86r5 | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-qk9zw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-r5s7c | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-56qsh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6j5qq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6jq7f | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-c8zln | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d5nx4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dx296 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f7wvh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lkwjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pkkm8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-q9bl5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-swz58 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xp5l2 | Running | 1/1 | 0 | - | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 16:03:55 | Pod/rollout-657959664b-c2994 | pod created |
| 2026-12-26 16:03:55 | Pod/rollout-657959664b-c2994 | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-c2994 to triagem-worker |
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
| 2026-12-26 16:03:56 | Pod/rollout-657959664b-c2994 | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: failed to create exec "78423eaf49ec741bbf9258cc8dcbe915ee0204ffe50e6049de07fb87a633c7af": cannot exec in a stopped state |
| 2026-12-26 16:05:21 | Pod/rollout-657959664b-c2994 | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (3x, first at 2026-12-26 16:04:08) |
| 2026-12-26 16:06:43 | container/app | previous run started |
| 2026-12-26 16:06:43 | container/app | previous run ended: Error, exit 1, end 2026-12-26 16:06:43 |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, first at 2026-12-26 16:03:55) |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Normal] Created: Container created (6x, first at 2026-12-26 16:03:56) |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Normal] Started: Container started (6x, first at 2026-12-26 16:03:56) |
| 2026-12-26 16:06:43 | Pod/rollout-657959664b-c2994 | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task c3b05670b77220caa1615155e40c62740531f3bc5bec7bb387f97800f45304ea not found |
| 2026-12-26 16:06:45 | Pod/rollout-657959664b-c2994 | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-c2994_triagem-lab(e1aa66af-e83e-48d1-bac6-f897e0a9d629) (11x, first at 2026-12-26 16:03:57) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (118 bytes).

### app, previous run (previous)

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (118 bytes).

````
2026-12-26T19:06:43.532307789Z starting release 2
2026-12-26T19:06:43.532317039Z error: CACHE_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
