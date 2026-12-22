# Evidence: pod triagem-lab/sandbox-865b6874bf-6b7pn

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 20:21:22
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.1
- Target received: `triagem-lab/sandbox-865b6874bf-6b7pn`, resolved as Pod triagem-lab/sandbox-865b6874bf-6b7pn
  - Pod triagem-lab/sandbox-865b6874bf-6b7pn exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-6b7pn

The pod does not start: for 4 min, node triagem-worker2 has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c66349d0ce1c37d5e4145da285b5b859e8c1fdc2bbd94b690908f26034d141e3": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-22T23:16:55Z`
- `evidence.json` `/collectedAt`: `2026-12-22T23:21:22Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands only read):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-6b7pn -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-6b7pn`

## Key facts

- 2026-12-22 20:16:55: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 20:16:55: condition Ready=False (ContainersNotReady)
- 2026-12-22 20:16:55: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 20:21:19: Pod/sandbox-865b6874bf-6b7pn: FailedCreatePodSandBox 21x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 908f26034d141e3": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 20:16:55
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-22 20:16:55, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 20:16:55 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 20:16:55 |  |
| Ready | False | ContainersNotReady | 2026-12-22 20:16:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 20:16:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 20:16:55 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 20:16:40 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 20:16:40 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 20:16:40 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 20:16:52 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-f8wb9 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-t2xxn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-dg4rf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-dfhfb | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-kst2j | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-6b7pn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-4mbzw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 20:16:42 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 20:16:52 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 20:16:55 | Pod/sandbox-865b6874bf-6b7pn | pod created |
| 2026-12-22 20:16:55 | Pod/sandbox-865b6874bf-6b7pn | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-6b7pn to triagem-worker2 |
| 2026-12-22 20:16:55 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f98860e6ded7ee19f25f585a94fd6cbe435758abaa923fdd0fba6cb654936700": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:16:55 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-6b7pn |
| 2026-12-22 20:17:07 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ab765c37a23d326fc66c73f6058f6450ee83de788f4c1e8ba4942e5a0cb7acd7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:20 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "078df529e54cf337b4cfb8c8bde698df08e654dffbc94db39e106b8d6846aaad": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:32 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "eb2a4ba8b80280b88ab97aa9d2661dee9f7ebee5351d1b79895377d0f78051c8": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:45 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ee4e87ff1de36262724a0ea1452b562422e305429283652f17907944261f3a5d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:17:56 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f2852617881e3dee49d14c2591fca9edc03528137c63f6d70cf1f4c821224512": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:18:10 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ffcb8db5101b7cf07b47f89b6d89231e05ff49c2eacdcb62af87448df1f4e83a": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:18:24 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "35671faab5d8e6b0b03ee2b913dc23ca831eeea65ecb6e3383b21e01591224fc": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:18:38 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "842c36bd768f23ef9ada1886cad7fd0f3609199a1f948d872ce0853f5ca756d5": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 20:21:19 | Pod/sandbox-865b6874bf-6b7pn | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c66349d0ce1c37d5e4145da285b5b859e8c1fdc2bbd94b690908f26034d141e3": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (12x, first at 2026-12-22 20:18:50) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
