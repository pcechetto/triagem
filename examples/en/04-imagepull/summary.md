# Evidence: pod triagem-lab/imagepull-949f7965b-cdpt8

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 13:46:48
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-16-gcd2e5a5-dirty
- Target received: `triagem-lab/imagepull-949f7965b-cdpt8`, resolved as Pod triagem-lab/imagepull-949f7965b-cdpt8
  - Pod triagem-lab/imagepull-949f7965b-cdpt8 exists

## Key facts

- container web in waiting: ImagePullBackOff
- 2026-12-16 13:39:44: condition Ready=False (ContainersNotReady)
- 2026-12-16 13:39:44: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:45:07: Pod/imagepull-949f7965b-cdpt8: Failed 31x; last message: Error: ImagePullBackOff

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 13:39:44
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2026-12-16 13:39:44, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (ImagePullBackOff) | false | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:no-such-tag-0000`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: never started (ImagePullBackOff); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 13:39:44 |  |
| Initialized | True |  | 2026-12-16 13:39:44 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:39:44 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:39:44 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 13:39:44 |  |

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
| 2026-12-16 13:39:44 | Pod/imagepull-949f7965b-cdpt8 | pod created |
| 2026-12-16 13:39:44 | Pod/imagepull-949f7965b-cdpt8 | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-cdpt8 to triagem-worker2 |
| 2026-12-16 13:39:44 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-cdpt8 |
| 2026-12-16 13:42:58 | Pod/imagepull-949f7965b-cdpt8 | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (5x, first at 2026-12-16 13:39:44) |
| 2026-12-16 13:42:59 | Pod/imagepull-949f7965b-cdpt8 | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (5x, first at 2026-12-16 13:39:54) |
| 2026-12-16 13:42:59 | Pod/imagepull-949f7965b-cdpt8 | [Warning] Failed: Error: ErrImagePull (5x, first at 2026-12-16 13:39:54) |
| 2026-12-16 13:45:07 | Pod/imagepull-949f7965b-cdpt8 | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (21x, first at 2026-12-16 13:39:54) |
| 2026-12-16 13:45:07 | Pod/imagepull-949f7965b-cdpt8 | [Warning] Failed: Error: ImagePullBackOff (21x, first at 2026-12-16 13:39:54) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
