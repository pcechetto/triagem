# Evidence: pod triagem-lab/crashloop-7c6cd645cc-49c5c

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-21 22:22:37
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.8.0
- Target received: `crashloop-7c6cd645cc-49c5c`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-49c5c
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-49c5c" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-49c5c exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-49c5c, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-22T01:21:28.814625714Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-49c5c -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-49c5c`

## Key facts

- 2026-12-21 22:21:28: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-21 22:21:29: condition Ready=False (ContainersNotReady)
- 2026-12-21 22:21:29: condition ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:22:35: Pod/crashloop-7c6cd645cc-49c5c: BackOff 7x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-49c5c_triagem-lab(078e4bc1-5c44-4d10-98ff-6dbb08dad860)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-21 22:18:28
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-21 22:18:28, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-21 22:21:28 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:29 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:21:29 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:21:29 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 192 Mi | 3.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-l4bsp | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-49c5c | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7xqvc | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-7jpqp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-glc67 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/crashloop-7c6cd645cc-49c5c | pod created |
| 2026-12-21 22:18:28 | Pod/crashloop-7c6cd645cc-49c5c | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-49c5c to triagem-worker |
| 2026-12-21 22:18:28 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-49c5c |
| 2026-12-21 22:18:29 | Pod/crashloop-7c6cd645cc-49c5c | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-21 22:18:37 | Pod/crashloop-7c6cd645cc-49c5c | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.697s (8.5s including waiting). Image size: 1906887 bytes. |
| 2026-12-21 22:21:28 | container/app | previous run started |
| 2026-12-21 22:21:28 | container/app | previous run ended: Error, exit 1, end 2026-12-21 22:21:28 |
| 2026-12-21 22:21:28 | Pod/crashloop-7c6cd645cc-49c5c | [Normal] Created: Container created (6x, first at 2026-12-21 22:18:37) |
| 2026-12-21 22:21:28 | Pod/crashloop-7c6cd645cc-49c5c | [Normal] Started: Container started (6x, first at 2026-12-21 22:18:37) |
| 2026-12-21 22:21:28 | Pod/crashloop-7c6cd645cc-49c5c | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-21 22:18:37) |
| 2026-12-21 22:22:35 | Pod/crashloop-7c6cd645cc-49c5c | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-49c5c_triagem-lab(078e4bc1-5c44-4d10-98ff-6dbb08dad860) (7x, first at 2026-12-21 22:18:38) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-22T01:21:28.814576725Z starting application
2026-12-22T01:21:28.814587098Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-22T01:21:28.814588598Z Authorization: Bearer [MASKED]
2026-12-22T01:21:28.814625714Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
