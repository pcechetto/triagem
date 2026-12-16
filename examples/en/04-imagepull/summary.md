# Evidence: pod triagem-lab/imagepull-754b865557-qzflp

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-6-g0feff32-dirty
- Target received: `triagem-lab/imagepull-754b865557-qzflp`, resolved as Pod triagem-lab/imagepull-754b865557-qzflp
  - Pod triagem-lab/imagepull-754b865557-qzflp exists

## Key facts

- container web in waiting: ErrImagePull
- 2026-12-16 12:41:38: condition Ready=False (ContainersNotReady)
- 2026-12-16 12:41:38: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:50: Pod/imagepull-754b865557-qzflp: Failed 3x; last message: Error: ImagePullBackOff

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 12:41:38
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-754b865557 (revision 1, created at 2026-12-16 12:41:38, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (ErrImagePull) | false | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:tag-inexistente-0000`
  - no probes
  - env: `SENHA_FAKE` (literal, redacted)
  - logs: never started (ErrImagePull); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:38 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:38 | containers with unready status: [web] |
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
| 2026-12-16 12:41:38 | Pod/imagepull-754b865557-qzflp | pod created |
| 2026-12-16 12:41:38 | Pod/imagepull-754b865557-qzflp | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-754b865557-qzflp to triagem-worker2 |
| 2026-12-16 12:41:38 | ReplicaSet/imagepull-754b865557 | [Normal] SuccessfulCreate: Created pod: imagepull-754b865557-qzflp |
| 2026-12-16 12:41:39 | Pod/imagepull-754b865557-qzflp | [Normal] Pulling: Pulling image "nginx:tag-inexistente-0000" |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Warning] Failed: Failed to pull image "nginx:tag-inexistente-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:tag-inexistente-0000": failed to resolve reference "docker.io/library/nginx:tag-inexistente-0000": docker.io/library/nginx:tag-inexistente-0000: not found |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Warning] Failed: Error: ErrImagePull |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Normal] BackOff: Back-off pulling image "nginx:tag-inexistente-0000" |
| 2026-12-16 12:41:50 | Pod/imagepull-754b865557-qzflp | [Warning] Failed: Error: ImagePullBackOff |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
