# Evidence: pod triagem-lab/imagepull-949f7965b-l59gr

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:50
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/imagepull-949f7965b-l59gr`, resolved as Pod triagem-lab/imagepull-949f7965b-l59gr
  - Pod triagem-lab/imagepull-949f7965b-l59gr exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ImagePullFailing: Pod/imagepull-949f7965b-l59gr, container web

The registry does not have the image nginx:no-such-tag-0000 of container web: the tag or the name is likely wrong.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `ImagePullBackOff`
- `evidence.json` `/pod/containers/0/image`: `nginx:no-such-tag-0000`
- `evidence.json` `/pod/containers/0/state/message`: `Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference…`
- `evidence.json` `/events/5/message`: `Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/libr…`

Next steps (the commands only read):

- check that the tag exists in the registry, e.g. `docker manifest inspect nginx:no-such-tag-0000`
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/imagepull`

## Key facts

- container web in waiting: ImagePullBackOff
- 2026-12-22 13:29:39: condition Ready=False (ContainersNotReady)
- 2026-12-22 13:29:39: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:54:58: Pod/imagepull-949f7965b-l59gr: Failed 119x; last message: Error: ImagePullBackOff

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 13:29:39
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2026-12-22 13:29:39, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:39 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:29:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:29:39 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 13:29:39 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:29:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:29:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:29:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:29:39 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 218 Mi | 3.7% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-lgh46 | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-sp4br | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-hpk62 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-mmvk2 | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7ccc546d87-m77wp | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-xxq4j | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-l59gr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-c245d | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:28 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Pod/imagepull-949f7965b-l59gr | pod created |
| 2026-12-22 13:29:39 | Pod/imagepull-949f7965b-l59gr | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-l59gr to triagem-worker |
| 2026-12-22 13:29:39 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-l59gr |
| 2026-12-22 13:29:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 13:32:53 | Pod/imagepull-949f7965b-l59gr | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (5x, first at 2026-12-22 13:29:40) |
| 2026-12-22 13:32:54 | Pod/imagepull-949f7965b-l59gr | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (5x, first at 2026-12-22 13:29:45) |
| 2026-12-22 13:32:54 | Pod/imagepull-949f7965b-l59gr | [Warning] Failed: Error: ErrImagePull (5x, first at 2026-12-22 13:29:45) |
| 2026-12-22 13:54:45 | Pod/imagepull-949f7965b-l59gr | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (108x, first at 2026-12-22 13:29:46) |
| 2026-12-22 13:54:58 | Pod/imagepull-949f7965b-l59gr | [Warning] Failed: Error: ImagePullBackOff (109x, first at 2026-12-22 13:29:46) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
