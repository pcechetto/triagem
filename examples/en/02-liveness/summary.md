# Evidence: pod triagem-lab/liveness-7b94f5649c-9ldq9

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-18 19:27:07
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.6.0
- Target received: `triagem-lab/liveness-7b94f5649c-9ldq9`, resolved as Pod triagem-lab/liveness-7b94f5649c-9ldq9
  - Pod triagem-lab/liveness-7b94f5649c-9ldq9 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-9ldq9, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-9ldq9`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-9ldq9 -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-18 19:26:04: condition Ready=False (ContainersNotReady)
- 2026-12-18 19:26:04: condition ContainersReady=False (ContainersNotReady)
- 2026-12-18 19:26:04: Pod/liveness-7b94f5649c-9ldq9: Unhealthy 14x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-18 19:26:04: Pod/liveness-7b94f5649c-9ldq9: BackOff 7x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-9ldq9_triagem-lab(cb5b26e5-55fb-4e20-937e-1417d22a91c2)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-18 19:22:58
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-18 19:22:58, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-18 19:26:04 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 19:22:59 |  |
| Initialized | True |  | 2026-12-18 19:22:58 |  |
| Ready | False | ContainersNotReady | 2026-12-18 19:26:04 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 19:26:04 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-18 19:22:58 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 19:22:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 19:22:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 19:22:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 19:22:54 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-9ldq9 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-z6gpn | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-7jvkz | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-c6drn | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-18 19:22:44 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-18 19:22:54 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-18 19:22:58 | Pod/liveness-7b94f5649c-9ldq9 | pod created |
| 2026-12-18 19:22:58 | Pod/liveness-7b94f5649c-9ldq9 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-9ldq9 to triagem-worker |
| 2026-12-18 19:22:58 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-9ldq9 |
| 2026-12-18 19:22:59 | Pod/liveness-7b94f5649c-9ldq9 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-18 19:23:04 | Pod/liveness-7b94f5649c-9ldq9 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.701s (4.701s including waiting). Image size: 21832241 bytes. |
| 2026-12-18 19:24:24 | Pod/liveness-7b94f5649c-9ldq9 | [Normal] Created: Container created (6x, first at 2026-12-18 19:23:04) |
| 2026-12-18 19:24:24 | Pod/liveness-7b94f5649c-9ldq9 | [Normal] Started: Container started (6x, first at 2026-12-18 19:23:04) |
| 2026-12-18 19:24:24 | Pod/liveness-7b94f5649c-9ldq9 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-18 19:23:14) |
| 2026-12-18 19:24:34 | Pod/liveness-7b94f5649c-9ldq9 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-18 19:23:14) |
| 2026-12-18 19:25:55 | container/web | previous run started |
| 2026-12-18 19:26:04 | container/web | previous run ended: Completed, exit 0, end 2026-12-18 19:26:04 |
| 2026-12-18 19:26:04 | Pod/liveness-7b94f5649c-9ldq9 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, first at 2026-12-18 19:23:09) |
| 2026-12-18 19:26:04 | Pod/liveness-7b94f5649c-9ldq9 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-9ldq9_triagem-lab(cb5b26e5-55fb-4e20-937e-1417d22a91c2) (7x, first at 2026-12-18 19:23:44) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-18T22:25:55.041190662Z 2026/12/18 22:25:55 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-18T22:25:55.041206120Z 2026/12/18 22:25:55 [notice] 1#1: start worker processes
2026-12-18T22:25:55.041257077Z 2026/12/18 22:25:55 [notice] 1#1: start worker process 37
2026-12-18T22:25:55.041312618Z 2026/12/18 22:25:55 [notice] 1#1: start worker process 38
2026-12-18T22:25:55.041357200Z 2026/12/18 22:25:55 [notice] 1#1: start worker process 39
2026-12-18T22:25:55.041460239Z 2026/12/18 22:25:55 [notice] 1#1: start worker process 40
2026-12-18T22:25:59.223272591Z 2026/12/18 22:25:59 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-18T22:26:04.221590406Z 2026/12/18 22:26:04 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-18T22:26:04.221610780Z 10.244.3.1 - - [18/Dec/2026:22:26:04 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-18T22:26:04.231737312Z 2026/12/18 22:26:04 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-18T22:26:04.231859393Z 2026/12/18 22:26:04 [notice] 40#40: gracefully shutting down
2026-12-18T22:26:04.233315903Z 2026/12/18 22:26:04 [notice] 37#37: gracefully shutting down
2026-12-18T22:26:04.233346319Z 2026/12/18 22:26:04 [notice] 37#37: exiting
2026-12-18T22:26:04.233349528Z 2026/12/18 22:26:04 [notice] 40#40: exiting
2026-12-18T22:26:04.233351111Z 2026/12/18 22:26:04 [notice] 38#38: gracefully shutting down
2026-12-18T22:26:04.233352694Z 2026/12/18 22:26:04 [notice] 40#40: exit
2026-12-18T22:26:04.233354069Z 2026/12/18 22:26:04 [notice] 38#38: exiting
2026-12-18T22:26:04.233364902Z 2026/12/18 22:26:04 [notice] 38#38: exit
2026-12-18T22:26:04.233557065Z 2026/12/18 22:26:04 [notice] 39#39: gracefully shutting down
2026-12-18T22:26:04.233672104Z 2026/12/18 22:26:04 [notice] 39#39: exiting
2026-12-18T22:26:04.233779352Z 2026/12/18 22:26:04 [notice] 39#39: exit
2026-12-18T22:26:04.234845329Z 2026/12/18 22:26:04 [notice] 37#37: exit
2026-12-18T22:26:04.249891672Z 2026/12/18 22:26:04 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-18T22:26:04.249928171Z 2026/12/18 22:26:04 [notice] 1#1: worker process 40 exited with code 0
2026-12-18T22:26:04.249936879Z 2026/12/18 22:26:04 [notice] 1#1: signal 29 (SIGIO) received
2026-12-18T22:26:04.253525927Z 2026/12/18 22:26:04 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-18T22:26:04.253564343Z 2026/12/18 22:26:04 [notice] 1#1: worker process 37 exited with code 0
2026-12-18T22:26:04.253572884Z 2026/12/18 22:26:04 [notice] 1#1: worker process 38 exited with code 0
2026-12-18T22:26:04.253574551Z 2026/12/18 22:26:04 [notice] 1#1: worker process 39 exited with code 0
2026-12-18T22:26:04.253812129Z 2026/12/18 22:26:04 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
