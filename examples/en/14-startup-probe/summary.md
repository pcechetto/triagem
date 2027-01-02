# Evidence: pod triagem-lab/startup-ccfb9f6d9-8cz5m

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:41:46
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/startup-ccfb9f6d9-8cz5m`, resolved as Pod triagem-lab/startup-ccfb9f6d9-8cz5m
  - Pod triagem-lab/startup-ccfb9f6d9-8cz5m exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2027-01-01 22:40:45
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 18x on Pod/startup-ccfb9f6d9-8cz5m, last at 2027-01-01 22:40:45; BackOff 6x on Pod/startup-ccfb9f6d9-8cz5m, last at 2027-01-01 22:40:46
- Log of `web`: 42 line(s) collected, 0 recognized as error lines
- Log of the previous run of `web`: 42 line(s) collected, 0 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2027-01-01 22:38:39: condition Ready=False (ContainersNotReady)
- 2027-01-01 22:38:39: condition ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:40:45: Pod/startup-ccfb9f6d9-8cz5m: Unhealthy 18x; last message: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2027-01-01 22:40:46: Pod/startup-ccfb9f6d9-8cz5m: BackOff 6x; last message: Back-off restarting failed container web in pod startup-ccfb9f6d9-8cz5m_triagem-lab(193a2b93-d20e-4d32-a0a1-d114dc2d1d35)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-8cz5m, container web

The kubelet restarts container web because its startup probe fails (Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused) before the app is up: the probe (httpGet http :8080/healthz) gives it 9 s to start (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), so the app likely needs more time, or the probe's port or path is wrong; its last termination (Completed, code 0) is the kubelet stopping it, not the app failing on its own.

Evidence:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-8cz5m`
- see how far the app got before the kubelet stopped it: `kubectl -n triagem-lab logs startup-ccfb9f6d9-8cz5m -c web --previous`
- check that the probe's port and path exist in the app, and that failureThreshold × periodSeconds covers its real start time; liveness and readiness probes only run after the startup probe succeeds

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2027-01-01 22:38:39
- Owner: Deployment/startup (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/startup-ccfb9f6d9 (revision 1, created at 2027-01-01 22:38:39, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2027-01-01 22:40:45 | cpu=10m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (initial delay 0s, period 3s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:39 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:38:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:38:39 | containers with unready status: [web] |
| PodScheduled | True |  | 2027-01-01 22:38:39 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 260m | 6.5% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-lqs8q | Running | 1/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-bvtsv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-5cc5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-8cz5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-4k4ts | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fhbnv | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fm882 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-j66jn | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-twmr8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-x7np4 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-zttfq | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-6nx9p | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-bpm4q | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-4b8rk | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9v48h | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f465l | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gsbmb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-h4k75 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lfgc7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lwlns | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rbhcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rk6wc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rpqc4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rzfdg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-sl2w4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-wbb8t | Running | 1/1 | 0 | - | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2027-01-01 22:38:39 | Pod/startup-ccfb9f6d9-8cz5m | pod created |
| 2027-01-01 22:38:39 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-8cz5m to triagem-worker |
| 2027-01-01 22:38:39 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2027-01-01 22:38:39 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-8cz5m |
| 2027-01-01 22:38:48 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.041s (9.066s including waiting). Image size: 21832241 bytes. |
| 2027-01-01 22:40:37 | container/web | previous run started |
| 2027-01-01 22:40:37 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Created: Container created (6x, first at 2027-01-01 22:38:48) |
| 2027-01-01 22:40:37 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Started: Container started (6x, first at 2027-01-01 22:38:48) |
| 2027-01-01 22:40:37 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2027-01-01 22:38:57) |
| 2027-01-01 22:40:45 | container/web | previous run ended: Completed, exit 0, end 2027-01-01 22:40:45 |
| 2027-01-01 22:40:45 | Pod/startup-ccfb9f6d9-8cz5m | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, first at 2027-01-01 22:38:51) |
| 2027-01-01 22:40:45 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Killing: Container web failed startup probe, will be restarted (6x, first at 2027-01-01 22:38:57) |
| 2027-01-01 22:40:46 | Pod/startup-ccfb9f6d9-8cz5m | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-8cz5m_triagem-lab(193a2b93-d20e-4d32-a0a1-d114dc2d1d35) (6x, first at 2027-01-01 22:39:15) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (3992 bytes).

### web, previous run (previous)

42 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (3992 bytes).

````
2027-01-02T01:40:37.888741817Z 2027/01/02 01:40:37 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2027-01-02T01:40:37.888742400Z 2027/01/02 01:40:37 [notice] 1#1: OS: Linux 6.8.0-117-generic
2027-01-02T01:40:37.888743317Z 2027/01/02 01:40:37 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2027-01-02T01:40:37.888743776Z 2027/01/02 01:40:37 [notice] 1#1: start worker processes
2027-01-02T01:40:37.888744276Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 37
2027-01-02T01:40:37.888744734Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 38
2027-01-02T01:40:37.888745192Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 39
2027-01-02T01:40:37.888747901Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 40
2027-01-02T01:40:45.698676593Z 2027/01/02 01:40:45 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2027-01-02T01:40:45.700151847Z 2027/01/02 01:40:45 [notice] 37#37: gracefully shutting down
2027-01-02T01:40:45.700182141Z 2027/01/02 01:40:45 [notice] 37#37: exiting
2027-01-02T01:40:45.700184933Z 2027/01/02 01:40:45 [notice] 40#40: gracefully shutting down
2027-01-02T01:40:45.700187141Z 2027/01/02 01:40:45 [notice] 40#40: exiting
2027-01-02T01:40:45.700189475Z 2027/01/02 01:40:45 [notice] 37#37: exit
2027-01-02T01:40:45.700190891Z 2027/01/02 01:40:45 [notice] 40#40: exit
2027-01-02T01:40:45.700192475Z 2027/01/02 01:40:45 [notice] 38#38: gracefully shutting down
2027-01-02T01:40:45.700194308Z 2027/01/02 01:40:45 [notice] 38#38: exiting
2027-01-02T01:40:45.700195933Z 2027/01/02 01:40:45 [notice] 38#38: exit
2027-01-02T01:40:45.700845430Z 2027/01/02 01:40:45 [notice] 39#39: gracefully shutting down
2027-01-02T01:40:45.700924393Z 2027/01/02 01:40:45 [notice] 39#39: exiting
2027-01-02T01:40:45.701049442Z 2027/01/02 01:40:45 [notice] 39#39: exit
2027-01-02T01:40:45.713450675Z 2027/01/02 01:40:45 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2027-01-02T01:40:45.713486011Z 2027/01/02 01:40:45 [notice] 1#1: worker process 40 exited with code 0
2027-01-02T01:40:45.713993749Z 2027/01/02 01:40:45 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2027-01-02T01:40:45.714008375Z 2027/01/02 01:40:45 [notice] 1#1: worker process 37 exited with code 0
2027-01-02T01:40:45.714059503Z 2027/01/02 01:40:45 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2027-01-02T01:40:45.718380842Z 2027/01/02 01:40:45 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2027-01-02T01:40:45.718417386Z 2027/01/02 01:40:45 [notice] 1#1: worker process 38 exited with code 0
2027-01-02T01:40:45.718572395Z 2027/01/02 01:40:45 [notice] 1#1: worker process 39 exited with code 0
2027-01-02T01:40:45.718588854Z 2027/01/02 01:40:45 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
