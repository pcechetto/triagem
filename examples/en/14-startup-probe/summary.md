# Evidence: pod triagem-lab/startup-ccfb9f6d9-f8wb9

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 20:21:22
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.1
- Target received: `triagem-lab/startup-ccfb9f6d9-f8wb9`, resolved as Pod triagem-lab/startup-ccfb9f6d9-f8wb9
  - Pod triagem-lab/startup-ccfb9f6d9-f8wb9 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-f8wb9, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-f8wb9`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-f8wb9 -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 20:16:54: condition Ready=False (ContainersNotReady)
- 2026-12-22 20:16:54: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 20:19:01: Pod/startup-ccfb9f6d9-f8wb9: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-22 20:20:14: Pod/startup-ccfb9f6d9-f8wb9: BackOff 7x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-f8wb9_triagem-lab(c133ecca-81d0-47c7-a55f-2f20f57026ec)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 20:16:54
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-22 20:16:54, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-22 20:20:31 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 20:16:55 |  |
| Initialized | True |  | 2026-12-22 20:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 20:16:54 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 20:16:54 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 20:16:54 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 20:16:40 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 20:16:40 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 20:16:40 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 20:16:52 | kubelet is posting ready status |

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
| triagem-lab/startup-ccfb9f6d9-f8wb9 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-t2xxn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-dg4rf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-dfhfb | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-kst2j | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-6b7pn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-4mbzw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 20:16:42 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 20:16:52 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 20:16:54 | Pod/startup-ccfb9f6d9-f8wb9 | pod created |
| 2026-12-22 20:16:54 | Pod/startup-ccfb9f6d9-f8wb9 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-f8wb9 to triagem-worker2 |
| 2026-12-22 20:16:54 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-f8wb9 |
| 2026-12-22 20:16:55 | Pod/startup-ccfb9f6d9-f8wb9 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 20:17:10 | Pod/startup-ccfb9f6d9-f8wb9 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.038s (15.17s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 20:18:54 | Pod/startup-ccfb9f6d9-f8wb9 | [Normal] Created: Container created (6x, first at 2026-12-22 20:17:10) |
| 2026-12-22 20:18:54 | Pod/startup-ccfb9f6d9-f8wb9 | [Normal] Started: Container started (6x, first at 2026-12-22 20:17:10) |
| 2026-12-22 20:18:54 | Pod/startup-ccfb9f6d9-f8wb9 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 20:17:19) |
| 2026-12-22 20:19:01 | Pod/startup-ccfb9f6d9-f8wb9 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, first at 2026-12-22 20:17:13) |
| 2026-12-22 20:19:01 | Pod/startup-ccfb9f6d9-f8wb9 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-22 20:17:19) |
| 2026-12-22 20:20:14 | Pod/startup-ccfb9f6d9-f8wb9 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-f8wb9_triagem-lab(c133ecca-81d0-47c7-a55f-2f20f57026ec) (7x, first at 2026-12-22 20:17:37) |
| 2026-12-22 20:20:23 | container/web | previous run started |
| 2026-12-22 20:20:31 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 20:20:31 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3798 bytes).

### web, previous run (previous)

40 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-22T23:20:23.947945566Z 2026/12/22 23:20:23 [notice] 1#1: nginx/1.27.5
2026-12-22T23:20:23.947946691Z 2026/12/22 23:20:23 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T23:20:23.947947274Z 2026/12/22 23:20:23 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T23:20:23.947948024Z 2026/12/22 23:20:23 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T23:20:23.947967732Z 2026/12/22 23:20:23 [notice] 1#1: start worker processes
2026-12-22T23:20:23.947992897Z 2026/12/22 23:20:23 [notice] 1#1: start worker process 36
2026-12-22T23:20:23.948042978Z 2026/12/22 23:20:23 [notice] 1#1: start worker process 37
2026-12-22T23:20:23.948131432Z 2026/12/22 23:20:23 [notice] 1#1: start worker process 38
2026-12-22T23:20:23.948132432Z 2026/12/22 23:20:23 [notice] 1#1: start worker process 39
2026-12-22T23:20:31.236820546Z 2026/12/22 23:20:31 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T23:20:31.236869961Z 2026/12/22 23:20:31 [notice] 36#36: gracefully shutting down
2026-12-22T23:20:31.236872961Z 2026/12/22 23:20:31 [notice] 37#37: gracefully shutting down
2026-12-22T23:20:31.236885419Z 2026/12/22 23:20:31 [notice] 36#36: exiting
2026-12-22T23:20:31.236888168Z 2026/12/22 23:20:31 [notice] 37#37: exiting
2026-12-22T23:20:31.236890168Z 2026/12/22 23:20:31 [notice] 38#38: gracefully shutting down
2026-12-22T23:20:31.236891877Z 2026/12/22 23:20:31 [notice] 38#38: exiting
2026-12-22T23:20:31.236894085Z 2026/12/22 23:20:31 [notice] 36#36: exit
2026-12-22T23:20:31.236909626Z 2026/12/22 23:20:31 [notice] 37#37: exit
2026-12-22T23:20:31.236911834Z 2026/12/22 23:20:31 [notice] 38#38: exit
2026-12-22T23:20:31.237263611Z 2026/12/22 23:20:31 [notice] 39#39: gracefully shutting down
2026-12-22T23:20:31.237274152Z 2026/12/22 23:20:31 [notice] 39#39: exiting
2026-12-22T23:20:31.237431270Z 2026/12/22 23:20:31 [notice] 39#39: exit
2026-12-22T23:20:31.255736776Z 2026/12/22 23:20:31 [notice] 1#1: signal 17 (SIGCHLD) received from 36
2026-12-22T23:20:31.255794732Z 2026/12/22 23:20:31 [notice] 1#1: worker process 36 exited with code 0
2026-12-22T23:20:31.255820564Z 2026/12/22 23:20:31 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T23:20:31.255843229Z 2026/12/22 23:20:31 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T23:20:31.255852854Z 2026/12/22 23:20:31 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T23:20:31.257746148Z 2026/12/22 23:20:31 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T23:20:31.257766272Z 2026/12/22 23:20:31 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T23:20:31.257973721Z 2026/12/22 23:20:31 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
