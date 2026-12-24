# Evidence: pod triagem-lab/sandbox-865b6874bf-64r9d

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 13:31:47
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.0
- Target received: `triagem-lab/sandbox-865b6874bf-64r9d`, resolved as Pod triagem-lab/sandbox-865b6874bf-64r9d
  - Pod triagem-lab/sandbox-865b6874bf-64r9d exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-64r9d

The pod does not start: for 2 min, node triagem-worker has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "82861def5f440daed8c2eb4acdd483f3b707bf97bdd1073e2604bb6c3937580f": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T16:28:56Z`
- `evidence.json` `/collectedAt`: `2026-12-24T16:31:47Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands only read):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-64r9d -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-64r9d`

## Key facts

- 2026-12-24 13:28:56: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 13:28:56: condition Ready=False (ContainersNotReady)
- 2026-12-24 13:28:56: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 13:31:41: Pod/sandbox-865b6874bf-64r9d: FailedCreatePodSandBox 13x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 604bb6c3937580f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 13:28:56
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-24 13:28:56, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 13:28:56 | no pod sandbox exists |
| Initialized | True |  | 2026-12-24 13:28:56 |  |
| Ready | False | ContainersNotReady | 2026-12-24 13:28:56 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 13:28:56 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 13:28:56 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 13:28:38 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 13:28:38 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 13:28:38 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 13:28:51 | kubelet is posting ready status |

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
| triagem-lab/noprogram-595fddb85c-2jz4v | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-kcg94 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c9wps | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pdczn | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-w8fgz | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-pm8gv | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-64r9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-22vch | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 13:28:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 13:28:51 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 13:28:56 | Pod/sandbox-865b6874bf-64r9d | pod created |
| 2026-12-24 13:28:56 | Pod/sandbox-865b6874bf-64r9d | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-64r9d to triagem-worker |
| 2026-12-24 13:28:56 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "986d0b46c352db5ca55cda8ebd066824cf06f417ca4331f710778029ba6f29e7": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:28:56 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-64r9d |
| 2026-12-24 13:29:09 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "03b5f6a00e3ed0be80ff76bb0b3a655457abf679d19e6e9ef59a73e8050fc563": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:29:23 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "587082ce97f9573bfaf3b1db4f8c3b6329a1160279a9c8dc69fd92ec0582bfd2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:29:35 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "43ff08d4a53f7ee6be8ab213d1f383578814740251e832397ad8118fbd885e67": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:29:50 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a4225fd210fa50294a7d0037bf98b15946d9adff4ad93c955f26881265d357d1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:04 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ba6192347ea6f2e793e30df6c607b56a3d590c4df9a67327d9c9bde2f0350314": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:15 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d87e0caf70c6ed946571be15ee7a04f1215c1819ee7ec6386a518f1955bcdb0e": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:30 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "abdbe3eebb75af5f1c6a11b5e43e71a8f858b71a12a3b57b26ba0b440a39d360": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:30:45 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a245a9cf386c2b7ae66ad1935e685b226e79e5384b46d198e75320db277a249b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 13:31:41 | Pod/sandbox-865b6874bf-64r9d | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "82861def5f440daed8c2eb4acdd483f3b707bf97bdd1073e2604bb6c3937580f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (4x, first at 2026-12-24 13:31:00) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
