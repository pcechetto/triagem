# Evidence: pod triagem-lab/liveness-7b94f5649c-ssths

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 17:47:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.17.0
- Target received: `triagem-lab/liveness-7b94f5649c-ssths`, resolved as Pod triagem-lab/liveness-7b94f5649c-ssths
  - Pod triagem-lab/liveness-7b94f5649c-ssths exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-26 17:47:31
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 12x on Pod/liveness-7b94f5649c-ssths, last at 2026-12-26 17:47:31; BackOff 6x on Pod/liveness-7b94f5649c-ssths, last at 2026-12-26 17:47:32
- Log of `web`: 47 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 47 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 17:47:32: condition Ready=False (ContainersNotReady)
- 2026-12-26 17:47:32: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:47:31: Pod/liveness-7b94f5649c-ssths: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 17:47:32: Pod/liveness-7b94f5649c-ssths: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-ssths_triagem-lab(9d3ac628-1b70-4ac8-97dd-15e8df4da18c)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-ssths, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-ssths`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-ssths -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 17:45:21
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-26 17:45:21, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-26 17:47:31 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:21 |  |
| Initialized | True |  | 2026-12-26 17:45:21 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:47:32 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:47:32 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 17:45:21 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 274 Mi | 4.6% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 26 | 23.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-ssths | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-kxtsp | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p8fr8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-9p7rh | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-52rhm | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6d25p | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6rqnl | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-77mvc | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-dmpcg | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jf4vb | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xlrhp | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-4k5vt | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5nh9p | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5qxbd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9dnf7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bcbzn | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cxts7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d6tlp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-fmlwv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftl6n | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gwrs4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-hgq4g | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-jcxs5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-s8hn7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-trd7j | Running | 1/1 | 0 | - | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 17:45:21 | Pod/liveness-7b94f5649c-ssths | pod created |
| 2026-12-26 17:45:21 | Pod/liveness-7b94f5649c-ssths | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-ssths to triagem-worker2 |
| 2026-12-26 17:45:21 | Pod/liveness-7b94f5649c-ssths | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 17:45:21 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-ssths |
| 2026-12-26 17:45:26 | Pod/liveness-7b94f5649c-ssths | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.747s (4.747s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 17:47:22 | container/web | previous run started |
| 2026-12-26 17:47:22 | Pod/liveness-7b94f5649c-ssths | [Normal] Created: Container created (6x, first at 2026-12-26 17:45:26) |
| 2026-12-26 17:47:22 | Pod/liveness-7b94f5649c-ssths | [Normal] Started: Container started (6x, first at 2026-12-26 17:45:26) |
| 2026-12-26 17:47:22 | Pod/liveness-7b94f5649c-ssths | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 17:45:36) |
| 2026-12-26 17:47:31 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 17:47:31 |
| 2026-12-26 17:47:31 | Pod/liveness-7b94f5649c-ssths | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-26 17:45:31) |
| 2026-12-26 17:47:31 | Pod/liveness-7b94f5649c-ssths | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-26 17:45:36) |
| 2026-12-26 17:47:32 | Pod/liveness-7b94f5649c-ssths | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-ssths_triagem-lab(9d3ac628-1b70-4ac8-97dd-15e8df4da18c) (6x, first at 2026-12-26 17:45:56) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4886 bytes).

### web, previous run (previous)

47 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4886 bytes).

````
2026-12-26T20:47:22.466847948Z 2026/12/26 20:47:22 [notice] 1#1: start worker process 37
2026-12-26T20:47:22.466887532Z 2026/12/26 20:47:22 [notice] 1#1: start worker process 38
2026-12-26T20:47:22.466947784Z 2026/12/26 20:47:22 [notice] 1#1: start worker process 39
2026-12-26T20:47:22.467017910Z 2026/12/26 20:47:22 [notice] 1#1: start worker process 40
2026-12-26T20:47:26.343009114Z 2026/12/26 20:47:26 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-26T20:47:31.344070977Z 2026/12/26 20:47:31 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-26T20:47:31.344090852Z 10.244.3.1 - - [26/Dec/2026:20:47:31 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-26T20:47:31.352460038Z 2026/12/26 20:47:31 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T20:47:31.352878170Z 2026/12/26 20:47:31 [notice] 37#37: gracefully shutting down
2026-12-26T20:47:31.354033523Z 2026/12/26 20:47:31 [notice] 37#37: exiting
2026-12-26T20:47:31.354041190Z 2026/12/26 20:47:31 [notice] 38#38: gracefully shutting down
2026-12-26T20:47:31.354043357Z 2026/12/26 20:47:31 [notice] 39#39: gracefully shutting down
2026-12-26T20:47:31.354044815Z 2026/12/26 20:47:31 [notice] 38#38: exiting
2026-12-26T20:47:31.354067690Z 2026/12/26 20:47:31 [notice] 40#40: gracefully shutting down
2026-12-26T20:47:31.354077524Z 2026/12/26 20:47:31 [notice] 39#39: exiting
2026-12-26T20:47:31.354079441Z 2026/12/26 20:47:31 [notice] 39#39: exit
2026-12-26T20:47:31.354241235Z 2026/12/26 20:47:31 [notice] 38#38: exit
2026-12-26T20:47:31.354277902Z 2026/12/26 20:47:31 [notice] 40#40: exiting
2026-12-26T20:47:31.354439697Z 2026/12/26 20:47:31 [notice] 37#37: exit
2026-12-26T20:47:31.354527782Z 2026/12/26 20:47:31 [notice] 40#40: exit
2026-12-26T20:47:31.371526240Z 2026/12/26 20:47:31 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T20:47:31.371538366Z 2026/12/26 20:47:31 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T20:47:31.375553976Z 2026/12/26 20:47:31 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T20:47:31.375564851Z 2026/12/26 20:47:31 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T20:47:31.375577643Z 2026/12/26 20:47:31 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T20:47:31.375582893Z 2026/12/26 20:47:31 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T20:47:31.375584102Z 2026/12/26 20:47:31 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T20:47:31.378469401Z 2026/12/26 20:47:31 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T20:47:31.378475360Z 2026/12/26 20:47:31 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T20:47:31.378576028Z 2026/12/26 20:47:31 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
