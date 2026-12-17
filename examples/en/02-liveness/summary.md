# Evidence: pod triagem-lab/liveness-7b94f5649c-xf6fc

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 23:05:10
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.5.0
- Target received: `triagem-lab/liveness-7b94f5649c-xf6fc`, resolved as Pod triagem-lab/liveness-7b94f5649c-xf6fc
  - Pod triagem-lab/liveness-7b94f5649c-xf6fc exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-xf6fc, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-xf6fc`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-xf6fc -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-16 23:04:41: condition Ready=False (ContainersNotReady)
- 2026-12-16 23:04:41: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 23:04:41: Pod/liveness-7b94f5649c-xf6fc: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-16 23:04:41: Pod/liveness-7b94f5649c-xf6fc: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-xf6fc_triagem-lab(1075577d-1efd-455a-96aa-1453a35d4ad4)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 23:02:15
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-16 23:02:15, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-16 23:04:41 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 23:02:16 |  |
| Initialized | True |  | 2026-12-16 23:02:15 |  |
| Ready | False | ContainersNotReady | 2026-12-16 23:04:41 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 23:04:41 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 23:02:15 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 23:01:58 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 23:01:58 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 23:01:58 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 23:02:11 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 5.8 Gi | 74 Mi | 1.3% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-xf6fc | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-784rw | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-p5cz4 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-2nxrz | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 23:02:01 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 23:02:11 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 23:02:15 | Pod/liveness-7b94f5649c-xf6fc | pod created |
| 2026-12-16 23:02:15 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-xf6fc to triagem-worker2 |
| 2026-12-16 23:02:15 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-xf6fc |
| 2026-12-16 23:02:16 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 23:02:20 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.521s (4.521s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 23:04:31 | container/web | previous run started |
| 2026-12-16 23:04:31 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Created: Container created (6x, first at 2026-12-16 23:02:20) |
| 2026-12-16 23:04:31 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Started: Container started (6x, first at 2026-12-16 23:02:20) |
| 2026-12-16 23:04:31 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 23:02:31) |
| 2026-12-16 23:04:41 | container/web | previous run ended: Completed, exit 0, end 2026-12-16 23:04:41 |
| 2026-12-16 23:04:41 | Pod/liveness-7b94f5649c-xf6fc | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-16 23:02:26) |
| 2026-12-16 23:04:41 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-16 23:02:31) |
| 2026-12-16 23:04:41 | Pod/liveness-7b94f5649c-xf6fc | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-xf6fc_triagem-lab(1075577d-1efd-455a-96aa-1453a35d4ad4) (6x, first at 2026-12-16 23:03:01) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4692 bytes).

### web, previous run (previous)

45 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4692 bytes).

````
2026-12-17T02:04:31.379812354Z 2026/12/17 02:04:31 [notice] 1#1: start worker processes
2026-12-17T02:04:31.379853989Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 38
2026-12-17T02:04:31.379974104Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 39
2026-12-17T02:04:31.379998443Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 40
2026-12-17T02:04:31.380117057Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 41
2026-12-17T02:04:36.111108168Z 2026/12/17 02:04:36 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T02:04:41.111787587Z 2026/12/17 02:04:41 [error] 40#40: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T02:04:41.111960878Z 10.244.2.1 - - [17/Dec/2026:02:04:41 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-17T02:04:41.123145045Z 2026/12/17 02:04:41 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-17T02:04:41.123605988Z 2026/12/17 02:04:41 [notice] 38#38: gracefully shutting down
2026-12-17T02:04:41.123609697Z 2026/12/17 02:04:41 [notice] 39#39: gracefully shutting down
2026-12-17T02:04:41.124467110Z 2026/12/17 02:04:41 [notice] 38#38: exiting
2026-12-17T02:04:41.124480905Z 2026/12/17 02:04:41 [notice] 40#40: gracefully shutting down
2026-12-17T02:04:41.124483364Z 2026/12/17 02:04:41 [notice] 39#39: exiting
2026-12-17T02:04:41.124485072Z 2026/12/17 02:04:41 [notice] 41#41: gracefully shutting down
2026-12-17T02:04:41.124486823Z 2026/12/17 02:04:41 [notice] 40#40: exiting
2026-12-17T02:04:41.124488115Z 2026/12/17 02:04:41 [notice] 41#41: exiting
2026-12-17T02:04:41.124489574Z 2026/12/17 02:04:41 [notice] 38#38: exit
2026-12-17T02:04:41.124490866Z 2026/12/17 02:04:41 [notice] 39#39: exit
2026-12-17T02:04:41.124492116Z 2026/12/17 02:04:41 [notice] 40#40: exit
2026-12-17T02:04:41.124493366Z 2026/12/17 02:04:41 [notice] 41#41: exit
2026-12-17T02:04:41.136033242Z 2026/12/17 02:04:41 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-17T02:04:41.136043495Z 2026/12/17 02:04:41 [notice] 1#1: worker process 38 exited with code 0
2026-12-17T02:04:41.136049163Z 2026/12/17 02:04:41 [notice] 1#1: worker process 39 exited with code 0
2026-12-17T02:04:41.136050455Z 2026/12/17 02:04:41 [notice] 1#1: worker process 41 exited with code 0
2026-12-17T02:04:41.136123847Z 2026/12/17 02:04:41 [notice] 1#1: signal 29 (SIGIO) received
2026-12-17T02:04:41.136126598Z 2026/12/17 02:04:41 [notice] 1#1: signal 17 (SIGCHLD) received from 41
2026-12-17T02:04:41.137845591Z 2026/12/17 02:04:41 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-17T02:04:41.137852634Z 2026/12/17 02:04:41 [notice] 1#1: worker process 40 exited with code 0
2026-12-17T02:04:41.137919859Z 2026/12/17 02:04:41 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
