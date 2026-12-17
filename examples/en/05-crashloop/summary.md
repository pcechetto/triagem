# Evidence: pod triagem-lab/crashloop-7c6cd645cc-c6jt6

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 21:17:43
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0
- Target received: `crashloop-7c6cd645cc-c6jt6`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-c6jt6
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-c6jt6" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-c6jt6 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-c6jt6, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-17T00:15:53.993661148Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-c6jt6 -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-c6jt6`

## Key facts

- 2026-12-16 21:15:53: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 21:15:54: condition Ready=False (ContainersNotReady)
- 2026-12-16 21:15:54: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 21:17:15: Pod/crashloop-7c6cd645cc-c6jt6: BackOff 8x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-c6jt6_triagem-lab(2979638d-c643-4ea7-a34d-751a0a8ddc22)
- 2026-12-16 21:12:50: Pod/crashloop-7c6cd645cc-c6jt6: FailedScheduling 1x; last message: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 21:12:50
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-16 21:12:50, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-16 21:15:53 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 21:12:58 |  |
| Initialized | True |  | 2026-12-16 21:12:57 |  |
| Ready | False | ContainersNotReady | 2026-12-16 21:15:54 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 21:15:54 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 21:12:57 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 21:12:46 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 21:12:46 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 21:12:46 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 21:12:57 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-t2xnb | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c6jt6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-7wngw | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-t5jjz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nr9pn | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-hpl48 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 21:12:45 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 21:12:47 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 21:12:50 | Pod/crashloop-7c6cd645cc-c6jt6 | pod created |
| 2026-12-16 21:12:50 | Pod/crashloop-7c6cd645cc-c6jt6 | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 21:12:50 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-c6jt6 |
| 2026-12-16 21:12:57 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-c6jt6 to triagem-worker |
| 2026-12-16 21:12:57 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 21:12:58 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 21:13:01 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.67s (3.67s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 21:15:53 | container/app | previous run started |
| 2026-12-16 21:15:53 | container/app | previous run ended: Error, exit 1, end 2026-12-16 21:15:53 |
| 2026-12-16 21:15:53 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Created: Container created (6x, first at 2026-12-16 21:13:01) |
| 2026-12-16 21:15:53 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Started: Container started (6x, first at 2026-12-16 21:13:01) |
| 2026-12-16 21:15:53 | Pod/crashloop-7c6cd645cc-c6jt6 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 21:13:01) |
| 2026-12-16 21:17:15 | Pod/crashloop-7c6cd645cc-c6jt6 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-c6jt6_triagem-lab(2979638d-c643-4ea7-a34d-751a0a8ddc22) (8x, first at 2026-12-16 21:13:02) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-17T00:15:53.993661398Z starting application
2026-12-17T00:15:53.993733521Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-17T00:15:53.993736062Z Authorization: Bearer [MASKED]
2026-12-17T00:15:53.993661148Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
