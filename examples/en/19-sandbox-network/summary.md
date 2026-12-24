# Evidence: pod triagem-lab/sandbox-865b6874bf-nv55z

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-23 23:11:14
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.12.0
- Target received: `triagem-lab/sandbox-865b6874bf-nv55z`, resolved as Pod triagem-lab/sandbox-865b6874bf-nv55z
  - Pod triagem-lab/sandbox-865b6874bf-nv55z exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-nv55z

The pod does not start: for 3 min, node triagem-worker has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c7d2100e6ede21e248aefd5248cb46ab9d1a6a03bafbf40108a785fdb8758d6c": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T02:08:09Z`
- `evidence.json` `/collectedAt`: `2026-12-24T02:11:14Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands only read):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-nv55z -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-nv55z`

## Key facts

- 2026-12-23 23:08:09: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-23 23:08:09: condition Ready=False (ContainersNotReady)
- 2026-12-23 23:08:09: condition ContainersReady=False (ContainersNotReady)
- 2026-12-23 23:11:02: Pod/sandbox-865b6874bf-nv55z: FailedCreatePodSandBox 15x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 8a785fdb8758d6c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-23 23:08:09
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-23 23:08:09, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-23 23:08:09 | no pod sandbox exists |
| Initialized | True |  | 2026-12-23 23:08:09 |  |
| Ready | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-23 23:08:09 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 23:07:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 23:07:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 23:07:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 23:08:04 | kubelet is posting ready status |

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
| triagem-lab/startup-ccfb9f6d9-57cl4 | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-cvrbv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-bbtmq | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-v5q5r | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-ll7df | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-nv55z | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-2cvrj | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-23 23:07:54 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-23 23:08:04 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-23 23:08:09 | Pod/sandbox-865b6874bf-nv55z | pod created |
| 2026-12-23 23:08:09 | Pod/sandbox-865b6874bf-nv55z | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-nv55z to triagem-worker |
| 2026-12-23 23:08:09 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-nv55z |
| 2026-12-23 23:08:10 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "805de93885db3f97a1244db6aead213fb5dae28bb0e673f4f44b255585974742": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:20 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5a2aeef44eb60dc7daaf08f779db4506c3f796f89440cf1bf8781df7ea82d298": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:33 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9f10e72d1111562773638ae064dee7066be3eb0447b7805c32d2d289b89fa1b3": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:47 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9c9ef07057a9cfc8a3fc0a39ae8086453380a3a81d952e137e41c264f3a2072f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:08:58 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "813e62b3f18b65db168c43f0f711ee7ba1fc0e1ea4fa06a9a87b41646a7d99a2": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:11 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2cd7935261772a6958b994fd04fe2873f619e403dd8256f2fe0903e19759fb9c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:23 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c851b8252bb725b775f2374fe0c20960ea303eff46f72ffa76733324add2a46d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:36 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "184751ec48023db67f5ab578a45631cdbfdd9a66d454846829b292810fa03832": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:09:49 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "cca7f33ec5f8b3616f54d300b7752d1ea39be129d2b5130b26d46716f099e7b4": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-23 23:11:02 | Pod/sandbox-865b6874bf-nv55z | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c7d2100e6ede21e248aefd5248cb46ab9d1a6a03bafbf40108a785fdb8758d6c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (6x, first at 2026-12-23 23:10:00) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
