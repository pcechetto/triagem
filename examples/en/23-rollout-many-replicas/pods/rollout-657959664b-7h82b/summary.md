# Evidence: pod triagem-lab/rollout-657959664b-7h82b

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:15
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `app` Error, exit 1, end 2026-12-26 23:29:24
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 7x on Pod/rollout-657959664b-7h82b, last at 2026-12-26 23:29:24; BackOff 15x on Pod/rollout-657959664b-7h82b, last at 2026-12-26 23:32:11
- Log of `app`: 2 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app`: 2 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-26 23:29:24: container app: last termination Error, exit 1; 6 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 23:23:47: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:23:47: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:32:11: Pod/rollout-657959664b-7h82b: BackOff 15x; last message: Back-off restarting failed container app in pod rollout-657959664b-7h82b_triagem-lab(65448469-2757-445d-872c-c4b65853a8a2)
- 2026-12-26 23:29:24: Pod/rollout-657959664b-7h82b: Unhealthy 7x; last message: Readiness probe errored and resulted in unknown state: rpc error: code = NotFoun … led to load task: no running task found: task be26c9ad34e9bcbbef690a248d2f0df16d035e9b80bc956243b241c9803b90d5 not found

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/rollout-657959664b-7h82b, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: CACHE_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `raw/logs/app.previous.log` `L1`: `2026-12-27T02:29:24.173905797Z error: CACHE_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs rollout-657959664b-7h82b -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 2 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod rollout-657959664b-7h82b`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 23:23:47
- Owner: Deployment/rollout (revision 2, replicas ready 21/28, updated 14) → ReplicaSet/rollout-657959664b (revision 2, created at 2026-12-26 23:23:47, replicas ready 0/14) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, end 2026-12-26 23:29:24 | cpu=5m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `RELEASE` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:47 |  |
| Initialized | True |  | 2026-12-26 23:23:47 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:47 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:47 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:23:47 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:29:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:29:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:29:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:29:16 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 305m | 7.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-2v26k | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-6d85t | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7h82b | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-b2b9x | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bdvxx | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-cqpwr | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-mh65h | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tzdkv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-x7qs2 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-rstbb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-ght5p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-vdc7r | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-nfltc | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-5kqvt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-5vvv8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6fq77 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6g6pc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-blgq7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dtmdc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftld6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n8twb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-v65qp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zbrlw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-4kdf5 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 23:23:47 | Pod/rollout-657959664b-7h82b | pod created |
| 2026-12-26 23:23:47 | Pod/rollout-657959664b-7h82b | [Normal] Scheduled: Successfully assigned triagem-lab/rollout-657959664b-7h82b to triagem-worker2 |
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
| 2026-12-26 23:25:13 | Pod/rollout-657959664b-7h82b | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = Unknown desc = failed to exec in container: container is in CONTAINER_EXITED state (5x, first at 2026-12-26 23:23:47) |
| 2026-12-26 23:28:55 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-26 23:29:16 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (2x, first at 2026-12-26 23:23:18) |
| 2026-12-26 23:29:24 | container/app | previous run started |
| 2026-12-26 23:29:24 | container/app | previous run ended: Error, exit 1, end 2026-12-26 23:29:24 |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (7x, first at 2026-12-26 23:23:47) |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Normal] Created: Container created (7x, first at 2026-12-26 23:23:47) |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Normal] Started: Container started (7x, first at 2026-12-26 23:23:47) |
| 2026-12-26 23:29:24 | Pod/rollout-657959664b-7h82b | [Warning] Unhealthy: Readiness probe errored and resulted in unknown state: rpc error: code = NotFound desc = failed to exec in container: failed to load task: no running task found: task be26c9ad34e9bcbbef690a248d2f0df16d035e9b80bc956243b241c9803b90d5 not found (2x, first at 2026-12-26 23:29:24) |
| 2026-12-26 23:32:11 | Pod/rollout-657959664b-7h82b | [Warning] BackOff: Back-off restarting failed container app in pod rollout-657959664b-7h82b_triagem-lab(65448469-2757-445d-872c-c4b65853a8a2) (15x, first at 2026-12-26 23:23:49) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (118 bytes).

### app, previous run (previous)

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (118 bytes).

````
2026-12-27T02:29:24.173905797Z error: CACHE_URL variable is missing
2026-12-27T02:29:24.173913005Z starting release 2
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
