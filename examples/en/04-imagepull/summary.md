# Evidence: pod triagem-lab/imagepull-949f7965b-m7n5n

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-23 22:04:10
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.1
- Target received: `triagem-lab/imagepull-949f7965b-m7n5n`, resolved as Pod triagem-lab/imagepull-949f7965b-m7n5n
  - Pod triagem-lab/imagepull-949f7965b-m7n5n exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ImagePullFailing: Pod/imagepull-949f7965b-m7n5n, container web

The registry does not have the image nginx:no-such-tag-0000 of container web: the tag or the name is likely wrong.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `ImagePullBackOff`
- `evidence.json` `/pod/containers/0/image`: `nginx:no-such-tag-0000`
- `evidence.json` `/pod/containers/0/state/message`: `Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference…`
- `evidence.json` `/events/6/message`: `Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/libr…`

Next steps (the commands only read):

- check that the tag exists in the registry, e.g. `docker manifest inspect nginx:no-such-tag-0000`
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/imagepull`

## Key facts

- container web in waiting: ImagePullBackOff
- 2026-12-23 22:01:24: condition Ready=False (ContainersNotReady)
- 2026-12-23 22:01:24: condition ContainersReady=False (ContainersNotReady)
- 2026-12-23 22:04:00: Pod/imagepull-949f7965b-m7n5n: Failed 17x; last message: Error: ImagePullBackOff

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-23 22:01:24
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2026-12-23 22:01:24, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-23 22:01:25 |  |
| Initialized | True |  | 2026-12-23 22:01:24 |  |
| Ready | False | ContainersNotReady | 2026-12-23 22:01:24 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 22:01:24 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-23 22:01:24 |  |

## Pod's node: triagem-worker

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
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 170 Mi | 2.9% | 384 Mi | 6.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-jl4c2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-kpbgn | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-8ngs8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-m7n5n | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-tqksz | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-d2v8b | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-d8gld | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-j5gkv | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-23 22:01:08 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-23 22:01:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-23 22:01:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-23 22:01:24 | Pod/imagepull-949f7965b-m7n5n | pod created |
| 2026-12-23 22:01:24 | Pod/imagepull-949f7965b-m7n5n | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-m7n5n to triagem-worker |
| 2026-12-23 22:01:24 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-m7n5n |
| 2026-12-23 22:03:07 | Pod/imagepull-949f7965b-m7n5n | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (4x, first at 2026-12-23 22:01:25) |
| 2026-12-23 22:03:08 | Pod/imagepull-949f7965b-m7n5n | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (4x, first at 2026-12-23 22:01:35) |
| 2026-12-23 22:03:08 | Pod/imagepull-949f7965b-m7n5n | [Warning] Failed: Error: ErrImagePull (4x, first at 2026-12-23 22:01:35) |
| 2026-12-23 22:04:00 | Pod/imagepull-949f7965b-m7n5n | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (9x, first at 2026-12-23 22:01:36) |
| 2026-12-23 22:04:00 | Pod/imagepull-949f7965b-m7n5n | [Warning] Failed: Error: ImagePullBackOff (9x, first at 2026-12-23 22:01:36) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
