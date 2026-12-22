# Evidence: pod triagem-lab/liveness-7b94f5649c-h2kwl

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 20:19:37
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.1
- Target received: `triagem-lab/liveness-7b94f5649c-h2kwl`, resolved as Pod triagem-lab/liveness-7b94f5649c-h2kwl
  - Pod triagem-lab/liveness-7b94f5649c-h2kwl exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-h2kwl, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-h2kwl`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-h2kwl -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 20:19:05: condition Ready=False (ContainersNotReady)
- 2026-12-22 20:19:05: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 20:19:04: Pod/liveness-7b94f5649c-h2kwl: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-22 20:19:05: Pod/liveness-7b94f5649c-h2kwl: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-h2kwl_triagem-lab(017421d1-1d06-4c46-adaa-a547e04e1c7c)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 20:16:54
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-22 20:16:54, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-22 20:19:04 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 20:16:54 |  |
| Initialized | True |  | 2026-12-22 20:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 20:19:05 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 20:19:05 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 20:16:54 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 20:16:40 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 20:16:40 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 20:16:40 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 20:16:51 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-h2kwl | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-q6jxv | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-cllsk | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-mp54l | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-xttzw | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 20:16:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 20:16:51 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 20:16:54 | Pod/liveness-7b94f5649c-h2kwl | pod created |
| 2026-12-22 20:16:54 | Pod/liveness-7b94f5649c-h2kwl | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-h2kwl to triagem-worker |
| 2026-12-22 20:16:54 | Pod/liveness-7b94f5649c-h2kwl | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 20:16:54 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-h2kwl |
| 2026-12-22 20:16:59 | Pod/liveness-7b94f5649c-h2kwl | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.407s (4.407s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 20:18:53 | container/web | previous run started |
| 2026-12-22 20:18:53 | Pod/liveness-7b94f5649c-h2kwl | [Normal] Created: Container created (6x, first at 2026-12-22 20:16:59) |
| 2026-12-22 20:18:53 | Pod/liveness-7b94f5649c-h2kwl | [Normal] Started: Container started (6x, first at 2026-12-22 20:16:59) |
| 2026-12-22 20:18:53 | Pod/liveness-7b94f5649c-h2kwl | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 20:17:09) |
| 2026-12-22 20:19:04 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 20:19:04 |
| 2026-12-22 20:19:04 | Pod/liveness-7b94f5649c-h2kwl | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-22 20:17:04) |
| 2026-12-22 20:19:04 | Pod/liveness-7b94f5649c-h2kwl | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-22 20:17:09) |
| 2026-12-22 20:19:05 | Pod/liveness-7b94f5649c-h2kwl | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-h2kwl_triagem-lab(017421d1-1d06-4c46-adaa-a547e04e1c7c) (6x, first at 2026-12-22 20:17:39) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-22T23:18:54.001141278Z 2026/12/22 23:18:53 [notice] 1#1: start worker processes
2026-12-22T23:18:54.001470444Z 2026/12/22 23:18:53 [notice] 1#1: start worker process 37
2026-12-22T23:18:54.001536902Z 2026/12/22 23:18:53 [notice] 1#1: start worker process 38
2026-12-22T23:18:54.001834860Z 2026/12/22 23:18:53 [notice] 1#1: start worker process 39
2026-12-22T23:18:54.001894818Z 2026/12/22 23:18:53 [notice] 1#1: start worker process 40
2026-12-22T23:18:59.807167836Z 2026/12/22 23:18:59 [error] 39#39: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-22T23:19:04.803678807Z 10.244.3.1 - - [22/Dec/2026:23:19:04 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-22T23:19:04.803679307Z 2026/12/22 23:19:04 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-22T23:19:04.807243925Z 2026/12/22 23:19:04 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T23:19:04.807250675Z 2026/12/22 23:19:04 [notice] 38#38: gracefully shutting down
2026-12-22T23:19:04.807252009Z 2026/12/22 23:19:04 [notice] 37#37: gracefully shutting down
2026-12-22T23:19:04.807252717Z 2026/12/22 23:19:04 [notice] 39#39: gracefully shutting down
2026-12-22T23:19:04.807253342Z 2026/12/22 23:19:04 [notice] 40#40: gracefully shutting down
2026-12-22T23:19:04.807254175Z 2026/12/22 23:19:04 [notice] 38#38: exiting
2026-12-22T23:19:04.807255175Z 2026/12/22 23:19:04 [notice] 37#37: exiting
2026-12-22T23:19:04.807255800Z 2026/12/22 23:19:04 [notice] 39#39: exiting
2026-12-22T23:19:04.807256467Z 2026/12/22 23:19:04 [notice] 40#40: exiting
2026-12-22T23:19:04.807257050Z 2026/12/22 23:19:04 [notice] 37#37: exit
2026-12-22T23:19:04.807257717Z 2026/12/22 23:19:04 [notice] 39#39: exit
2026-12-22T23:19:04.807258300Z 2026/12/22 23:19:04 [notice] 38#38: exit
2026-12-22T23:19:04.807258925Z 2026/12/22 23:19:04 [notice] 40#40: exit
2026-12-22T23:19:04.816861240Z 2026/12/22 23:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T23:19:04.816865948Z 2026/12/22 23:19:04 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T23:19:04.819187194Z 2026/12/22 23:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T23:19:04.819190652Z 2026/12/22 23:19:04 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T23:19:04.819191319Z 2026/12/22 23:19:04 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-22T23:19:04.821285773Z 2026/12/22 23:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T23:19:04.821288565Z 2026/12/22 23:19:04 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T23:19:04.821304440Z 2026/12/22 23:19:04 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T23:19:04.821364565Z 2026/12/22 23:19:04 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
