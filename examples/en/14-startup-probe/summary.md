# Evidence: pod triagem-lab/startup-ccfb9f6d9-4c6hw

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 13:31:46
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.0
- Target received: `triagem-lab/startup-ccfb9f6d9-4c6hw`, resolved as Pod triagem-lab/startup-ccfb9f6d9-4c6hw
  - Pod triagem-lab/startup-ccfb9f6d9-4c6hw exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-4c6hw, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.1.5:8080/healthz": dial tcp 10.244.1.5:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.1.5:8080/healthz": dial tcp 10.244.1.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-4c6hw`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-4c6hw -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-24 13:28:55: condition Ready=False (ContainersNotReady)
- 2026-12-24 13:28:55: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 13:30:49: Pod/startup-ccfb9f6d9-4c6hw: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.1.5:8080/healthz": dial tcp 10.244.1.5:8080: connect: connection refused
- 2026-12-24 13:30:50: Pod/startup-ccfb9f6d9-4c6hw: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-4c6hw_triagem-lab(fe5193a1-c8ef-417c-af0c-e4a81e8c4ab0)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 13:28:55
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2026-12-24 13:28:55, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-24 13:30:49 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 13:28:55 |  |
| Initialized | True |  | 2026-12-24 13:28:55 |  |
| Ready | False | ContainersNotReady | 2026-12-24 13:28:55 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 13:28:55 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 13:28:55 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 13:28:38 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 13:28:38 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 13:28:38 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 13:28:49 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-c55j7 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-4c6hw | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p2hxg | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-qxx2f | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-cjv2t | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-znx68 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5p929 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 13:28:39 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 13:28:49 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 13:28:55 | Pod/startup-ccfb9f6d9-4c6hw | pod created |
| 2026-12-24 13:28:55 | Pod/startup-ccfb9f6d9-4c6hw | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-4c6hw to triagem-worker2 |
| 2026-12-24 13:28:55 | Pod/startup-ccfb9f6d9-4c6hw | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 13:28:55 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-4c6hw |
| 2026-12-24 13:29:06 | Pod/startup-ccfb9f6d9-4c6hw | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 993ms (10.556s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 13:30:43 | container/web | previous run started |
| 2026-12-24 13:30:43 | Pod/startup-ccfb9f6d9-4c6hw | [Normal] Created: Container created (6x, first at 2026-12-24 13:29:06) |
| 2026-12-24 13:30:43 | Pod/startup-ccfb9f6d9-4c6hw | [Normal] Started: Container started (6x, first at 2026-12-24 13:29:06) |
| 2026-12-24 13:30:43 | Pod/startup-ccfb9f6d9-4c6hw | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 13:29:13) |
| 2026-12-24 13:30:49 | container/web | previous run ended: Completed, exit 0, end 2026-12-24 13:30:49 |
| 2026-12-24 13:30:49 | Pod/startup-ccfb9f6d9-4c6hw | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.5:8080/healthz": dial tcp 10.244.1.5:8080: connect: connection refused (18x, first at 2026-12-24 13:29:07) |
| 2026-12-24 13:30:49 | Pod/startup-ccfb9f6d9-4c6hw | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2026-12-24 13:29:13) |
| 2026-12-24 13:30:50 | Pod/startup-ccfb9f6d9-4c6hw | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-4c6hw_triagem-lab(fe5193a1-c8ef-417c-af0c-e4a81e8c4ab0) (6x, first at 2026-12-24 13:29:31) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3798 bytes).

### web, previous run (previous)

40 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-24T16:30:43.324999214Z 2026/12/24 16:30:43 [notice] 1#1: nginx/1.27.5
2026-12-24T16:30:43.325000339Z 2026/12/24 16:30:43 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T16:30:43.325000922Z 2026/12/24 16:30:43 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T16:30:43.325001631Z 2026/12/24 16:30:43 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T16:30:43.325017756Z 2026/12/24 16:30:43 [notice] 1#1: start worker processes
2026-12-24T16:30:43.325062630Z 2026/12/24 16:30:43 [notice] 1#1: start worker process 37
2026-12-24T16:30:43.325109589Z 2026/12/24 16:30:43 [notice] 1#1: start worker process 38
2026-12-24T16:30:43.325181547Z 2026/12/24 16:30:43 [notice] 1#1: start worker process 39
2026-12-24T16:30:43.325279047Z 2026/12/24 16:30:43 [notice] 1#1: start worker process 40
2026-12-24T16:30:49.835820433Z 2026/12/24 16:30:49 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T16:30:49.835865849Z 2026/12/24 16:30:49 [notice] 37#37: gracefully shutting down
2026-12-24T16:30:49.835867599Z 2026/12/24 16:30:49 [notice] 40#40: gracefully shutting down
2026-12-24T16:30:49.835869849Z 2026/12/24 16:30:49 [notice] 37#37: exiting
2026-12-24T16:30:49.835870724Z 2026/12/24 16:30:49 [notice] 38#38: gracefully shutting down
2026-12-24T16:30:49.835872266Z 2026/12/24 16:30:49 [notice] 38#38: exiting
2026-12-24T16:30:49.835873391Z 2026/12/24 16:30:49 [notice] 40#40: exiting
2026-12-24T16:30:49.835874433Z 2026/12/24 16:30:49 [notice] 38#38: exit
2026-12-24T16:30:49.835875391Z 2026/12/24 16:30:49 [notice] 37#37: exit
2026-12-24T16:30:49.835876183Z 2026/12/24 16:30:49 [notice] 40#40: exit
2026-12-24T16:30:49.835877224Z 2026/12/24 16:30:49 [notice] 39#39: gracefully shutting down
2026-12-24T16:30:49.835878266Z 2026/12/24 16:30:49 [notice] 39#39: exiting
2026-12-24T16:30:49.835879058Z 2026/12/24 16:30:49 [notice] 39#39: exit
2026-12-24T16:30:49.846314163Z 2026/12/24 16:30:49 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T16:30:49.846337246Z 2026/12/24 16:30:49 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T16:30:49.846345829Z 2026/12/24 16:30:49 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T16:30:49.846349579Z 2026/12/24 16:30:49 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T16:30:49.846401621Z 2026/12/24 16:30:49 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T16:30:49.849187782Z 2026/12/24 16:30:49 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-24T16:30:49.849203115Z 2026/12/24 16:30:49 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T16:30:49.849335365Z 2026/12/24 16:30:49 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
