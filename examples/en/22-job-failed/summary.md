# Evidence: pod triagem-lab/migration-j7kqx

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 13:09:41
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0
- Target received: `triagem-lab/migration-j7kqx`, resolved as Pod triagem-lab/migration-j7kqx
  - Pod triagem-lab/migration-j7kqx exists

## What was observed

- Phase: Failed, on node triagem-worker
- Ready containers: 0/1 (`migrate` terminated: Error, exit 3, end 2026-12-26 13:05:23)
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (PodFailed), ContainersReady (PodFailed)
- Warning events: BackoffLimitExceeded 1x on Job/migration, last at 2026-12-26 13:05:26
- Log of `migrate`: 2 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-26 13:05:23: container migrate terminated: Error, exit 3
- 2026-12-26 13:05:25: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 13:05:24: condition Ready=False (PodFailed)
- 2026-12-26 13:05:24: condition ContainersReady=False (PodFailed)
- 2026-12-26 13:05:26: Job/migration: BackoffLimitExceeded 1x; last message: Job has reached the specified backoff limit

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerExitedWithError: Pod/migration-j7kqx, container migrate

Container migrate of a pod of Job migration ended with code 3 and was not restarted, so the pod ended as Failed; the last error line of its log is: ERROR: relation orders does not exist.

Evidence:

- `evidence.json` `/pod/phase`: `Failed`
- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `3`
- `evidence.json` `/pod/containers/0/state/termination/reason`: `Error`
- `evidence.json` `/pod/owners/0/name`: `migration`
- `raw/logs/migrate.log` `L2`: `2026-12-26T16:05:23.514828960Z ERROR: relation orders does not exist`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the last run: `kubectl -n triagem-lab logs migration-j7kqx -c migrate`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod migration-j7kqx`
- the Job creates another pod after a failure, up to its backoffLimit; see whether it still tries: `kubectl -n triagem-lab describe job migration`

## Pod

- Phase: Failed
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 13:05:08
- Owner: Job/migration → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| migrate | terminated: Error, exit 3, end 2026-12-26 13:05:23 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **migrate**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 13:05:25 | pod sandbox is not ready |
| Initialized | True |  | 2026-12-26 13:05:08 |  |
| Ready | False | PodFailed | 2026-12-26 13:05:24 |  |
| ContainersReady | False | PodFailed | 2026-12-26 13:05:24 |  |
| PodScheduled | True |  | 2026-12-26 13:05:08 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:08 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-bkgtz | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-pc5q9 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-hxbm9 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-hsvvv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-j7kqx | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-wtvnw | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-8vhxs | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-hlps2 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 13:04:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 13:05:08 | Pod/migration-j7kqx | pod created |
| 2026-12-26 13:05:08 | Pod/migration-j7kqx | [Normal] Scheduled: Successfully assigned triagem-lab/migration-j7kqx to triagem-worker |
| 2026-12-26 13:05:08 | Job/migration | [Normal] SuccessfulCreate: Created pod: migration-j7kqx |
| 2026-12-26 13:05:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 13:05:09 | Pod/migration-j7kqx | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 13:05:23 | container/migrate | ended: Error, exit 3, end 2026-12-26 13:05:23 |
| 2026-12-26 13:05:23 | Pod/migration-j7kqx | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.535s (14.129s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 13:05:23 | Pod/migration-j7kqx | [Normal] Created: Container created |
| 2026-12-26 13:05:23 | Pod/migration-j7kqx | [Normal] Started: Container started |
| 2026-12-26 13:05:26 | Job/migration | [Warning] BackoffLimitExceeded: Job has reached the specified backoff limit |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### migrate, current run

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/migrate.log` (124 bytes).

````
2026-12-26T16:05:23.514809503Z applying 0042_add_price
2026-12-26T16:05:23.514828960Z ERROR: relation orders does not exist
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
