# Evidence: pod triagem-lab/startup-ccfb9f6d9-9qjk5

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:58:27
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0
- Target received: `triagem-lab/startup-ccfb9f6d9-9qjk5`, resolved as Pod triagem-lab/startup-ccfb9f6d9-9qjk5
  - Pod triagem-lab/startup-ccfb9f6d9-9qjk5 exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `web` Completed, exit 0, end 2026-12-24 19:57:11
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/startup-ccfb9f6d9-9qjk5, last at 2026-12-24 19:55:42; Unhealthy 19x on Pod/startup-ccfb9f6d9-9qjk5, last at 2026-12-24 19:57:05
- Log of `web`: 40 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback
- Log of the previous run of `web`: 40 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-24 19:53:08: condition Ready=False (ContainersNotReady)
- 2026-12-24 19:53:08: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:57:05: Pod/startup-ccfb9f6d9-9qjk5: Unhealthy 19x; last message: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused
- 2026-12-24 19:55:42: Pod/startup-ccfb9f6d9-9qjk5: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-9qjk5_triagem-lab(9bb7deb6-bc32-4458-8c78-668c391ef3d8)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-9qjk5, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-9qjk5`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-9qjk5 -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 19:53:08
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-24 19:53:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-24 19:57:11 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:09 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 416 Mi | 7.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/startup-ccfb9f6d9-9qjk5 | pod created |
| 2026-12-24 19:53:08 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-9qjk5 to triagem-worker2 |
| 2026-12-24 19:53:08 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-9qjk5 |
| 2026-12-24 19:53:09 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 19:53:46 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 975ms (37.452s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 19:55:35 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Created: Container created (6x, first at 2026-12-24 19:53:46) |
| 2026-12-24 19:55:35 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Started: Container started (6x, first at 2026-12-24 19:53:46) |
| 2026-12-24 19:55:35 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 19:53:54) |
| 2026-12-24 19:55:41 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-24 19:53:53) |
| 2026-12-24 19:55:42 | Pod/startup-ccfb9f6d9-9qjk5 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-9qjk5_triagem-lab(9bb7deb6-bc32-4458-8c78-668c391ef3d8) (6x, first at 2026-12-24 19:54:11) |
| 2026-12-24 19:57:04 | container/web | previous run started |
| 2026-12-24 19:57:05 | Pod/startup-ccfb9f6d9-9qjk5 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused (19x, first at 2026-12-24 19:53:47) |
| 2026-12-24 19:57:11 | container/web | previous run ended: Completed, exit 0, end 2026-12-24 19:57:11 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3798 bytes).

### web, previous run (previous)

40 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-24T22:57:04.162677183Z 2026/12/24 22:57:04 [notice] 1#1: nginx/1.27.5
2026-12-24T22:57:04.162679475Z 2026/12/24 22:57:04 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T22:57:04.162680600Z 2026/12/24 22:57:04 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T22:57:04.162681309Z 2026/12/24 22:57:04 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T22:57:04.162697272Z 2026/12/24 22:57:04 [notice] 1#1: start worker processes
2026-12-24T22:57:04.163363215Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 37
2026-12-24T22:57:04.163366007Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 38
2026-12-24T22:57:04.163367091Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 39
2026-12-24T22:57:04.163367674Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 40
2026-12-24T22:57:11.958476529Z 2026/12/24 22:57:11 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T22:57:11.958596478Z 2026/12/24 22:57:11 [notice] 38#38: gracefully shutting down
2026-12-24T22:57:11.958603896Z 2026/12/24 22:57:11 [notice] 39#39: gracefully shutting down
2026-12-24T22:57:11.958629820Z 2026/12/24 22:57:11 [notice] 39#39: exiting
2026-12-24T22:57:11.958633154Z 2026/12/24 22:57:11 [notice] 38#38: exiting
2026-12-24T22:57:11.959388523Z 2026/12/24 22:57:11 [notice] 39#39: exit
2026-12-24T22:57:11.959416489Z 2026/12/24 22:57:11 [notice] 38#38: exit
2026-12-24T22:57:11.959420865Z 2026/12/24 22:57:11 [notice] 37#37: gracefully shutting down
2026-12-24T22:57:11.959423282Z 2026/12/24 22:57:11 [notice] 37#37: exiting
2026-12-24T22:57:11.959425491Z 2026/12/24 22:57:11 [notice] 37#37: exit
2026-12-24T22:57:11.960120094Z 2026/12/24 22:57:11 [notice] 40#40: gracefully shutting down
2026-12-24T22:57:11.960132264Z 2026/12/24 22:57:11 [notice] 40#40: exiting
2026-12-24T22:57:11.960245586Z 2026/12/24 22:57:11 [notice] 40#40: exit
2026-12-24T22:57:11.976363196Z 2026/12/24 22:57:11 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-24T22:57:11.976415460Z 2026/12/24 22:57:11 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T22:57:11.976430256Z 2026/12/24 22:57:11 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T22:57:11.976441009Z 2026/12/24 22:57:11 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T22:57:11.978041229Z 2026/12/24 22:57:11 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T22:57:11.978056650Z 2026/12/24 22:57:11 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T22:57:11.978063819Z 2026/12/24 22:57:11 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T22:57:11.978220777Z 2026/12/24 22:57:11 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
