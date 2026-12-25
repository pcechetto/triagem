# Evidence: pod triagem-lab/startup-ccfb9f6d9-xnldk

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 09:38:36
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.1
- Target received: `triagem-lab/startup-ccfb9f6d9-xnldk`, resolved as Pod triagem-lab/startup-ccfb9f6d9-xnldk
  - Pod triagem-lab/startup-ccfb9f6d9-xnldk exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `web` Completed, exit 0, end 2026-12-25 09:37:30
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 18x on Pod/startup-ccfb9f6d9-xnldk, last at 2026-12-25 09:36:00; BackOff 7x on Pod/startup-ccfb9f6d9-xnldk, last at 2026-12-25 09:37:08
- Log of `web`: 42 line(s) collected, 0 recognized as error lines
- Log of the previous run of `web`: 42 line(s) collected, 0 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-25 09:33:50: condition Ready=False (ContainersNotReady)
- 2026-12-25 09:33:50: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:36:00: Pod/startup-ccfb9f6d9-xnldk: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-25 09:37:08: Pod/startup-ccfb9f6d9-xnldk: BackOff 7x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-xnldk_triagem-lab(490fff2e-2d48-4c08-9b4e-997779360674)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-xnldk, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-xnldk`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-xnldk -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-25 09:33:50
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-25 09:33:50, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-25 09:37:30 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 09:33:51 |  |
| Initialized | True |  | 2026-12-25 09:33:50 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:33:50 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:33:50 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-25 09:33:50 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:46 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5s8m5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xnldk | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5mvgs | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-vpgw6 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-2mqbf | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-klwkl | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-nf28b | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 09:33:36 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 09:33:46 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 09:33:50 | Pod/startup-ccfb9f6d9-xnldk | pod created |
| 2026-12-25 09:33:50 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-xnldk to triagem-worker2 |
| 2026-12-25 09:33:50 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-xnldk |
| 2026-12-25 09:33:51 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-25 09:34:01 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 983ms (9.868s including waiting). Image size: 21832241 bytes. |
| 2026-12-25 09:35:52 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Created: Container created (6x, first at 2026-12-25 09:34:01) |
| 2026-12-25 09:35:52 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-25 09:34:09) |
| 2026-12-25 09:35:53 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Started: Container started (6x, first at 2026-12-25 09:34:01) |
| 2026-12-25 09:36:00 | Pod/startup-ccfb9f6d9-xnldk | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, first at 2026-12-25 09:34:03) |
| 2026-12-25 09:36:00 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-25 09:34:09) |
| 2026-12-25 09:37:08 | Pod/startup-ccfb9f6d9-xnldk | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-xnldk_triagem-lab(490fff2e-2d48-4c08-9b4e-997779360674) (7x, first at 2026-12-25 09:34:27) |
| 2026-12-25 09:37:22 | container/web | previous run started |
| 2026-12-25 09:37:30 | container/web | previous run ended: Completed, exit 0, end 2026-12-25 09:37:30 |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3992 bytes).

### web, previous run (previous)

42 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-25T12:37:22.031664024Z 2026/12/25 12:37:22 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-25T12:37:22.031664566Z 2026/12/25 12:37:22 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-25T12:37:22.031666149Z 2026/12/25 12:37:22 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-25T12:37:22.031690441Z 2026/12/25 12:37:22 [notice] 1#1: start worker processes
2026-12-25T12:37:22.031868023Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 38
2026-12-25T12:37:22.031869356Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 39
2026-12-25T12:37:22.031869939Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 40
2026-12-25T12:37:22.031870523Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 41
2026-12-25T12:37:30.075233328Z 2026/12/25 12:37:30 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-25T12:37:30.075282661Z 2026/12/25 12:37:30 [notice] 38#38: gracefully shutting down
2026-12-25T12:37:30.075284577Z 2026/12/25 12:37:30 [notice] 40#40: gracefully shutting down
2026-12-25T12:37:30.075285911Z 2026/12/25 12:37:30 [notice] 41#41: gracefully shutting down
2026-12-25T12:37:30.075288077Z 2026/12/25 12:37:30 [notice] 38#38: exiting
2026-12-25T12:37:30.075289036Z 2026/12/25 12:37:30 [notice] 40#40: exiting
2026-12-25T12:37:30.075289952Z 2026/12/25 12:37:30 [notice] 41#41: exiting
2026-12-25T12:37:30.075290827Z 2026/12/25 12:37:30 [notice] 40#40: exit
2026-12-25T12:37:30.075291911Z 2026/12/25 12:37:30 [notice] 38#38: exit
2026-12-25T12:37:30.075292786Z 2026/12/25 12:37:30 [notice] 41#41: exit
2026-12-25T12:37:30.075293661Z 2026/12/25 12:37:30 [notice] 39#39: gracefully shutting down
2026-12-25T12:37:30.075294577Z 2026/12/25 12:37:30 [notice] 39#39: exiting
2026-12-25T12:37:30.075295494Z 2026/12/25 12:37:30 [notice] 39#39: exit
2026-12-25T12:37:30.087159905Z 2026/12/25 12:37:30 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-25T12:37:30.087215447Z 2026/12/25 12:37:30 [notice] 1#1: worker process 38 exited with code 0
2026-12-25T12:37:30.089814469Z 2026/12/25 12:37:30 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-25T12:37:30.089835510Z 2026/12/25 12:37:30 [notice] 1#1: worker process 40 exited with code 0
2026-12-25T12:37:30.089842635Z 2026/12/25 12:37:30 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-25T12:37:30.093277276Z 2026/12/25 12:37:30 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-25T12:37:30.093293943Z 2026/12/25 12:37:30 [notice] 1#1: worker process 39 exited with code 0
2026-12-25T12:37:30.093317401Z 2026/12/25 12:37:30 [notice] 1#1: worker process 41 exited with code 0
2026-12-25T12:37:30.093320234Z 2026/12/25 12:37:30 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
