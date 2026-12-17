# Evidence: pod triagem-lab/imagepull-949f7965b-g7ssr

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 23:05:10
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.5.0
- Target received: `triagem-lab/imagepull-949f7965b-g7ssr`, resolved as Pod triagem-lab/imagepull-949f7965b-g7ssr
  - Pod triagem-lab/imagepull-949f7965b-g7ssr exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ImagePullFailing: Pod/imagepull-949f7965b-g7ssr, container web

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
- 2026-12-16 23:02:15: condition Ready=False (ContainersNotReady)
- 2026-12-16 23:02:15: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 23:05:07: Pod/imagepull-949f7965b-g7ssr: Failed 19x; last message: Error: ImagePullBackOff

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 23:02:15
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2026-12-16 23:02:15, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-16 23:02:16 |  |
| Initialized | True |  | 2026-12-16 23:02:15 |  |
| Ready | False | ContainersNotReady | 2026-12-16 23:02:15 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 23:02:15 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 23:02:15 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 23:01:58 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 23:01:58 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 23:01:58 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 23:02:11 | kubelet is posting ready status |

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
| triagem-lab/oomkill-7df4bd888d-cvf6r | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-flrvc | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-4mmmv | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-g7ssr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-5brpg | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 23:02:01 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 23:02:11 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 23:02:15 | Pod/imagepull-949f7965b-g7ssr | pod created |
| 2026-12-16 23:02:15 | Pod/imagepull-949f7965b-g7ssr | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-g7ssr to triagem-worker |
| 2026-12-16 23:02:15 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-g7ssr |
| 2026-12-16 23:03:49 | Pod/imagepull-949f7965b-g7ssr | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (4x, first at 2026-12-16 23:02:16) |
| 2026-12-16 23:03:50 | Pod/imagepull-949f7965b-g7ssr | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (4x, first at 2026-12-16 23:02:17) |
| 2026-12-16 23:03:50 | Pod/imagepull-949f7965b-g7ssr | [Warning] Failed: Error: ErrImagePull (4x, first at 2026-12-16 23:02:17) |
| 2026-12-16 23:05:07 | Pod/imagepull-949f7965b-g7ssr | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (11x, first at 2026-12-16 23:02:17) |
| 2026-12-16 23:05:07 | Pod/imagepull-949f7965b-g7ssr | [Warning] Failed: Error: ImagePullBackOff (11x, first at 2026-12-16 23:02:17) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
