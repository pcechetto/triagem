# Evidence: pod triagem-lab/sandbox-865b6874bf-896hk

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 23:09:06
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.0
- Target received: `triagem-lab/sandbox-865b6874bf-896hk`, resolved as Pod triagem-lab/sandbox-865b6874bf-896hk
  - Pod triagem-lab/sandbox-865b6874bf-896hk exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-896hk

The pod does not start: for 4 min, node triagem-worker2 has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "3c529034a7ed673778505b1ebeabb3a6da8e35ab0f4497cd1c7d9824feaa18a0": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-23T02:04:37Z`
- `evidence.json` `/collectedAt`: `2026-12-23T02:09:06Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands only read):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-896hk -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-896hk`

## Key facts

- 2026-12-22 23:04:37: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 23:04:37: condition Ready=False (ContainersNotReady)
- 2026-12-22 23:04:37: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:09:05: Pod/sandbox-865b6874bf-896hk: FailedCreatePodSandBox 21x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … c7d9824feaa18a0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 23:04:37
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-22 23:04:37, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 23:04:37 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 23:04:37 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:04:37 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:04:37 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 23:04:37 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:32 | kubelet is posting ready status |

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
| triagem-lab/startup-ccfb9f6d9-jg7bh | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-thssb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-mxkp8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-nplrf | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-fqzzm | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-896hk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-8xjnz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 23:04:22 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 23:04:32 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 23:04:37 | Pod/sandbox-865b6874bf-896hk | pod created |
| 2026-12-22 23:04:37 | Pod/sandbox-865b6874bf-896hk | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-896hk to triagem-worker2 |
| 2026-12-22 23:04:37 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "8b4186531add90312c45125189e37d24ed15445376ffc8db02ae0f03bf878490": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:04:37 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-896hk |
| 2026-12-22 23:04:50 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "99b10e8ae746cc1e03c7385df85c1bbbf5eeddc17333560418823d20fc46bdc2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:05 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "12d267859c442a478626cd208b15b4933a9729d29f037c11f115a1447cd13eb1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:17 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "460dc0429eab6110f579e371eb1a9433fc7a4a618a96197c276109182c9bd9da": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:30 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "037486a0f4507e0123695046f8829ca797ae1f4baf89aee3db0aaff121acdcfb": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:41 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "46b0fd29153da2ea5ec69911bf50a6e67c8111c0c9b67fe6f91d6cc7e771d234": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:05:54 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "56239ef27a695f371665d0b0c04ba00eacc239b804355ef5feb6797468ee21c8": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:06:07 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "719f9bc27d0f86da5b236c08ed860ff46c764220b50c836ff43ded6cb3afaff7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:06:19 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "750fa79bd03b6d8fa37589f816178751bedbcf0f18223268cde425fa2be9b894": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 23:09:05 | Pod/sandbox-865b6874bf-896hk | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "3c529034a7ed673778505b1ebeabb3a6da8e35ab0f4497cd1c7d9824feaa18a0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (12x, first at 2026-12-22 23:06:32) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
