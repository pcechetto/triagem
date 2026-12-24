# Evidence: pod triagem-lab/startup-ccfb9f6d9-w2v7k

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 18:20:33
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1-5-g9eb7dea
- Target received: `triagem-lab/startup-ccfb9f6d9-w2v7k`, resolved as Pod triagem-lab/startup-ccfb9f6d9-w2v7k
  - Pod triagem-lab/startup-ccfb9f6d9-w2v7k exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `web` Completed, exit 0, end 2026-12-24 18:19:46
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/startup-ccfb9f6d9-w2v7k, last at 2026-12-24 18:18:10; Unhealthy 19x on Pod/startup-ccfb9f6d9-w2v7k, last at 2026-12-24 18:19:40
- Log of `web`: 42 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback
- Log of the previous run of `web`: 42 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-24 18:16:09: condition Ready=False (ContainersNotReady)
- 2026-12-24 18:16:09: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:19:40: Pod/startup-ccfb9f6d9-w2v7k: Unhealthy 19x; last message: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-24 18:18:10: Pod/startup-ccfb9f6d9-w2v7k: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-w2v7k_triagem-lab(58f59c47-0d24-4c0e-873f-5f4b6fe6e571)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-w2v7k, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-w2v7k`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-w2v7k -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 18:16:09
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-24 18:16:09, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-24 18:19:46 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:10 |  |
| Initialized | True |  | 2026-12-24 18:16:09 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:16:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:16:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 18:16:09 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:09 | Pod/startup-ccfb9f6d9-w2v7k | pod created |
| 2026-12-24 18:16:09 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-w2v7k to triagem-worker |
| 2026-12-24 18:16:09 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-w2v7k |
| 2026-12-24 18:16:10 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 18:16:20 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.069s (9.655s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 18:18:03 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Created: Container created (6x, first at 2026-12-24 18:16:20) |
| 2026-12-24 18:18:03 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Started: Container started (6x, first at 2026-12-24 18:16:20) |
| 2026-12-24 18:18:03 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 18:16:28) |
| 2026-12-24 18:18:10 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-24 18:16:28) |
| 2026-12-24 18:18:10 | Pod/startup-ccfb9f6d9-w2v7k | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-w2v7k_triagem-lab(58f59c47-0d24-4c0e-873f-5f4b6fe6e571) (6x, first at 2026-12-24 18:16:46) |
| 2026-12-24 18:19:37 | container/web | previous run started |
| 2026-12-24 18:19:40 | Pod/startup-ccfb9f6d9-w2v7k | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (19x, first at 2026-12-24 18:16:22) |
| 2026-12-24 18:19:46 | container/web | previous run ended: Completed, exit 0, end 2026-12-24 18:19:46 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3992 bytes).

### web, previous run (previous)

42 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-24T21:19:37.415368289Z 2026/12/24 21:19:37 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T21:19:37.415368997Z 2026/12/24 21:19:37 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T21:19:37.415369914Z 2026/12/24 21:19:37 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T21:19:37.415542626Z 2026/12/24 21:19:37 [notice] 1#1: start worker processes
2026-12-24T21:19:37.415546584Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 37
2026-12-24T21:19:37.415547459Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 38
2026-12-24T21:19:37.415548043Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 39
2026-12-24T21:19:37.415548668Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 40
2026-12-24T21:19:46.260682030Z 2026/12/24 21:19:46 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T21:19:46.260735989Z 2026/12/24 21:19:46 [notice] 38#38: gracefully shutting down
2026-12-24T21:19:46.260738739Z 2026/12/24 21:19:46 [notice] 37#37: gracefully shutting down
2026-12-24T21:19:46.260741573Z 2026/12/24 21:19:46 [notice] 38#38: exiting
2026-12-24T21:19:46.260743239Z 2026/12/24 21:19:46 [notice] 37#37: exiting
2026-12-24T21:19:46.260744823Z 2026/12/24 21:19:46 [notice] 37#37: exit
2026-12-24T21:19:46.260746489Z 2026/12/24 21:19:46 [notice] 38#38: exit
2026-12-24T21:19:46.262157139Z 2026/12/24 21:19:46 [notice] 39#39: gracefully shutting down
2026-12-24T21:19:46.262187181Z 2026/12/24 21:19:46 [notice] 39#39: exiting
2026-12-24T21:19:46.262190056Z 2026/12/24 21:19:46 [notice] 39#39: exit
2026-12-24T21:19:46.262191765Z 2026/12/24 21:19:46 [notice] 40#40: gracefully shutting down
2026-12-24T21:19:46.262194348Z 2026/12/24 21:19:46 [notice] 40#40: exiting
2026-12-24T21:19:46.262196390Z 2026/12/24 21:19:46 [notice] 40#40: exit
2026-12-24T21:19:46.274105390Z 2026/12/24 21:19:46 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T21:19:46.274130849Z 2026/12/24 21:19:46 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T21:19:46.274999698Z 2026/12/24 21:19:46 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T21:19:46.275013823Z 2026/12/24 21:19:46 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T21:19:46.275062866Z 2026/12/24 21:19:46 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T21:19:46.275067074Z 2026/12/24 21:19:46 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-24T21:19:46.276963357Z 2026/12/24 21:19:46 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T21:19:46.277011025Z 2026/12/24 21:19:46 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T21:19:46.277141652Z 2026/12/24 21:19:46 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
