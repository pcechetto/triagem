# Evidence: pod triagem-lab/liveness-7b94f5649c-5s8m5

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 09:36:44
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.1
- Target received: `triagem-lab/liveness-7b94f5649c-5s8m5`, resolved as Pod triagem-lab/liveness-7b94f5649c-5s8m5
  - Pod triagem-lab/liveness-7b94f5649c-5s8m5 exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-25 09:35:30
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 12x on Pod/liveness-7b94f5649c-5s8m5, last at 2026-12-25 09:35:30; BackOff 4x on Pod/liveness-7b94f5649c-5s8m5, last at 2026-12-25 09:35:31
- Log of `web`: 44 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 44 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-25 09:35:31: condition Ready=False (ContainersNotReady)
- 2026-12-25 09:35:31: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:35:30: Pod/liveness-7b94f5649c-5s8m5: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-25 09:35:31: Pod/liveness-7b94f5649c-5s8m5: BackOff 4x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-5s8m5_triagem-lab(048629d2-59ad-433c-b613-50a96c13ff10)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-5s8m5, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-5s8m5`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-5s8m5 -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-25 09:33:50
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-25 09:33:50, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-25 09:35:30 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 09:33:50 |  |
| Initialized | True |  | 2026-12-25 09:33:50 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:35:31 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:35:31 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-25 09:33:50 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:46 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5s8m5 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xnldk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5mvgs | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-vpgw6 | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-klwkl | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-nf28b | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 09:33:36 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 09:33:46 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 09:33:50 | Pod/liveness-7b94f5649c-5s8m5 | pod created |
| 2026-12-25 09:33:50 | Pod/liveness-7b94f5649c-5s8m5 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-5s8m5 to triagem-worker2 |
| 2026-12-25 09:33:50 | Pod/liveness-7b94f5649c-5s8m5 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-25 09:33:50 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-5s8m5 |
| 2026-12-25 09:33:58 | Pod/liveness-7b94f5649c-5s8m5 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.485s (8.253s including waiting). Image size: 21832241 bytes. |
| 2026-12-25 09:35:20 | container/web | previous run started |
| 2026-12-25 09:35:20 | Pod/liveness-7b94f5649c-5s8m5 | [Normal] Created: Container created (6x, first at 2026-12-25 09:33:58) |
| 2026-12-25 09:35:20 | Pod/liveness-7b94f5649c-5s8m5 | [Normal] Started: Container started (6x, first at 2026-12-25 09:33:59) |
| 2026-12-25 09:35:20 | Pod/liveness-7b94f5649c-5s8m5 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-25 09:34:10) |
| 2026-12-25 09:35:30 | container/web | previous run ended: Completed, exit 0, end 2026-12-25 09:35:30 |
| 2026-12-25 09:35:30 | Pod/liveness-7b94f5649c-5s8m5 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-25 09:34:05) |
| 2026-12-25 09:35:30 | Pod/liveness-7b94f5649c-5s8m5 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-25 09:34:10) |
| 2026-12-25 09:35:31 | Pod/liveness-7b94f5649c-5s8m5 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-5s8m5_triagem-lab(048629d2-59ad-433c-b613-50a96c13ff10) (4x, first at 2026-12-25 09:34:40) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-25T12:35:20.711849324Z 2026/12/25 12:35:20 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-25T12:35:20.711959322Z 2026/12/25 12:35:20 [notice] 1#1: start worker processes
2026-12-25T12:35:20.711961739Z 2026/12/25 12:35:20 [notice] 1#1: start worker process 37
2026-12-25T12:35:20.711962406Z 2026/12/25 12:35:20 [notice] 1#1: start worker process 38
2026-12-25T12:35:20.712007363Z 2026/12/25 12:35:20 [notice] 1#1: start worker process 39
2026-12-25T12:35:20.712257027Z 2026/12/25 12:35:20 [notice] 1#1: start worker process 40
2026-12-25T12:35:25.599467382Z 2026/12/25 12:35:25 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-25T12:35:30.600344180Z 2026/12/25 12:35:30 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-25T12:35:30.600421596Z 10.244.3.1 - - [25/Dec/2026:12:35:30 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-25T12:35:30.613430064Z 2026/12/25 12:35:30 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-25T12:35:30.613498188Z 2026/12/25 12:35:30 [notice] 39#39: gracefully shutting down
2026-12-25T12:35:30.613505646Z 2026/12/25 12:35:30 [notice] 39#39: exiting
2026-12-25T12:35:30.613507563Z 2026/12/25 12:35:30 [notice] 37#37: gracefully shutting down
2026-12-25T12:35:30.613509438Z 2026/12/25 12:35:30 [notice] 37#37: exiting
2026-12-25T12:35:30.613519271Z 2026/12/25 12:35:30 [notice] 38#38: gracefully shutting down
2026-12-25T12:35:30.613521271Z 2026/12/25 12:35:30 [notice] 38#38: exiting
2026-12-25T12:35:30.613523271Z 2026/12/25 12:35:30 [notice] 39#39: exit
2026-12-25T12:35:30.613525146Z 2026/12/25 12:35:30 [notice] 38#38: exit
2026-12-25T12:35:30.613707769Z 2026/12/25 12:35:30 [notice] 37#37: exit
2026-12-25T12:35:30.614483593Z 2026/12/25 12:35:30 [notice] 40#40: gracefully shutting down
2026-12-25T12:35:30.614531842Z 2026/12/25 12:35:30 [notice] 40#40: exiting
2026-12-25T12:35:30.614697298Z 2026/12/25 12:35:30 [notice] 40#40: exit
2026-12-25T12:35:30.626050662Z 2026/12/25 12:35:30 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-25T12:35:30.626079078Z 2026/12/25 12:35:30 [notice] 1#1: worker process 39 exited with code 0
2026-12-25T12:35:30.626088453Z 2026/12/25 12:35:30 [notice] 1#1: signal 29 (SIGIO) received
2026-12-25T12:35:30.629908282Z 2026/12/25 12:35:30 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-25T12:35:30.629929823Z 2026/12/25 12:35:30 [notice] 1#1: worker process 37 exited with code 0
2026-12-25T12:35:30.629945448Z 2026/12/25 12:35:30 [notice] 1#1: worker process 38 exited with code 0
2026-12-25T12:35:30.630417984Z 2026/12/25 12:35:30 [notice] 1#1: worker process 40 exited with code 0
2026-12-25T12:35:30.630424776Z 2026/12/25 12:35:30 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
