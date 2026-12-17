# Evidence: pod triagem-lab/oomkill-7df4bd888d-mr9rh

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 22:58:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0-dirty
- Target received: `triagem-lab/oomkill-7df4bd888d-mr9rh`, resolved as Pod triagem-lab/oomkill-7df4bd888d-mr9rh
  - Pod triagem-lab/oomkill-7df4bd888d-mr9rh exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-mr9rh, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-mr9rh --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-mr9rh -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-16 22:57:43: container app: last termination OOMKilled, exit 137; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 22:57:43: condition Ready=False (ContainersNotReady)
- 2026-12-16 22:57:43: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 22:58:55: Pod/oomkill-7df4bd888d-mr9rh: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-mr9rh_triagem-lab(179e2471-c62f-4ee6-94a5-af51e6cb2cd4)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 22:54:39
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 22:54:39, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | OOMKilled, exit 137, end 2026-12-16 22:57:43 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 22:54:40 |  |
| Initialized | True |  | 2026-12-16 22:54:39 |  |
| Ready | False | ContainersNotReady | 2026-12-16 22:57:43 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 22:57:43 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 22:54:39 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 22:54:13 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 22:54:13 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 22:54:13 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 22:54:26 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-mr9rh | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-vh9nt | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-k9pvf | Running | 1/1 | 0 | - | 0 |
| triagem-lab/readiness-855686655b-zzctc | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 22:54:13 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-16 22:54:16 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 22:54:26 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 22:54:39 | Pod/oomkill-7df4bd888d-mr9rh | pod created |
| 2026-12-16 22:54:39 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-mr9rh to triagem-worker2 |
| 2026-12-16 22:54:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-mr9rh |
| 2026-12-16 22:54:40 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 22:54:49 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.411s (8.91s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 22:57:43 | container/app | previous run started |
| 2026-12-16 22:57:43 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 22:57:43 |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Created: Container created (6x, first at 2026-12-16 22:54:49) |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Started: Container started (6x, first at 2026-12-16 22:54:49) |
| 2026-12-16 22:57:43 | Pod/oomkill-7df4bd888d-mr9rh | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 22:54:50) |
| 2026-12-16 22:58:55 | Pod/oomkill-7df4bd888d-mr9rh | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-mr9rh_triagem-lab(179e2471-c62f-4ee6-94a5-af51e6cb2cd4) (6x, first at 2026-12-16 22:54:51) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
