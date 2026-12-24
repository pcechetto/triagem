# Evidence: pod triagem-lab/migration-w8fgz

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 13:31:47
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.0
- Target received: `triagem-lab/migration-w8fgz`, resolved as Pod triagem-lab/migration-w8fgz
  - Pod triagem-lab/migration-w8fgz exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerExitedWithError: Pod/migration-w8fgz, container migrate

Container migrate of a pod of Job migration ended with code 3 and was not restarted, so the pod ended as Failed; the last error line of its log is: ERROR: relation orders does not exist.

Evidence:

- `evidence.json` `/pod/phase`: `Failed`
- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `3`
- `evidence.json` `/pod/containers/0/state/termination/reason`: `Error`
- `evidence.json` `/pod/owners/0/name`: `migration`
- `raw/logs/migrate.log` `L2`: `2026-12-24T16:29:08.173444596Z ERROR: relation orders does not exist`

Next steps (the commands only read):

- read the whole log of the last run: `kubectl -n triagem-lab logs migration-w8fgz -c migrate`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod migration-w8fgz`
- the Job creates another pod after a failure, up to its backoffLimit; see whether it still tries: `kubectl -n triagem-lab describe job migration`

## Key facts

- 2026-12-24 13:29:08: container migrate terminated: Error, exit 3
- 2026-12-24 13:29:09: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 13:29:08: condition Ready=False (PodFailed)
- 2026-12-24 13:29:08: condition ContainersReady=False (PodFailed)

## Pod

- Phase: Failed
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 13:28:55
- Owner: Job/migration → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| migrate | terminated: Error, exit 3, end 2026-12-24 13:29:08 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **migrate**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 13:29:09 | pod sandbox is not ready |
| Initialized | True |  | 2026-12-24 13:28:55 |  |
| Ready | False | PodFailed | 2026-12-24 13:29:08 |  |
| ContainersReady | False | PodFailed | 2026-12-24 13:29:08 |  |
| PodScheduled | True |  | 2026-12-24 13:28:55 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 13:28:38 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 13:28:38 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 13:28:38 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 13:28:51 | kubelet is posting ready status |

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
| triagem-lab/noprogram-595fddb85c-2jz4v | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-kcg94 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c9wps | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pdczn | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-w8fgz | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-pm8gv | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-64r9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-22vch | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 13:28:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 13:28:51 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 13:28:55 | Pod/migration-w8fgz | pod created |
| 2026-12-24 13:28:55 | Pod/migration-w8fgz | [Normal] Scheduled: Successfully assigned triagem-lab/migration-w8fgz to triagem-worker |
| 2026-12-24 13:28:55 | Pod/migration-w8fgz | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 13:29:08 | container/migrate | ended: Error, exit 3, end 2026-12-24 13:29:08 |
| 2026-12-24 13:29:08 | Pod/migration-w8fgz | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.245s (12.52s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 13:29:08 | Pod/migration-w8fgz | [Normal] Created: Container created |
| 2026-12-24 13:29:08 | Pod/migration-w8fgz | [Normal] Started: Container started |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### migrate, current run

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/migrate.log` (124 bytes).

````
2026-12-24T16:29:08.173433512Z applying 0042_add_price
2026-12-24T16:29:08.173444596Z ERROR: relation orders does not exist
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
