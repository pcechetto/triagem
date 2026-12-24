# Evidence: pod triagem-lab/liveness-7b94f5649c-4qkqx

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 16:29:11
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1
- Target received: `triagem-lab/liveness-7b94f5649c-4qkqx`, resolved as Pod triagem-lab/liveness-7b94f5649c-4qkqx
  - Pod triagem-lab/liveness-7b94f5649c-4qkqx exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-4qkqx, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-4qkqx`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-4qkqx -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-24 16:29:06: condition Ready=False (ContainersNotReady)
- 2026-12-24 16:29:06: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:29:06: Pod/liveness-7b94f5649c-4qkqx: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-24 16:29:06: Pod/liveness-7b94f5649c-4qkqx: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-4qkqx_triagem-lab(dd621e4c-6f3c-4509-a80a-639daacc626d)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 16:26:36
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-24 16:26:36, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-24 16:29:06 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 16:26:36 |  |
| Initialized | True |  | 2026-12-24 16:26:36 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:29:06 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:29:06 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 16:26:36 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:32 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-4qkqx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-nvnvb | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c4js2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7k82j | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-wkfgp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-fb4nv | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 16:26:22 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 16:26:32 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 16:26:36 | Pod/liveness-7b94f5649c-4qkqx | pod created |
| 2026-12-24 16:26:36 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-4qkqx to triagem-worker |
| 2026-12-24 16:26:36 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 16:26:36 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-4qkqx |
| 2026-12-24 16:26:41 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.06s (5.06s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 16:28:56 | container/web | previous run started |
| 2026-12-24 16:28:56 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Created: Container created (6x, first at 2026-12-24 16:26:41) |
| 2026-12-24 16:28:56 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Started: Container started (6x, first at 2026-12-24 16:26:41) |
| 2026-12-24 16:28:56 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 16:26:51) |
| 2026-12-24 16:29:06 | container/web | previous run ended: Completed, exit 0, end 2026-12-24 16:29:06 |
| 2026-12-24 16:29:06 | Pod/liveness-7b94f5649c-4qkqx | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-24 16:26:46) |
| 2026-12-24 16:29:06 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-24 16:26:51) |
| 2026-12-24 16:29:06 | Pod/liveness-7b94f5649c-4qkqx | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-4qkqx_triagem-lab(dd621e4c-6f3c-4509-a80a-639daacc626d) (6x, first at 2026-12-24 16:27:21) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-24T19:28:56.622740157Z 2026/12/24 19:28:56 [notice] 1#1: start worker processes
2026-12-24T19:28:56.622740907Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 37
2026-12-24T19:28:56.622741490Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 38
2026-12-24T19:28:56.622741990Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 39
2026-12-24T19:28:56.622744782Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 40
2026-12-24T19:29:01.492446554Z 2026/12/24 19:29:01 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T19:29:06.493298528Z 10.244.3.1 - - [24/Dec/2026:19:29:06 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T19:29:06.493331157Z 2026/12/24 19:29:06 [error] 39#39: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T19:29:06.506348886Z 2026/12/24 19:29:06 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T19:29:06.506379056Z 2026/12/24 19:29:06 [notice] 37#37: gracefully shutting down
2026-12-24T19:29:06.506382764Z 2026/12/24 19:29:06 [notice] 37#37: exiting
2026-12-24T19:29:06.506384681Z 2026/12/24 19:29:06 [notice] 37#37: exit
2026-12-24T19:29:06.508034535Z 2026/12/24 19:29:06 [notice] 38#38: gracefully shutting down
2026-12-24T19:29:06.508049037Z 2026/12/24 19:29:06 [notice] 38#38: exiting
2026-12-24T19:29:06.508050954Z 2026/12/24 19:29:06 [notice] 39#39: gracefully shutting down
2026-12-24T19:29:06.508052621Z 2026/12/24 19:29:06 [notice] 39#39: exiting
2026-12-24T19:29:06.508054121Z 2026/12/24 19:29:06 [notice] 39#39: exit
2026-12-24T19:29:06.509279885Z 2026/12/24 19:29:06 [notice] 40#40: gracefully shutting down
2026-12-24T19:29:06.509296637Z 2026/12/24 19:29:06 [notice] 38#38: exit
2026-12-24T19:29:06.509299637Z 2026/12/24 19:29:06 [notice] 40#40: exiting
2026-12-24T19:29:06.509414067Z 2026/12/24 19:29:06 [notice] 40#40: exit
2026-12-24T19:29:06.515460045Z 2026/12/24 19:29:06 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T19:29:06.515486923Z 2026/12/24 19:29:06 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T19:29:06.524409061Z 2026/12/24 19:29:06 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T19:29:06.524422063Z 2026/12/24 19:29:06 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T19:29:06.524424063Z 2026/12/24 19:29:06 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T19:29:06.524426647Z 2026/12/24 19:29:06 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-24T19:29:06.528312671Z 2026/12/24 19:29:06 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T19:29:06.528323298Z 2026/12/24 19:29:06 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T19:29:06.528433685Z 2026/12/24 19:29:06 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
