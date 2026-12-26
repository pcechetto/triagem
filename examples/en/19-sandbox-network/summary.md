# Evidence: pod triagem-lab/sandbox-865b6874bf-ld7m2

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:09
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/sandbox-865b6874bf-ld7m2`, resolved as Pod triagem-lab/sandbox-865b6874bf-ld7m2
  - Pod triagem-lab/sandbox-865b6874bf-ld7m2 exists

## What was observed

- Phase: Pending, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedCreatePodSandBox 22x on Pod/sandbox-865b6874bf-ld7m2, last at 2026-12-26 16:07:58
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2026-12-26 16:03:32: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 16:03:32: condition Ready=False (ContainersNotReady)
- 2026-12-26 16:03:32: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:07:58: Pod/sandbox-865b6874bf-ld7m2: FailedCreatePodSandBox 22x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 85bd04d5d481a6d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-ld7m2

The pod does not start: for 4 min, node triagem-worker2 has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "dc98f4992284795cdb718852ab45e9aa34a8c04c5d0f738dd85bd04d5d481a6d": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2026-12-26T19:03:32Z`
- `evidence.json` `/collectedAt`: `2026-12-26T19:08:09Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands shown only read; any change is up to you):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-ld7m2 -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-ld7m2`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 16:03:32
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2026-12-26 16:03:32, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 16:03:32 | no pod sandbox exists |
| Initialized | True |  | 2026-12-26 16:03:32 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:03:32 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:03:32 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 16:03:32 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 310m | 7.8% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/rollout-657959664b-8mddt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-95kns | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bjr4f | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-f7xrb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gsnqj | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-hl76r | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tqzmb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-22blk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-pvddz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-9zt7k | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-h95fc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-d8qh7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-ghdrn | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-2xhjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-8p5hw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9qww9 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cdqtg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dbmg4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-g7mfh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-r7v8p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vkzvq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vzncs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-ld7m2 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fbrpq | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 16:03:32 | Pod/sandbox-865b6874bf-ld7m2 | pod created |
| 2026-12-26 16:03:32 | Pod/sandbox-865b6874bf-ld7m2 | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-ld7m2 to triagem-worker2 |
| 2026-12-26 16:03:32 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "85c67a00849724f626d5cceefd16457044d95a39e460b6ceb3d23cbcb2fc53c9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:03:32 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-ld7m2 |
| 2026-12-26 16:03:46 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "35c73e791eac3c244fc95d1bf5ea1264d4709e9a6124b55fe88a3071b7d3df70": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:03:57 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "976af4a41bc7ae5ce7e52f9e977b0fcf3accd731eb6988cb09690c3632476be0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:09 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "61154be2d7cee41c4bd0fef3eba26641a1931aac2c2d56b996cd8ad0339af868": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:20 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "089272748a5cf8990ffd0bd3ef3d231c18734354796bb017a8f6f91924b8ddd0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:32 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "dc3c3aeaba8007311359926ec1466f580f4188714bcae8cb53ac3e2922faee96": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:04:46 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "9b4b0055959b18617c87b966d99cc2a3569649a1bc54165681f9d3a850b7dedb": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:05:01 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c417b7ba606c85ab7499cedc55b9bcaa68983338099dfdc13527ef85ffa10aa6": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:05:13 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "75c19d9fa9f2cff8de3963e3f168e2053ed8c270befdc794af1bf4a1cad7cfbb": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2026-12-26 16:07:58 | Pod/sandbox-865b6874bf-ld7m2 | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "dc98f4992284795cdb718852ab45e9aa34a8c04c5d0f738dd85bd04d5d481a6d": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (13x, first at 2026-12-26 16:05:28) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
