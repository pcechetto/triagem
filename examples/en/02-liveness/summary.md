# Evidence: pod triagem-lab/liveness-7b94f5649c-wnhlk

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-18 11:27:35
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.5.1
- Target received: `triagem-lab/liveness-7b94f5649c-wnhlk`, resolved as Pod triagem-lab/liveness-7b94f5649c-wnhlk
  - Pod triagem-lab/liveness-7b94f5649c-wnhlk exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-wnhlk, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-wnhlk`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-wnhlk -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-18 11:27:00: condition Ready=False (ContainersNotReady)
- 2026-12-18 11:27:00: condition ContainersReady=False (ContainersNotReady)
- 2026-12-18 11:27:00: Pod/liveness-7b94f5649c-wnhlk: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-18 11:27:00: Pod/liveness-7b94f5649c-wnhlk: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-wnhlk_triagem-lab(be857e89-0d06-4886-9ea9-bde2b6ca0d6c)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-18 11:24:49
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-18 11:24:49, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-18 11:27:00 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 11:24:50 |  |
| Initialized | True |  | 2026-12-18 11:24:49 |  |
| Ready | False | ContainersNotReady | 2026-12-18 11:27:00 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 11:27:00 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-18 11:24:49 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 11:24:33 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 11:24:33 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 11:24:33 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 11:24:45 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-wnhlk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-fpjbj | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-bmngm | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-6cd9z | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-18 11:24:35 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 11:24:45 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 11:24:49 | Pod/liveness-7b94f5649c-wnhlk | pod created |
| 2026-12-18 11:24:49 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-wnhlk to triagem-worker2 |
| 2026-12-18 11:24:49 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-wnhlk |
| 2026-12-18 11:24:50 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-18 11:24:54 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.559s (4.559s including waiting). Image size: 21832241 bytes. |
| 2026-12-18 11:26:51 | container/web | previous run started |
| 2026-12-18 11:26:51 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Created: Container created (6x, first at 2026-12-18 11:24:54) |
| 2026-12-18 11:26:51 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Started: Container started (6x, first at 2026-12-18 11:24:54) |
| 2026-12-18 11:26:51 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-18 11:25:05) |
| 2026-12-18 11:27:00 | container/web | previous run ended: Completed, exit 0, end 2026-12-18 11:27:00 |
| 2026-12-18 11:27:00 | Pod/liveness-7b94f5649c-wnhlk | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-18 11:25:00) |
| 2026-12-18 11:27:00 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-18 11:25:05) |
| 2026-12-18 11:27:00 | Pod/liveness-7b94f5649c-wnhlk | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-wnhlk_triagem-lab(be857e89-0d06-4886-9ea9-bde2b6ca0d6c) (6x, first at 2026-12-18 11:25:35) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-18T14:26:51.244649999Z 2026/12/18 14:26:51 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-18T14:26:51.244660708Z 2026/12/18 14:26:51 [notice] 1#1: start worker processes
2026-12-18T14:26:51.244693210Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 37
2026-12-18T14:26:51.244765464Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 38
2026-12-18T14:26:51.244832134Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 39
2026-12-18T14:26:51.244912930Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 40
2026-12-18T14:26:55.179742078Z 2026/12/18 14:26:55 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-18T14:27:00.180545638Z 2026/12/18 14:27:00 [error] 37#37: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-18T14:27:00.180545596Z 10.244.2.1 - - [18/Dec/2026:14:27:00 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-18T14:27:00.196258962Z 2026/12/18 14:27:00 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-18T14:27:00.196331632Z 2026/12/18 14:27:00 [notice] 38#38: gracefully shutting down
2026-12-18T14:27:00.196334298Z 2026/12/18 14:27:00 [notice] 37#37: gracefully shutting down
2026-12-18T14:27:00.196336173Z 2026/12/18 14:27:00 [notice] 38#38: exiting
2026-12-18T14:27:00.196337173Z 2026/12/18 14:27:00 [notice] 37#37: exiting
2026-12-18T14:27:00.196338007Z 2026/12/18 14:27:00 [notice] 40#40: gracefully shutting down
2026-12-18T14:27:00.196338965Z 2026/12/18 14:27:00 [notice] 37#37: exit
2026-12-18T14:27:00.196339882Z 2026/12/18 14:27:00 [notice] 40#40: exiting
2026-12-18T14:27:00.196340674Z 2026/12/18 14:27:00 [notice] 38#38: exit
2026-12-18T14:27:00.196341465Z 2026/12/18 14:27:00 [notice] 40#40: exit
2026-12-18T14:27:00.196939407Z 2026/12/18 14:27:00 [notice] 39#39: gracefully shutting down
2026-12-18T14:27:00.197158624Z 2026/12/18 14:27:00 [notice] 39#39: exiting
2026-12-18T14:27:00.197660229Z 2026/12/18 14:27:00 [notice] 39#39: exit
2026-12-18T14:27:00.207843905Z 2026/12/18 14:27:00 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-18T14:27:00.207872156Z 2026/12/18 14:27:00 [notice] 1#1: worker process 40 exited with code 0
2026-12-18T14:27:00.207879448Z 2026/12/18 14:27:00 [notice] 1#1: signal 29 (SIGIO) received
2026-12-18T14:27:00.213626605Z 2026/12/18 14:27:00 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-18T14:27:00.213640564Z 2026/12/18 14:27:00 [notice] 1#1: worker process 37 exited with code 0
2026-12-18T14:27:00.213642730Z 2026/12/18 14:27:00 [notice] 1#1: worker process 38 exited with code 0
2026-12-18T14:27:00.213644481Z 2026/12/18 14:27:00 [notice] 1#1: worker process 39 exited with code 0
2026-12-18T14:27:00.213646147Z 2026/12/18 14:27:00 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
