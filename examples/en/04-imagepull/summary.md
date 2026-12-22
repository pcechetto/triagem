# Evidence: pod triagem-lab/imagepull-949f7965b-x2vh2

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 18:19:44
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.0
- Target received: `triagem-lab/imagepull-949f7965b-x2vh2`, resolved as Pod triagem-lab/imagepull-949f7965b-x2vh2
  - Pod triagem-lab/imagepull-949f7965b-x2vh2 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ImagePullFailing: Pod/imagepull-949f7965b-x2vh2, container web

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
- 2026-12-22 18:16:54: condition Ready=False (ContainersNotReady)
- 2026-12-22 18:16:54: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 18:19:35: Pod/imagepull-949f7965b-x2vh2: Failed 18x; last message: Error: ImagePullBackOff

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 18:16:54
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2026-12-22 18:16:54, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-22 18:16:54 |  |
| Initialized | True |  | 2026-12-22 18:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 18:16:54 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 18:16:54 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 18:16:54 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 18:16:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 18:16:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 18:16:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 18:16:49 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 170 Mi | 2.9% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/exitszero-6765dbb7cb-sqcb6 | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-ttppt | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-wlgfw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-x2vh2 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-llfsm | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-vrzz9 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-gldcv | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-m57k4 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 18:16:37 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 18:16:39 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 18:16:49 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 18:16:54 | Pod/imagepull-949f7965b-x2vh2 | pod created |
| 2026-12-22 18:16:54 | Pod/imagepull-949f7965b-x2vh2 | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-x2vh2 to triagem-worker2 |
| 2026-12-22 18:16:54 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-x2vh2 |
| 2026-12-22 18:18:24 | Pod/imagepull-949f7965b-x2vh2 | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (4x, first at 2026-12-22 18:16:54) |
| 2026-12-22 18:18:25 | Pod/imagepull-949f7965b-x2vh2 | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (4x, first at 2026-12-22 18:16:55) |
| 2026-12-22 18:18:25 | Pod/imagepull-949f7965b-x2vh2 | [Warning] Failed: Error: ErrImagePull (4x, first at 2026-12-22 18:16:55) |
| 2026-12-22 18:19:35 | Pod/imagepull-949f7965b-x2vh2 | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (10x, first at 2026-12-22 18:16:56) |
| 2026-12-22 18:19:35 | Pod/imagepull-949f7965b-x2vh2 | [Warning] Failed: Error: ImagePullBackOff (10x, first at 2026-12-22 18:16:56) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
