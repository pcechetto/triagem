# Evidence: pod triagem-lab/startup-ccfb9f6d9-2v26k

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:14
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `triagem-lab/startup-ccfb9f6d9-2v26k`, resolved as Pod triagem-lab/startup-ccfb9f6d9-2v26k
  - Pod triagem-lab/startup-ccfb9f6d9-2v26k exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 7
- Last termination: `web` Completed, exit 0, end 2026-12-26 23:29:53
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 18x on Pod/startup-ccfb9f6d9-2v26k, last at 2026-12-26 23:25:35; BackOff 10x on Pod/startup-ccfb9f6d9-2v26k, last at 2026-12-26 23:29:06
- Log of `web`: 41 line(s) collected, 0 recognized as error lines
- Log of the previous run of `web`: 41 line(s) collected, 0 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 23:23:23: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:23:23: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:25:35: Pod/startup-ccfb9f6d9-2v26k: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-26 23:29:06: Pod/startup-ccfb9f6d9-2v26k: BackOff 10x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-2v26k_triagem-lab(8b833c1a-37f8-41c2-b3c1-40435a95b68f)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-2v26k, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/8/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/8/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `7`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-2v26k`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-2v26k -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 23:23:23
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-26 23:23:23, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 7 | Completed, exit 0, end 2026-12-26 23:29:53 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:23 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:23 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:23 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 23:23:23 |  |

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
| 2026-12-26 23:23:23 | Pod/startup-ccfb9f6d9-2v26k | pod created |
| 2026-12-26 23:23:23 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-2v26k to triagem-worker2 |
| 2026-12-26 23:23:23 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 23:23:23 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-2v26k |
| 2026-12-26 23:23:37 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 986ms (13.692s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 23:25:29 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Created: Container created (6x, first at 2026-12-26 23:23:37) |
| 2026-12-26 23:25:29 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Started: Container started (6x, first at 2026-12-26 23:23:37) |
| 2026-12-26 23:25:35 | Pod/startup-ccfb9f6d9-2v26k | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, first at 2026-12-26 23:23:38) |
| 2026-12-26 23:25:35 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-26 23:23:44) |
| 2026-12-26 23:28:55 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-26 23:29:06 | Pod/startup-ccfb9f6d9-2v26k | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-2v26k_triagem-lab(8b833c1a-37f8-41c2-b3c1-40435a95b68f) (10x, first at 2026-12-26 23:24:02) |
| 2026-12-26 23:29:16 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (2x, first at 2026-12-26 23:23:18) |
| 2026-12-26 23:29:47 | container/web | previous run started |
| 2026-12-26 23:29:47 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, first at 2026-12-26 23:23:44) |
| 2026-12-26 23:29:53 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 23:29:53 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3900 bytes).

### web, previous run (previous)

41 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3900 bytes).

````
2026-12-27T02:29:47.177025058Z 2026/12/27 02:29:47 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-27T02:29:47.177025558Z 2026/12/27 02:29:47 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-27T02:29:47.177026100Z 2026/12/27 02:29:47 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-27T02:29:47.177046223Z 2026/12/27 02:29:47 [notice] 1#1: start worker processes
2026-12-27T02:29:47.177082179Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 37
2026-12-27T02:29:47.177116218Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 38
2026-12-27T02:29:47.177192421Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 39
2026-12-27T02:29:47.177193213Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 40
2026-12-27T02:29:53.429205469Z 2026/12/27 02:29:53 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-27T02:29:53.429220009Z 2026/12/27 02:29:53 [notice] 37#37: gracefully shutting down
2026-12-27T02:29:53.429221801Z 2026/12/27 02:29:53 [notice] 37#37: exiting
2026-12-27T02:29:53.429222676Z 2026/12/27 02:29:53 [notice] 37#37: exit
2026-12-27T02:29:53.429223426Z 2026/12/27 02:29:53 [notice] 38#38: gracefully shutting down
2026-12-27T02:29:53.429224218Z 2026/12/27 02:29:53 [notice] 38#38: exiting
2026-12-27T02:29:53.429225051Z 2026/12/27 02:29:53 [notice] 38#38: exit
2026-12-27T02:29:53.429232259Z 2026/12/27 02:29:53 [notice] 39#39: gracefully shutting down
2026-12-27T02:29:53.429233883Z 2026/12/27 02:29:53 [notice] 39#39: exiting
2026-12-27T02:29:53.429234633Z 2026/12/27 02:29:53 [notice] 39#39: exit
2026-12-27T02:29:53.429303129Z 2026/12/27 02:29:53 [notice] 40#40: gracefully shutting down
2026-12-27T02:29:53.429308212Z 2026/12/27 02:29:53 [notice] 40#40: exiting
2026-12-27T02:29:53.429359000Z 2026/12/27 02:29:53 [notice] 40#40: exit
2026-12-27T02:29:53.443726518Z 2026/12/27 02:29:53 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-27T02:29:53.443732934Z 2026/12/27 02:29:53 [notice] 1#1: worker process 39 exited with code 0
2026-12-27T02:29:53.443734017Z 2026/12/27 02:29:53 [notice] 1#1: worker process 40 exited with code 0
2026-12-27T02:29:53.443735601Z 2026/12/27 02:29:53 [notice] 1#1: signal 29 (SIGIO) received
2026-12-27T02:29:53.443736642Z 2026/12/27 02:29:53 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-27T02:29:53.446025187Z 2026/12/27 02:29:53 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-27T02:29:53.446032770Z 2026/12/27 02:29:53 [notice] 1#1: worker process 37 exited with code 0
2026-12-27T02:29:53.446034062Z 2026/12/27 02:29:53 [notice] 1#1: worker process 38 exited with code 0
2026-12-27T02:29:53.446043644Z 2026/12/27 02:29:53 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
