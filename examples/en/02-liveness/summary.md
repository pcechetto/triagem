# Evidence: pod triagem-lab/liveness-7b94f5649c-rqpkc

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:10
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `triagem-lab/liveness-7b94f5649c-rqpkc`, resolved as Pod triagem-lab/liveness-7b94f5649c-rqpkc
  - Pod triagem-lab/liveness-7b94f5649c-rqpkc exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 7
- Last termination: `web` Completed, exit 0, end 2026-12-26 23:30:12
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 10x on Pod/liveness-7b94f5649c-rqpkc, last at 2026-12-26 23:29:37; Unhealthy 16x on Pod/liveness-7b94f5649c-rqpkc, last at 2026-12-26 23:30:12
- Log of `web`: 44 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 44 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 23:30:13: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:30:13: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:30:12: Pod/liveness-7b94f5649c-rqpkc: Unhealthy 16x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 23:29:37: Pod/liveness-7b94f5649c-rqpkc: BackOff 10x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-rqpkc_triagem-lab(78a921c6-65ab-4e3d-a0b2-b7d88b46d9b0)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-rqpkc, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/12/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/12/count`: `16`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `7`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-rqpkc`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-rqpkc -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 23:23:22
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-26 23:23:22, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 7 | Completed, exit 0, end 2026-12-26 23:30:12 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:30:13 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:30:13 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 23:23:22 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 320m | 8.0% | 0 | 0.0% |
| memory | 5.8 Gi | 314 Mi | 5.3% | 896 Mi | 15.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 28 | 25.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 6 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-ntdtc | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:23:22 | Pod/liveness-7b94f5649c-rqpkc | pod created |
| 2026-12-26 23:23:22 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-rqpkc to triagem-worker |
| 2026-12-26 23:23:22 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-rqpkc |
| 2026-12-26 23:23:23 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 23:23:27 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.577s (4.577s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 23:25:27 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Created: Container created (6x, first at 2026-12-26 23:23:27) |
| 2026-12-26 23:25:27 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Started: Container started (6x, first at 2026-12-26 23:23:27) |
| 2026-12-26 23:25:37 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-26 23:23:37) |
| 2026-12-26 23:29:37 | Pod/liveness-7b94f5649c-rqpkc | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-rqpkc_triagem-lab(78a921c6-65ab-4e3d-a0b2-b7d88b46d9b0) (10x, first at 2026-12-26 23:23:57) |
| 2026-12-26 23:30:01 | container/web | previous run started |
| 2026-12-26 23:30:01 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, first at 2026-12-26 23:23:37) |
| 2026-12-26 23:30:12 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 23:30:12 |
| 2026-12-26 23:30:12 | Pod/liveness-7b94f5649c-rqpkc | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, first at 2026-12-26 23:23:32) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4590 bytes).

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-27T02:30:01.225565668Z 2026/12/27 02:30:01 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-27T02:30:01.225567251Z 2026/12/27 02:30:01 [notice] 1#1: start worker processes
2026-12-27T02:30:01.225649912Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 37
2026-12-27T02:30:01.225692992Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 38
2026-12-27T02:30:01.225770403Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 39
2026-12-27T02:30:01.226031010Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 40
2026-12-27T02:30:07.934994967Z 2026/12/27 02:30:07 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-27T02:30:12.937485900Z 2026/12/27 02:30:12 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-27T02:30:12.937485900Z 10.244.2.1 - - [27/Dec/2026:02:30:12 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-27T02:30:12.946854899Z 2026/12/27 02:30:12 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-27T02:30:12.946907270Z 2026/12/27 02:30:12 [notice] 37#37: gracefully shutting down
2026-12-27T02:30:12.946909604Z 2026/12/27 02:30:12 [notice] 38#38: gracefully shutting down
2026-12-27T02:30:12.948253716Z 2026/12/27 02:30:12 [notice] 38#38: exiting
2026-12-27T02:30:12.948277381Z 2026/12/27 02:30:12 [notice] 40#40: gracefully shutting down
2026-12-27T02:30:12.948279006Z 2026/12/27 02:30:12 [notice] 37#37: exiting
2026-12-27T02:30:12.948280256Z 2026/12/27 02:30:12 [notice] 40#40: exiting
2026-12-27T02:30:12.948281214Z 2026/12/27 02:30:12 [notice] 38#38: exit
2026-12-27T02:30:12.948282381Z 2026/12/27 02:30:12 [notice] 40#40: exit
2026-12-27T02:30:12.948283797Z 2026/12/27 02:30:12 [notice] 37#37: exit
2026-12-27T02:30:12.948284714Z 2026/12/27 02:30:12 [notice] 39#39: gracefully shutting down
2026-12-27T02:30:12.948285631Z 2026/12/27 02:30:12 [notice] 39#39: exiting
2026-12-27T02:30:12.948286547Z 2026/12/27 02:30:12 [notice] 39#39: exit
2026-12-27T02:30:12.958162844Z 2026/12/27 02:30:12 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-27T02:30:12.958202633Z 2026/12/27 02:30:12 [notice] 1#1: worker process 37 exited with code 0
2026-12-27T02:30:12.958211424Z 2026/12/27 02:30:12 [notice] 1#1: worker process 38 exited with code 0
2026-12-27T02:30:12.958305667Z 2026/12/27 02:30:12 [notice] 1#1: signal 29 (SIGIO) received
2026-12-27T02:30:12.959914636Z 2026/12/27 02:30:12 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-27T02:30:12.959931385Z 2026/12/27 02:30:12 [notice] 1#1: worker process 40 exited with code 0
2026-12-27T02:30:12.960030961Z 2026/12/27 02:30:12 [notice] 1#1: worker process 39 exited with code 0
2026-12-27T02:30:12.960182283Z 2026/12/27 02:30:12 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
