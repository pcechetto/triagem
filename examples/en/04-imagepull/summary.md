# Evidence: pod triagem-lab/imagepull-949f7965b-nr9pn

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 21:17:43
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0
- Target received: `triagem-lab/imagepull-949f7965b-nr9pn`, resolved as Pod triagem-lab/imagepull-949f7965b-nr9pn
  - Pod triagem-lab/imagepull-949f7965b-nr9pn exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ImagePullFailing: Pod/imagepull-949f7965b-nr9pn, container web

The registry does not have the image nginx:no-such-tag-0000 of container web: the tag or the name is likely wrong.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `ImagePullBackOff`
- `evidence.json` `/pod/containers/0/image`: `nginx:no-such-tag-0000`
- `evidence.json` `/pod/containers/0/state/message`: `Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference…`
- `evidence.json` `/events/7/message`: `Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/libr…`

Next steps (the commands only read):

- check that the tag exists in the registry, e.g. `docker manifest inspect nginx:no-such-tag-0000`
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/imagepull`

## Key facts

- container web in waiting: ImagePullBackOff
- 2026-12-16 21:12:57: condition Ready=False (ContainersNotReady)
- 2026-12-16 21:12:57: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 21:17:21: Pod/imagepull-949f7965b-nr9pn: Failed 25x; last message: Error: ImagePullBackOff
- 2026-12-16 21:12:50: Pod/imagepull-949f7965b-nr9pn: FailedScheduling 1x; last message: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 21:12:50
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2026-12-16 21:12:50, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-16 21:12:58 |  |
| Initialized | True |  | 2026-12-16 21:12:57 |  |
| Ready | False | ContainersNotReady | 2026-12-16 21:12:57 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 21:12:57 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 21:12:57 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 21:12:46 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 21:12:46 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 21:12:46 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 21:12:57 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-t2xnb | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c6jt6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-7wngw | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-t5jjz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nr9pn | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-hpl48 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 21:12:45 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 21:12:47 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 21:12:50 | Pod/imagepull-949f7965b-nr9pn | pod created |
| 2026-12-16 21:12:50 | Pod/imagepull-949f7965b-nr9pn | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 21:12:50 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-nr9pn |
| 2026-12-16 21:12:57 | Pod/imagepull-949f7965b-nr9pn | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-nr9pn to triagem-worker |
| 2026-12-16 21:12:57 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 21:16:14 | Pod/imagepull-949f7965b-nr9pn | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (5x, first at 2026-12-16 21:12:58) |
| 2026-12-16 21:16:16 | Pod/imagepull-949f7965b-nr9pn | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (5x, first at 2026-12-16 21:13:12) |
| 2026-12-16 21:16:16 | Pod/imagepull-949f7965b-nr9pn | [Warning] Failed: Error: ErrImagePull (5x, first at 2026-12-16 21:13:12) |
| 2026-12-16 21:17:21 | Pod/imagepull-949f7965b-nr9pn | [Warning] Failed: Error: ImagePullBackOff (15x, first at 2026-12-16 21:13:13) |
| 2026-12-16 21:17:32 | Pod/imagepull-949f7965b-nr9pn | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (16x, first at 2026-12-16 21:13:13) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
