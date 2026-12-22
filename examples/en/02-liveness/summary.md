# Evidence: pod triagem-lab/liveness-7b94f5649c-5qrzt

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:50
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/liveness-7b94f5649c-5qrzt`, resolved as Pod triagem-lab/liveness-7b94f5649c-5qrzt
  - Pod triagem-lab/liveness-7b94f5649c-5qrzt exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-5qrzt, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `16`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `13`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-5qrzt`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-5qrzt -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 13:53:01: condition Ready=False (ContainersNotReady)
- 2026-12-22 13:53:01: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:55:32: Pod/liveness-7b94f5649c-5qrzt: BackOff 28x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-5qrzt_triagem-lab(4a6a6a4b-a82b-4559-9dab-47ea15330ba9)
- 2026-12-22 13:36:50: Pod/liveness-7b94f5649c-5qrzt: Unhealthy 16x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 13:29:39
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-22 13:29:39, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 13 | Completed, exit 0, end 2026-12-22 13:53:00 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:39 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:53:01 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:53:01 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 13:29:39 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:38:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:38:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:38:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:38:07 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5qrzt | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-2lhqg | Running | 0/1 | 9 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-dfj5s | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-7m6d2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-cgwpg | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-mkd9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:25 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 13:29:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Pod/liveness-7b94f5649c-5qrzt | pod created |
| 2026-12-22 13:29:39 | Pod/liveness-7b94f5649c-5qrzt | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-5qrzt to triagem-worker2 |
| 2026-12-22 13:29:39 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-5qrzt |
| 2026-12-22 13:29:40 | Pod/liveness-7b94f5649c-5qrzt | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 13:29:45 | Pod/liveness-7b94f5649c-5qrzt | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.105s (5.105s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 13:33:36 | Pod/liveness-7b94f5649c-5qrzt | [Normal] Created: Container created (6x, first at 2026-12-22 13:29:45) |
| 2026-12-22 13:33:36 | Pod/liveness-7b94f5649c-5qrzt | [Normal] Started: Container started (6x, first at 2026-12-22 13:29:45) |
| 2026-12-22 13:33:45 | Pod/liveness-7b94f5649c-5qrzt | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-22 13:29:55) |
| 2026-12-22 13:36:50 | Pod/liveness-7b94f5649c-5qrzt | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, first at 2026-12-22 13:29:50) |
| 2026-12-22 13:37:50 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (2x, first at 2026-12-22 13:32:20) |
| 2026-12-22 13:37:57 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 13:38:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, first at 2026-12-22 13:29:37) |
| 2026-12-22 13:52:39 | Pod/liveness-7b94f5649c-5qrzt | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (12x, first at 2026-12-22 13:29:55) |
| 2026-12-22 13:52:50 | container/web | previous run started |
| 2026-12-22 13:53:00 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 13:53:00 |
| 2026-12-22 13:55:32 | Pod/liveness-7b94f5649c-5qrzt | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-5qrzt_triagem-lab(4a6a6a4b-a82b-4559-9dab-47ea15330ba9) (28x, first at 2026-12-22 13:30:15) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-22T16:52:50.217523319Z 2026/12/22 16:52:50 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T16:52:50.217523819Z 2026/12/22 16:52:50 [notice] 1#1: start worker processes
2026-12-22T16:52:50.217524277Z 2026/12/22 16:52:50 [notice] 1#1: start worker process 37
2026-12-22T16:52:50.217524861Z 2026/12/22 16:52:50 [notice] 1#1: start worker process 38
2026-12-22T16:52:50.217525236Z 2026/12/22 16:52:50 [notice] 1#1: start worker process 39
2026-12-22T16:52:50.217525694Z 2026/12/22 16:52:50 [notice] 1#1: start worker process 40
2026-12-22T16:52:55.113306656Z 2026/12/22 16:52:55 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-22T16:53:00.112730760Z 2026/12/22 16:53:00 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-22T16:53:00.112757135Z 10.244.3.1 - - [22/Dec/2026:16:53:00 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-22T16:53:00.121123209Z 2026/12/22 16:53:00 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T16:53:00.121167626Z 2026/12/22 16:53:00 [notice] 37#37: gracefully shutting down
2026-12-22T16:53:00.121172043Z 2026/12/22 16:53:00 [notice] 37#37: exiting
2026-12-22T16:53:00.121303376Z 2026/12/22 16:53:00 [notice] 37#37: exit
2026-12-22T16:53:00.121311626Z 2026/12/22 16:53:00 [notice] 38#38: gracefully shutting down
2026-12-22T16:53:00.121874212Z 2026/12/22 16:53:00 [notice] 38#38: exiting
2026-12-22T16:53:00.121885337Z 2026/12/22 16:53:00 [notice] 39#39: gracefully shutting down
2026-12-22T16:53:00.121886587Z 2026/12/22 16:53:00 [notice] 38#38: exit
2026-12-22T16:53:00.121887795Z 2026/12/22 16:53:00 [notice] 39#39: exiting
2026-12-22T16:53:00.121888795Z 2026/12/22 16:53:00 [notice] 39#39: exit
2026-12-22T16:53:00.122537089Z 2026/12/22 16:53:00 [notice] 40#40: gracefully shutting down
2026-12-22T16:53:00.122550298Z 2026/12/22 16:53:00 [notice] 40#40: exiting
2026-12-22T16:53:00.122556631Z 2026/12/22 16:53:00 [notice] 40#40: exit
2026-12-22T16:53:00.135022054Z 2026/12/22 16:53:00 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T16:53:00.135033970Z 2026/12/22 16:53:00 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T16:53:00.135040179Z 2026/12/22 16:53:00 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T16:53:00.135135304Z 2026/12/22 16:53:00 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T16:53:00.136875144Z 2026/12/22 16:53:00 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T16:53:00.136882769Z 2026/12/22 16:53:00 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T16:53:00.136887061Z 2026/12/22 16:53:00 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T16:53:00.137039270Z 2026/12/22 16:53:00 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
