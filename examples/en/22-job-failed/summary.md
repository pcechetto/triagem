# Evidence: pod triagem-lab/migration-d8qh7

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:10
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/migration-d8qh7`, resolved as Pod triagem-lab/migration-d8qh7
  - Pod triagem-lab/migration-d8qh7 exists

## What was observed

- Phase: Failed, on node triagem-worker2
- Ready containers: 0/1 (`migrate` terminated: Error, exit 3, end 2026-12-26 16:03:44)
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (PodFailed), ContainersReady (PodFailed)
- Warning events: BackoffLimitExceeded 1x on Job/migration, last at 2026-12-26 16:03:47
- Log of `migrate`: 2 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-26 16:03:44: container migrate terminated: Error, exit 3
- 2026-12-26 16:03:46: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 16:03:45: condition Ready=False (PodFailed)
- 2026-12-26 16:03:45: condition ContainersReady=False (PodFailed)
- 2026-12-26 16:03:47: Job/migration: BackoffLimitExceeded 1x; last message: Job has reached the specified backoff limit

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerExitedWithError: Pod/migration-d8qh7, container migrate

Container migrate of a pod of Job migration ended with code 3 and was not restarted, so the pod ended as Failed; the last error line of its log is: ERROR: relation orders does not exist.

Evidence:

- `evidence.json` `/pod/phase`: `Failed`
- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `3`
- `evidence.json` `/pod/containers/0/state/termination/reason`: `Error`
- `evidence.json` `/pod/owners/0/name`: `migration`
- `raw/logs/migrate.log` `L2`: `2026-12-26T19:03:44.599337715Z ERROR: relation orders does not exist`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the last run: `kubectl -n triagem-lab logs migration-d8qh7 -c migrate`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod migration-d8qh7`
- the Job creates another pod after a failure, up to its backoffLimit; see whether it still tries: `kubectl -n triagem-lab describe job migration`

## Pod

- Phase: Failed
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 16:03:31
- Owner: Job/migration → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| migrate | terminated: Error, exit 3, end 2026-12-26 16:03:44 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **migrate**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 16:03:46 | pod sandbox is not ready |
| Initialized | True |  | 2026-12-26 16:03:31 |  |
| Ready | False | PodFailed | 2026-12-26 16:03:45 |  |
| ContainersReady | False | PodFailed | 2026-12-26 16:03:45 |  |
| PodScheduled | True |  | 2026-12-26 16:03:31 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 310m | 7.8% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/rollout-657959664b-8mddt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-95kns | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bjr4f | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-f7xrb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gsnqj | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-hl76r | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tqzmb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-22blk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-pvddz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-9zt7k | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-h95fc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-d8qh7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-ghdrn | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-2xhjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-8p5hw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9qww9 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cdqtg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dbmg4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-g7mfh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-r7v8p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vkzvq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vzncs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-ld7m2 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fbrpq | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 16:03:31 | Pod/migration-d8qh7 | pod created |
| 2026-12-26 16:03:31 | Pod/migration-d8qh7 | [Normal] Scheduled: Successfully assigned triagem-lab/migration-d8qh7 to triagem-worker2 |
| 2026-12-26 16:03:31 | Pod/migration-d8qh7 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 16:03:31 | Job/migration | [Normal] SuccessfulCreate: Created pod: migration-d8qh7 |
| 2026-12-26 16:03:44 | container/migrate | ended: Error, exit 3, end 2026-12-26 16:03:44 |
| 2026-12-26 16:03:44 | Pod/migration-d8qh7 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.4s (13.165s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 16:03:44 | Pod/migration-d8qh7 | [Normal] Created: Container created |
| 2026-12-26 16:03:44 | Pod/migration-d8qh7 | [Normal] Started: Container started |
| 2026-12-26 16:03:47 | Job/migration | [Warning] BackoffLimitExceeded: Job has reached the specified backoff limit |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### migrate, current run

2 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/migrate.log` (124 bytes).

````
2026-12-26T19:03:44.599283507Z applying 0042_add_price
2026-12-26T19:03:44.599337715Z ERROR: relation orders does not exist
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
