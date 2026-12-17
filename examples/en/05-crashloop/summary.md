# Evidence: pod triagem-lab/crashloop-7c6cd645cc-7dgvw

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 18:35:39
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.3.0-1-g09a384e-dirty
- Target received: `crashloop-7c6cd645cc-7dgvw`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-7dgvw
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-7dgvw" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-7dgvw exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-7dgvw, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `raw/logs/app.previous.log` `L4`: `2026-12-16T21:33:54.923627162Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-7dgvw -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-7dgvw`

## Key facts

- 2026-12-16 18:33:54: container app: last termination Error, exit 1; 6 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 18:33:55: condition Ready=False (ContainersNotReady)
- 2026-12-16 18:33:55: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 18:35:13: Pod/crashloop-7c6cd645cc-7dgvw: BackOff 11x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-7dgvw_triagem-lab(d53042fa-d1bc-4d9b-a6fb-dc0c738dd1c7)
- 2026-12-16 18:28:04: Pod/crashloop-7c6cd645cc-7dgvw: FailedScheduling 1x; last message: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 18:28:04
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-16 18:28:04, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, end 2026-12-16 18:33:54 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 18:28:13 |  |
| Initialized | True |  | 2026-12-16 18:28:12 |  |
| Ready | False | ContainersNotReady | 2026-12-16 18:33:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 18:33:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 18:28:12 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 18:28:01 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 18:28:01 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 18:28:01 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 18:28:12 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 114 Mi | 1.9% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-v6xd9 | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-7dgvw | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-swfqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-k4skp | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-xh6j5 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 18:28:00 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 18:28:02 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 18:28:04 | Pod/crashloop-7c6cd645cc-7dgvw | pod created |
| 2026-12-16 18:28:04 | Pod/crashloop-7c6cd645cc-7dgvw | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 18:28:04 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-7dgvw |
| 2026-12-16 18:28:12 | Pod/crashloop-7c6cd645cc-7dgvw | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-7dgvw to triagem-worker |
| 2026-12-16 18:28:12 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 18:28:13 | Pod/crashloop-7c6cd645cc-7dgvw | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 18:28:21 | Pod/crashloop-7c6cd645cc-7dgvw | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.51s (8.284s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 18:33:54 | container/app | previous run started |
| 2026-12-16 18:33:54 | container/app | previous run ended: Error, exit 1, end 2026-12-16 18:33:54 |
| 2026-12-16 18:33:54 | Pod/crashloop-7c6cd645cc-7dgvw | [Normal] Created: Container created (7x, first at 2026-12-16 18:28:21) |
| 2026-12-16 18:33:54 | Pod/crashloop-7c6cd645cc-7dgvw | [Normal] Started: Container started (7x, first at 2026-12-16 18:28:21) |
| 2026-12-16 18:33:54 | Pod/crashloop-7c6cd645cc-7dgvw | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, first at 2026-12-16 18:28:21) |
| 2026-12-16 18:35:13 | Pod/crashloop-7c6cd645cc-7dgvw | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-7dgvw_triagem-lab(d53042fa-d1bc-4d9b-a6fb-dc0c738dd1c7) (11x, first at 2026-12-16 18:28:22) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-16T21:33:54.923592453Z starting application
2026-12-16T21:33:54.923660537Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-16T21:33:54.923663787Z Authorization: Bearer [MASKED]
2026-12-16T21:33:54.923627162Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
