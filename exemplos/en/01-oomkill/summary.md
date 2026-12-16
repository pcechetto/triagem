# Evidence: pod triagem-lab/oomkill-6bfff64ccd-cpztk

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-6-g0feff32-dirty
- Target received: `triagem-lab/oomkill-6bfff64ccd-cpztk`, resolved as Pod triagem-lab/oomkill-6bfff64ccd-cpztk
  - Pod triagem-lab/oomkill-6bfff64ccd-cpztk exists

## Key facts

- 2026-12-16 12:41:44: container app: last termination OOMKilled, exit 137; 1 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 12:41:45: condition Ready=False (ContainersNotReady)
- 2026-12-16 12:41:45: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:46: Pod/oomkill-6bfff64ccd-cpztk: BackOff 2x; last message: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 12:41:38
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-6bfff64ccd (revision 1, created at 2026-12-16 12:41:38, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 1 | OOMKilled, exit 137, end 2026-12-16 12:41:44 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `SENHA_FAKE` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:45 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:45 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 12:41:38 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:04 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-6bfff64ccd-cpztk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-kh5t9 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-gdc8k | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-qzflp | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-5jhh6 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 12:40:54 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 12:41:04 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 12:41:38 | Pod/oomkill-6bfff64ccd-cpztk | pod created |
| 2026-12-16 12:41:38 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-cpztk to triagem-worker2 |
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-cpztk |
| 2026-12-16 12:41:39 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 12:41:44 | container/app | previous run started |
| 2026-12-16 12:41:44 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 12:41:44 |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.412s (5.412s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Created: Container created (2x, first at 2026-12-16 12:41:44) |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Started: Container started (2x, first at 2026-12-16 12:41:44) |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-16 12:41:46 | Pod/oomkill-6bfff64ccd-cpztk | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b) (2x, first at 2026-12-16 12:41:45) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
