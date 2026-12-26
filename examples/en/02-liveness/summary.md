# Evidence: pod triagem-lab/liveness-7b94f5649c-2w492

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:07:50
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/liveness-7b94f5649c-2w492`, resolved as Pod triagem-lab/liveness-7b94f5649c-2w492
  - Pod triagem-lab/liveness-7b94f5649c-2w492 exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `web` Completed, exit 0, end 2026-12-26 16:07:16
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 14x on Pod/liveness-7b94f5649c-2w492, last at 2026-12-26 16:07:16; BackOff 9x on Pod/liveness-7b94f5649c-2w492, last at 2026-12-26 16:07:16
- Log of `web`: 46 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 46 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 16:07:16: condition Ready=False (ContainersNotReady)
- 2026-12-26 16:07:16: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:07:16: Pod/liveness-7b94f5649c-2w492: Unhealthy 14x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 16:07:16: Pod/liveness-7b94f5649c-2w492: BackOff 9x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-2w492_triagem-lab(34e852d3-ef03-40f1-827a-146ac16a625a)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-2w492, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-2w492`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-2w492 -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 16:03:30
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-26 16:03:30, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-26 16:07:16 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 16:03:31 |  |
| Initialized | True |  | 2026-12-26 16:03:30 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:07:16 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:07:16 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 16:03:30 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 265m | 6.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-2w492 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-j2vtg | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-pxpbx | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2pgm5 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-kqldv | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-d8bpn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jdldt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kgr4p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-psd27 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s86r5 | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-qk9zw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-r5s7c | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-56qsh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6j5qq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6jq7f | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-c8zln | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d5nx4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dx296 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f7wvh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lkwjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pkkm8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-q9bl5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-swz58 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xp5l2 | Running | 1/1 | 0 | - | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 16:03:30 | Pod/liveness-7b94f5649c-2w492 | pod created |
| 2026-12-26 16:03:30 | Pod/liveness-7b94f5649c-2w492 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-2w492 to triagem-worker |
| 2026-12-26 16:03:30 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-2w492 |
| 2026-12-26 16:03:31 | Pod/liveness-7b94f5649c-2w492 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 16:03:35 | Pod/liveness-7b94f5649c-2w492 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.288s (4.288s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 16:05:38 | Pod/liveness-7b94f5649c-2w492 | [Normal] Created: Container created (6x, first at 2026-12-26 16:03:35) |
| 2026-12-26 16:05:38 | Pod/liveness-7b94f5649c-2w492 | [Normal] Started: Container started (6x, first at 2026-12-26 16:03:35) |
| 2026-12-26 16:05:38 | Pod/liveness-7b94f5649c-2w492 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 16:03:46) |
| 2026-12-26 16:05:46 | Pod/liveness-7b94f5649c-2w492 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-26 16:03:46) |
| 2026-12-26 16:07:08 | container/web | previous run started |
| 2026-12-26 16:07:16 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 16:07:16 |
| 2026-12-26 16:07:16 | Pod/liveness-7b94f5649c-2w492 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, first at 2026-12-26 16:03:41) |
| 2026-12-26 16:07:16 | Pod/liveness-7b94f5649c-2w492 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-2w492_triagem-lab(34e852d3-ef03-40f1-827a-146ac16a625a) (9x, first at 2026-12-26 16:04:16) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4784 bytes).

### web, previous run (previous)

46 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-26T19:07:08.569130825Z 2026/12/26 19:07:08 [notice] 1#1: start worker processes
2026-12-26T19:07:08.569473197Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 37
2026-12-26T19:07:08.569476280Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 38
2026-12-26T19:07:08.569476905Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 39
2026-12-26T19:07:08.569477405Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 40
2026-12-26T19:07:11.233840109Z 2026/12/26 19:07:11 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.4.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.4.2:80"
2026-12-26T19:07:16.235520109Z 2026/12/26 19:07:16 [error] 40#40: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.4.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.4.2:80"
2026-12-26T19:07:16.235648025Z 10.244.4.1 - - [26/Dec/2026:19:07:16 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-26T19:07:16.245044942Z 2026/12/26 19:07:16 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T19:07:16.245807727Z 2026/12/26 19:07:16 [notice] 37#37: gracefully shutting down
2026-12-26T19:07:16.245828351Z 2026/12/26 19:07:16 [notice] 37#37: exiting
2026-12-26T19:07:16.245831560Z 2026/12/26 19:07:16 [notice] 38#38: gracefully shutting down
2026-12-26T19:07:16.245833393Z 2026/12/26 19:07:16 [notice] 38#38: exiting
2026-12-26T19:07:16.245835435Z 2026/12/26 19:07:16 [notice] 37#37: exit
2026-12-26T19:07:16.245837476Z 2026/12/26 19:07:16 [notice] 38#38: exit
2026-12-26T19:07:16.245839351Z 2026/12/26 19:07:16 [notice] 39#39: gracefully shutting down
2026-12-26T19:07:16.245845268Z 2026/12/26 19:07:16 [notice] 39#39: exiting
2026-12-26T19:07:16.245847351Z 2026/12/26 19:07:16 [notice] 39#39: exit
2026-12-26T19:07:16.246797885Z 2026/12/26 19:07:16 [notice] 40#40: gracefully shutting down
2026-12-26T19:07:16.246812218Z 2026/12/26 19:07:16 [notice] 40#40: exiting
2026-12-26T19:07:16.246814051Z 2026/12/26 19:07:16 [notice] 40#40: exit
2026-12-26T19:07:16.254795731Z 2026/12/26 19:07:16 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T19:07:16.254823064Z 2026/12/26 19:07:16 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T19:07:16.254825439Z 2026/12/26 19:07:16 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T19:07:16.256902962Z 2026/12/26 19:07:16 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T19:07:16.256916795Z 2026/12/26 19:07:16 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T19:07:16.256931628Z 2026/12/26 19:07:16 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T19:07:16.258929902Z 2026/12/26 19:07:16 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T19:07:16.258939611Z 2026/12/26 19:07:16 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T19:07:16.259086484Z 2026/12/26 19:07:16 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
