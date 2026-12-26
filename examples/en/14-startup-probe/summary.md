# Evidence: pod triagem-lab/startup-ccfb9f6d9-j2vtg

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:09
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/startup-ccfb9f6d9-j2vtg`, resolved as Pod triagem-lab/startup-ccfb9f6d9-j2vtg
  - Pod triagem-lab/startup-ccfb9f6d9-j2vtg exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `web` Completed, exit 0, end 2026-12-26 16:07:01
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/startup-ccfb9f6d9-j2vtg, last at 2026-12-26 16:05:29; Unhealthy 19x on Pod/startup-ccfb9f6d9-j2vtg, last at 2026-12-26 16:06:55
- Log of `web`: 43 line(s) collected, 0 recognized as error lines
- Log of the previous run of `web`: 43 line(s) collected, 0 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-26 16:03:31: condition Ready=False (ContainersNotReady)
- 2026-12-26 16:03:31: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:06:55: Pod/startup-ccfb9f6d9-j2vtg: Unhealthy 19x; last message: Startup probe failed: Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused
- 2026-12-26 16:05:29: Pod/startup-ccfb9f6d9-j2vtg: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-j2vtg_triagem-lab(4b812cd3-aba6-4198-9327-b439f40583b1)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-j2vtg, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-j2vtg`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-j2vtg -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 16:03:31
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-26 16:03:31, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-26 16:07:01 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 16:03:31 |  |
| Initialized | True |  | 2026-12-26 16:03:31 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:03:31 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:03:31 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 16:03:31 |  |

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
| 2026-12-26 16:03:31 | Pod/startup-ccfb9f6d9-j2vtg | pod created |
| 2026-12-26 16:03:31 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-j2vtg to triagem-worker |
| 2026-12-26 16:03:31 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 16:03:31 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-j2vtg |
| 2026-12-26 16:03:41 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.094s (9.445s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 16:05:21 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Created: Container created (6x, first at 2026-12-26 16:03:41) |
| 2026-12-26 16:05:21 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Started: Container started (6x, first at 2026-12-26 16:03:41) |
| 2026-12-26 16:05:21 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 16:03:49) |
| 2026-12-26 16:05:28 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-26 16:03:49) |
| 2026-12-26 16:05:29 | Pod/startup-ccfb9f6d9-j2vtg | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-j2vtg_triagem-lab(4b812cd3-aba6-4198-9327-b439f40583b1) (6x, first at 2026-12-26 16:04:07) |
| 2026-12-26 16:06:53 | container/web | previous run started |
| 2026-12-26 16:06:55 | Pod/startup-ccfb9f6d9-j2vtg | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused (19x, first at 2026-12-26 16:03:43) |
| 2026-12-26 16:07:01 | container/web | previous run ended: Completed, exit 0, end 2026-12-26 16:07:01 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4094 bytes).

### web, previous run (previous)

43 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4094 bytes).

````
2026-12-26T19:06:53.551834573Z 2026/12/26 19:06:53 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T19:06:53.551835240Z 2026/12/26 19:06:53 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T19:06:53.551851032Z 2026/12/26 19:06:53 [notice] 1#1: start worker processes
2026-12-26T19:06:53.551886198Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 37
2026-12-26T19:06:53.552006572Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 38
2026-12-26T19:06:53.552007739Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 39
2026-12-26T19:06:53.552008447Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 40
2026-12-26T19:07:01.687789575Z 2026/12/26 19:07:01 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T19:07:01.687943615Z 2026/12/26 19:07:01 [notice] 38#38: gracefully shutting down
2026-12-26T19:07:01.687955240Z 2026/12/26 19:07:01 [notice] 38#38: exiting
2026-12-26T19:07:01.687958115Z 2026/12/26 19:07:01 [notice] 39#39: gracefully shutting down
2026-12-26T19:07:01.687960656Z 2026/12/26 19:07:01 [notice] 37#37: gracefully shutting down
2026-12-26T19:07:01.687964198Z 2026/12/26 19:07:01 [notice] 39#39: exiting
2026-12-26T19:07:01.687967240Z 2026/12/26 19:07:01 [notice] 37#37: exiting
2026-12-26T19:07:01.689110563Z 2026/12/26 19:07:01 [notice] 37#37: exit
2026-12-26T19:07:01.689124938Z 2026/12/26 19:07:01 [notice] 38#38: exit
2026-12-26T19:07:01.689127480Z 2026/12/26 19:07:01 [notice] 39#39: exit
2026-12-26T19:07:01.689131355Z 2026/12/26 19:07:01 [notice] 40#40: gracefully shutting down
2026-12-26T19:07:01.689134854Z 2026/12/26 19:07:01 [notice] 40#40: exiting
2026-12-26T19:07:01.689138188Z 2026/12/26 19:07:01 [notice] 40#40: exit
2026-12-26T19:07:01.701199082Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T19:07:01.701287373Z 2026/12/26 19:07:01 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T19:07:01.701504746Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T19:07:01.701572662Z 2026/12/26 19:07:01 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T19:07:01.701586412Z 2026/12/26 19:07:01 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T19:07:01.701653995Z 2026/12/26 19:07:01 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T19:07:01.701666828Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T19:07:01.703894933Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T19:07:01.703906392Z 2026/12/26 19:07:01 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T19:07:01.704088223Z 2026/12/26 19:07:01 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
