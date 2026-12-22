# Evidence: pod triagem-lab/liveness-7b94f5649c-77lsj

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:56:45
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `triagem-lab/liveness-7b94f5649c-77lsj`, resolved as Pod triagem-lab/liveness-7b94f5649c-77lsj
  - Pod triagem-lab/liveness-7b94f5649c-77lsj exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-77lsj, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/13/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/13/count`: `34`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `17`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-77lsj`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-77lsj -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 00:54:42: condition Ready=False (ContainersNotReady)
- 2026-12-22 00:54:42: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:49:51: Pod/liveness-7b94f5649c-77lsj: BackOff 36x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-77lsj_triagem-lab(5c00fe23-6fdc-4eb7-9a21-cebf5ad9f9c8)
- 2026-12-22 00:54:32: Pod/liveness-7b94f5649c-77lsj: Unhealthy 34x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 00:18:52
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-22 00:18:52, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 17 | Completed, exit 0, end 2026-12-22 00:54:42 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:54:42 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:54:42 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:54:31 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:54:31 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:54:31 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:54:31 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 800 Mi | 13.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-77lsj | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-cqnct | Running | 0/1 | 12 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-wksrj | Running | 0/1 | 12 | Completed | 16 Mi |
| kube-system/kindnet-2hhn6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-7djhz | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7bcb4c4c96-7h2hg | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-sq459 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 00:18:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/liveness-7b94f5649c-77lsj | pod created |
| 2026-12-22 00:18:52 | Pod/liveness-7b94f5649c-77lsj | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-77lsj to triagem-worker |
| 2026-12-22 00:18:52 | Pod/liveness-7b94f5649c-77lsj | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 00:18:52 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-77lsj |
| 2026-12-22 00:19:20 | Pod/liveness-7b94f5649c-77lsj | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.415s (27.913s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 00:21:27 | Pod/liveness-7b94f5649c-77lsj | [Normal] Started: Container started (6x, first at 2026-12-22 00:19:20) |
| 2026-12-22 00:21:37 | Pod/liveness-7b94f5649c-77lsj | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-22 00:19:32) |
| 2026-12-22 00:49:51 | Pod/liveness-7b94f5649c-77lsj | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-77lsj_triagem-lab(5c00fe23-6fdc-4eb7-9a21-cebf5ad9f9c8) (36x, first at 2026-12-22 00:20:02) |
| 2026-12-22 00:53:18 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:02) |
| 2026-12-22 00:54:21 | Pod/liveness-7b94f5649c-77lsj | [Normal] Created: Container created (17x, first at 2026-12-22 00:19:20) |
| 2026-12-22 00:54:21 | Pod/liveness-7b94f5649c-77lsj | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (16x, first at 2026-12-22 00:19:32) |
| 2026-12-22 00:54:21 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:36) |
| 2026-12-22 00:54:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady (3x, first at 2026-12-22 00:18:51) |
| 2026-12-22 00:54:32 | container/web | previous run started |
| 2026-12-22 00:54:32 | Pod/liveness-7b94f5649c-77lsj | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (34x, first at 2026-12-22 00:19:27) |
| 2026-12-22 00:54:42 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 00:54:42 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-22T03:54:32.517503229Z 2026/12/22 03:54:32 [notice] 1#1: start worker processes
2026-12-22T03:54:32.517505937Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 37
2026-12-22T03:54:32.517506562Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 38
2026-12-22T03:54:32.517507062Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 39
2026-12-22T03:54:32.517507562Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 40
2026-12-22T03:54:37.441319289Z 2026/12/22 03:54:37 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T03:54:42.441407778Z 2026/12/22 03:54:42 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T03:54:42.441511445Z 10.244.2.1 - - [22/Dec/2026:03:54:42 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-22T03:54:42.450854137Z 2026/12/22 03:54:42 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T03:54:42.450940596Z 2026/12/22 03:54:42 [notice] 38#38: gracefully shutting down
2026-12-22T03:54:42.450944513Z 2026/12/22 03:54:42 [notice] 38#38: exiting
2026-12-22T03:54:42.451995312Z 2026/12/22 03:54:42 [notice] 37#37: gracefully shutting down
2026-12-22T03:54:42.452012687Z 2026/12/22 03:54:42 [notice] 37#37: exiting
2026-12-22T03:54:42.452013812Z 2026/12/22 03:54:42 [notice] 38#38: exit
2026-12-22T03:54:42.452015271Z 2026/12/22 03:54:42 [notice] 37#37: exit
2026-12-22T03:54:42.452016396Z 2026/12/22 03:54:42 [notice] 39#39: gracefully shutting down
2026-12-22T03:54:42.452020979Z 2026/12/22 03:54:42 [notice] 39#39: exiting
2026-12-22T03:54:42.452022521Z 2026/12/22 03:54:42 [notice] 40#40: gracefully shutting down
2026-12-22T03:54:42.452023479Z 2026/12/22 03:54:42 [notice] 40#40: exiting
2026-12-22T03:54:42.452024604Z 2026/12/22 03:54:42 [notice] 39#39: exit
2026-12-22T03:54:42.452026646Z 2026/12/22 03:54:42 [notice] 40#40: exit
2026-12-22T03:54:42.465301449Z 2026/12/22 03:54:42 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T03:54:42.465346783Z 2026/12/22 03:54:42 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T03:54:42.470474195Z 2026/12/22 03:54:42 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-22T03:54:42.470543820Z 2026/12/22 03:54:42 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T03:54:42.470555695Z 2026/12/22 03:54:42 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-22T03:54:42.474283139Z 2026/12/22 03:54:42 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T03:54:42.474322056Z 2026/12/22 03:54:42 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T03:54:42.474337347Z 2026/12/22 03:54:42 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T03:54:42.474565057Z 2026/12/22 03:54:42 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
