# Evidence: pod triagem-lab/liveness-7b94f5649c-x76wk

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 15:37:06
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/liveness-7b94f5649c-x76wk`, resolved as Pod triagem-lab/liveness-7b94f5649c-x76wk
  - Pod triagem-lab/liveness-7b94f5649c-x76wk exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-26 15:36:45
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 12x on Pod/liveness-7b94f5649c-x76wk, last at 2026-12-26 15:36:45; BackOff 6x on Pod/liveness-7b94f5649c-x76wk, last at 2026-12-26 15:36:46
- Log of `web`: 48 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 48 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 15:36:46: condition Ready=False (ContainersNotReady)
- 2026-12-26 15:36:46: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:36:45: Pod/liveness-7b94f5649c-x76wk: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 15:36:46: Pod/liveness-7b94f5649c-x76wk: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-x76wk_triagem-lab(cdade05f-05a8-4df4-a3b2-9fe5da38d210)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-x76wk, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-x76wk`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-x76wk -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 15:34:24
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-26 15:34:24, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-26 15:36:45 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:34:25 |  |
| Initialized | True |  | 2026-12-26 15:34:24 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:36:46 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:36:46 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 15:34:24 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:19 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-x76wk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-hz8vk | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-l2dr6 | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-xs9h2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5tzrj | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kccdc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 15:34:09 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 15:34:19 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 15:34:24 | Pod/liveness-7b94f5649c-x76wk | pod created |
| 2026-12-26 15:34:24 | Pod/liveness-7b94f5649c-x76wk | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-x76wk to triagem-worker2 |
| 2026-12-26 15:34:24 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-x76wk |
| 2026-12-26 15:34:25 | Pod/liveness-7b94f5649c-x76wk | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 15:34:29 | Pod/liveness-7b94f5649c-x76wk | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.397s (4.397s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 15:36:34 | container/web | previous run started |
| 2026-12-26 15:36:34 | Pod/liveness-7b94f5649c-x76wk | [Normal] Created: Container created (6x, first at 2026-12-26 15:34:29) |
| 2026-12-26 15:36:34 | Pod/liveness-7b94f5649c-x76wk | [Normal] Started: Container started (6x, first at 2026-12-26 15:34:29) |
| 2026-12-26 15:36:34 | Pod/liveness-7b94f5649c-x76wk | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 15:34:40) |
| 2026-12-26 15:36:45 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 15:36:45 |
| 2026-12-26 15:36:45 | Pod/liveness-7b94f5649c-x76wk | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-26 15:34:35) |
| 2026-12-26 15:36:45 | Pod/liveness-7b94f5649c-x76wk | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-26 15:34:40) |
| 2026-12-26 15:36:46 | Pod/liveness-7b94f5649c-x76wk | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-x76wk_triagem-lab(cdade05f-05a8-4df4-a3b2-9fe5da38d210) (6x, first at 2026-12-26 15:35:10) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4978 bytes).

### web, previous run (previous)

48 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4978 bytes).

````
2026-12-26T18:36:34.695577301Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 37
2026-12-26T18:36:34.695616215Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 38
2026-12-26T18:36:34.695678086Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 39
2026-12-26T18:36:34.695698585Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 40
2026-12-26T18:36:40.061586322Z 2026/12/26 18:36:40 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-26T18:36:45.062238277Z 2026/12/26 18:36:45 [error] 37#37: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-26T18:36:45.062336687Z 10.244.2.1 - - [26/Dec/2026:18:36:45 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-26T18:36:45.071676889Z 2026/12/26 18:36:45 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T18:36:45.071713136Z 2026/12/26 18:36:45 [notice] 37#37: gracefully shutting down
2026-12-26T18:36:45.071724844Z 2026/12/26 18:36:45 [notice] 37#37: exiting
2026-12-26T18:36:45.071726760Z 2026/12/26 18:36:45 [notice] 38#38: gracefully shutting down
2026-12-26T18:36:45.071730427Z 2026/12/26 18:36:45 [notice] 38#38: exiting
2026-12-26T18:36:45.071927331Z 2026/12/26 18:36:45 [notice] 37#37: exit
2026-12-26T18:36:45.071935497Z 2026/12/26 18:36:45 [notice] 38#38: exit
2026-12-26T18:36:45.072513961Z 2026/12/26 18:36:45 [notice] 39#39: gracefully shutting down
2026-12-26T18:36:45.072557500Z 2026/12/26 18:36:45 [notice] 39#39: exiting
2026-12-26T18:36:45.072663910Z 2026/12/26 18:36:45 [notice] 39#39: exit
2026-12-26T18:36:45.073702927Z 2026/12/26 18:36:45 [notice] 40#40: gracefully shutting down
2026-12-26T18:36:45.074021532Z 2026/12/26 18:36:45 [notice] 40#40: exiting
2026-12-26T18:36:45.074696448Z 2026/12/26 18:36:45 [notice] 40#40: exit
2026-12-26T18:36:45.082345339Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T18:36:45.082366880Z 2026/12/26 18:36:45 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T18:36:45.086084895Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T18:36:45.086100977Z 2026/12/26 18:36:45 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T18:36:45.087969192Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T18:36:45.088011315Z 2026/12/26 18:36:45 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T18:36:45.088014106Z 2026/12/26 18:36:45 [notice] 1#1: signal 29 (SIGIO) received  [repeated 3 times]
2026-12-26T18:36:45.088173596Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T18:36:45.088178179Z 2026/12/26 18:36:45 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T18:36:45.088342127Z 2026/12/26 18:36:45 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
