# Evidence: pod triagem-lab/startup-ccfb9f6d9-kxtsp

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 17:48:26
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.17.0
- Target received: `triagem-lab/startup-ccfb9f6d9-kxtsp`, resolved as Pod triagem-lab/startup-ccfb9f6d9-kxtsp
  - Pod triagem-lab/startup-ccfb9f6d9-kxtsp exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-26 17:47:33
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 18x on Pod/startup-ccfb9f6d9-kxtsp, last at 2026-12-26 17:47:33; BackOff 6x on Pod/startup-ccfb9f6d9-kxtsp, last at 2026-12-26 17:47:34
- Log of `web`: 43 line(s) collected, 0 recognized as error lines
- Log of the previous run of `web`: 43 line(s) collected, 0 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 17:45:21: condition Ready=False (ContainersNotReady)
- 2026-12-26 17:45:21: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:47:33: Pod/startup-ccfb9f6d9-kxtsp: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-26 17:47:34: Pod/startup-ccfb9f6d9-kxtsp: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-kxtsp_triagem-lab(de2a6683-f19d-4318-9186-a10c26b19dbe)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-kxtsp, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-kxtsp`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-kxtsp -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 17:45:21
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-26 17:45:21, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-26 17:47:33 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:21 |  |
| Initialized | True |  | 2026-12-26 17:45:21 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:45:21 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:45:21 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 17:45:21 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 274 Mi | 4.6% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 26 | 23.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-ssths | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-kxtsp | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p8fr8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-9p7rh | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-52rhm | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6d25p | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6rqnl | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-77mvc | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-dmpcg | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jf4vb | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xlrhp | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-4k5vt | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5nh9p | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5qxbd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9dnf7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bcbzn | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cxts7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d6tlp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-fmlwv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftl6n | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gwrs4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-hgq4g | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-jcxs5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-s8hn7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-trd7j | Running | 1/1 | 0 | - | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 17:45:21 | Pod/startup-ccfb9f6d9-kxtsp | pod created |
| 2026-12-26 17:45:21 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-kxtsp to triagem-worker2 |
| 2026-12-26 17:45:21 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 17:45:21 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-kxtsp |
| 2026-12-26 17:45:32 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 975ms (10.423s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 17:47:25 | container/web | previous run started |
| 2026-12-26 17:47:25 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Created: Container created (6x, first at 2026-12-26 17:45:32) |
| 2026-12-26 17:47:25 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Started: Container started (6x, first at 2026-12-26 17:45:32) |
| 2026-12-26 17:47:25 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 17:45:39) |
| 2026-12-26 17:47:33 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 17:47:33 |
| 2026-12-26 17:47:33 | Pod/startup-ccfb9f6d9-kxtsp | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, first at 2026-12-26 17:45:33) |
| 2026-12-26 17:47:33 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-26 17:45:39) |
| 2026-12-26 17:47:34 | Pod/startup-ccfb9f6d9-kxtsp | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-kxtsp_triagem-lab(de2a6683-f19d-4318-9186-a10c26b19dbe) (6x, first at 2026-12-26 17:45:57) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4094 bytes).

### web, previous run (previous)

43 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4094 bytes).

````
2026-12-26T20:47:25.451122236Z 2026/12/26 20:47:25 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T20:47:25.451130778Z 2026/12/26 20:47:25 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T20:47:25.451193279Z 2026/12/26 20:47:25 [notice] 1#1: start worker processes
2026-12-26T20:47:25.451283947Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 37
2026-12-26T20:47:25.451335406Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 38
2026-12-26T20:47:25.451400366Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 39
2026-12-26T20:47:25.451688247Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 40
2026-12-26T20:47:33.701523398Z 2026/12/26 20:47:33 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T20:47:33.701543940Z 2026/12/26 20:47:33 [notice] 38#38: gracefully shutting down
2026-12-26T20:47:33.701546231Z 2026/12/26 20:47:33 [notice] 38#38: exiting
2026-12-26T20:47:33.701547273Z 2026/12/26 20:47:33 [notice] 37#37: gracefully shutting down
2026-12-26T20:47:33.701548106Z 2026/12/26 20:47:33 [notice] 40#40: gracefully shutting down
2026-12-26T20:47:33.701548982Z 2026/12/26 20:47:33 [notice] 37#37: exiting
2026-12-26T20:47:33.701549773Z 2026/12/26 20:47:33 [notice] 40#40: exiting
2026-12-26T20:47:33.701550565Z 2026/12/26 20:47:33 [notice] 38#38: exit
2026-12-26T20:47:33.701551357Z 2026/12/26 20:47:33 [notice] 37#37: exit
2026-12-26T20:47:33.701552190Z 2026/12/26 20:47:33 [notice] 40#40: exit
2026-12-26T20:47:33.701552982Z 2026/12/26 20:47:33 [notice] 39#39: gracefully shutting down
2026-12-26T20:47:33.701553815Z 2026/12/26 20:47:33 [notice] 39#39: exiting
2026-12-26T20:47:33.701853028Z 2026/12/26 20:47:33 [notice] 39#39: exit
2026-12-26T20:47:33.712204117Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T20:47:33.712214742Z 2026/12/26 20:47:33 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T20:47:33.714447654Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T20:47:33.714455154Z 2026/12/26 20:47:33 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T20:47:33.714457405Z 2026/12/26 20:47:33 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T20:47:33.716675691Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T20:47:33.716685567Z 2026/12/26 20:47:33 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T20:47:33.716698775Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T20:47:33.716700442Z 2026/12/26 20:47:33 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T20:47:33.716701859Z 2026/12/26 20:47:33 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
