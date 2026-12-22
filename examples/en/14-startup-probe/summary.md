# Evidence: pod triagem-lab/startup-ccfb9f6d9-rwxg9

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 18:19:51
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.0
- Target received: `triagem-lab/startup-ccfb9f6d9-rwxg9`, resolved as Pod triagem-lab/startup-ccfb9f6d9-rwxg9
  - Pod triagem-lab/startup-ccfb9f6d9-rwxg9 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-rwxg9, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-rwxg9`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-rwxg9 -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 18:16:54: condition Ready=False (ContainersNotReady)
- 2026-12-22 18:16:54: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 18:19:04: Pod/startup-ccfb9f6d9-rwxg9: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused
- 2026-12-22 18:19:04: Pod/startup-ccfb9f6d9-rwxg9: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-rwxg9_triagem-lab(3101ad53-bec7-4487-97ce-38391832087e)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 18:16:54
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-22 18:16:54, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-22 18:19:04 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 18:16:55 |  |
| Initialized | True |  | 2026-12-22 18:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 18:16:54 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 18:16:54 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 18:16:54 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 18:16:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 18:16:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 18:16:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 18:16:50 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-6sjsx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-rwxg9 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-g6jwl | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-kgxsq | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-47xrh | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-hz4xg | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 18:16:40 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 18:16:50 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 18:16:54 | Pod/startup-ccfb9f6d9-rwxg9 | pod created |
| 2026-12-22 18:16:54 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-rwxg9 to triagem-worker |
| 2026-12-22 18:16:54 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-rwxg9 |
| 2026-12-22 18:16:55 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 18:17:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.089s (9.681s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 18:18:56 | container/web | previous run started |
| 2026-12-22 18:18:56 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Created: Container created (6x, first at 2026-12-22 18:17:04) |
| 2026-12-22 18:18:56 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Started: Container started (6x, first at 2026-12-22 18:17:04) |
| 2026-12-22 18:18:56 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 18:17:13) |
| 2026-12-22 18:19:04 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 18:19:04 |
| 2026-12-22 18:19:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused (18x, first at 2026-12-22 18:17:07) |
| 2026-12-22 18:19:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-22 18:17:13) |
| 2026-12-22 18:19:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-rwxg9_triagem-lab(3101ad53-bec7-4487-97ce-38391832087e) (6x, first at 2026-12-22 18:17:31) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3992 bytes).

### web, previous run (previous)

42 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-22T21:18:56.575901897Z 2026/12/22 21:18:56 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T21:18:56.575902605Z 2026/12/22 21:18:56 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T21:18:56.575903480Z 2026/12/22 21:18:56 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T21:18:56.576093982Z 2026/12/22 21:18:56 [notice] 1#1: start worker processes
2026-12-22T21:18:56.576097065Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 37
2026-12-22T21:18:56.576097814Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 38
2026-12-22T21:18:56.576098356Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 39
2026-12-22T21:18:56.576098856Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 40
2026-12-22T21:19:04.115478716Z 2026/12/22 21:19:04 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T21:19:04.115529415Z 2026/12/22 21:19:04 [notice] 37#37: gracefully shutting down
2026-12-22T21:19:04.115533081Z 2026/12/22 21:19:04 [notice] 37#37: exiting
2026-12-22T21:19:04.115534414Z 2026/12/22 21:19:04 [notice] 37#37: exit
2026-12-22T21:19:04.115544121Z 2026/12/22 21:19:04 [notice] 38#38: gracefully shutting down
2026-12-22T21:19:04.115545329Z 2026/12/22 21:19:04 [notice] 38#38: exiting
2026-12-22T21:19:04.115628355Z 2026/12/22 21:19:04 [notice] 38#38: exit
2026-12-22T21:19:04.116095145Z 2026/12/22 21:19:04 [notice] 39#39: gracefully shutting down
2026-12-22T21:19:04.116121348Z 2026/12/22 21:19:04 [notice] 39#39: exiting
2026-12-22T21:19:04.116254199Z 2026/12/22 21:19:04 [notice] 39#39: exit
2026-12-22T21:19:04.117124081Z 2026/12/22 21:19:04 [notice] 40#40: gracefully shutting down
2026-12-22T21:19:04.117198484Z 2026/12/22 21:19:04 [notice] 40#40: exiting
2026-12-22T21:19:04.117283427Z 2026/12/22 21:19:04 [notice] 40#40: exit
2026-12-22T21:19:04.127116247Z 2026/12/22 21:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-22T21:19:04.127147283Z 2026/12/22 21:19:04 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T21:19:04.127155156Z 2026/12/22 21:19:04 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T21:19:04.127842197Z 2026/12/22 21:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T21:19:04.127857111Z 2026/12/22 21:19:04 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T21:19:04.127864484Z 2026/12/22 21:19:04 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-22T21:19:04.131039610Z 2026/12/22 21:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T21:19:04.131074520Z 2026/12/22 21:19:04 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T21:19:04.131219452Z 2026/12/22 21:19:04 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
