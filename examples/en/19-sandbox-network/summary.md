# Evidence: pod triagem-lab/sandbox-865b6874bf-dc9nz

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 16:30:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1
- Target received: `triagem-lab/sandbox-865b6874bf-dc9nz`, resolved as Pod triagem-lab/sandbox-865b6874bf-dc9nz
  - Pod triagem-lab/sandbox-865b6874bf-dc9nz exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-dc9nz

The pod does not start: for 4 min, node triagem-worker2 has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/14/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "63e84c4f842f4ee43fb3315a5e4c1964bf36426055cd13e97fbf8f1474fdb017": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T19:26:37Z`
- `evidence.json` `/collectedAt`: `2026-12-24T19:30:57Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands only read):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-dc9nz -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-dc9nz`

## Key facts

- 2026-12-24 16:26:37: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 16:26:37: condition Ready=False (ContainersNotReady)
- 2026-12-24 16:26:37: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:30:43: Pod/sandbox-865b6874bf-dc9nz: FailedCreatePodSandBox 20x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … fbf8f1474fdb017": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 16:26:37
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-24 16:26:37, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 16:26:37 | no pod sandbox exists |
| Initialized | True |  | 2026-12-24 16:26:37 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:26:37 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:26:37 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 16:26:37 |  |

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
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-477bg | Running | 0/1 | 5 | StartError | 8 Mi |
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
| 2026-12-24 16:26:37 | Pod/sandbox-865b6874bf-dc9nz | pod created |
| 2026-12-24 16:26:37 | Pod/sandbox-865b6874bf-dc9nz | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-dc9nz to triagem-worker2 |
| 2026-12-24 16:26:37 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2e0c166b9566e6d9b5d13dac85beb176971061162f2fac831d14ce609e552656": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:26:37 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-dc9nz |
| 2026-12-24 16:26:50 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "6ab8b6a897251d0ae00c4510410182f71a0175f6ba3bbc8462e8bc30c95d105b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:04 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e6af5d4f121a2405f0d990c7cabf6da4d2be01e6558ffa956c661446091cee4c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:17 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "b9a4aa01c3d05a7674e529bf488b29d44239e06f0699b25dd1b6eb29482d351b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:31 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "4bd992df616deb9fccf5f2eb9cfc98e7e14639bc405f5c6dcb6b689fb5fa90e1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:27:46 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c1b97eabb3880d972a20742f5fa495fcbdccaaa6e78173d84c6a1ff87b6ba4e6": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:28:01 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9a2388ad5d68a5172fe54e00c652539d7298c2806d66fdaf2a52e15042d79530": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:28:15 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a22aa8e09303bd1fb9372dcf1ac3bd157dd5ce9e51523310a08f73737deb8491": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:28:26 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "565f78071853ee3d074e8b3785cac40d1071bbada8e4ed0a40116aef0b08b114": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 16:30:43 | Pod/sandbox-865b6874bf-dc9nz | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "63e84c4f842f4ee43fb3315a5e4c1964bf36426055cd13e97fbf8f1474fdb017": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (11x, first at 2026-12-24 16:28:38) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
