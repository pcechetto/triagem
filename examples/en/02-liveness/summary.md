# Evidence: pod triagem-lab/liveness-7b94f5649c-dp7tb

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 13:07:58
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0
- Target received: `triagem-lab/liveness-7b94f5649c-dp7tb`, resolved as Pod triagem-lab/liveness-7b94f5649c-dp7tb
  - Pod triagem-lab/liveness-7b94f5649c-dp7tb exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-26 13:06:44
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 12x on Pod/liveness-7b94f5649c-dp7tb, last at 2026-12-26 13:06:44; BackOff 5x on Pod/liveness-7b94f5649c-dp7tb, last at 2026-12-26 13:07:50
- Log of `web`: 46 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 46 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 13:06:44: condition Ready=False (ContainersNotReady)
- 2026-12-26 13:06:44: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 13:06:44: Pod/liveness-7b94f5649c-dp7tb: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 13:07:50: Pod/liveness-7b94f5649c-dp7tb: BackOff 5x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-dp7tb_triagem-lab(ca7c6bf0-1875-4508-854c-593d2d78ab18)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-dp7tb, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-dp7tb`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-dp7tb -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 13:05:08
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-26 13:05:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-26 13:06:44 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 13:05:09 |  |
| Initialized | True |  | 2026-12-26 13:05:08 |  |
| Ready | False | ContainersNotReady | 2026-12-26 13:06:44 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 13:06:44 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 13:05:08 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:07 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-dp7tb | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xlvd2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-jmpqr | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-96vzs | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-79sjx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-mdzkp | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 13:04:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 13:05:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 13:05:08 | Pod/liveness-7b94f5649c-dp7tb | pod created |
| 2026-12-26 13:05:08 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-dp7tb to triagem-worker2 |
| 2026-12-26 13:05:08 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-dp7tb |
| 2026-12-26 13:05:09 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 13:05:13 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.706s (4.706s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 13:06:34 | container/web | previous run started |
| 2026-12-26 13:06:34 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Created: Container created (6x, first at 2026-12-26 13:05:13) |
| 2026-12-26 13:06:34 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Started: Container started (6x, first at 2026-12-26 13:05:14) |
| 2026-12-26 13:06:34 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 13:05:24) |
| 2026-12-26 13:06:44 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 13:06:44 |
| 2026-12-26 13:06:44 | Pod/liveness-7b94f5649c-dp7tb | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-26 13:05:19) |
| 2026-12-26 13:06:44 | Pod/liveness-7b94f5649c-dp7tb | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-26 13:05:24) |
| 2026-12-26 13:07:50 | Pod/liveness-7b94f5649c-dp7tb | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-dp7tb_triagem-lab(ca7c6bf0-1875-4508-854c-593d2d78ab18) (5x, first at 2026-12-26 13:05:54) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-26T16:06:34.306427241Z 2026/12/26 16:06:34 [notice] 1#1: start worker processes
2026-12-26T16:06:34.306429533Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 37
2026-12-26T16:06:34.306430200Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 38
2026-12-26T16:06:34.306430742Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 39
2026-12-26T16:06:34.306431200Z 2026/12/26 16:06:34 [notice] 1#1: start worker process 40
2026-12-26T16:06:39.157122088Z 2026/12/26 16:06:39 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-26T16:06:44.155836935Z 2026/12/26 16:06:44 [error] 39#39: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-26T16:06:44.155847562Z 10.244.3.1 - - [26/Dec/2026:16:06:44 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-26T16:06:44.159334959Z 2026/12/26 16:06:44 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T16:06:44.159343961Z 2026/12/26 16:06:44 [notice] 37#37: gracefully shutting down
2026-12-26T16:06:44.159345044Z 2026/12/26 16:06:44 [notice] 39#39: gracefully shutting down
2026-12-26T16:06:44.159346086Z 2026/12/26 16:06:44 [notice] 37#37: exiting
2026-12-26T16:06:44.159346711Z 2026/12/26 16:06:44 [notice] 39#39: exiting
2026-12-26T16:06:44.159347378Z 2026/12/26 16:06:44 [notice] 38#38: gracefully shutting down
2026-12-26T16:06:44.159347961Z 2026/12/26 16:06:44 [notice] 38#38: exiting
2026-12-26T16:06:44.159348587Z 2026/12/26 16:06:44 [notice] 38#38: exit
2026-12-26T16:06:44.159349170Z 2026/12/26 16:06:44 [notice] 37#37: exit
2026-12-26T16:06:44.159349795Z 2026/12/26 16:06:44 [notice] 39#39: exit
2026-12-26T16:06:44.159352962Z 2026/12/26 16:06:44 [notice] 40#40: gracefully shutting down
2026-12-26T16:06:44.159390428Z 2026/12/26 16:06:44 [notice] 40#40: exiting
2026-12-26T16:06:44.159436020Z 2026/12/26 16:06:44 [notice] 40#40: exit
2026-12-26T16:06:44.172721901Z 2026/12/26 16:06:44 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T16:06:44.172728278Z 2026/12/26 16:06:44 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T16:06:44.173756802Z 2026/12/26 16:06:44 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T16:06:44.173759594Z 2026/12/26 16:06:44 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T16:06:44.173760636Z 2026/12/26 16:06:44 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T16:06:44.177782090Z 2026/12/26 16:06:44 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T16:06:44.177784841Z 2026/12/26 16:06:44 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T16:06:44.178185498Z 2026/12/26 16:06:44 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T16:06:44.178188999Z 2026/12/26 16:06:44 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
