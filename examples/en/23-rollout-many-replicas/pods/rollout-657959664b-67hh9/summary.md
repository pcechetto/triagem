# Evidence: pod triagem-lab/rollout-657959664b-67hh9

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:15
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `app` Error, exit 1, end 2026-12-26 23:29:54
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Failed 1x on Pod/rollout-657959664b-67hh9, last at 2026-12-26 23:24:18; Unhealthy 6x on Pod/rollout-657959664b-67hh9, last at 2026-12-26 23:29:54; BackOff 14x on Pod/rollout-657959664b-67hh9, last at 2026-12-26 23:31:04
- Log of `app`: 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app`: 2 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-26 23:29:54: container app: last termination Error, exit 1; 6 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 23:23:47: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:23:47: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:31:04: Pod/rollout-657959664b-67hh9: BackOff 14x; last message: Back-off restarting failed container app in pod rollout-657959664b-67hh9_triagem-lab(dcdaa11f-b120-414b-95a1-6a58f58d772e)
- 2026-12-26 23:29:54: Pod/rollout-657959664b-67hh9: Unhealthy 6x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state
- 2026-12-26 23:24:18: Pod/rollout-657959664b-67hh9: Failed 1x; last message: Error: failed to create containerd task: failed to create shim task: failed to s … ifo "/run/containerd/io.containerd.grpc.v1.cri/containers/app/io/478249649/app-stdout" failed: context deadline exceeded

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/rollout-657959664b-67hh9, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `raw/logs/app.previous.log` `L2`: `2026-12-27T02:29:54.212467718Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-67hh9 -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-67hh9`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 23:23:47
- Owner: Deployment/rollout (revision 2, replicas ready 21/28, updated 14) → ReplicaSet/rollout-657959664b (revision 2, created at 2026-12-26 23:23:47, replicas ready 0/14) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, end 2026-12-26 23:29:54 | cpu=5m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:48 |  |
| Initialized | True |  | 2026-12-26 23:23:47 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:47 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:47 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:23:47 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 270m | 6.8% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 6 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:23:47 | Pod/rollout-657959664b-67hh9 | pod created |
| 2026-12-26 23:23:47 | Pod/rollout-657959664b-67hh9 | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-67hh9 to triagem-worker |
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
| 2026-12-26 23:24:18 | Pod/rollout-657959664b-67hh9 | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: failed to start io pipe copy: unable to copy pipes: containerd-shim: opening w/o fifo "/run/containerd/io.containerd.grpc.v1.cri/containers/app/io/478249649/app-stdout" failed: context deadline exceeded |
| 2026-12-26 23:29:54 | container/app | previous run started |
| 2026-12-26 23:29:54 | container/app | previous run ended: Error, exit 1, end 2026-12-26 23:29:54 |
| 2026-12-26 23:29:54 | Pod/rollout-657959664b-67hh9 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (7x, first at 2026-12-26 23:23:48) |
| 2026-12-26 23:29:54 | Pod/rollout-657959664b-67hh9 | [Normal] Created: Container created (7x, first at 2026-12-26 23:23:48) |
| 2026-12-26 23:29:54 | Pod/rollout-657959664b-67hh9 | [Normal] Started: Container started (6x, first at 2026-12-26 23:24:19) |
| 2026-12-26 23:29:54 | Pod/rollout-657959664b-67hh9 | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (6x, first at 2026-12-26 23:24:19) |
| 2026-12-26 23:31:04 | Pod/rollout-657959664b-67hh9 | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-67hh9_triagem-lab(dcdaa11f-b120-414b-95a1-6a58f58d772e) (14x, first at 2026-12-26 23:24:20) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (118 bytes).

### app, previous run (previous)

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (118 bytes).

````
2026-12-27T02:29:54.212450303Z starting release 2
2026-12-27T02:29:54.212467718Z error: CACHE_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
