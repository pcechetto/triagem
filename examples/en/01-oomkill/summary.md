# Evidence: pod triagem-lab/oomkill-7df4bd888d-wcng8

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 13:46:47
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-16-gcd2e5a5-dirty
- Target received: `triagem-lab/oomkill-7df4bd888d-wcng8`, resolved as Pod triagem-lab/oomkill-7df4bd888d-wcng8
  - Pod triagem-lab/oomkill-7df4bd888d-wcng8 exists

## Key facts

- 2026-12-16 13:45:29: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 13:45:30: condition Ready=False (ContainersNotReady)
- 2026-12-16 13:45:30: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:46:47: Pod/oomkill-7df4bd888d-wcng8: BackOff 5x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-wcng8_triagem-lab(f9226c2a-8447-47d9-9254-df4fcabda432)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 13:44:05
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 13:39:44, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2026-12-16 13:45:29 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 13:44:06 |  |
| Initialized | True |  | 2026-12-16 13:44:05 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:45:30 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:45:30 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 13:44:05 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 13:39:27 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 13:39:27 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 13:39:27 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 13:39:40 | kubelet is posting ready status |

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
| triagem-lab/oomkill-7df4bd888d-wcng8 | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-7tcbp | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-4rnnq | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-cdpt8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-42rk7 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 13:39:30 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 13:39:40 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 13:39:44 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-pgfmz |
| 2026-12-16 13:44:05 | Pod/oomkill-7df4bd888d-wcng8 | pod created |
| 2026-12-16 13:44:05 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-wcng8 to triagem-worker2 |
| 2026-12-16 13:44:05 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-wcng8 |
| 2026-12-16 13:45:29 | container/app | previous run started |
| 2026-12-16 13:45:29 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 13:45:29 |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 13:44:06) |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Created: Container created (5x, first at 2026-12-16 13:44:06) |
| 2026-12-16 13:45:29 | Pod/oomkill-7df4bd888d-wcng8 | [Normal] Started: Container started (5x, first at 2026-12-16 13:44:06) |
| 2026-12-16 13:46:47 | Pod/oomkill-7df4bd888d-wcng8 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-wcng8_triagem-lab(f9226c2a-8447-47d9-9254-df4fcabda432) (5x, first at 2026-12-16 13:44:07) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
