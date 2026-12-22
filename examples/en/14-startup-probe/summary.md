# Evidence: pod triagem-lab/startup-ccfb9f6d9-8bkhv

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:57:42
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `triagem-lab/startup-ccfb9f6d9-8bkhv`, resolved as Pod triagem-lab/startup-ccfb9f6d9-8bkhv
  - Pod triagem-lab/startup-ccfb9f6d9-8bkhv exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-8bkhv, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/7/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/7/count`: `22`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `17`
- `evidence.json` `/events/6/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-8bkhv`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-8bkhv -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 00:18:52: condition Ready=False (ContainersNotReady)
- 2026-12-22 00:18:52: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:57:17: Pod/startup-ccfb9f6d9-8bkhv: BackOff 38x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-8bkhv_triagem-lab(b39b984e-8469-4c61-baa1-d72cb29e270f)
- 2026-12-22 00:27:40: Pod/startup-ccfb9f6d9-8bkhv: Unhealthy 22x; last message: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 00:18:52
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-22 00:18:52, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 17 | Completed, exit 0, end 2026-12-22 00:55:55 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:51:41 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:51:41 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:51:41 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:51:41 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-8bkhv | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-rp2cj | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-44k7n | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-v8bpv | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pcvzp | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-gqh84 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-8nc5r | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 00:18:40 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/startup-ccfb9f6d9-8bkhv | pod created |
| 2026-12-22 00:18:52 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-8bkhv to triagem-worker2 |
| 2026-12-22 00:18:52 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 00:18:52 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-8bkhv |
| 2026-12-22 00:21:15 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.002s (2m22.48s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 00:22:58 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Started: Container started (6x, first at 2026-12-22 00:21:15) |
| 2026-12-22 00:23:04 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-22 00:21:22) |
| 2026-12-22 00:27:40 | Pod/startup-ccfb9f6d9-8bkhv | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (22x, first at 2026-12-22 00:21:16) |
| 2026-12-22 00:43:53 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Created: Container created (13x, first at 2026-12-22 00:21:15) |
| 2026-12-22 00:50:01 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 00:51:13 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (5x, first at 2026-12-22 00:20:02) |
| 2026-12-22 00:51:41 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (6x, first at 2026-12-22 00:18:50) |
| 2026-12-22 00:55:40 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (16x, first at 2026-12-22 00:21:22) |
| 2026-12-22 00:55:46 | container/web | previous run started |
| 2026-12-22 00:55:55 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 00:55:55 |
| 2026-12-22 00:57:17 | Pod/startup-ccfb9f6d9-8bkhv | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-8bkhv_triagem-lab(b39b984e-8469-4c61-baa1-d72cb29e270f) (38x, first at 2026-12-22 00:21:40) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3798 bytes).

### web, previous run (previous)

40 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-22T03:55:46.976303833Z 2026/12/22 03:55:46 [notice] 1#1: nginx/1.27.5
2026-12-22T03:55:46.976304916Z 2026/12/22 03:55:46 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T03:55:46.976305625Z 2026/12/22 03:55:46 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T03:55:46.976306291Z 2026/12/22 03:55:46 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T03:55:46.976508376Z 2026/12/22 03:55:46 [notice] 1#1: start worker processes
2026-12-22T03:55:46.976510626Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 37
2026-12-22T03:55:46.976511168Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 38
2026-12-22T03:55:46.976511626Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 39
2026-12-22T03:55:46.976512043Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 40
2026-12-22T03:55:55.896556592Z 2026/12/22 03:55:55 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T03:55:55.897125388Z 2026/12/22 03:55:55 [notice] 37#37: gracefully shutting down
2026-12-22T03:55:55.897132721Z 2026/12/22 03:55:55 [notice] 37#37: exiting
2026-12-22T03:55:55.897235764Z 2026/12/22 03:55:55 [notice] 40#40: gracefully shutting down
2026-12-22T03:55:55.897242305Z 2026/12/22 03:55:55 [notice] 40#40: exiting
2026-12-22T03:55:55.897246805Z 2026/12/22 03:55:55 [notice] 37#37: exit
2026-12-22T03:55:55.898033769Z 2026/12/22 03:55:55 [notice] 40#40: exit
2026-12-22T03:55:55.898046561Z 2026/12/22 03:55:55 [notice] 38#38: gracefully shutting down
2026-12-22T03:55:55.898051228Z 2026/12/22 03:55:55 [notice] 38#38: exiting
2026-12-22T03:55:55.898175895Z 2026/12/22 03:55:55 [notice] 38#38: exit
2026-12-22T03:55:55.898780941Z 2026/12/22 03:55:55 [notice] 39#39: gracefully shutting down
2026-12-22T03:55:55.898794525Z 2026/12/22 03:55:55 [notice] 39#39: exiting
2026-12-22T03:55:55.898897275Z 2026/12/22 03:55:55 [notice] 39#39: exit
2026-12-22T03:55:55.914156592Z 2026/12/22 03:55:55 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T03:55:55.914218134Z 2026/12/22 03:55:55 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T03:55:55.914220217Z 2026/12/22 03:55:55 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T03:55:55.916025647Z 2026/12/22 03:55:55 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T03:55:55.916031605Z 2026/12/22 03:55:55 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T03:55:55.916034230Z 2026/12/22 03:55:55 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T03:55:55.916034938Z 2026/12/22 03:55:55 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T03:55:55.916103314Z 2026/12/22 03:55:55 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
