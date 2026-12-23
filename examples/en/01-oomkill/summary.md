# Evidence: pod triagem-lab/oomkill-7df4bd888d-grlkk

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 23:13:18
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.0
- Target received: `triagem-lab/oomkill-7df4bd888d-grlkk`, resolved as Pod triagem-lab/oomkill-7df4bd888d-grlkk
  - Pod triagem-lab/oomkill-7df4bd888d-grlkk exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-grlkk, container app

Container app was killed for using more memory than its limit (64Mi), 1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-23T02:12:00Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-grlkk --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-grlkk -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-22 23:12:00: container app: last termination OOMKilled, exit 137; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-22 23:12:01: condition Ready=False (ContainersNotReady)
- 2026-12-22 23:12:01: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:13:10: Pod/oomkill-7df4bd888d-grlkk: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-grlkk_triagem-lab(7ebeb55b-e702-49ce-8a52-ec71c1898a6f)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 23:08:58
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-22 23:04:36, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | OOMKilled, exit 137, end 2026-12-22 23:12:00 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 23:08:58 |  |
| Initialized | True |  | 2026-12-22 23:08:58 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:12:01 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:12:01 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 23:08:58 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:31 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 736 Mi | 12.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-kl7c4 | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-nzg2q | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-rk69n | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-grlkk | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-gv9vj | Running | 1/1 | 0 | - | 50 Mi |
| triagem/triagem-9bbc949d4-b84hp | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-p6d9s | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 23:04:19 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-22 23:04:21 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 23:04:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 23:04:36 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gwbqz |
| 2026-12-22 23:08:58 | Pod/oomkill-7df4bd888d-grlkk | pod created |
| 2026-12-22 23:08:58 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-grlkk to triagem-worker |
| 2026-12-22 23:08:58 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 23:08:58 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-grlkk |
| 2026-12-22 23:09:03 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.793s (4.793s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 23:11:59 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Created: Container created (6x, first at 2026-12-22 23:09:03) |
| 2026-12-22 23:11:59 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 23:09:04) |
| 2026-12-22 23:12:00 | container/app | previous run started |
| 2026-12-22 23:12:00 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-22 23:12:00 |
| 2026-12-22 23:12:00 | Pod/oomkill-7df4bd888d-grlkk | [Normal] Started: Container started (6x, first at 2026-12-22 23:09:03) |
| 2026-12-22 23:13:10 | Pod/oomkill-7df4bd888d-grlkk | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-grlkk_triagem-lab(7ebeb55b-e702-49ce-8a52-ec71c1898a6f) (6x, first at 2026-12-22 23:09:05) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
