# Evidence: pod triagem-lab/liveness-7b94f5649c-8n95c

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 07:47:41
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.0
- Target received: `triagem-lab/liveness-7b94f5649c-8n95c`, resolved as Pod triagem-lab/liveness-7b94f5649c-8n95c
  - Pod triagem-lab/liveness-7b94f5649c-8n95c exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2026-12-25 07:47:13
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 12x on Pod/liveness-7b94f5649c-8n95c, last at 2026-12-25 07:47:13; BackOff 6x on Pod/liveness-7b94f5649c-8n95c, last at 2026-12-25 07:47:14
- Log of `web`: 44 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 44 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-25 07:47:14: condition Ready=False (ContainersNotReady)
- 2026-12-25 07:47:14: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:47:13: Pod/liveness-7b94f5649c-8n95c: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-25 07:47:14: Pod/liveness-7b94f5649c-8n95c: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-8n95c_triagem-lab(b53a1ee0-3f5f-4739-9249-0461f4d3d3af)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-8n95c, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-8n95c`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-8n95c -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-25 07:44:47
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-25 07:44:47, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-25 07:47:13 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | True |  | 2026-12-25 07:44:47 |  |
| Ready | False | ContainersNotReady | 2026-12-25 07:47:14 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:47:14 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-25 07:44:47 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:43 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-8n95c | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-wv5mt | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-czfkn | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-6kqdj | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-gjnf5 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-mlsr9 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-m7kjn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 07:44:33 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 07:44:43 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 07:44:47 | Pod/liveness-7b94f5649c-8n95c | pod created |
| 2026-12-25 07:44:47 | Pod/liveness-7b94f5649c-8n95c | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-8n95c to triagem-worker |
| 2026-12-25 07:44:47 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-8n95c |
| 2026-12-25 07:44:48 | Pod/liveness-7b94f5649c-8n95c | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-25 07:44:53 | Pod/liveness-7b94f5649c-8n95c | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.462s (5.462s including waiting). Image size: 21832241 bytes. |
| 2026-12-25 07:47:01 | container/web | previous run started |
| 2026-12-25 07:47:01 | Pod/liveness-7b94f5649c-8n95c | [Normal] Created: Container created (6x, first at 2026-12-25 07:44:53) |
| 2026-12-25 07:47:01 | Pod/liveness-7b94f5649c-8n95c | [Normal] Started: Container started (6x, first at 2026-12-25 07:44:53) |
| 2026-12-25 07:47:01 | Pod/liveness-7b94f5649c-8n95c | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-25 07:45:03) |
| 2026-12-25 07:47:13 | container/web | previous run ended: Completed, exit 0, end 2026-12-25 07:47:13 |
| 2026-12-25 07:47:13 | Pod/liveness-7b94f5649c-8n95c | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-25 07:44:58) |
| 2026-12-25 07:47:13 | Pod/liveness-7b94f5649c-8n95c | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-25 07:45:03) |
| 2026-12-25 07:47:14 | Pod/liveness-7b94f5649c-8n95c | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-8n95c_triagem-lab(b53a1ee0-3f5f-4739-9249-0461f4d3d3af) (6x, first at 2026-12-25 07:45:33) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-25T10:47:01.875226334Z 2026/12/25 10:47:01 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-25T10:47:01.875226834Z 2026/12/25 10:47:01 [notice] 1#1: start worker processes
2026-12-25T10:47:01.875227334Z 2026/12/25 10:47:01 [notice] 1#1: start worker process 37
2026-12-25T10:47:01.875227792Z 2026/12/25 10:47:01 [notice] 1#1: start worker process 38
2026-12-25T10:47:01.875228250Z 2026/12/25 10:47:01 [notice] 1#1: start worker process 39
2026-12-25T10:47:01.875228834Z 2026/12/25 10:47:01 [notice] 1#1: start worker process 40
2026-12-25T10:47:08.265897755Z 2026/12/25 10:47:08 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-25T10:47:13.265430717Z 2026/12/25 10:47:13 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-25T10:47:13.265583843Z 10.244.3.1 - - [25/Dec/2026:10:47:13 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-25T10:47:13.277779463Z 2026/12/25 10:47:13 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-25T10:47:13.277801422Z 2026/12/25 10:47:13 [notice] 37#37: gracefully shutting down
2026-12-25T10:47:13.277804130Z 2026/12/25 10:47:13 [notice] 37#37: exiting
2026-12-25T10:47:13.277806172Z 2026/12/25 10:47:13 [notice] 37#37: exit
2026-12-25T10:47:13.277807714Z 2026/12/25 10:47:13 [notice] 38#38: gracefully shutting down
2026-12-25T10:47:13.277809047Z 2026/12/25 10:47:13 [notice] 38#38: exiting
2026-12-25T10:47:13.277810464Z 2026/12/25 10:47:13 [notice] 38#38: exit
2026-12-25T10:47:13.277895923Z 2026/12/25 10:47:13 [notice] 40#40: gracefully shutting down
2026-12-25T10:47:13.277903673Z 2026/12/25 10:47:13 [notice] 40#40: exiting
2026-12-25T10:47:13.278187009Z 2026/12/25 10:47:13 [notice] 40#40: exit
2026-12-25T10:47:13.278440178Z 2026/12/25 10:47:13 [notice] 39#39: gracefully shutting down
2026-12-25T10:47:13.278574346Z 2026/12/25 10:47:13 [notice] 39#39: exiting
2026-12-25T10:47:13.278676555Z 2026/12/25 10:47:13 [notice] 39#39: exit
2026-12-25T10:47:13.290979177Z 2026/12/25 10:47:13 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-25T10:47:13.291006094Z 2026/12/25 10:47:13 [notice] 1#1: worker process 37 exited with code 0
2026-12-25T10:47:13.291113095Z 2026/12/25 10:47:13 [notice] 1#1: worker process 38 exited with code 0
2026-12-25T10:47:13.291119720Z 2026/12/25 10:47:13 [notice] 1#1: worker process 40 exited with code 0
2026-12-25T10:47:13.291122886Z 2026/12/25 10:47:13 [notice] 1#1: signal 29 (SIGIO) received
2026-12-25T10:47:13.294765922Z 2026/12/25 10:47:13 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-25T10:47:13.294783756Z 2026/12/25 10:47:13 [notice] 1#1: worker process 39 exited with code 0
2026-12-25T10:47:13.294977383Z 2026/12/25 10:47:13 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
