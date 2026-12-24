# Evidence: pod triagem-lab/liveness-7b94f5649c-g7jxt

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-23 23:10:59
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.12.0
- Target received: `triagem-lab/liveness-7b94f5649c-g7jxt`, resolved as Pod triagem-lab/liveness-7b94f5649c-g7jxt
  - Pod triagem-lab/liveness-7b94f5649c-g7jxt exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-g7jxt, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-g7jxt`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-g7jxt -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-23 23:09:44: condition Ready=False (ContainersNotReady)
- 2026-12-23 23:09:44: condition ContainersReady=False (ContainersNotReady)
- 2026-12-23 23:09:44: Pod/liveness-7b94f5649c-g7jxt: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-23 23:10:52: Pod/liveness-7b94f5649c-g7jxt: BackOff 5x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-g7jxt_triagem-lab(279e518d-4626-46e4-98e7-4f24cd8d5da4)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-23 23:08:08
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-23 23:08:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-23 23:09:44 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 23:08:09 |  |
| Initialized | True |  | 2026-12-23 23:08:08 |  |
| Ready | False | ContainersNotReady | 2026-12-23 23:09:44 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 23:09:44 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-23 23:08:08 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 23:07:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 23:07:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 23:07:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 23:08:03 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-g7jxt | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-qkzpm | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7g7hf | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-mzthv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-zkd8k | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-23 23:07:53 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-23 23:08:03 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-23 23:08:08 | Pod/liveness-7b94f5649c-g7jxt | pod created |
| 2026-12-23 23:08:08 | Pod/liveness-7b94f5649c-g7jxt | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-g7jxt to triagem-worker2 |
| 2026-12-23 23:08:08 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-g7jxt |
| 2026-12-23 23:08:09 | Pod/liveness-7b94f5649c-g7jxt | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-23 23:08:13 | Pod/liveness-7b94f5649c-g7jxt | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.595s (4.595s including waiting). Image size: 21832241 bytes. |
| 2026-12-23 23:09:34 | container/web | previous run started |
| 2026-12-23 23:09:34 | Pod/liveness-7b94f5649c-g7jxt | [Normal] Created: Container created (6x, first at 2026-12-23 23:08:13) |
| 2026-12-23 23:09:34 | Pod/liveness-7b94f5649c-g7jxt | [Normal] Started: Container started (6x, first at 2026-12-23 23:08:13) |
| 2026-12-23 23:09:34 | Pod/liveness-7b94f5649c-g7jxt | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-23 23:08:24) |
| 2026-12-23 23:09:44 | container/web | previous run ended: Completed, exit 0, end 2026-12-23 23:09:44 |
| 2026-12-23 23:09:44 | Pod/liveness-7b94f5649c-g7jxt | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-23 23:08:19) |
| 2026-12-23 23:09:44 | Pod/liveness-7b94f5649c-g7jxt | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-23 23:08:24) |
| 2026-12-23 23:10:52 | Pod/liveness-7b94f5649c-g7jxt | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-g7jxt_triagem-lab(279e518d-4626-46e4-98e7-4f24cd8d5da4) (5x, first at 2026-12-23 23:08:54) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-24T02:09:34.189920730Z 2026/12/24 02:09:34 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T02:09:34.189947188Z 2026/12/24 02:09:34 [notice] 1#1: start worker processes
2026-12-24T02:09:34.190076229Z 2026/12/24 02:09:34 [notice] 1#1: start worker process 37
2026-12-24T02:09:34.190077438Z 2026/12/24 02:09:34 [notice] 1#1: start worker process 38
2026-12-24T02:09:34.190077979Z 2026/12/24 02:09:34 [notice] 1#1: start worker process 39
2026-12-24T02:09:34.190336687Z 2026/12/24 02:09:34 [notice] 1#1: start worker process 40
2026-12-24T02:09:39.069593515Z 2026/12/24 02:09:39 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T02:09:44.068996761Z 2026/12/24 02:09:44 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T02:09:44.069084344Z 10.244.3.1 - - [24/Dec/2026:02:09:44 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T02:09:44.087206165Z 2026/12/24 02:09:44 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T02:09:44.087935788Z 2026/12/24 02:09:44 [notice] 37#37: gracefully shutting down
2026-12-24T02:09:44.087943996Z 2026/12/24 02:09:44 [notice] 38#38: gracefully shutting down
2026-12-24T02:09:44.087947079Z 2026/12/24 02:09:44 [notice] 37#37: exiting
2026-12-24T02:09:44.087948912Z 2026/12/24 02:09:44 [notice] 39#39: gracefully shutting down
2026-12-24T02:09:44.087950954Z 2026/12/24 02:09:44 [notice] 37#37: exit
2026-12-24T02:09:44.087954996Z 2026/12/24 02:09:44 [notice] 38#38: exiting
2026-12-24T02:09:44.087956829Z 2026/12/24 02:09:44 [notice] 39#39: exiting
2026-12-24T02:09:44.087958371Z 2026/12/24 02:09:44 [notice] 40#40: gracefully shutting down
2026-12-24T02:09:44.087960121Z 2026/12/24 02:09:44 [notice] 40#40: exiting
2026-12-24T02:09:44.087961912Z 2026/12/24 02:09:44 [notice] 38#38: exit
2026-12-24T02:09:44.087963746Z 2026/12/24 02:09:44 [notice] 39#39: exit
2026-12-24T02:09:44.087980829Z 2026/12/24 02:09:44 [notice] 40#40: exit
2026-12-24T02:09:44.101137915Z 2026/12/24 02:09:44 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T02:09:44.101172331Z 2026/12/24 02:09:44 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T02:09:44.101181665Z 2026/12/24 02:09:44 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T02:09:44.101238331Z 2026/12/24 02:09:44 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T02:09:44.104029031Z 2026/12/24 02:09:44 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T02:09:44.104040239Z 2026/12/24 02:09:44 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T02:09:44.104084823Z 2026/12/24 02:09:44 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T02:09:44.104259989Z 2026/12/24 02:09:44 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
