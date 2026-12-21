# Evidence: pod triagem-lab/startup-ccfb9f6d9-j4pwf

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-21 19:49:24
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.7.0
- Target received: `triagem-lab/startup-ccfb9f6d9-j4pwf`, resolved as Pod triagem-lab/startup-ccfb9f6d9-j4pwf
  - Pod triagem-lab/startup-ccfb9f6d9-j4pwf exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-j4pwf, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/6/message`: `Startup probe failed: Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused`
- `evidence.json` `/events/6/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/7/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-j4pwf`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-j4pwf -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-21 19:45:04: condition Ready=False (ContainersNotReady)
- 2026-12-21 19:45:04: condition ContainersReady=False (ContainersNotReady)
- 2026-12-21 19:46:59: Pod/startup-ccfb9f6d9-j4pwf: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused
- 2026-12-21 19:48:07: Pod/startup-ccfb9f6d9-j4pwf: BackOff 7x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-j4pwf_triagem-lab(76f33df1-91f6-4617-a701-e67c8646b7c7)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-21 19:45:04
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-21 19:45:04, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-21 19:48:29 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 19:45:05 |  |
| Initialized | True |  | 2026-12-21 19:45:04 |  |
| Ready | False | ContainersNotReady | 2026-12-21 19:45:04 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 19:45:04 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-21 19:45:04 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 19:39:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 19:39:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 19:39:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 19:40:07 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-j4pwf | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-h4jgn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-htnkw | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-6vpzg | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-254gf | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-21 19:39:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-21 19:40:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-21 19:45:04 | Pod/startup-ccfb9f6d9-j4pwf | pod created |
| 2026-12-21 19:45:04 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-j4pwf to triagem-worker2 |
| 2026-12-21 19:45:04 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-j4pwf |
| 2026-12-21 19:46:51 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Created: Container created (6x, first at 2026-12-21 19:45:05) |
| 2026-12-21 19:46:51 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Started: Container started (6x, first at 2026-12-21 19:45:05) |
| 2026-12-21 19:46:59 | Pod/startup-ccfb9f6d9-j4pwf | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused (18x, first at 2026-12-21 19:45:08) |
| 2026-12-21 19:46:59 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-21 19:45:14) |
| 2026-12-21 19:48:07 | Pod/startup-ccfb9f6d9-j4pwf | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-j4pwf_triagem-lab(76f33df1-91f6-4617-a701-e67c8646b7c7) (7x, first at 2026-12-21 19:45:32) |
| 2026-12-21 19:48:22 | container/web | previous run started |
| 2026-12-21 19:48:22 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, first at 2026-12-21 19:45:05) |
| 2026-12-21 19:48:29 | container/web | previous run ended: Completed, exit 0, end 2026-12-21 19:48:29 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3798 bytes).

### web, previous run (previous)

40 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-21T22:48:22.633486101Z 2026/12/21 22:48:22 [notice] 1#1: nginx/1.27.5
2026-12-21T22:48:22.633486893Z 2026/12/21 22:48:22 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-21T22:48:22.633487518Z 2026/12/21 22:48:22 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-21T22:48:22.633488101Z 2026/12/21 22:48:22 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-21T22:48:22.633745316Z 2026/12/21 22:48:22 [notice] 1#1: start worker processes
2026-12-21T22:48:22.633753567Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 37
2026-12-21T22:48:22.634039616Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 38
2026-12-21T22:48:22.634173119Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 39
2026-12-21T22:48:22.634179494Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 40
2026-12-21T22:48:29.035758090Z 2026/12/21 22:48:29 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-21T22:48:29.035863509Z 2026/12/21 22:48:29 [notice] 39#39: gracefully shutting down
2026-12-21T22:48:29.035872510Z 2026/12/21 22:48:29 [notice] 37#37: gracefully shutting down
2026-12-21T22:48:29.035875968Z 2026/12/21 22:48:29 [notice] 39#39: exiting
2026-12-21T22:48:29.035877010Z 2026/12/21 22:48:29 [notice] 37#37: exiting
2026-12-21T22:48:29.037358297Z 2026/12/21 22:48:29 [notice] 37#37: exit
2026-12-21T22:48:29.037391423Z 2026/12/21 22:48:29 [notice] 39#39: exit
2026-12-21T22:48:29.037394131Z 2026/12/21 22:48:29 [notice] 38#38: gracefully shutting down
2026-12-21T22:48:29.037395006Z 2026/12/21 22:48:29 [notice] 38#38: exiting
2026-12-21T22:48:29.037568052Z 2026/12/21 22:48:29 [notice] 38#38: exit
2026-12-21T22:48:29.038343280Z 2026/12/21 22:48:29 [notice] 40#40: gracefully shutting down
2026-12-21T22:48:29.038401698Z 2026/12/21 22:48:29 [notice] 40#40: exiting
2026-12-21T22:48:29.038521743Z 2026/12/21 22:48:29 [notice] 40#40: exit
2026-12-21T22:48:29.056881540Z 2026/12/21 22:48:29 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-21T22:48:29.056924624Z 2026/12/21 22:48:29 [notice] 1#1: worker process 39 exited with code 0
2026-12-21T22:48:29.056931833Z 2026/12/21 22:48:29 [notice] 1#1: worker process 40 exited with code 0
2026-12-21T22:48:29.056934791Z 2026/12/21 22:48:29 [notice] 1#1: signal 29 (SIGIO) received
2026-12-21T22:48:29.060743387Z 2026/12/21 22:48:29 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-21T22:48:29.060764638Z 2026/12/21 22:48:29 [notice] 1#1: worker process 37 exited with code 0
2026-12-21T22:48:29.060786096Z 2026/12/21 22:48:29 [notice] 1#1: worker process 38 exited with code 0
2026-12-21T22:48:29.060969934Z 2026/12/21 22:48:29 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
