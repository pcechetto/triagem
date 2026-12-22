# Evidence: pod triagem-lab/startup-ccfb9f6d9-lgh46

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:54
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/startup-ccfb9f6d9-lgh46`, resolved as Pod triagem-lab/startup-ccfb9f6d9-lgh46
  - Pod triagem-lab/startup-ccfb9f6d9-lgh46 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-lgh46, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/8/message`: `Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused`
- `evidence.json` `/events/8/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `13`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-lgh46`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-lgh46 -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 13:29:40: condition Ready=False (ContainersNotReady)
- 2026-12-22 13:29:40: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:55:08: Pod/startup-ccfb9f6d9-lgh46: BackOff 34x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-lgh46_triagem-lab(f92cd269-cf8e-45a3-85aa-b3741110cf95)
- 2026-12-22 13:32:04: Pod/startup-ccfb9f6d9-lgh46: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 13:29:40
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-22 13:29:40, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 13 | Completed, exit 0, end 2026-12-22 13:52:28 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:40 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 13:29:40 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:29:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:29:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:29:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:29:39 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 218 Mi | 3.7% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-lgh46 | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-sp4br | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-hpk62 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-mmvk2 | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7ccc546d87-m77wp | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-xxq4j | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-l59gr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-c245d | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:28 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 13:29:40 | Pod/startup-ccfb9f6d9-lgh46 | pod created |
| 2026-12-22 13:29:40 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-lgh46 to triagem-worker |
| 2026-12-22 13:29:40 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 13:29:40 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-lgh46 |
| 2026-12-22 13:29:58 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.721s (17.829s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 13:31:57 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Created: Container created (6x, first at 2026-12-22 13:29:58) |
| 2026-12-22 13:31:57 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Started: Container started (6x, first at 2026-12-22 13:29:58) |
| 2026-12-22 13:32:04 | Pod/startup-ccfb9f6d9-lgh46 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused (18x, first at 2026-12-22 13:30:01) |
| 2026-12-22 13:32:04 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-22 13:30:07) |
| 2026-12-22 13:52:11 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (12x, first at 2026-12-22 13:30:07) |
| 2026-12-22 13:52:19 | container/web | previous run started |
| 2026-12-22 13:52:28 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 13:52:28 |
| 2026-12-22 13:55:08 | Pod/startup-ccfb9f6d9-lgh46 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-lgh46_triagem-lab(f92cd269-cf8e-45a3-85aa-b3741110cf95) (34x, first at 2026-12-22 13:30:25) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3798 bytes).

### web, previous run (previous)

40 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-22T16:52:19.664750799Z 2026/12/22 16:52:19 [notice] 1#1: nginx/1.27.5
2026-12-22T16:52:19.664752424Z 2026/12/22 16:52:19 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T16:52:19.664753341Z 2026/12/22 16:52:19 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T16:52:19.664756716Z 2026/12/22 16:52:19 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T16:52:19.664779091Z 2026/12/22 16:52:19 [notice] 1#1: start worker processes
2026-12-22T16:52:19.664839591Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 37
2026-12-22T16:52:19.664887966Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 38
2026-12-22T16:52:19.665244217Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 39
2026-12-22T16:52:19.665247259Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 40
2026-12-22T16:52:28.566108954Z 2026/12/22 16:52:28 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T16:52:28.566198788Z 2026/12/22 16:52:28 [notice] 37#37: gracefully shutting down
2026-12-22T16:52:28.566201455Z 2026/12/22 16:52:28 [notice] 39#39: gracefully shutting down
2026-12-22T16:52:28.566202830Z 2026/12/22 16:52:28 [notice] 38#38: gracefully shutting down
2026-12-22T16:52:28.566205121Z 2026/12/22 16:52:28 [notice] 37#37: exiting
2026-12-22T16:52:28.566206080Z 2026/12/22 16:52:28 [notice] 39#39: exiting
2026-12-22T16:52:28.566207288Z 2026/12/22 16:52:28 [notice] 38#38: exiting
2026-12-22T16:52:28.566208205Z 2026/12/22 16:52:28 [notice] 37#37: exit
2026-12-22T16:52:28.566209996Z 2026/12/22 16:52:28 [notice] 38#38: exit
2026-12-22T16:52:28.566211163Z 2026/12/22 16:52:28 [notice] 39#39: exit
2026-12-22T16:52:28.566212288Z 2026/12/22 16:52:28 [notice] 40#40: gracefully shutting down
2026-12-22T16:52:28.566213246Z 2026/12/22 16:52:28 [notice] 40#40: exiting
2026-12-22T16:52:28.566214246Z 2026/12/22 16:52:28 [notice] 40#40: exit
2026-12-22T16:52:28.580150121Z 2026/12/22 16:52:28 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T16:52:28.580177704Z 2026/12/22 16:52:28 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T16:52:28.580186454Z 2026/12/22 16:52:28 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T16:52:28.580189579Z 2026/12/22 16:52:28 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T16:52:28.582041376Z 2026/12/22 16:52:28 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T16:52:28.582208293Z 2026/12/22 16:52:28 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T16:52:28.582211585Z 2026/12/22 16:52:28 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T16:52:28.582213460Z 2026/12/22 16:52:28 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
