# Evidence: pod triagem-lab/migration-2hxzd

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 12:28:23
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.12.0-12-g94a8f86
- Target received: `triagem-lab/migration-2hxzd`, resolved as Pod triagem-lab/migration-2hxzd
  - Pod triagem-lab/migration-2hxzd exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerExitedWithError: Pod/migration-2hxzd, container migrate

Container migrate of a pod of Job migration ended with code 3 and was not restarted, so the pod ended as Failed; the last error line of its log is: ERROR: relation orders does not exist.

Evidence:

- `evidence.json` `/pod/phase`: `Failed`
- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `3`
- `evidence.json` `/pod/containers/0/state/termination/reason`: `Error`
- `evidence.json` `/pod/owners/0/name`: `migration`
- `raw/logs/migrate.log` `L2`: `2026-12-24T15:24:17.044795940Z ERROR: relation orders does not exist`

Next steps (the commands only read):

- read the whole log of the last run: `kubectl -n triagem-lab logs migration-2hxzd -c migrate`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod migration-2hxzd`
- the Job creates another pod after a failure, up to its backoffLimit; see whether it still tries: `kubectl -n triagem-lab describe job migration`

## Key facts

- 2026-12-24 12:24:17: container migrate terminated: Error, exit 3
- 2026-12-24 12:24:18: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 12:24:17: condition Ready=False (PodFailed)
- 2026-12-24 12:24:17: condition ContainersReady=False (PodFailed)

## Pod

- Phase: Failed
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 12:24:16
- Owner: Job/migration → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| migrate | terminated: Error, exit 3, end 2026-12-24 12:24:17 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **migrate**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 12:24:18 | pod sandbox is not ready |
| Initialized | True |  | 2026-12-24 12:24:16 |  |
| Ready | False | PodFailed | 2026-12-24 12:24:17 |  |
| ContainersReady | False | PodFailed | 2026-12-24 12:24:17 |  |
| PodScheduled | True |  | 2026-12-24 12:24:16 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 12:11:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 12:11:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 12:11:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 12:11:49 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 114 Mi | 1.9% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-skjjd | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6krcc | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-66wch | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kc8t9 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-2hxzd | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-mmzz2 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 12:11:39 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 12:11:49 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | pod created |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | [Normal] Scheduled: Successfully assigned triagem-lab/migration-2hxzd to triagem-worker |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-24 12:24:16 | Pod/migration-2hxzd | [Normal] Created: Container created |
| 2026-12-24 12:24:17 | container/migrate | ended: Error, exit 3, end 2026-12-24 12:24:17 |
| 2026-12-24 12:24:17 | Pod/migration-2hxzd | [Normal] Started: Container started |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### migrate, current run

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/migrate.log` (124 bytes).

````
2026-12-24T15:24:17.044765065Z applying 0042_add_price
2026-12-24T15:24:17.044795940Z ERROR: relation orders does not exist
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
