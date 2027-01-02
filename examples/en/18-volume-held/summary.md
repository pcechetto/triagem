# Evidence: pod triagem-lab/volume-waiting

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:44:26
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/volume-waiting`, resolved as Pod triagem-lab/volume-waiting
  - Pod triagem-lab/volume-waiting exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedAttachVolume 1x on Pod/volume-waiting, last at 2027-01-01 22:43:11
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2027-01-01 22:43:11: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2027-01-01 22:43:11: condition Ready=False (ContainersNotReady)
- 2027-01-01 22:43:11: condition ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:43:11: Pod/volume-waiting: FailedAttachVolume 1x; last message: Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### VolumeNotMounting: Pod/volume-waiting

The pod does not start, and has been waiting for volume triagem-held (PersistentVolumeClaim held) for 1 min: it is still attached to node triagem-worker2 for pod volume-holder, and that node lost contact with the control plane: Kubernetes keeps the volume there while that pod exists, because it cannot tell whether the node still writes to it.

Evidence:

- `evidence.json` `/events/3/message`: `Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder`
- `evidence.json` `/events/3/count`: `1`
- `evidence.json` `/pod/conditions/4/lastTransition`: `2027-01-02T01:43:11Z`
- `evidence.json` `/collectedAt`: `2027-01-02T01:44:26Z`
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
- Created at: 2027-01-01 22:43:11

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2027-01-01 22:43:11 | no pod sandbox exists |
| Initialized | True |  | 2027-01-01 22:43:11 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:43:11 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:43:11 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:43:11 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 265m | 6.6% | 0 | 0.0% |
| memory | 5.8 Gi | 290 Mi | 4.9% | 880 Mi | 14.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 28 | 25.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-bvtsv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/liveness-7b94f5649c-lqs8q | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-8cz5m | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-5cc5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-4k4ts | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fhbnv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fm882 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-j66jn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-twmr8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-x7np4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-zttfq | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-6nx9p | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-bpm4q | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-4b8rk | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9v48h | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f465l | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gsbmb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-h4k75 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lfgc7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lwlns | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rbhcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rk6wc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rpqc4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rzfdg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-sl2w4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-wbb8t | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/volume-waiting | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2027-01-01 22:43:11 | Pod/volume-waiting | pod created |
| 2027-01-01 22:43:11 | Pod/volume-waiting | [Normal] Scheduled: Successfully assigned triagem-lab/volume-waiting to triagem-worker |
| 2027-01-01 22:43:11 | Pod/volume-waiting | [Warning] FailedAttachVolume: Waiting for detach for volume "triagem-held" Volume is already used by pod(s) volume-holder |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
