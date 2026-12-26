# Evidence: pod triagem-lab/sandbox-865b6874bf-j5fbw

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 17:49:55
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.17.0
- Target received: `triagem-lab/sandbox-865b6874bf-j5fbw`, resolved as Pod triagem-lab/sandbox-865b6874bf-j5fbw
  - Pod triagem-lab/sandbox-865b6874bf-j5fbw exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedCreatePodSandBox 22x on Pod/sandbox-865b6874bf-j5fbw, last at 2026-12-26 17:49:51
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2026-12-26 17:45:22: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 17:45:22: condition Ready=False (ContainersNotReady)
- 2026-12-26 17:45:22: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:49:51: Pod/sandbox-865b6874bf-j5fbw: FailedCreatePodSandBox 22x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 37f59dfa73d55bd": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-j5fbw

The pod does not start: for 4 min, node triagem-worker has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9da8f9e2e9bb8c879f6f8d973ed7b5bebabfd3878ef27e61137f59dfa73d55bd": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-26T20:45:22Z`
- `evidence.json` `/collectedAt`: `2026-12-26T20:49:55Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands shown only read; any change is up to you):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-j5fbw -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-j5fbw`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 17:45:22
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-26 17:45:22, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 17:45:22 | no pod sandbox exists |
| Initialized | True |  | 2026-12-26 17:45:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:45:22 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:45:22 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 17:45:22 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 320m | 8.0% | 0 | 0.0% |
| memory | 5.8 Gi | 290 Mi | 4.9% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 25 | 22.7% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-bvdr9 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-bjgs2 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bnsw4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gtnp2 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-ll45p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s8x5n | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-t24xx | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xglch | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-np86q | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-b88zv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-6sdhz | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-z6794 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-6gfvv | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-hxdjf | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-2xbbv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6zjlt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-75hqh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-8kf9c | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n6dj4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pgr2t | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qmphg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qtjn6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zh7bj | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-j5fbw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-gkhrr | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 17:45:22 | Pod/sandbox-865b6874bf-j5fbw | pod created |
| 2026-12-26 17:45:22 | Pod/sandbox-865b6874bf-j5fbw | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-j5fbw to triagem-worker |
| 2026-12-26 17:45:22 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "bac6cbaa50ffd4b5d97f224863b66f1b5c51d04bcdf3134b0b7148f8c352e87b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:45:22 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-j5fbw |
| 2026-12-26 17:45:36 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d6d174d5c2b7ba141519d0c19be885eb1a9ca95141820cdd48868c9d928c44aa": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:45:51 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "f5be2b637743c30335a6b8b3edda8d4bee14b5991b9cc1af65c9702c1dc61bc9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:46:06 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "246fe486b9fae78fc31010199ca96236c8b5fbc1e3d2ed3f952e78db9a5f45c5": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:46:20 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2c6614645901be9d7ce537ab9215d61540fd0aaa599b7aee471d2c12294977de": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:46:34 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "4499997285290349d15daffbfd2b1fcfbd05e6b53e6d7ed3804ee2ce44231a6d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:46:46 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9179543f6b10f31627065c0630c73afea9465832c1cf94eeb19af69aaf29ff8f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:46:59 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "34cbf61cd63c4e220dd04b5b05038feebaf6543cdd1ffbd0cfb035ecec5ae8c3": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:47:12 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d5e9cdef68b02bf5ad422e9830d5f674fea98294b3c697e06d27fb5017e74a7f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 17:49:51 | Pod/sandbox-865b6874bf-j5fbw | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9da8f9e2e9bb8c879f6f8d973ed7b5bebabfd3878ef27e61137f59dfa73d55bd": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (13x, first at 2026-12-26 17:47:23) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
