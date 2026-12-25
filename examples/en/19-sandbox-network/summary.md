# Evidence: pod triagem-lab/sandbox-865b6874bf-m7kjn

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 07:49:29
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.0
- Target received: `triagem-lab/sandbox-865b6874bf-m7kjn`, resolved as Pod triagem-lab/sandbox-865b6874bf-m7kjn
  - Pod triagem-lab/sandbox-865b6874bf-m7kjn exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedCreatePodSandBox 22x on Pod/sandbox-865b6874bf-m7kjn, last at 2026-12-25 07:49:26
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2026-12-25 07:44:49: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-25 07:44:49: condition Ready=False (ContainersNotReady)
- 2026-12-25 07:44:49: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:49:26: Pod/sandbox-865b6874bf-m7kjn: FailedCreatePodSandBox 22x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … c606b797fbee114": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-m7kjn

The pod does not start: for 4 min, node triagem-worker has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2410d4b4f07497d105520e161121073335fec3a8560e38ca5c606b797fbee114": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-25T10:44:49Z`
- `evidence.json` `/collectedAt`: `2026-12-25T10:49:29Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands shown only read; any change is up to you):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-m7kjn -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-m7kjn`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-25 07:44:49
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-25 07:44:49, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-25 07:44:49 | no pod sandbox exists |
| Initialized | True |  | 2026-12-25 07:44:49 |  |
| Ready | False | ContainersNotReady | 2026-12-25 07:44:49 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:44:49 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 07:44:49 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:43 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-8n95c | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-wv5mt | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-czfkn | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-6kqdj | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-gjnf5 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-mlsr9 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-m7kjn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 07:44:33 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 07:44:43 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 07:44:49 | Pod/sandbox-865b6874bf-m7kjn | pod created |
| 2026-12-25 07:44:49 | Pod/sandbox-865b6874bf-m7kjn | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-m7kjn to triagem-worker |
| 2026-12-25 07:44:49 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9135acfd864d328f6d90e53e652405fa31b590b0ac941f652a9e5a4bf7e5ff14": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:44:49 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-m7kjn |
| 2026-12-25 07:44:59 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "3d69fe83dc86d339c9c969ae877643778281d929384c9b6c99fe1802bf54e7de": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:45:12 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a040dbfa33d90662bfdffa6c53c6b4e0291dc983a9a3d2453cebd66b10141d61": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:45:24 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "7473f141cf0bad7b828914db22dbcb5069701a68d23e1f4bd17156bef985cdc0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:45:36 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "98896dc1acaf01da8f66b954b61a0293e0e990d98f24b7a3fd8814bf58f22e54": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:45:49 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "b02f7c3f0c61b954648c10034aa2aad8649679d176e29145d3ceb42709f37a3f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:46:04 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "b5007862b595c4bdcf32ae3308ce173cac7865e66cdbc8b0d5034f5b6a2a179c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:46:19 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "00ac6a397098a80b5a374b0b6ef131e2c40c6954b9f38d1b7ef9a32e38858447": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:46:32 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2a92aa883d77bff037f1094847b80617fd915a92f6f9ac6decf1af6ba6d804c9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-25 07:49:26 | Pod/sandbox-865b6874bf-m7kjn | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2410d4b4f07497d105520e161121073335fec3a8560e38ca5c606b797fbee114": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (13x, first at 2026-12-25 07:46:45) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
