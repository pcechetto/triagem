# Evidence: pod triagem-lab/liveness-7b94f5649c-lqs8q

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:41:20
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/liveness-7b94f5649c-lqs8q`, resolved as Pod triagem-lab/liveness-7b94f5649c-lqs8q
  - Pod triagem-lab/liveness-7b94f5649c-lqs8q exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `web` Completed, exit 0, end 2027-01-01 22:40:14
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 12x on Pod/liveness-7b94f5649c-lqs8q, last at 2027-01-01 22:40:14; BackOff 4x on Pod/liveness-7b94f5649c-lqs8q, last at 2027-01-01 22:40:15
- Log of `web`: 45 line(s) collected, 2 recognized as error lines
- Log of the previous run of `web`: 45 line(s) collected, 2 recognized as error lines

### Key facts

- container web in waiting: CrashLoopBackOff
- 2027-01-01 22:40:15: condition Ready=False (ContainersNotReady)
- 2027-01-01 22:40:15: condition ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:40:14: Pod/liveness-7b94f5649c-lqs8q: Unhealthy 12x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2027-01-01 22:40:15: Pod/liveness-7b94f5649c-lqs8q: BackOff 4x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-lqs8q_triagem-lab(94dac54f-7847-4025-a8cd-68e4fc533baa)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-lqs8q, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-lqs8q`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-lqs8q -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2027-01-01 22:38:38
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2027-01-01 22:38:38, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2027-01-01 22:40:14 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:38 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:40:15 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:40:15 | containers with unready status: [web] |
| PodScheduled | True |  | 2027-01-01 22:38:38 |  |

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
| triagem-lab/liveness-7b94f5649c-lqs8q | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-8cz5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-bvtsv | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-5cc5m | Running | 0/1 | 4 | Completed | 16 Mi |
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
| 2027-01-01 22:38:38 | Pod/liveness-7b94f5649c-lqs8q | pod created |
| 2027-01-01 22:38:38 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-lqs8q to triagem-worker |
| 2027-01-01 22:38:38 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-lqs8q |
| 2027-01-01 22:38:39 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2027-01-01 22:38:43 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.23s (4.23s including waiting). Image size: 21832241 bytes. |
| 2027-01-01 22:40:04 | container/web | previous run started |
| 2027-01-01 22:40:04 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Created: Container created (6x, first at 2027-01-01 22:38:43) |
| 2027-01-01 22:40:04 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Started: Container started (6x, first at 2027-01-01 22:38:43) |
| 2027-01-01 22:40:04 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, first at 2027-01-01 22:38:54) |
| 2027-01-01 22:40:14 | container/web | previous run ended: Completed, exit 0, end 2027-01-01 22:40:14 |
| 2027-01-01 22:40:14 | Pod/liveness-7b94f5649c-lqs8q | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, first at 2027-01-01 22:38:49) |
| 2027-01-01 22:40:14 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2027-01-01 22:38:54) |
| 2027-01-01 22:40:15 | Pod/liveness-7b94f5649c-lqs8q | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-lqs8q_triagem-lab(94dac54f-7847-4025-a8cd-68e4fc533baa) (4x, first at 2027-01-01 22:39:24) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4692 bytes).

### web, previous run (previous)

45 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4692 bytes).

````
2027-01-02T01:40:04.407266859Z 2027/01/02 01:40:04 [notice] 1#1: start worker processes
2027-01-02T01:40:04.407267317Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 37
2027-01-02T01:40:04.407267776Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 38
2027-01-02T01:40:04.407268234Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 39
2027-01-02T01:40:04.407268693Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 40
2027-01-02T01:40:09.279596181Z 2027/01/02 01:40:09 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2027-01-02T01:40:14.279885386Z 2027/01/02 01:40:14 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2027-01-02T01:40:14.279885428Z 10.244.3.1 - - [02/Jan/2027:01:40:14 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2027-01-02T01:40:14.289875765Z 2027/01/02 01:40:14 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2027-01-02T01:40:14.291499073Z 2027/01/02 01:40:14 [notice] 37#37: gracefully shutting down
2027-01-02T01:40:14.291521367Z 2027/01/02 01:40:14 [notice] 37#37: exiting
2027-01-02T01:40:14.291523284Z 2027/01/02 01:40:14 [notice] 38#38: gracefully shutting down
2027-01-02T01:40:14.291524951Z 2027/01/02 01:40:14 [notice] 38#38: exiting
2027-01-02T01:40:14.291526576Z 2027/01/02 01:40:14 [notice] 38#38: exit
2027-01-02T01:40:14.291769854Z 2027/01/02 01:40:14 [notice] 37#37: exit
2027-01-02T01:40:14.291959375Z 2027/01/02 01:40:14 [notice] 39#39: gracefully shutting down
2027-01-02T01:40:14.291963417Z 2027/01/02 01:40:14 [notice] 39#39: exiting
2027-01-02T01:40:14.291977377Z 2027/01/02 01:40:14 [notice] 39#39: exit
2027-01-02T01:40:14.292632576Z 2027/01/02 01:40:14 [notice] 40#40: gracefully shutting down
2027-01-02T01:40:14.292681957Z 2027/01/02 01:40:14 [notice] 40#40: exiting
2027-01-02T01:40:14.292796095Z 2027/01/02 01:40:14 [notice] 40#40: exit
2027-01-02T01:40:14.305125613Z 2027/01/02 01:40:14 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2027-01-02T01:40:14.305137114Z 2027/01/02 01:40:14 [notice] 1#1: worker process 37 exited with code 0
2027-01-02T01:40:14.305138281Z 2027/01/02 01:40:14 [notice] 1#1: worker process 40 exited with code 0
2027-01-02T01:40:14.305143073Z 2027/01/02 01:40:14 [notice] 1#1: signal 29 (SIGIO) received
2027-01-02T01:40:14.305144156Z 2027/01/02 01:40:14 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2027-01-02T01:40:14.307141299Z 2027/01/02 01:40:14 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2027-01-02T01:40:14.307147591Z 2027/01/02 01:40:14 [notice] 1#1: worker process 38 exited with code 0
2027-01-02T01:40:14.307148925Z 2027/01/02 01:40:14 [notice] 1#1: worker process 39 exited with code 0
2027-01-02T01:40:14.307197888Z 2027/01/02 01:40:14 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
