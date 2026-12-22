# Evidence: pod triagem-lab/liveness-7b94f5649c-6sjsx

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 18:19:43
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.0
- Target received: `triagem-lab/liveness-7b94f5649c-6sjsx`, resolved as Pod triagem-lab/liveness-7b94f5649c-6sjsx
  - Pod triagem-lab/liveness-7b94f5649c-6sjsx exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-6sjsx, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-6sjsx`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-6sjsx -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-22 18:19:09: condition Ready=False (ContainersNotReady)
- 2026-12-22 18:19:09: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 18:19:09: Pod/liveness-7b94f5649c-6sjsx: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-22 18:19:09: Pod/liveness-7b94f5649c-6sjsx: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-6sjsx_triagem-lab(3f43bce7-3da5-44c3-ad7c-f540ae257d0f)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 18:16:54
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-22 18:16:54, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-22 18:19:09 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 18:16:54 |  |
| Initialized | True |  | 2026-12-22 18:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 18:19:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 18:19:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 18:16:54 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 18:16:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 18:16:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 18:16:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 18:16:50 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 192 Mi | 3.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-6sjsx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-rwxg9 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-g6jwl | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-47xrh | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-hz4xg | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 18:16:40 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 18:16:50 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 18:16:54 | Pod/liveness-7b94f5649c-6sjsx | pod created |
| 2026-12-22 18:16:54 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-6sjsx to triagem-worker |
| 2026-12-22 18:16:54 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 18:16:54 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-6sjsx |
| 2026-12-22 18:16:59 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.306s (4.306s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 18:18:58 | container/web | previous run started |
| 2026-12-22 18:18:58 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Created: Container created (6x, first at 2026-12-22 18:16:59) |
| 2026-12-22 18:18:58 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Started: Container started (6x, first at 2026-12-22 18:16:59) |
| 2026-12-22 18:18:58 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 18:17:09) |
| 2026-12-22 18:19:09 | container/web | previous run ended: Completed, exit 0, end 2026-12-22 18:19:09 |
| 2026-12-22 18:19:09 | Pod/liveness-7b94f5649c-6sjsx | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2026-12-22 18:17:04) |
| 2026-12-22 18:19:09 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-22 18:17:09) |
| 2026-12-22 18:19:09 | Pod/liveness-7b94f5649c-6sjsx | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-6sjsx_triagem-lab(3f43bce7-3da5-44c3-ad7c-f540ae257d0f) (6x, first at 2026-12-22 18:17:39) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-22T21:18:58.583202473Z 2026/12/22 21:18:58 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T21:18:58.583203014Z 2026/12/22 21:18:58 [notice] 1#1: start worker processes
2026-12-22T21:18:58.583203514Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 37
2026-12-22T21:18:58.583204056Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 38
2026-12-22T21:18:58.583204514Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 39
2026-12-22T21:18:58.583205055Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 40
2026-12-22T21:19:04.659173075Z 2026/12/22 21:19:04 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T21:19:09.658626724Z 2026/12/22 21:19:09 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T21:19:09.658660301Z 10.244.2.1 - - [22/Dec/2026:21:19:09 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-22T21:19:09.667919682Z 2026/12/22 21:19:09 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T21:19:09.669043740Z 2026/12/22 21:19:09 [notice] 37#37: gracefully shutting down
2026-12-22T21:19:09.669064278Z 2026/12/22 21:19:09 [notice] 38#38: gracefully shutting down
2026-12-22T21:19:09.669067444Z 2026/12/22 21:19:09 [notice] 37#37: exiting
2026-12-22T21:19:09.669069569Z 2026/12/22 21:19:09 [notice] 39#39: gracefully shutting down
2026-12-22T21:19:09.669071110Z 2026/12/22 21:19:09 [notice] 38#38: exiting
2026-12-22T21:19:09.669072569Z 2026/12/22 21:19:09 [notice] 39#39: exiting
2026-12-22T21:19:09.669074152Z 2026/12/22 21:19:09 [notice] 39#39: exit
2026-12-22T21:19:09.669075901Z 2026/12/22 21:19:09 [notice] 38#38: exit
2026-12-22T21:19:09.669077484Z 2026/12/22 21:19:09 [notice] 37#37: exit
2026-12-22T21:19:09.670318981Z 2026/12/22 21:19:09 [notice] 40#40: gracefully shutting down
2026-12-22T21:19:09.670341894Z 2026/12/22 21:19:09 [notice] 40#40: exiting
2026-12-22T21:19:09.670343894Z 2026/12/22 21:19:09 [notice] 40#40: exit
2026-12-22T21:19:09.680348397Z 2026/12/22 21:19:09 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T21:19:09.680391181Z 2026/12/22 21:19:09 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T21:19:09.680395139Z 2026/12/22 21:19:09 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T21:19:09.682099890Z 2026/12/22 21:19:09 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-22T21:19:09.682124469Z 2026/12/22 21:19:09 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T21:19:09.682210038Z 2026/12/22 21:19:09 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T21:19:09.682228285Z 2026/12/22 21:19:09 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T21:19:09.682482450Z 2026/12/22 21:19:09 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
