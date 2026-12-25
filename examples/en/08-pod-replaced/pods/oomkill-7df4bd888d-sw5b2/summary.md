# Evidence: pod triagem-lab/oomkill-7df4bd888d-sw5b2

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 07:49:21
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` terminated: OOMKilled, exit 137, end 2026-12-25 07:49:20)
- Restarts: 1
- Last termination: `app` OOMKilled, exit 137, end 2026-12-25 07:49:20
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 1x on Pod/oomkill-7df4bd888d-sw5b2, last at 2026-12-25 07:49:21
- Log of `app`: empty
- Log of the previous run of `app`: could not be read

### Key facts

- 2026-12-25 07:49:20: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-25 07:49:20: container app terminated: OOMKilled, exit 137
- 2026-12-25 07:49:21: condition Ready=False (ContainersNotReady)
- 2026-12-25 07:49:21: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:49:21: Pod/oomkill-7df4bd888d-sw5b2: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-sw5b2_triagem-lab(d52a1af8-38c4-4260-9c87-cc68131659c2)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-sw5b2, container app

Container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-25T10:49:20Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-sw5b2 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-sw5b2 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-25 07:49:19
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-25 07:44:47, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-25 07:49:20 | false | 1 | OOMKilled, exit 137, end 2026-12-25 07:49:20 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 07:49:19 |  |
| Initialized | True |  | 2026-12-25 07:49:19 |  |
| Ready | False | ContainersNotReady | 2026-12-25 07:49:21 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:49:21 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 07:49:19 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:42 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-5trsj | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-sw5b2 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-szjp8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-pz6gl | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-f8bsf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-2q5dt | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-t8jvl | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-q8656 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 07:44:32 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 07:44:42 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 07:44:47 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-9rtvk |
| 2026-12-25 07:49:19 | Pod/oomkill-7df4bd888d-sw5b2 | pod created |
| 2026-12-25 07:49:19 | Pod/oomkill-7df4bd888d-sw5b2 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-sw5b2 to triagem-worker2 |
| 2026-12-25 07:49:19 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-sw5b2 |
| 2026-12-25 07:49:20 | container/app | previous run started |
| 2026-12-25 07:49:20 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-25 07:49:20 |
| 2026-12-25 07:49:20 | container/app | ended: OOMKilled, exit 137, end 2026-12-25 07:49:20 |
| 2026-12-25 07:49:20 | Pod/oomkill-7df4bd888d-sw5b2 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, first at 2026-12-25 07:49:19) |
| 2026-12-25 07:49:20 | Pod/oomkill-7df4bd888d-sw5b2 | [Normal] Created: Container created (2x, first at 2026-12-25 07:49:19) |
| 2026-12-25 07:49:20 | Pod/oomkill-7df4bd888d-sw5b2 | [Normal] Started: Container started (2x, first at 2026-12-25 07:49:20) |
| 2026-12-25 07:49:21 | Pod/oomkill-7df4bd888d-sw5b2 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-sw5b2_triagem-lab(d52a1af8-38c4-4260-9c87-cc68131659c2) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- previous log of container app unavailable: unable to retrieve container logs for containerd://d68374e8b222b0720861d4a57f6e9844267860a8b8bc6fabbbe713a4d971107c

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
