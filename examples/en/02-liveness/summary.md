# Evidence: pod triagem-lab/liveness-7b94f5649c-zdx2s

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:57:29
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0
- Target received: `triagem-lab/liveness-7b94f5649c-zdx2s`, resolved as Pod triagem-lab/liveness-7b94f5649c-zdx2s
  - Pod triagem-lab/liveness-7b94f5649c-zdx2s exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `web` Completed, exit 0, end 2026-12-24 19:56:13
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 14x on Pod/liveness-7b94f5649c-zdx2s, last at 2026-12-24 19:56:13; BackOff 8x on Pod/liveness-7b94f5649c-zdx2s, last at 2026-12-24 19:57:29
- Log of `web`: 42 line(s) collected, 2 with error, erro, fatal, panic, exception, caused by or traceback
- Log of the previous run of `web`: 42 line(s) collected, 2 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-24 19:56:13: condition Ready=False (ContainersNotReady)
- 2026-12-24 19:56:13: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:56:13: Pod/liveness-7b94f5649c-zdx2s: Unhealthy 14x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-24 19:57:29: Pod/liveness-7b94f5649c-zdx2s: BackOff 8x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-zdx2s_triagem-lab(8c73af40-3726-4658-ab8c-110f52297079)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-zdx2s, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-zdx2s`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-zdx2s -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 19:53:08
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-24 19:53:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-24 19:56:13 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:56:13 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:56:13 | containers with unready status: [web] |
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
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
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
| 2026-12-24 19:53:08 | Pod/liveness-7b94f5649c-zdx2s | pod created |
| 2026-12-24 19:53:08 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-zdx2s to triagem-worker2 |
| 2026-12-24 19:53:08 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 19:53:08 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-zdx2s |
| 2026-12-24 19:53:13 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.712s (4.712s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 19:54:33 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Created: Container created (6x, first at 2026-12-24 19:53:13) |
| 2026-12-24 19:54:33 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Started: Container started (6x, first at 2026-12-24 19:53:13) |
| 2026-12-24 19:54:33 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 19:53:23) |
| 2026-12-24 19:54:43 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-24 19:53:23) |
| 2026-12-24 19:56:05 | container/web | previous run started |
| 2026-12-24 19:56:13 | container/web | previous run ended: Completed, exit 0, end 2026-12-24 19:56:13 |
| 2026-12-24 19:56:13 | Pod/liveness-7b94f5649c-zdx2s | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, first at 2026-12-24 19:53:18) |
| 2026-12-24 19:57:29 | Pod/liveness-7b94f5649c-zdx2s | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-zdx2s_triagem-lab(8c73af40-3726-4658-ab8c-110f52297079) (8x, first at 2026-12-24 19:53:53) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4396 bytes).

### web, previous run (previous)

42 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4396 bytes).

````
2026-12-24T22:56:05.169540528Z 2026/12/24 22:56:05 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T22:56:05.169541279Z 2026/12/24 22:56:05 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T22:56:05.169542155Z 2026/12/24 22:56:05 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T22:56:05.169544782Z 2026/12/24 22:56:05 [notice] 1#1: start worker processes
2026-12-24T22:56:05.169734992Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 37
2026-12-24T22:56:05.169737494Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 38
2026-12-24T22:56:05.169738120Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 39
2026-12-24T22:56:05.169738704Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 40
2026-12-24T22:56:08.488757861Z 2026/12/24 22:56:08 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.2:80"
2026-12-24T22:56:13.489485170Z 2026/12/24 22:56:13 [error] 37#37: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.2:80"
2026-12-24T22:56:13.489506061Z 10.244.1.1 - - [24/Dec/2026:22:56:13 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T22:56:13.493279222Z 2026/12/24 22:56:13 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T22:56:13.493288312Z 2026/12/24 22:56:13 [notice] 37#37: gracefully shutting down
2026-12-24T22:56:13.493289396Z 2026/12/24 22:56:13 [notice] 37#37: exiting
2026-12-24T22:56:13.493289896Z 2026/12/24 22:56:13 [notice] 37#37: exit
2026-12-24T22:56:13.493395723Z 2026/12/24 22:56:13 [notice] 38#38: gracefully shutting down
2026-12-24T22:56:13.493411026Z 2026/12/24 22:56:13 [notice] 38#38: exiting
2026-12-24T22:56:13.493412444Z 2026/12/24 22:56:13 [notice] 38#38: exit
2026-12-24T22:56:13.493413486Z 2026/12/24 22:56:13 [notice] 39#39: gracefully shutting down
2026-12-24T22:56:13.493729132Z 2026/12/24 22:56:13 [notice] 39#39: exiting
2026-12-24T22:56:13.493732093Z 2026/12/24 22:56:13 [notice] 39#39: exit
2026-12-24T22:56:13.493760655Z 2026/12/24 22:56:13 [notice] 40#40: gracefully shutting down
2026-12-24T22:56:13.493764116Z 2026/12/24 22:56:13 [notice] 40#40: exiting
2026-12-24T22:56:13.493822284Z 2026/12/24 22:56:13 [notice] 40#40: exit
2026-12-24T22:56:13.509718430Z 2026/12/24 22:56:13 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T22:56:13.509733566Z 2026/12/24 22:56:13 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T22:56:13.509737485Z 2026/12/24 22:56:13 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T22:56:13.509738152Z 2026/12/24 22:56:13 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T22:56:13.509752830Z 2026/12/24 22:56:13 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T22:56:13.509814958Z 2026/12/24 22:56:13 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
