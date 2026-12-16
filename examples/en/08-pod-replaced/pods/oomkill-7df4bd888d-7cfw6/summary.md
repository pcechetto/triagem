# Evidence: pod triagem-lab/oomkill-7df4bd888d-7cfw6

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 13:46:51
- Timezone: America/Sao_Paulo (UTC-03:00)

## Key facts

- 2026-12-16 13:46:49: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 13:46:49: container app terminated: OOMKilled, exit 137
- 2026-12-16 13:46:50: condition Ready=False (ContainersNotReady)
- 2026-12-16 13:46:50: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:46:50: Pod/oomkill-7df4bd888d-7cfw6: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-7cfw6_triagem-lab(2e90860a-0d56-4a4a-94aa-7789b1af2aa9)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 13:46:48
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 13:39:44, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-16 13:46:49 | false | 1 | OOMKilled, exit 137, end 2026-12-16 13:46:49 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 13:46:49 |  |
| Initialized | True |  | 2026-12-16 13:46:48 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:46:50 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:46:50 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 13:46:48 |  |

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
| triagem-lab/oomkill-7df4bd888d-7cfw6 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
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
| 2026-12-16 13:44:05 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-wcng8 |
| 2026-12-16 13:46:48 | Pod/oomkill-7df4bd888d-7cfw6 | pod created |
| 2026-12-16 13:46:48 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7cfw6 to triagem-worker2 |
| 2026-12-16 13:46:48 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7cfw6 |
| 2026-12-16 13:46:49 | container/app | previous run started |
| 2026-12-16 13:46:49 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 13:46:49 |
| 2026-12-16 13:46:49 | container/app | ended: OOMKilled, exit 137, end 2026-12-16 13:46:49 |
| 2026-12-16 13:46:49 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, first at 2026-12-16 13:46:49) |
| 2026-12-16 13:46:49 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Created: Container created (2x, first at 2026-12-16 13:46:49) |
| 2026-12-16 13:46:49 | Pod/oomkill-7df4bd888d-7cfw6 | [Normal] Started: Container started (2x, first at 2026-12-16 13:46:49) |
| 2026-12-16 13:46:50 | Pod/oomkill-7df4bd888d-7cfw6 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7cfw6_triagem-lab(2e90860a-0d56-4a4a-94aa-7789b1af2aa9) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://a8cc526613224a92a9256371cc9b65adff4d7019ec846705f3e0a908ab8dd2fd
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
