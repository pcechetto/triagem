# Evidence: pod triagem-lab/liveness-7b94f5649c-p8zpm

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-20 21:23:31
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.6.2
- Target received: `triagem-lab/liveness-7b94f5649c-p8zpm`, resolved as Pod triagem-lab/liveness-7b94f5649c-p8zpm
  - Pod triagem-lab/liveness-7b94f5649c-p8zpm exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-p8zpm, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-p8zpm`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-p8zpm -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-20 21:23:11: condition Ready=False (ContainersNotReady)
- 2026-12-20 21:23:11: condition ContainersReady=False (ContainersNotReady)
- 2026-12-20 21:23:10: Pod/liveness-7b94f5649c-p8zpm: Unhealthy 14x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-20 21:23:11: Pod/liveness-7b94f5649c-p8zpm: BackOff 8x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-p8zpm_triagem-lab(915d78c6-7c1c-40a4-85ea-fe3b9eff7bbf)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-20 21:19:10
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-20 21:19:10, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-20 21:23:10 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-20 21:19:10 |  |
| Initialized | True |  | 2026-12-20 21:19:10 |  |
| Ready | False | ContainersNotReady | 2026-12-20 21:23:11 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-20 21:23:11 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-20 21:19:10 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-20 21:18:52 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-20 21:18:52 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-20 21:18:52 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-20 21:19:05 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-p8zpm | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-bcn6m | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-n6rph | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-b4nlf | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-20 21:18:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-20 21:19:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-20 21:19:10 | Pod/liveness-7b94f5649c-p8zpm | pod created |
| 2026-12-20 21:19:10 | Pod/liveness-7b94f5649c-p8zpm | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-p8zpm to triagem-worker |
| 2026-12-20 21:19:10 | Pod/liveness-7b94f5649c-p8zpm | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-20 21:19:10 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-p8zpm |
| 2026-12-20 21:19:15 | Pod/liveness-7b94f5649c-p8zpm | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.674s (4.674s including waiting). Image size: 21832241 bytes. |
| 2026-12-20 21:21:18 | Pod/liveness-7b94f5649c-p8zpm | [Normal] Created: Container created (6x, first at 2026-12-20 21:19:15) |
| 2026-12-20 21:21:18 | Pod/liveness-7b94f5649c-p8zpm | [Normal] Started: Container started (6x, first at 2026-12-20 21:19:15) |
| 2026-12-20 21:21:18 | Pod/liveness-7b94f5649c-p8zpm | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-20 21:19:25) |
| 2026-12-20 21:21:30 | Pod/liveness-7b94f5649c-p8zpm | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-20 21:19:25) |
| 2026-12-20 21:23:00 | container/web | previous run started |
| 2026-12-20 21:23:10 | container/web | previous run ended: Completed, exit 0, end 2026-12-20 21:23:10 |
| 2026-12-20 21:23:10 | Pod/liveness-7b94f5649c-p8zpm | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, first at 2026-12-20 21:19:20) |
| 2026-12-20 21:23:11 | Pod/liveness-7b94f5649c-p8zpm | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-p8zpm_triagem-lab(915d78c6-7c1c-40a4-85ea-fe3b9eff7bbf) (8x, first at 2026-12-20 21:19:55) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-21T00:23:00.633763114Z 2026/12/21 00:23:00 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-21T00:23:00.633763656Z 2026/12/21 00:23:00 [notice] 1#1: start worker processes
2026-12-21T00:23:00.633764156Z 2026/12/21 00:23:00 [notice] 1#1: start worker process 38
2026-12-21T00:23:00.633766324Z 2026/12/21 00:23:00 [notice] 1#1: start worker process 39
2026-12-21T00:23:00.633766824Z 2026/12/21 00:23:00 [notice] 1#1: start worker process 40
2026-12-21T00:23:00.633767325Z 2026/12/21 00:23:00 [notice] 1#1: start worker process 41
2026-12-21T00:23:05.397088366Z 2026/12/21 00:23:05 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-21T00:23:10.396979902Z 2026/12/21 00:23:10 [error] 41#41: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-21T00:23:10.398264827Z 10.244.2.1 - - [21/Dec/2026:00:23:10 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-21T00:23:10.409557234Z 2026/12/21 00:23:10 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-21T00:23:10.410227542Z 2026/12/21 00:23:10 [notice] 38#38: gracefully shutting down
2026-12-21T00:23:10.410233629Z 2026/12/21 00:23:10 [notice] 41#41: gracefully shutting down
2026-12-21T00:23:10.410236255Z 2026/12/21 00:23:10 [notice] 38#38: exiting
2026-12-21T00:23:10.410237797Z 2026/12/21 00:23:10 [notice] 41#41: exiting
2026-12-21T00:23:10.410239298Z 2026/12/21 00:23:10 [notice] 41#41: exit
2026-12-21T00:23:10.410240924Z 2026/12/21 00:23:10 [notice] 38#38: exit
2026-12-21T00:23:10.410321419Z 2026/12/21 00:23:10 [notice] 39#39: gracefully shutting down
2026-12-21T00:23:10.410334508Z 2026/12/21 00:23:10 [notice] 39#39: exiting
2026-12-21T00:23:10.410471113Z 2026/12/21 00:23:10 [notice] 39#39: exit
2026-12-21T00:23:10.410590585Z 2026/12/21 00:23:10 [notice] 40#40: gracefully shutting down
2026-12-21T00:23:10.410741487Z 2026/12/21 00:23:10 [notice] 40#40: exiting
2026-12-21T00:23:10.410745031Z 2026/12/21 00:23:10 [notice] 40#40: exit
2026-12-21T00:23:10.427098935Z 2026/12/21 00:23:10 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-21T00:23:10.427125072Z 2026/12/21 00:23:10 [notice] 1#1: worker process 38 exited with code 0
2026-12-21T00:23:10.427143038Z 2026/12/21 00:23:10 [notice] 1#1: signal 29 (SIGIO) received
2026-12-21T00:23:10.431928450Z 2026/12/21 00:23:10 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-21T00:23:10.431942206Z 2026/12/21 00:23:10 [notice] 1#1: worker process 39 exited with code 0
2026-12-21T00:23:10.432052715Z 2026/12/21 00:23:10 [notice] 1#1: worker process 40 exited with code 0
2026-12-21T00:23:10.432059885Z 2026/12/21 00:23:10 [notice] 1#1: worker process 41 exited with code 0
2026-12-21T00:23:10.432231214Z 2026/12/21 00:23:10 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
