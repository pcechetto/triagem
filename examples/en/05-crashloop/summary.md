# Evidence: pod triagem-lab/crashloop-7c6cd645cc-6k2cj

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-18 11:21:03
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.5.0-dirty
- Target received: `crashloop-7c6cd645cc-6k2cj`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-6k2cj
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-6k2cj" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-6k2cj exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-6k2cj, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-18T14:19:39.415933004Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-6k2cj -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-6k2cj`

## Key facts

- 2026-12-18 11:19:39: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-18 11:19:39: condition Ready=False (ContainersNotReady)
- 2026-12-18 11:19:39: condition ContainersReady=False (ContainersNotReady)
- 2026-12-18 11:21:02: Pod/crashloop-7c6cd645cc-6k2cj: BackOff 8x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-6k2cj_triagem-lab(0f376b0b-bd82-4170-86cb-7ce84c7a50b3)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-18 11:16:32
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-18 11:16:32, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-18 11:19:39 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 11:16:32 |  |
| Initialized | True |  | 2026-12-18 11:16:32 |  |
| Ready | False | ContainersNotReady | 2026-12-18 11:19:39 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 11:19:39 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-18 11:16:32 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 11:16:17 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 11:16:17 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 11:16:17 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 11:16:30 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 5.8 Gi | 74 Mi | 1.3% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-hwn94 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6k2cj | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-flktt | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-78xpt | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-18 11:16:20 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 11:16:30 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 11:16:32 | Pod/crashloop-7c6cd645cc-6k2cj | pod created |
| 2026-12-18 11:16:32 | Pod/crashloop-7c6cd645cc-6k2cj | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-6k2cj to triagem-worker2 |
| 2026-12-18 11:16:32 | Pod/crashloop-7c6cd645cc-6k2cj | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-18 11:16:32 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-6k2cj |
| 2026-12-18 11:16:41 | Pod/crashloop-7c6cd645cc-6k2cj | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.41s (8.535s including waiting). Image size: 1906887 bytes. |
| 2026-12-18 11:19:39 | container/app | previous run started |
| 2026-12-18 11:19:39 | container/app | previous run ended: Error, exit 1, end 2026-12-18 11:19:39 |
| 2026-12-18 11:19:39 | Pod/crashloop-7c6cd645cc-6k2cj | [Normal] Created: Container created (6x, first at 2026-12-18 11:16:41) |
| 2026-12-18 11:19:39 | Pod/crashloop-7c6cd645cc-6k2cj | [Normal] Started: Container started (6x, first at 2026-12-18 11:16:41) |
| 2026-12-18 11:19:39 | Pod/crashloop-7c6cd645cc-6k2cj | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-18 11:16:41) |
| 2026-12-18 11:21:02 | Pod/crashloop-7c6cd645cc-6k2cj | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-6k2cj_triagem-lab(0f376b0b-bd82-4170-86cb-7ce84c7a50b3) (8x, first at 2026-12-18 11:16:42) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-18T14:19:39.415818964Z starting application
2026-12-18T14:19:39.415914713Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-18T14:19:39.415918338Z Authorization: Bearer [MASKED]
2026-12-18T14:19:39.415933004Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
