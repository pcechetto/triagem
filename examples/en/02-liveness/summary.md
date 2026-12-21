# Evidence: pod triagem-lab/liveness-7b94f5649c-gwvt2

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-21 19:49:16
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.7.0
- Target received: `triagem-lab/liveness-7b94f5649c-gwvt2`, resolved as Pod triagem-lab/liveness-7b94f5649c-gwvt2
  - Pod triagem-lab/liveness-7b94f5649c-gwvt2 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-gwvt2, container web

The kubelet restarts container web because its liveness probe fails (HTTP probe failed with statuscode: 404): the probe (httpGet http :80/does-not-exist) likely does not match what the app serves, or the app does not answer in time.

Evidence:

- `evidence.json` `/events/8/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/8/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-gwvt2`
- see what the app logged before the restart: `kubectl -n triagem-lab logs liveness-7b94f5649c-gwvt2 -c web --previous`
- check that the probe's port and path exist in the app, and whether initialDelaySeconds and timeoutSeconds give it enough time

## Key facts

- container web in waiting: CrashLoopBackOff
- 2026-12-21 19:48:09: condition Ready=False (ContainersNotReady)
- 2026-12-21 19:48:09: condition ContainersReady=False (ContainersNotReady)
- 2026-12-21 19:48:09: Pod/liveness-7b94f5649c-gwvt2: Unhealthy 14x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-21 19:48:09: Pod/liveness-7b94f5649c-gwvt2: BackOff 6x; last message: Back-off restarting failed container web in pod liveness-7b94f5649c-gwvt2_triagem-lab(5ba3a638-9529-4b19-b87f-bb09b80fe61e)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-21 19:45:04
- Owner: Deployment/liveness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/liveness-7b94f5649c (revision 1, created at 2026-12-21 19:45:04, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, end 2026-12-21 19:48:09 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 19:45:04 |  |
| Initialized | True |  | 2026-12-21 19:45:04 |  |
| Ready | False | ContainersNotReady | 2026-12-21 19:48:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 19:48:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-21 19:45:04 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 19:39:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 19:39:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 19:39:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 19:40:08 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-gwvt2 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-9clz8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-n6tsp | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-hgw64 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-4k8xw | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-21 19:39:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 19:40:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 19:45:04 | Pod/liveness-7b94f5649c-gwvt2 | pod created |
| 2026-12-21 19:45:04 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-gwvt2 to triagem-worker |
| 2026-12-21 19:45:04 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-gwvt2 |
| 2026-12-21 19:46:24 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Created: Container created (6x, first at 2026-12-21 19:45:04) |
| 2026-12-21 19:46:24 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Started: Container started (6x, first at 2026-12-21 19:45:04) |
| 2026-12-21 19:46:34 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, first at 2026-12-21 19:45:14) |
| 2026-12-21 19:47:59 | container/web | previous run started |
| 2026-12-21 19:47:59 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, first at 2026-12-21 19:45:04) |
| 2026-12-21 19:48:09 | container/web | previous run ended: Completed, exit 0, end 2026-12-21 19:48:09 |
| 2026-12-21 19:48:09 | Pod/liveness-7b94f5649c-gwvt2 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, first at 2026-12-21 19:45:09) |
| 2026-12-21 19:48:09 | Pod/liveness-7b94f5649c-gwvt2 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-gwvt2_triagem-lab(5ba3a638-9529-4b19-b87f-bb09b80fe61e) (6x, first at 2026-12-21 19:45:44) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/web.log` (4980 bytes).

### web, previous run (previous)

48 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4980 bytes).

````
2026-12-21T22:47:59.709998350Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 38
2026-12-21T22:47:59.710208273Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 39
2026-12-21T22:47:59.710210690Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 40
2026-12-21T22:47:59.710211315Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 41
2026-12-21T22:48:04.659620592Z 2026/12/21 22:48:04 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.12:80"
2026-12-21T22:48:09.659035392Z 2026/12/21 22:48:09 [error] 39#39: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.12:80"
2026-12-21T22:48:09.659112894Z 10.244.3.1 - - [21/Dec/2026:22:48:09 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-21T22:48:09.668266776Z 2026/12/21 22:48:09 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-21T22:48:09.668312611Z 2026/12/21 22:48:09 [notice] 38#38: gracefully shutting down
2026-12-21T22:48:09.668315736Z 2026/12/21 22:48:09 [notice] 41#41: gracefully shutting down
2026-12-21T22:48:09.668319111Z 2026/12/21 22:48:09 [notice] 38#38: exiting
2026-12-21T22:48:09.668321027Z 2026/12/21 22:48:09 [notice] 41#41: exiting
2026-12-21T22:48:09.668784624Z 2026/12/21 22:48:09 [notice] 40#40: gracefully shutting down
2026-12-21T22:48:09.668798416Z 2026/12/21 22:48:09 [notice] 40#40: exiting
2026-12-21T22:48:09.668800791Z 2026/12/21 22:48:09 [notice] 41#41: exit
2026-12-21T22:48:09.668802583Z 2026/12/21 22:48:09 [notice] 38#38: exit
2026-12-21T22:48:09.668804333Z 2026/12/21 22:48:09 [notice] 39#39: gracefully shutting down
2026-12-21T22:48:09.668805874Z 2026/12/21 22:48:09 [notice] 40#40: exit
2026-12-21T22:48:09.668807708Z 2026/12/21 22:48:09 [notice] 39#39: exiting
2026-12-21T22:48:09.668809333Z 2026/12/21 22:48:09 [notice] 39#39: exit
2026-12-21T22:48:09.679515550Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-21T22:48:09.679579927Z 2026/12/21 22:48:09 [notice] 1#1: worker process 39 exited with code 0
2026-12-21T22:48:09.680558454Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-21T22:48:09.680597872Z 2026/12/21 22:48:09 [notice] 1#1: worker process 38 exited with code 0
2026-12-21T22:48:09.681498022Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 41
2026-12-21T22:48:09.681536190Z 2026/12/21 22:48:09 [notice] 1#1: worker process 41 exited with code 0
2026-12-21T22:48:09.681539232Z 2026/12/21 22:48:09 [notice] 1#1: signal 29 (SIGIO) received  [repeated 3 times]
2026-12-21T22:48:09.683420534Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-21T22:48:09.683441368Z 2026/12/21 22:48:09 [notice] 1#1: worker process 40 exited with code 0
2026-12-21T22:48:09.683591122Z 2026/12/21 22:48:09 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
