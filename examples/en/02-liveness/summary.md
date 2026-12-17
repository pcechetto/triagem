# Evidence: pod triagem-lab/liveness-7b94f5649c-pdzjn

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 22:58:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0-dirty
- Target received: `triagem-lab/liveness-7b94f5649c-pdzjn`, resolved as Pod triagem-lab/liveness-7b94f5649c-pdzjn
  - Pod triagem-lab/liveness-7b94f5649c-pdzjn exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-pdzjn, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-pdzjn`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-pdzjn -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-16 22:58:36: condition Ready=False (ContainersNotReady)
- 2026-12-16 22:58:36: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 22:58:35: Pod/liveness-7b94f5649c-pdzjn: Unhealthy 14x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-16 22:58:36: Pod/liveness-7b94f5649c-pdzjn: BackOff 9x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-pdzjn_triagem-lab(05449f3b-8a6d-4769-a30e-908f8bceb3b8)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 22:54:39
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-16 22:54:39, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-16 22:58:35 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 22:54:40 |  |
| Initialized | True |  | 2026-12-16 22:54:40 |  |
| Ready | False | ContainersNotReady | 2026-12-16 22:58:36 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 22:58:36 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 22:54:39 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 22:54:13 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 22:54:13 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 22:54:13 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 22:54:26 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 90 Mi | 1.5% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-pdzjn | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5fnlm | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-htltz | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-mmffj | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-4rzb8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 22:54:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 22:54:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 22:54:39 | Pod/liveness-7b94f5649c-pdzjn | pod created |
| 2026-12-16 22:54:39 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-pdzjn |
| 2026-12-16 22:54:40 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-pdzjn to triagem-worker |
| 2026-12-16 22:54:40 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 22:54:45 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.073s (5.073s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 22:56:55 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Created: Container created (6x, first at 2026-12-16 22:54:45) |
| 2026-12-16 22:56:55 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Started: Container started (6x, first at 2026-12-16 22:54:45) |
| 2026-12-16 22:56:55 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 22:54:55) |
| 2026-12-16 22:57:05 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-16 22:54:55) |
| 2026-12-16 22:58:26 | container/web | previous run started |
| 2026-12-16 22:58:35 | container/web | previous run ended: Completed, exit 0, end 2026-12-16 22:58:35 |
| 2026-12-16 22:58:35 | Pod/liveness-7b94f5649c-pdzjn | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, first at 2026-12-16 22:54:50) |
| 2026-12-16 22:58:36 | Pod/liveness-7b94f5649c-pdzjn | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-pdzjn_triagem-lab(05449f3b-8a6d-4769-a30e-908f8bceb3b8) (9x, first at 2026-12-16 22:55:25) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-17T01:58:26.447041533Z 2026/12/17 01:58:26 [notice] 1#1: start worker processes
2026-12-17T01:58:26.447042200Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 38
2026-12-17T01:58:26.447042700Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 39
2026-12-17T01:58:26.447043325Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 40
2026-12-17T01:58:26.447043783Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 41
2026-12-17T01:58:30.315387019Z 2026/12/17 01:58:30 [error] 39#39: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T01:58:35.315106086Z 2026/12/17 01:58:35 [error] 41#41: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T01:58:35.315229961Z 10.244.2.1 - - [17/Dec/2026:01:58:35 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-17T01:58:35.326077897Z 2026/12/17 01:58:35 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-17T01:58:35.326114022Z 2026/12/17 01:58:35 [notice] 41#41: gracefully shutting down
2026-12-17T01:58:35.326981940Z 2026/12/17 01:58:35 [notice] 41#41: exiting
2026-12-17T01:58:35.327035023Z 2026/12/17 01:58:35 [notice] 38#38: gracefully shutting down
2026-12-17T01:58:35.327037357Z 2026/12/17 01:58:35 [notice] 38#38: exiting
2026-12-17T01:58:35.327038607Z 2026/12/17 01:58:35 [notice] 41#41: exit
2026-12-17T01:58:35.327039523Z 2026/12/17 01:58:35 [notice] 38#38: exit
2026-12-17T01:58:35.327040440Z 2026/12/17 01:58:35 [notice] 39#39: gracefully shutting down
2026-12-17T01:58:35.327041315Z 2026/12/17 01:58:35 [notice] 39#39: exiting
2026-12-17T01:58:35.327043023Z 2026/12/17 01:58:35 [notice] 39#39: exit
2026-12-17T01:58:35.327044607Z 2026/12/17 01:58:35 [notice] 40#40: gracefully shutting down
2026-12-17T01:58:35.327045732Z 2026/12/17 01:58:35 [notice] 40#40: exiting
2026-12-17T01:58:35.327046607Z 2026/12/17 01:58:35 [notice] 40#40: exit
2026-12-17T01:58:35.343612011Z 2026/12/17 01:58:35 [notice] 1#1: signal 17 (SIGCHLD) received from 41
2026-12-17T01:58:35.343659219Z 2026/12/17 01:58:35 [notice] 1#1: worker process 40 exited with code 0
2026-12-17T01:58:35.343667844Z 2026/12/17 01:58:35 [notice] 1#1: worker process 41 exited with code 0
2026-12-17T01:58:35.344090428Z 2026/12/17 01:58:35 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-17T01:58:35.344117387Z 2026/12/17 01:58:35 [notice] 1#1: worker process 38 exited with code 0
2026-12-17T01:58:35.344120095Z 2026/12/17 01:58:35 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-17T01:58:35.345347972Z 2026/12/17 01:58:35 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-17T01:58:35.345535598Z 2026/12/17 01:58:35 [notice] 1#1: worker process 39 exited with code 0
2026-12-17T01:58:35.345764806Z 2026/12/17 01:58:35 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
