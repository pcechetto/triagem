# Evidence: pod triagem-lab/startup-ccfb9f6d9-wv5mt

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 07:49:22
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.0
- Target received: `triagem-lab/startup-ccfb9f6d9-wv5mt`, resolved as Pod triagem-lab/startup-ccfb9f6d9-wv5mt
  - Pod triagem-lab/startup-ccfb9f6d9-wv5mt exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `web` Completed, exit 0, end 2026-12-25 07:48:21
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/startup-ccfb9f6d9-wv5mt, last at 2026-12-25 07:46:43; Unhealthy 19x on Pod/startup-ccfb9f6d9-wv5mt, last at 2026-12-25 07:48:15
- Log of `web`: 40 line(s) collected, 0 recognized as error lines
- Log of the previous run of `web`: 40 line(s) collected, 0 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-25 07:44:48: condition Ready=False (ContainersNotReady)
- 2026-12-25 07:44:48: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:48:15: Pod/startup-ccfb9f6d9-wv5mt: Unhealthy 19x; last message: Startup probe failed: Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused
- 2026-12-25 07:46:43: Pod/startup-ccfb9f6d9-wv5mt: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-wv5mt_triagem-lab(d55611d2-9930-49da-9120-ad3067e55ccb)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-wv5mt, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-wv5mt`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-wv5mt -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-25 07:44:48
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-25 07:44:48, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-25 07:48:21 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | True |  | 2026-12-25 07:44:48 |  |
| Ready | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-25 07:44:48 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:43 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-8n95c | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-wv5mt | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-czfkn | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-6kqdj | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-gjnf5 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-mlsr9 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-m7kjn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 07:44:33 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 07:44:43 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 07:44:48 | Pod/startup-ccfb9f6d9-wv5mt | pod created |
| 2026-12-25 07:44:48 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-wv5mt to triagem-worker |
| 2026-12-25 07:44:48 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-25 07:44:48 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-wv5mt |
| 2026-12-25 07:44:56 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.08s (7.49s including waiting). Image size: 21832241 bytes. |
| 2026-12-25 07:46:35 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Created: Container created (6x, first at 2026-12-25 07:44:56) |
| 2026-12-25 07:46:35 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Started: Container started (6x, first at 2026-12-25 07:44:56) |
| 2026-12-25 07:46:35 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-25 07:45:03) |
| 2026-12-25 07:46:42 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-25 07:45:03) |
| 2026-12-25 07:46:43 | Pod/startup-ccfb9f6d9-wv5mt | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-wv5mt_triagem-lab(d55611d2-9930-49da-9120-ad3067e55ccb) (6x, first at 2026-12-25 07:45:21) |
| 2026-12-25 07:48:13 | container/web | previous run started |
| 2026-12-25 07:48:15 | Pod/startup-ccfb9f6d9-wv5mt | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused (19x, first at 2026-12-25 07:44:57) |
| 2026-12-25 07:48:21 | container/web | previous run ended: Completed, exit 0, end 2026-12-25 07:48:21 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3798 bytes).

### web, previous run (previous)

40 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-25T10:48:13.883302422Z 2026/12/25 10:48:13 [notice] 1#1: nginx/1.27.5
2026-12-25T10:48:13.883303547Z 2026/12/25 10:48:13 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-25T10:48:13.883304130Z 2026/12/25 10:48:13 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-25T10:48:13.883304880Z 2026/12/25 10:48:13 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-25T10:48:13.883329171Z 2026/12/25 10:48:13 [notice] 1#1: start worker processes
2026-12-25T10:48:13.883374044Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 37
2026-12-25T10:48:13.883455083Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 38
2026-12-25T10:48:13.883456332Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 39
2026-12-25T10:48:13.883482998Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 40
2026-12-25T10:48:21.741904869Z 2026/12/25 10:48:21 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-25T10:48:21.741952159Z 2026/12/25 10:48:21 [notice] 37#37: gracefully shutting down
2026-12-25T10:48:21.741954201Z 2026/12/25 10:48:21 [notice] 38#38: gracefully shutting down
2026-12-25T10:48:21.741955743Z 2026/12/25 10:48:21 [notice] 39#39: gracefully shutting down
2026-12-25T10:48:21.741957617Z 2026/12/25 10:48:21 [notice] 37#37: exiting
2026-12-25T10:48:21.741958742Z 2026/12/25 10:48:21 [notice] 38#38: exiting
2026-12-25T10:48:21.741959992Z 2026/12/25 10:48:21 [notice] 39#39: exiting
2026-12-25T10:48:21.741961367Z 2026/12/25 10:48:21 [notice] 38#38: exit
2026-12-25T10:48:21.741962451Z 2026/12/25 10:48:21 [notice] 37#37: exit
2026-12-25T10:48:21.741963576Z 2026/12/25 10:48:21 [notice] 40#40: gracefully shutting down
2026-12-25T10:48:21.741964659Z 2026/12/25 10:48:21 [notice] 40#40: exiting
2026-12-25T10:48:21.741965784Z 2026/12/25 10:48:21 [notice] 40#40: exit
2026-12-25T10:48:21.741966825Z 2026/12/25 10:48:21 [notice] 39#39: exit
2026-12-25T10:48:21.750935582Z 2026/12/25 10:48:21 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-25T10:48:21.750977705Z 2026/12/25 10:48:21 [notice] 1#1: worker process 38 exited with code 0
2026-12-25T10:48:21.750992996Z 2026/12/25 10:48:21 [notice] 1#1: worker process 40 exited with code 0
2026-12-25T10:48:21.751104492Z 2026/12/25 10:48:21 [notice] 1#1: signal 29 (SIGIO) received
2026-12-25T10:48:21.752856928Z 2026/12/25 10:48:21 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-25T10:48:21.752877427Z 2026/12/25 10:48:21 [notice] 1#1: worker process 37 exited with code 0
2026-12-25T10:48:21.752949508Z 2026/12/25 10:48:21 [notice] 1#1: worker process 39 exited with code 0
2026-12-25T10:48:21.753094836Z 2026/12/25 10:48:21 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
