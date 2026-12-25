# Evidence: pod triagem-lab/sandbox-865b6874bf-4xpcm

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 09:38:36
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.1
- Target received: `triagem-lab/sandbox-865b6874bf-4xpcm`, resolved as Pod triagem-lab/sandbox-865b6874bf-4xpcm
  - Pod triagem-lab/sandbox-865b6874bf-4xpcm exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedCreatePodSandBox 23x on Pod/sandbox-865b6874bf-4xpcm, last at 2026-12-25 09:38:26
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2026-12-25 09:33:51: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-25 09:33:51: condition Ready=False (ContainersNotReady)
- 2026-12-25 09:33:51: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:38:26: Pod/sandbox-865b6874bf-4xpcm: FailedCreatePodSandBox 23x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … fbff9fe353233b2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-4xpcm

The pod does not start: for 4 min, node triagem-worker has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c1b184638c9be454c562add26d64b3ab822cfcb632a50b2b8fbff9fe353233b2": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-25T12:33:51Z`
- `evidence.json` `/collectedAt`: `2026-12-25T12:38:36Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands shown only read; any change is up to you):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-4xpcm -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-4xpcm`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-25 09:33:51
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-25 09:33:51, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (ContainerCreating) | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: never started (ContainerCreating); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-25 09:33:51 | no pod sandbox exists |
| Initialized | True |  | 2026-12-25 09:33:51 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:33:51 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:33:51 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 09:33:51 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:45 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-fkv8x | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-rvvnn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-q2cqx | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-4g8l2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-c965h | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-dx7k6 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-4xpcm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-dwwwr | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 09:33:35 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 09:33:45 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 09:33:51 | Pod/sandbox-865b6874bf-4xpcm | pod created |
| 2026-12-25 09:33:51 | Pod/sandbox-865b6874bf-4xpcm | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-4xpcm to triagem-worker |
| 2026-12-25 09:33:51 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5b91743a28e50a711e0705f1ec89771bb9197185d25403b3d1ae293e578e42d5": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:33:51 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-4xpcm |
| 2026-12-25 09:34:03 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f492ebe424f037e461b606e865657d243189a9783265efeb2b9106c23f63132a": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:15 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e45b8a4ab50e7e4a408c4b13570f72b8bbfe49d9b483416ac247857ae1e1b513": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:26 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5bda7e92e132b5b44970404c0ff8416c5e1e85b5a94e494253e38a69ab5a02e6": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:38 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "fb1d63bc1d2a558f4401642622ece0094dee266cb12400d3c149c74ac29fd44f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:34:51 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "62a01f06089b6c7c13cb629f3e1d0064dcd80a480dfc150bfc95665ff4ef1ba4": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:35:04 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f725f15b5eb13ab8acc3f140a2fb6b51d377b080728d143636ec23934978a624": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:35:17 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "23b5602d1a5d01c18de25d7181622b5125c3de1eabb35461a8bd617603e37273": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:35:32 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f214e086c5483ad4b03e1a241d2ca853506a38de92907fd8c901c841eb2e92d9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 09:38:26 | Pod/sandbox-865b6874bf-4xpcm | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c1b184638c9be454c562add26d64b3ab822cfcb632a50b2b8fbff9fe353233b2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (14x, first at 2026-12-25 09:35:44) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
