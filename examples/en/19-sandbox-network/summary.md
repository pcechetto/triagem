# Evidence: pod triagem-lab/sandbox-865b6874bf-gldcv

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 18:19:52
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.0
- Target received: `triagem-lab/sandbox-865b6874bf-gldcv`, resolved as Pod triagem-lab/sandbox-865b6874bf-gldcv
  - Pod triagem-lab/sandbox-865b6874bf-gldcv exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-gldcv

The pod does not start: for 2 min, node triagem-worker2 has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/14/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e872375a8e1e6454e114cf348108ae5ccebcf7e95dbe6b6efa55e243be7293d0": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-22T21:16:55Z`
- `evidence.json` `/collectedAt`: `2026-12-22T21:19:52Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands only read):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-gldcv -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-gldcv`

## Key facts

- 2026-12-22 18:16:55: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 18:16:55: condition Ready=False (ContainersNotReady)
- 2026-12-22 18:16:55: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 18:19:51: Pod/sandbox-865b6874bf-gldcv: FailedCreatePodSandBox 15x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … a55e243be7293d0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 18:16:55
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-22 18:16:55, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 18:16:55 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 18:16:55 |  |
| Ready | False | ContainersNotReady | 2026-12-22 18:16:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 18:16:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 18:16:55 |  |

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
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/exitszero-6765dbb7cb-sqcb6 | Running | 0/1 | 4 | Completed | 16 Mi |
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
| 2026-12-22 18:16:55 | Pod/sandbox-865b6874bf-gldcv | pod created |
| 2026-12-22 18:16:55 | Pod/sandbox-865b6874bf-gldcv | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-gldcv to triagem-worker2 |
| 2026-12-22 18:16:55 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a7edcf4a8987711c88278fc79cfca77653a37c0a6a040965eedd6b572cd53285": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:16:55 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-gldcv |
| 2026-12-22 18:17:07 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "6c0a385302c3186a1e08373f8cf27a6f933b5384dc62fd68087e5c8579adfa27": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:17:19 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d51a481c40e4286ed982106c598c5614b47e294d2e84ff008cbd5271b80168d7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:17:33 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "3af25690eb11249280403fa044ee03a5e4839705dccae9241df147ac12344a2d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:17:47 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "19ed8483d1365a6edae41af2f6eac6c966cb700e63430df7b09f8a3e35f75592": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:01 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2c09ed7fe44600c9b6b8194ca3ee220436bbc2a837a92d6cd2c89a6617eba5c0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:12 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "7f3ffe69b65edbd39e7e718ade070ca82b621bcea8f0748d9e6b849d696dd563": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:23 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c49ba5081b9e6eabcfcf353b074bb6b4eef051933ba07b908bba2bd0a0db7b8b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:18:37 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2b2141a66179ec6d6101d85ef17b6890ffeeed45421c48914c45984593c56f1c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-22 18:19:51 | Pod/sandbox-865b6874bf-gldcv | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "e872375a8e1e6454e114cf348108ae5ccebcf7e95dbe6b6efa55e243be7293d0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (6x, first at 2026-12-22 18:18:48) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
