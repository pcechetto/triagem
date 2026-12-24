# Evidence: pod triagem-lab/oomkill-7df4bd888d-jtjn7

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-23 22:05:56
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-jtjn7, container app

Container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T01:05:53Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-jtjn7 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-jtjn7 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-23 22:05:53: container app: last termination OOMKilled, exit 137; 1 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-23 22:05:54: condition Ready=False (ContainersNotReady)
- 2026-12-23 22:05:54: condition ContainersReady=False (ContainersNotReady)
- 2026-12-23 22:05:55: Pod/oomkill-7df4bd888d-jtjn7: BackOff 2x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-jtjn7_triagem-lab(f35d1e9a-4aff-4697-b2e6-9477f554bbd6)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-23 22:05:48
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-23 22:01:24, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 1 | OOMKilled, exit 137, end 2026-12-23 22:05:53 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 22:05:48 |  |
| Initialized | True |  | 2026-12-23 22:05:48 |  |
| Ready | False | ContainersNotReady | 2026-12-23 22:05:54 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 22:05:54 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-23 22:05:48 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 22:01:08 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 22:01:08 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 22:01:08 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 22:01:20 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-7kmk6 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-g28xp | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-xq5f2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-jtjn7 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-bxnmv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-x6f2m | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-23 22:01:10 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-23 22:01:20 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-23 22:01:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-kpbgn |
| 2026-12-23 22:05:48 | Pod/oomkill-7df4bd888d-jtjn7 | pod created |
| 2026-12-23 22:05:48 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-jtjn7 to triagem-worker2 |
| 2026-12-23 22:05:48 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-23 22:05:48 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-jtjn7 |
| 2026-12-23 22:05:52 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.548s (4.548s including waiting). Image size: 18585591 bytes. |
| 2026-12-23 22:05:53 | container/app | previous run started |
| 2026-12-23 22:05:53 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-23 22:05:53 |
| 2026-12-23 22:05:53 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Created: Container created (2x, first at 2026-12-23 22:05:52) |
| 2026-12-23 22:05:53 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Started: Container started (2x, first at 2026-12-23 22:05:52) |
| 2026-12-23 22:05:53 | Pod/oomkill-7df4bd888d-jtjn7 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-23 22:05:55 | Pod/oomkill-7df4bd888d-jtjn7 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-jtjn7_triagem-lab(f35d1e9a-4aff-4697-b2e6-9477f554bbd6) (2x, first at 2026-12-23 22:05:54) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
