# Evidence: pod triagem-lab/startup-ccfb9f6d9-qr62z

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 15:37:14
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/startup-ccfb9f6d9-qr62z`, resolved as Pod triagem-lab/startup-ccfb9f6d9-qr62z
  - Pod triagem-lab/startup-ccfb9f6d9-qr62z exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-26 15:36:55
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 18x on Pod/startup-ccfb9f6d9-qr62z, last at 2026-12-26 15:36:55; BackOff 7x on Pod/startup-ccfb9f6d9-qr62z, last at 2026-12-26 15:36:55
- Log of `web`: 42 line(s) collected, 0 recognized as error lines
- Log of the previous run of `web`: 42 line(s) collected, 0 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 15:34:25: condition Ready=False (ContainersNotReady)
- 2026-12-26 15:34:25: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:36:55: Pod/startup-ccfb9f6d9-qr62z: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-26 15:36:55: Pod/startup-ccfb9f6d9-qr62z: BackOff 7x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-qr62z_triagem-lab(5f0dda17-e0c4-446a-adee-ac7c352fbd74)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-qr62z, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-qr62z`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-qr62z -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 15:34:25
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-26 15:34:25, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-26 15:36:55 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:34:25 |  |
| Initialized | True |  | 2026-12-26 15:34:25 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:34:25 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:34:25 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 15:34:25 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:20 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-qr62z | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-dbj6v | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c8lhr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-g8hq9 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-w8sh8 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-9w8gp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-99n2w | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 15:34:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 15:34:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 15:34:25 | Pod/startup-ccfb9f6d9-qr62z | pod created |
| 2026-12-26 15:34:25 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-qr62z to triagem-worker |
| 2026-12-26 15:34:25 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 15:34:25 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-qr62z |
| 2026-12-26 15:34:40 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.044s (14.796s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 15:36:48 | container/web | previous run started |
| 2026-12-26 15:36:48 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Created: Container created (6x, first at 2026-12-26 15:34:40) |
| 2026-12-26 15:36:48 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Started: Container started (6x, first at 2026-12-26 15:34:40) |
| 2026-12-26 15:36:48 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 15:34:49) |
| 2026-12-26 15:36:55 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 15:36:55 |
| 2026-12-26 15:36:55 | Pod/startup-ccfb9f6d9-qr62z | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, first at 2026-12-26 15:34:43) |
| 2026-12-26 15:36:55 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-26 15:34:49) |
| 2026-12-26 15:36:55 | Pod/startup-ccfb9f6d9-qr62z | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-qr62z_triagem-lab(5f0dda17-e0c4-446a-adee-ac7c352fbd74) (7x, first at 2026-12-26 15:35:07) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3992 bytes).

### web, previous run (previous)

42 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-26T18:36:48.655132697Z 2026/12/26 18:36:48 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-26T18:36:48.655133239Z 2026/12/26 18:36:48 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T18:36:48.655133905Z 2026/12/26 18:36:48 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T18:36:48.655144946Z 2026/12/26 18:36:48 [notice] 1#1: start worker processes
2026-12-26T18:36:48.655301395Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 37
2026-12-26T18:36:48.655302645Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 38
2026-12-26T18:36:48.655303270Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 39
2026-12-26T18:36:48.655303853Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 40
2026-12-26T18:36:55.481541491Z 2026/12/26 18:36:55 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T18:36:55.481994464Z 2026/12/26 18:36:55 [notice] 37#37: gracefully shutting down
2026-12-26T18:36:55.482003630Z 2026/12/26 18:36:55 [notice] 38#38: gracefully shutting down
2026-12-26T18:36:55.482005589Z 2026/12/26 18:36:55 [notice] 40#40: gracefully shutting down
2026-12-26T18:36:55.482007714Z 2026/12/26 18:36:55 [notice] 39#39: gracefully shutting down
2026-12-26T18:36:55.482325528Z 2026/12/26 18:36:55 [notice] 37#37: exiting
2026-12-26T18:36:55.482341652Z 2026/12/26 18:36:55 [notice] 38#38: exiting
2026-12-26T18:36:55.482344610Z 2026/12/26 18:36:55 [notice] 40#40: exiting
2026-12-26T18:36:55.482346652Z 2026/12/26 18:36:55 [notice] 39#39: exiting
2026-12-26T18:36:55.482348526Z 2026/12/26 18:36:55 [notice] 37#37: exit
2026-12-26T18:36:55.482350360Z 2026/12/26 18:36:55 [notice] 40#40: exit
2026-12-26T18:36:55.482352193Z 2026/12/26 18:36:55 [notice] 39#39: exit
2026-12-26T18:36:55.482416356Z 2026/12/26 18:36:55 [notice] 38#38: exit
2026-12-26T18:36:55.490241929Z 2026/12/26 18:36:55 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T18:36:55.490277302Z 2026/12/26 18:36:55 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T18:36:55.492183521Z 2026/12/26 18:36:55 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T18:36:55.492204562Z 2026/12/26 18:36:55 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T18:36:55.492211853Z 2026/12/26 18:36:55 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T18:36:55.496177741Z 2026/12/26 18:36:55 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T18:36:55.496283693Z 2026/12/26 18:36:55 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T18:36:55.496319649Z 2026/12/26 18:36:55 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T18:36:55.496417268Z 2026/12/26 18:36:55 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
