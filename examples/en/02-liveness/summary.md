# Evidence: pod triagem-lab/liveness-7b94f5649c-d9srr

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 18:19:05
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1-5-g9eb7dea
- Target received: `triagem-lab/liveness-7b94f5649c-d9srr`, resolved as Pod triagem-lab/liveness-7b94f5649c-d9srr
  - Pod triagem-lab/liveness-7b94f5649c-d9srr exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-24 18:17:44
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 12x on Pod/liveness-7b94f5649c-d9srr, last at 2026-12-24 18:17:44; BackOff 4x on Pod/liveness-7b94f5649c-d9srr, last at 2026-12-24 18:17:45
- Log of `web`: 44 line(s) collected, 2 with error, erro, fatal, panic, exception, caused by or traceback
- Log of the previous run of `web`: 44 line(s) collected, 2 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-24 18:17:45: condition Ready=False (ContainersNotReady)
- 2026-12-24 18:17:45: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:17:44: Pod/liveness-7b94f5649c-d9srr: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-24 18:17:45: Pod/liveness-7b94f5649c-d9srr: BackOff 4x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-d9srr_triagem-lab(6e12781f-3920-449d-ad15-31cbd0b2fb74)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-d9srr, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-d9srr`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-d9srr -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 18:16:09
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-24 18:16:09, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-24 18:17:44 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:09 |  |
| Initialized | True |  | 2026-12-24 18:16:09 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:17:45 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:17:45 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 18:16:09 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:09 | Pod/liveness-7b94f5649c-d9srr | pod created |
| 2026-12-24 18:16:09 | Pod/liveness-7b94f5649c-d9srr | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-d9srr to triagem-worker |
| 2026-12-24 18:16:09 | Pod/liveness-7b94f5649c-d9srr | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 18:16:09 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-d9srr |
| 2026-12-24 18:16:14 | Pod/liveness-7b94f5649c-d9srr | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.741s (4.741s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 18:17:34 | container/web | previous run started |
| 2026-12-24 18:17:34 | Pod/liveness-7b94f5649c-d9srr | [Normal] Created: Container created (6x, first at 2026-12-24 18:16:14) |
| 2026-12-24 18:17:34 | Pod/liveness-7b94f5649c-d9srr | [Normal] Started: Container started (6x, first at 2026-12-24 18:16:14) |
| 2026-12-24 18:17:34 | Pod/liveness-7b94f5649c-d9srr | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 18:16:24) |
| 2026-12-24 18:17:44 | container/web | previous run ended: Completed, exit 0, end 2026-12-24 18:17:44 |
| 2026-12-24 18:17:44 | Pod/liveness-7b94f5649c-d9srr | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-24 18:16:19) |
| 2026-12-24 18:17:44 | Pod/liveness-7b94f5649c-d9srr | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-24 18:16:24) |
| 2026-12-24 18:17:45 | Pod/liveness-7b94f5649c-d9srr | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-d9srr_triagem-lab(6e12781f-3920-449d-ad15-31cbd0b2fb74) (4x, first at 2026-12-24 18:16:54) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-24T21:17:34.924695263Z 2026/12/24 21:17:34 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T21:17:34.924696055Z 2026/12/24 21:17:34 [notice] 1#1: start worker processes
2026-12-24T21:17:34.924696596Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 37
2026-12-24T21:17:34.924714846Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 38
2026-12-24T21:17:34.924731054Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 39
2026-12-24T21:17:34.924769221Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 40
2026-12-24T21:17:39.843984017Z 2026/12/24 21:17:39 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T21:17:44.844063602Z 2026/12/24 21:17:44 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T21:17:44.844095060Z 10.244.3.1 - - [24/Dec/2026:21:17:44 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T21:17:44.858463352Z 2026/12/24 21:17:44 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T21:17:44.858517561Z 2026/12/24 21:17:44 [notice] 37#37: gracefully shutting down
2026-12-24T21:17:44.858520019Z 2026/12/24 21:17:44 [notice] 38#38: gracefully shutting down
2026-12-24T21:17:44.858521935Z 2026/12/24 21:17:44 [notice] 40#40: gracefully shutting down
2026-12-24T21:17:44.858525144Z 2026/12/24 21:17:44 [notice] 40#40: exiting
2026-12-24T21:17:44.858526894Z 2026/12/24 21:17:44 [notice] 39#39: gracefully shutting down
2026-12-24T21:17:44.858528852Z 2026/12/24 21:17:44 [notice] 39#39: exiting
2026-12-24T21:17:44.858530894Z 2026/12/24 21:17:44 [notice] 37#37: exiting
2026-12-24T21:17:44.858532394Z 2026/12/24 21:17:44 [notice] 40#40: exit
2026-12-24T21:17:44.858533852Z 2026/12/24 21:17:44 [notice] 38#38: exiting
2026-12-24T21:17:44.858535310Z 2026/12/24 21:17:44 [notice] 38#38: exit
2026-12-24T21:17:44.859857719Z 2026/12/24 21:17:44 [notice] 39#39: exit
2026-12-24T21:17:44.859900761Z 2026/12/24 21:17:44 [notice] 37#37: exit
2026-12-24T21:17:44.872588813Z 2026/12/24 21:17:44 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-24T21:17:44.872644062Z 2026/12/24 21:17:44 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T21:17:44.872717437Z 2026/12/24 21:17:44 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T21:17:44.875521713Z 2026/12/24 21:17:44 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T21:17:44.877269661Z 2026/12/24 21:17:44 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T21:17:44.877287994Z 2026/12/24 21:17:44 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T21:17:44.877290369Z 2026/12/24 21:17:44 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T21:17:44.877293161Z 2026/12/24 21:17:44 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
