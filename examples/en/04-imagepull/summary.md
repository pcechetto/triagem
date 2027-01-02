# Evidence: pod triagem-lab/imagepull-949f7965b-nwr2p

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:41:20
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/imagepull-949f7965b-nwr2p`, resolved as Pod triagem-lab/imagepull-949f7965b-nwr2p
  - Pod triagem-lab/imagepull-949f7965b-nwr2p exists

## What was observed

- Phase: Pending, on node triagem-worker2
- Ready containers: 0/1 (`web` waiting (ImagePullBackOff))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Failed 16x on Pod/imagepull-949f7965b-nwr2p, last at 2027-01-01 22:41:09
- Log of `web`: never started (ImagePullBackOff); no logs

### Key facts

- container web in waiting: ImagePullBackOff: Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = … led to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found
- 2027-01-01 22:38:38: condition Ready=False (ContainersNotReady)
- 2027-01-01 22:38:38: condition ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:41:09: Pod/imagepull-949f7965b-nwr2p: Failed 16x; last message: Error: ImagePullBackOff

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ImagePullFailing: Pod/imagepull-949f7965b-nwr2p, container web

The registry does not have the image nginx:no-such-tag-0000 of container web: the tag or the name is likely wrong.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `ImagePullBackOff`
- `evidence.json` `/pod/containers/0/image`: `nginx:no-such-tag-0000`
- `evidence.json` `/pod/containers/0/state/message`: `Back-off pulling image "nginx:no-such-tag-0000": ErrImagePull: rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference…`
- `evidence.json` `/events/5/message`: `Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/libr…`

Next steps (the commands shown only read; any change is up to you):

- check that the tag exists in the registry, e.g. `docker manifest inspect nginx:no-such-tag-0000`
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/imagepull`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2027-01-01 22:38:38
- Owner: Deployment/imagepull (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/imagepull-949f7965b (revision 1, created at 2027-01-01 22:38:38, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:38 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:38:38 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:38:38 | containers with unready status: [web] |
| PodScheduled | True |  | 2027-01-01 22:38:38 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 315m | 7.9% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-qkd54 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-7hdfv | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| triagem-lab/rollout-657959664b-7bn9d | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7crb8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7wnw6 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7xsn7 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gvbxp | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kcgbf | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-w7pgf | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-2qqpf | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nwr2p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-fjxpq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-jlmk4 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-d2g65 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-442xf | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6dbnq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bzrtm | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cflcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kn5mc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qjrwq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xl6k4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zf66v | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-gfcfn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-6mvzp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2027-01-01 22:38:38 | Pod/imagepull-949f7965b-nwr2p | pod created |
| 2027-01-01 22:38:38 | Pod/imagepull-949f7965b-nwr2p | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-949f7965b-nwr2p to triagem-worker2 |
| 2027-01-01 22:38:38 | ReplicaSet/imagepull-949f7965b | [Normal] SuccessfulCreate: Created pod: imagepull-949f7965b-nwr2p |
| 2027-01-01 22:40:17 | Pod/imagepull-949f7965b-nwr2p | [Normal] Pulling: Pulling image "nginx:no-such-tag-0000" (4x, first at 2027-01-01 22:38:39) |
| 2027-01-01 22:40:18 | Pod/imagepull-949f7965b-nwr2p | [Warning] Failed: Failed to pull image "nginx:no-such-tag-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:no-such-tag-0000": failed to resolve reference "docker.io/library/nginx:no-such-tag-0000": docker.io/library/nginx:no-such-tag-0000: not found (4x, first at 2027-01-01 22:38:44) |
| 2027-01-01 22:40:18 | Pod/imagepull-949f7965b-nwr2p | [Warning] Failed: Error: ErrImagePull (4x, first at 2027-01-01 22:38:44) |
| 2027-01-01 22:41:09 | Pod/imagepull-949f7965b-nwr2p | [Normal] BackOff: Back-off pulling image "nginx:no-such-tag-0000" (8x, first at 2027-01-01 22:38:45) |
| 2027-01-01 22:41:09 | Pod/imagepull-949f7965b-nwr2p | [Warning] Failed: Error: ImagePullBackOff (8x, first at 2027-01-01 22:38:45) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
