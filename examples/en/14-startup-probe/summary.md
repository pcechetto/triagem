# Evidence: pod triagem-lab/startup-ccfb9f6d9-jl4c2

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-23 22:05:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.1
- Target received: `triagem-lab/startup-ccfb9f6d9-jl4c2`, resolved as Pod triagem-lab/startup-ccfb9f6d9-jl4c2
  - Pod triagem-lab/startup-ccfb9f6d9-jl4c2 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-jl4c2, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/10/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/10/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/11/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-jl4c2`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-jl4c2 -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-23 22:01:25: condition Ready=False (ContainersNotReady)
- 2026-12-23 22:01:25: condition ContainersReady=False (ContainersNotReady)
- 2026-12-23 22:04:07: Pod/startup-ccfb9f6d9-jl4c2: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-23 22:04:07: Pod/startup-ccfb9f6d9-jl4c2: BackOff 7x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-jl4c2_triagem-lab(f8f8dbd8-f7df-48a3-9428-3bf81576f13f)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-23 22:01:25
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-23 22:01:25, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-23 22:05:43 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 22:01:25 |  |
| Initialized | True |  | 2026-12-23 22:01:25 |  |
| Ready | False | ContainersNotReady | 2026-12-23 22:01:25 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 22:01:25 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-23 22:01:25 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 22:01:08 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 22:01:08 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 22:01:08 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 22:01:20 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-jl4c2 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-8ngs8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-m7n5n | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-tqksz | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-d2v8b | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-d8gld | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-j5gkv | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-23 22:01:08 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-23 22:01:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-23 22:01:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-23 22:01:25 | Pod/startup-ccfb9f6d9-jl4c2 | pod created |
| 2026-12-23 22:01:25 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-jl4c2 to triagem-worker |
| 2026-12-23 22:01:25 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-23 22:01:25 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-jl4c2 |
| 2026-12-23 22:01:40 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.047s (14.618s including waiting). Image size: 21832241 bytes. |
| 2026-12-23 22:04:00 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Created: Container created (6x, first at 2026-12-23 22:01:40) |
| 2026-12-23 22:04:00 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Started: Container started (6x, first at 2026-12-23 22:01:40) |
| 2026-12-23 22:04:00 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-23 22:01:46) |
| 2026-12-23 22:04:07 | Pod/startup-ccfb9f6d9-jl4c2 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, first at 2026-12-23 22:01:40) |
| 2026-12-23 22:04:07 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-23 22:01:46) |
| 2026-12-23 22:04:07 | Pod/startup-ccfb9f6d9-jl4c2 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-jl4c2_triagem-lab(f8f8dbd8-f7df-48a3-9428-3bf81576f13f) (7x, first at 2026-12-23 22:02:04) |
| 2026-12-23 22:05:37 | container/web | previous run started |
| 2026-12-23 22:05:43 | container/web | previous run ended: Completed, exit 0, end 2026-12-23 22:05:43 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4186 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4186 bytes).

````
2026-12-24T01:05:37.408377177Z 2026/12/24 01:05:37 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T01:05:37.408377927Z 2026/12/24 01:05:37 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T01:05:37.408378468Z 2026/12/24 01:05:37 [notice] 1#1: start worker processes
2026-12-24T01:05:37.408381593Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 37
2026-12-24T01:05:37.408808553Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 38
2026-12-24T01:05:37.408816928Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 39
2026-12-24T01:05:37.408818136Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 40
2026-12-24T01:05:43.487607261Z 2026/12/24 01:05:43 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T01:05:43.487660303Z 2026/12/24 01:05:43 [notice] 37#37: gracefully shutting down
2026-12-24T01:05:43.487664844Z 2026/12/24 01:05:43 [notice] 39#39: gracefully shutting down
2026-12-24T01:05:43.487666136Z 2026/12/24 01:05:43 [notice] 37#37: exiting
2026-12-24T01:05:43.487666678Z 2026/12/24 01:05:43 [notice] 39#39: exiting
2026-12-24T01:05:43.487667219Z 2026/12/24 01:05:43 [notice] 38#38: gracefully shutting down
2026-12-24T01:05:43.487667761Z 2026/12/24 01:05:43 [notice] 38#38: exiting
2026-12-24T01:05:43.487668469Z 2026/12/24 01:05:43 [notice] 40#40: gracefully shutting down
2026-12-24T01:05:43.487669303Z 2026/12/24 01:05:43 [notice] 40#40: exiting
2026-12-24T01:05:43.487669803Z 2026/12/24 01:05:43 [notice] 38#38: exit
2026-12-24T01:05:43.487670344Z 2026/12/24 01:05:43 [notice] 37#37: exit
2026-12-24T01:05:43.487670844Z 2026/12/24 01:05:43 [notice] 39#39: exit
2026-12-24T01:05:43.487671344Z 2026/12/24 01:05:43 [notice] 40#40: exit
2026-12-24T01:05:43.493622445Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T01:05:43.493638486Z 2026/12/24 01:05:43 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T01:05:43.495715409Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T01:05:43.495721034Z 2026/12/24 01:05:43 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T01:05:43.497947249Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T01:05:43.497954457Z 2026/12/24 01:05:43 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T01:05:43.497965374Z 2026/12/24 01:05:43 [notice] 1#1: signal 29 (SIGIO) received  [repeated 3 times]
2026-12-24T01:05:43.498682001Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-24T01:05:43.498686251Z 2026/12/24 01:05:43 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T01:05:43.498687668Z 2026/12/24 01:05:43 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
