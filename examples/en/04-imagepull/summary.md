# Evidence: pod triagem-lab/imagepull-949f7965b-p9lnk

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 16:29:12
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1
- Target received: `triagem-lab/imagepull-949f7965b-p9lnk`, resolved as Pod triagem-lab/imagepull-949f7965b-p9lnk
  - Pod triagem-lab/imagepull-949f7965b-p9lnk exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ImagePullFailing: Pod/imagepull-949f7965b-p9lnk, container web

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
- 2026-12-24 16:26:36: condition Ready=False (ContainersNotReady)
- 2026-12-24 16:26:36: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:29:02: Pod/imagepull-949f7965b-p9lnk: Failed 16x; last message: Error: ImagePullBackOff

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 16:26:36
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2026-12-24 16:26:36, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-24 16:26:36 |  |
| Initialized | True |  | 2026-12-24 16:26:36 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:26:36 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:26:36 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 16:26:36 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:31 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-477bg | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-txkvq | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-l5mt8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-p9lnk | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-7hksq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-7zzw7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-cph4f | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-dc9nz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-wf577 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 16:26:19 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-24 16:26:21 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 16:26:31 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 16:26:36 | Pod/imagepull-949f7965b-p9lnk | pod created |
| 2026-12-24 16:26:36 | Pod/imagepull-949f7965b-p9lnk | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-p9lnk to triagem-worker2 |
| 2026-12-24 16:26:36 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-p9lnk |
| 2026-12-24 16:28:11 | Pod/imagepull-949f7965b-p9lnk | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (4x, first at 2026-12-24 16:26:36) |
| 2026-12-24 16:28:12 | Pod/imagepull-949f7965b-p9lnk | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (4x, first at 2026-12-24 16:26:46) |
| 2026-12-24 16:28:12 | Pod/imagepull-949f7965b-p9lnk | [Warning] Failed: Error: ErrImagePull (4x, first at 2026-12-24 16:26:46) |
| 2026-12-24 16:29:02 | Pod/imagepull-949f7965b-p9lnk | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (8x, first at 2026-12-24 16:26:47) |
| 2026-12-24 16:29:02 | Pod/imagepull-949f7965b-p9lnk | [Warning] Failed: Error: ImagePullBackOff (8x, first at 2026-12-24 16:26:47) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
