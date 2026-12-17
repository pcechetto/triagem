# Evidence: pod triagem-lab/oomkill-7df4bd888d-klfbj

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 21:17:50
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-klfbj, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-klfbj --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-klfbj -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-16 21:17:48: container app: last termination OOMKilled, exit 137; 1 restart(s)

## Pod

- Phase: Running
- Ready containers: 1/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 21:17:43
- Owner: Deployment/oomkill (revision 1, replicas ready 1/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 21:12:50, replicas ready 1/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running since 2026-12-16 21:17:49 | true | 1 | OOMKilled, exit 137, end 2026-12-16 21:17:48 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 21:17:44 |  |
| Initialized | True |  | 2026-12-16 21:17:43 |  |
| Ready | True |  | 2026-12-16 21:17:49 |  |
| ContainersReady | True |  | 2026-12-16 21:17:49 |  |
| PodScheduled | True |  | 2026-12-16 21:17:43 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 21:12:46 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 21:12:46 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 21:12:46 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 21:12:58 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 82 Mi | 1.4% | 64 Mi | 1.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 3 | 2.7% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-klfbj | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-hv5td | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-5rtl8 | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 21:12:48 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 21:12:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7wngw |
| 2026-12-16 21:12:58 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 21:17:43 | Pod/oomkill-7df4bd888d-klfbj | pod created |
| 2026-12-16 21:17:43 | Pod/oomkill-7df4bd888d-klfbj | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-klfbj to triagem-worker2 |
| 2026-12-16 21:17:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-klfbj |
| 2026-12-16 21:17:44 | Pod/oomkill-7df4bd888d-klfbj | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 21:17:48 | container/app | previous run started |
| 2026-12-16 21:17:48 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 21:17:48 |
| 2026-12-16 21:17:48 | Pod/oomkill-7df4bd888d-klfbj | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.38s (4.38s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 21:17:49 | container/app | current run started |
| 2026-12-16 21:17:49 | Pod/oomkill-7df4bd888d-klfbj | [Normal] Created: Container created (2x, first at 2026-12-16 21:17:48) |
| 2026-12-16 21:17:49 | Pod/oomkill-7df4bd888d-klfbj | [Normal] Started: Container started (2x, first at 2026-12-16 21:17:48) |
| 2026-12-16 21:17:49 | Pod/oomkill-7df4bd888d-klfbj | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
