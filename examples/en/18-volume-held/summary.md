# Evidence: pod triagem-lab/volume-waiting

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:34:56
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `triagem-lab/volume-waiting`, resolved as Pod triagem-lab/volume-waiting
  - Pod triagem-lab/volume-waiting exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedAttachVolume 1x on Pod/volume-waiting, last at 2026-12-26 23:33:55
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2026-12-26 23:33:55: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-26 23:33:55: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:33:55: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:33:55: Pod/volume-waiting: FailedAttachVolume 1x; last message: Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### VolumeNotMounting: Pod/volume-waiting

The pod does not start, and has been waiting for volume triagem-held (PersistentVolumeClaim held) for 1 min: it is still attached to node triagem-worker2 for pod volume-holder, and that node lost contact with the control plane: Kubernetes keeps the volume there while that pod exists, because it cannot tell whether the node still writes to it.

Evidence:

- `evidence.json` `/events/4/message`: `Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder`
- `evidence.json` `/events/4/count`: `1`
- `evidence.json` `/pod/conditions/4/lastTransition`: `2026-12-27T02:33:55Z`
- `evidence.json` `/collectedAt`: `2026-12-27T02:34:56Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `evidence.json` `/pod/claims/0/volumeName`: `triagem-held`
- `evidence.json` `/pod/claims/0/heldBy/0/pod`: `volume-holder`
- `evidence.json` `/pod/claims/0/accessModes/0`: `ReadWriteOnce`
- `evidence.json` `/pod/claims/0/heldBy/0/node`: `triagem-worker2`
- `evidence.json` `/pod/claims/0/heldBy/0/nodeReady`: `Unknown`

Next steps (the commands shown only read; any change is up to you):

- see the node's conditions, taints and events: `kubectl describe node triagem-worker2`
- before anyone deletes pod volume-holder by force or marks the node as out of service, confirm that the machine is off, or two nodes may write to the same volume
- once the pod that used the volume is removed, Kubernetes takes about 6 minutes to release it from a node that lost contact
- see to which node it is attached: `kubectl get volumeattachment`
- see the volumes and the events of the pod: `kubectl -n triagem-lab describe pod volume-waiting`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 23:33:55

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (ContainerCreating) | false | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - logs: never started (ContainerCreating); no logs

### PersistentVolumeClaims

| Volume | Claim | Phase | StorageClass | Access modes | Requested | PersistentVolume |
|---|---|---|---|---|---|---|
| data | held | Bound | - | ReadWriteOnce | 1Gi | triagem-held |

- Volume triagem-held is still attached to node triagem-worker2 (Ready=Unknown), for pod volume-holder (Pending)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-26 23:33:55 | no pod sandbox exists |
| Initialized | True |  | 2026-12-26 23:33:55 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:33:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:33:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:33:55 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 275m | 6.9% | 0 | 0.0% |
| memory | 5.8 Gi | 290 Mi | 4.9% | 848 Mi | 14.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 28 | 25.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 7 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 7 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-waiting | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:33:55 | Pod/volume-waiting | pod created |
| 2026-12-26 23:33:55 | Pod/volume-waiting | [Normal] Scheduled: Successfully assigned triagem-lab/volume-waiting to triagem-worker |
| 2026-12-26 23:33:55 | Pod/volume-waiting | [Warning] FailedAttachVolume: Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
