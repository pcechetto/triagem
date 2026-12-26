# Evidence: pod triagem-lab/oomkill-7df4bd888d-f7trb

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 15:37:14
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 1/1
- Restarts: 1
- Last termination: `app` OOMKilled, exit 137, end 2026-12-26 15:37:13
- Pod conditions in False: none
- Warning events: none in the API at the time of the collection
- Log of `app`: empty
- Log of the previous run of `app`: empty

### Key facts

- 2026-12-26 15:37:13: container app: last termination OOMKilled, exit 137; 1 restart(s)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-f7trb, container app

Container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T18:37:13Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-f7trb --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-f7trb -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 1/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 15:37:09
- Owner: Deployment/oomkill (revision 1, replicas ready 1/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-26 15:34:24, replicas ready 1/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running since 2026-12-26 15:37:14 | true | 1 | OOMKilled, exit 137, end 2026-12-26 15:37:13 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:37:09 |  |
| Initialized | True |  | 2026-12-26 15:37:09 |  |
| Ready | True |  | 2026-12-26 15:37:14 |  |
| ContainersReady | True |  | 2026-12-26 15:37:14 |  |
| PodScheduled | True |  | 2026-12-26 15:37:09 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:19 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-x76wk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-hz8vk | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-l2dr6 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-f7trb | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-xs9h2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5tzrj | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kccdc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 15:34:09 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 15:34:19 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 15:34:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hpk9s |
| 2026-12-26 15:37:09 | Pod/oomkill-7df4bd888d-f7trb | pod created |
| 2026-12-26 15:37:09 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-f7trb to triagem-worker2 |
| 2026-12-26 15:37:09 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 15:37:09 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-f7trb |
| 2026-12-26 15:37:13 | container/app | previous run started |
| 2026-12-26 15:37:13 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-26 15:37:13 |
| 2026-12-26 15:37:13 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.189s (4.189s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 15:37:14 | container/app | current run started |
| 2026-12-26 15:37:14 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Created: Container created (2x, first at 2026-12-26 15:37:13) |
| 2026-12-26 15:37:14 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Started: Container started (2x, first at 2026-12-26 15:37:13) |
| 2026-12-26 15:37:14 | Pod/oomkill-7df4bd888d-f7trb | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
