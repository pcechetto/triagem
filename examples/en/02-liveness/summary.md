# Evidence: pod triagem-lab/liveness-7b94f5649c-kl7c4

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 23:07:33
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.0
- Target received: `triagem-lab/liveness-7b94f5649c-kl7c4`, resolved as Pod triagem-lab/liveness-7b94f5649c-kl7c4
  - Pod triagem-lab/liveness-7b94f5649c-kl7c4 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-kl7c4, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-kl7c4`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-kl7c4 -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 23:06:17: condition Ready=False (ContainersNotReady)
- 2026-12-22 23:06:17: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:06:16: Pod/liveness-7b94f5649c-kl7c4: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-22 23:07:22: Pod/liveness-7b94f5649c-kl7c4: BackOff 5x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-kl7c4_triagem-lab(4992dcbf-6e84-4219-9a68-b5261606b08d)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 23:04:36
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-22 23:04:36, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-22 23:06:16 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 23:04:36 |  |
| Initialized | True |  | 2026-12-22 23:04:36 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:06:17 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:06:17 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 23:04:36 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:31 | kubelet is posting ready status |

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
| triagem-lab/exitszero-6765dbb7cb-rk69n | Running | 1/1 | 5 | Completed | 16 Mi |
| triagem-lab/liveness-7b94f5649c-kl7c4 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-nzg2q | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-gv9vj | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-p6d9s | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 23:04:19 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-22 23:04:21 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 23:04:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 23:04:36 | Pod/liveness-7b94f5649c-kl7c4 | pod created |
| 2026-12-22 23:04:36 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-kl7c4 to triagem-worker |
| 2026-12-22 23:04:36 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 23:04:36 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-kl7c4 |
| 2026-12-22 23:04:44 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.149s (7.538s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 23:06:06 | container/web | previous run started |
| 2026-12-22 23:06:06 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Created: Container created (6x, first at 2026-12-22 23:04:44) |
| 2026-12-22 23:06:06 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Started: Container started (6x, first at 2026-12-22 23:04:44) |
| 2026-12-22 23:06:06 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 23:04:56) |
| 2026-12-22 23:06:16 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 23:06:16 |
| 2026-12-22 23:06:16 | Pod/liveness-7b94f5649c-kl7c4 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-22 23:04:51) |
| 2026-12-22 23:06:16 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-22 23:04:56) |
| 2026-12-22 23:07:22 | Pod/liveness-7b94f5649c-kl7c4 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-kl7c4_triagem-lab(4992dcbf-6e84-4219-9a68-b5261606b08d) (5x, first at 2026-12-22 23:05:26) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-23T02:06:06.780996273Z 2026/12/23 02:06:06 [notice] 1#1: start worker processes
2026-12-23T02:06:06.781012350Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 37
2026-12-23T02:06:06.781013892Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 38
2026-12-23T02:06:06.781014808Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 39
2026-12-23T02:06:06.781015683Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 40
2026-12-23T02:06:11.692998366Z 2026/12/23 02:06:11 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-23T02:06:16.693101800Z 2026/12/23 02:06:16 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-23T02:06:16.693253172Z 10.244.3.1 - - [23/Dec/2026:02:06:16 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-23T02:06:16.704039093Z 2026/12/23 02:06:16 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-23T02:06:16.704091203Z 2026/12/23 02:06:16 [notice] 38#38: gracefully shutting down
2026-12-23T02:06:16.704097993Z 2026/12/23 02:06:16 [notice] 38#38: exiting
2026-12-23T02:06:16.704116029Z 2026/12/23 02:06:16 [notice] 40#40: gracefully shutting down
2026-12-23T02:06:16.704118737Z 2026/12/23 02:06:16 [notice] 37#37: gracefully shutting down
2026-12-23T02:06:16.704121569Z 2026/12/23 02:06:16 [notice] 40#40: exiting
2026-12-23T02:06:16.704124443Z 2026/12/23 02:06:16 [notice] 37#37: exiting
2026-12-23T02:06:16.704127484Z 2026/12/23 02:06:16 [notice] 40#40: exit
2026-12-23T02:06:16.704130067Z 2026/12/23 02:06:16 [notice] 38#38: exit
2026-12-23T02:06:16.704132608Z 2026/12/23 02:06:16 [notice] 37#37: exit
2026-12-23T02:06:16.704135482Z 2026/12/23 02:06:16 [notice] 39#39: gracefully shutting down
2026-12-23T02:06:16.704138231Z 2026/12/23 02:06:16 [notice] 39#39: exiting
2026-12-23T02:06:16.704140814Z 2026/12/23 02:06:16 [notice] 39#39: exit
2026-12-23T02:06:16.713487656Z 2026/12/23 02:06:16 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-23T02:06:16.713524896Z 2026/12/23 02:06:16 [notice] 1#1: worker process 40 exited with code 0
2026-12-23T02:06:16.714246934Z 2026/12/23 02:06:16 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-23T02:06:16.714260388Z 2026/12/23 02:06:16 [notice] 1#1: worker process 38 exited with code 0
2026-12-23T02:06:16.714271385Z 2026/12/23 02:06:16 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-23T02:06:16.716222855Z 2026/12/23 02:06:16 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-23T02:06:16.716234851Z 2026/12/23 02:06:16 [notice] 1#1: worker process 39 exited with code 0
2026-12-23T02:06:16.716281421Z 2026/12/23 02:06:16 [notice] 1#1: worker process 37 exited with code 0
2026-12-23T02:06:16.716458119Z 2026/12/23 02:06:16 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
