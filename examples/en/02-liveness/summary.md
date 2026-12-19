# Evidence: pod triagem-lab/liveness-7b94f5649c-dnwbz

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-19 00:37:21
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.6.1
- Target received: `triagem-lab/liveness-7b94f5649c-dnwbz`, resolved as Pod triagem-lab/liveness-7b94f5649c-dnwbz
  - Pod triagem-lab/liveness-7b94f5649c-dnwbz exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-dnwbz, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `16`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `11`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-dnwbz`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-dnwbz -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-19 00:32:39: condition Ready=False (ContainersNotReady)
- 2026-12-19 00:32:39: condition ContainersReady=False (ContainersNotReady)
- 2026-12-19 00:35:12: Pod/liveness-7b94f5649c-dnwbz: BackOff 25x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-dnwbz_triagem-lab(cc24a4fa-175a-41c4-ac65-a73adc248503)
- 2026-12-19 00:21:38: Pod/liveness-7b94f5649c-dnwbz: Unhealthy 16x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-19 00:14:43
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-19 00:14:43, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 11 | Completed, exit 0, end 2026-12-19 00:32:38 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-19 00:14:43 |  |
| Initialized | True |  | 2026-12-19 00:14:43 |  |
| Ready | False | ContainersNotReady | 2026-12-19 00:32:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-19 00:32:39 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-19 00:14:43 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-19 00:14:21 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-19 00:14:21 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-19 00:14:21 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-19 00:14:34 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 140m | 3.5% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-dnwbz | Running | 0/1 | 11 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-gstd5 | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-xljkl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-jwk48 | Running | 1/1 | 0 | - | 0 |
| triagem/alertmanager-8445495cc-frr54 | Running | 1/1 | 0 | - | 32 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-19 00:14:24 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-19 00:14:34 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-19 00:14:43 | Pod/liveness-7b94f5649c-dnwbz | pod created |
| 2026-12-19 00:14:43 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-dnwbz to triagem-worker2 |
| 2026-12-19 00:14:43 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-19 00:14:43 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-dnwbz |
| 2026-12-19 00:14:48 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.939s (4.939s including waiting). Image size: 21832241 bytes. |
| 2026-12-19 00:16:59 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Created: Container created (6x, first at 2026-12-19 00:14:48) |
| 2026-12-19 00:16:59 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Started: Container started (6x, first at 2026-12-19 00:14:48) |
| 2026-12-19 00:17:08 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-19 00:14:58) |
| 2026-12-19 00:21:38 | Pod/liveness-7b94f5649c-dnwbz | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, first at 2026-12-19 00:14:53) |
| 2026-12-19 00:32:17 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (10x, first at 2026-12-19 00:14:58) |
| 2026-12-19 00:32:28 | container/web | previous run started |
| 2026-12-19 00:32:38 | container/web | previous run ended: Completed, exit 0, end 2026-12-19 00:32:38 |
| 2026-12-19 00:35:12 | Pod/liveness-7b94f5649c-dnwbz | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-dnwbz_triagem-lab(cc24a4fa-175a-41c4-ac65-a73adc248503) (25x, first at 2026-12-19 00:15:28) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-19T03:32:28.970912659Z 2026/12/19 03:32:28 [notice] 1#1: start worker processes
2026-12-19T03:32:28.970915117Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 37
2026-12-19T03:32:28.970915784Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 38
2026-12-19T03:32:28.970916284Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 39
2026-12-19T03:32:28.970916700Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 40
2026-12-19T03:32:33.846665661Z 2026/12/19 03:32:33 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-19T03:32:38.846404239Z 2026/12/19 03:32:38 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-19T03:32:38.846515363Z 10.244.3.1 - - [19/Dec/2026:03:32:38 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-19T03:32:38.856878549Z 2026/12/19 03:32:38 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-19T03:32:38.856918299Z 2026/12/19 03:32:38 [notice] 37#37: gracefully shutting down
2026-12-19T03:32:38.856921632Z 2026/12/19 03:32:38 [notice] 38#38: gracefully shutting down
2026-12-19T03:32:38.856925632Z 2026/12/19 03:32:38 [notice] 38#38: exiting
2026-12-19T03:32:38.856927465Z 2026/12/19 03:32:38 [notice] 39#39: gracefully shutting down
2026-12-19T03:32:38.856928757Z 2026/12/19 03:32:38 [notice] 39#39: exiting
2026-12-19T03:32:38.856929882Z 2026/12/19 03:32:38 [notice] 37#37: exiting
2026-12-19T03:32:38.856935632Z 2026/12/19 03:32:38 [notice] 38#38: exit
2026-12-19T03:32:38.856936924Z 2026/12/19 03:32:38 [notice] 37#37: exit
2026-12-19T03:32:38.856938715Z 2026/12/19 03:32:38 [notice] 39#39: exit
2026-12-19T03:32:38.857161380Z 2026/12/19 03:32:38 [notice] 40#40: gracefully shutting down
2026-12-19T03:32:38.857758499Z 2026/12/19 03:32:38 [notice] 40#40: exiting
2026-12-19T03:32:38.857765707Z 2026/12/19 03:32:38 [notice] 40#40: exit
2026-12-19T03:32:38.874611369Z 2026/12/19 03:32:38 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-19T03:32:38.874625494Z 2026/12/19 03:32:38 [notice] 1#1: worker process 37 exited with code 0
2026-12-19T03:32:38.876511641Z 2026/12/19 03:32:38 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-19T03:32:38.876518183Z 2026/12/19 03:32:38 [notice] 1#1: worker process 39 exited with code 0
2026-12-19T03:32:38.876522183Z 2026/12/19 03:32:38 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-19T03:32:38.876671098Z 2026/12/19 03:32:38 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-19T03:32:38.877367341Z 2026/12/19 03:32:38 [notice] 1#1: worker process 38 exited with code 0
2026-12-19T03:32:38.877377007Z 2026/12/19 03:32:38 [notice] 1#1: worker process 40 exited with code 0
2026-12-19T03:32:38.877379132Z 2026/12/19 03:32:38 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
