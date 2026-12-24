# Evidence: pod triagem-lab/sandbox-865b6874bf-bqmfm

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:58:27
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0
- Target received: `triagem-lab/sandbox-865b6874bf-bqmfm`, resolved as Pod triagem-lab/sandbox-865b6874bf-bqmfm
  - Pod triagem-lab/sandbox-865b6874bf-bqmfm exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedCreatePodSandBox 26x on Pod/sandbox-865b6874bf-bqmfm, last at 2026-12-24 19:58:23
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2026-12-24 19:53:09: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-24 19:53:09: condition Ready=False (ContainersNotReady)
- 2026-12-24 19:53:09: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:58:23: Pod/sandbox-865b6874bf-bqmfm: FailedCreatePodSandBox 26x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … ebf22a3207e1e9c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-bqmfm

The pod does not start: for 5 min, node triagem-worker has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "0dda1d61d35832b82d685cb062d99a6b53bf11c59a6841fe6ebf22a3207e1e9c": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-24T22:53:09Z`
- `evidence.json` `/collectedAt`: `2026-12-24T22:58:27Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands only read):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-bqmfm -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-bqmfm`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 19:53:09
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-24 19:53:09, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-24 19:53:09 | no pod sandbox exists |
| Initialized | True |  | 2026-12-24 19:53:09 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:53:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:53:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:53:09 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 98 Mi | 1.7% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-qnjc4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-84mll | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-9l2r5 | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-jt9kp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/migration-t5jd2 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-bqmfm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-pt784 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:52:43 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 19:53:09 | Pod/sandbox-865b6874bf-bqmfm | pod created |
| 2026-12-24 19:53:09 | Pod/sandbox-865b6874bf-bqmfm | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-bqmfm to triagem-worker |
| 2026-12-24 19:53:09 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2162f91e250f869c49049654d261a29007b3a301819f604e9eff897afde4236c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:53:09 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-bqmfm |
| 2026-12-24 19:53:21 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c37e6a7aaaec2643c3efd9d80045aa82fafcaab5776e7f0ce555a285dbc8f8b8": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:53:36 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "a615e4dd697aa9269f2bee56dd6856586db70adbc360fdf14ecc01c44a0dec0e": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:53:47 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5b7fe08dfc4e64f9ed1127b999111cf8632a6abcd60d43ab0c12db2779983915": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:54:01 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "88688199f556594fc2b98a39f0bfea57a1cd31e5f504b41d7d4d97b58af3b98f": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:54:15 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "43a23f87e0e49efefe6c4c4f81f9af0c839c8aeecfcf0b26bd2d2360671923e4": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:54:26 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1e9fdd4ab4ac1efa64757b3c698ec133c1c5d4fbbb3d6e2255b60a9a899dc045": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:54:39 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "ede787e9094bf8174ba5a5e1d0679dd4552406561598cffa76b575e2ef4bbd94": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:54:51 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "b1780b13782ff4ef2b45e7757ad66cb7b2439116b3eb5f3e932eef47f60e732b": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-24 19:58:23 | Pod/sandbox-865b6874bf-bqmfm | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "0dda1d61d35832b82d685cb062d99a6b53bf11c59a6841fe6ebf22a3207e1e9c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (17x, first at 2026-12-24 19:55:02) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
