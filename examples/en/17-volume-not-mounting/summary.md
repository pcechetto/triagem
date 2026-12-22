# Evidence: pod triagem-lab/volume-585856555d-4mbzw

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 20:21:22
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.1
- Target received: `triagem-lab/volume-585856555d-4mbzw`, resolved as Pod triagem-lab/volume-585856555d-4mbzw
  - Pod triagem-lab/volume-585856555d-4mbzw exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### VolumeNotMounting: Pod/volume-585856555d-4mbzw

The pod does not start, and has been waiting for volume reports for 4 min: path /srv/reports-that-do-not-exist does not exist on node triagem-worker2 (10 failed attempts).

Evidence:

- `evidence.json` `/events/4/message`: `MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv/reports-that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does …`
- `evidence.json` `/events/4/count`: `10`
- `evidence.json` `/pod/conditions/4/lastTransition`: `2026-12-22T23:16:55Z`
- `evidence.json` `/collectedAt`: `2026-12-22T23:21:22Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`

Next steps (the commands only read):

- on the node, check the path: it may be wrong in the spec, exist only on other nodes, or be on a disk that is not mounted
- see the volumes and the events of the pod: `kubectl -n triagem-lab describe pod volume-585856555d-4mbzw`

## Key facts

- 2026-12-22 20:16:55: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2026-12-22 20:16:55: condition Ready=False (ContainersNotReady)
- 2026-12-22 20:16:55: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 20:21:05: Pod/volume-585856555d-4mbzw: FailedMount 10x; last message: MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv … that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does not exist

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 20:16:55
- Owner: Deployment/volume (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/volume-585856555d (revision 1, created at 2026-12-22 20:16:55, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | False | PodSandboxNotReady | 2026-12-22 20:16:55 | no pod sandbox exists |
| Initialized | True |  | 2026-12-22 20:16:55 |  |
| Ready | False | ContainersNotReady | 2026-12-22 20:16:55 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 20:16:55 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 20:16:55 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 20:16:40 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 20:16:40 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 20:16:40 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 20:16:52 | kubelet is posting ready status |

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
| triagem-lab/startup-ccfb9f6d9-f8wb9 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-t2xxn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-dg4rf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-dfhfb | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-kst2j | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-6b7pn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-4mbzw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 20:16:42 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 20:16:52 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 20:16:55 | Pod/volume-585856555d-4mbzw | pod created |
| 2026-12-22 20:16:55 | Pod/volume-585856555d-4mbzw | [Normal] Scheduled: Successfully assigned triagem-lab/volume-585856555d-4mbzw to triagem-worker2 |
| 2026-12-22 20:16:55 | ReplicaSet/volume-585856555d | [Normal] SuccessfulCreate: Created pod: volume-585856555d-4mbzw |
| 2026-12-22 20:21:05 | Pod/volume-585856555d-4mbzw | [Warning] FailedMount: MountVolume.SetUp failed for volume "reports" : hostPath type check failed, /srv/reports-that-do-not-exist is not a directory, unable to determine its type: path "/srv/reports-that-do-not-exist" does not exist (10x, first at 2026-12-22 20:16:55) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
