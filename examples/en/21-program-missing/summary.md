# Evidence: pod triagem-lab/noprogram-595fddb85c-477bg

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 16:30:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1
- Target received: `triagem-lab/noprogram-595fddb85c-477bg`, resolved as Pod triagem-lab/noprogram-595fddb85c-477bg
  - Pod triagem-lab/noprogram-595fddb85c-477bg exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerNotStarting: Pod/noprogram-595fddb85c-477bg, container app

Container app does not start: the program "/app/server" is not in the container: the image does not have it, or a volume mounted over its directory hides it.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-477bg`
- check the path in the image, for example in its Dockerfile; a line of a shell, with cd or &&, needs sh -c before it
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Key facts

- 2026-12-24 16:29:30: container app: last termination StartError, exit 128; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-24 16:26:37: condition Ready=False (ContainersNotReady)
- 2026-12-24 16:26:37: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:30:35: Pod/noprogram-595fddb85c-477bg: BackOff 8x; last message: Back-off restarting failed container app in pod noprogram-595fddb85c-477bg_triagem-lab(61fc5290-3ee8-424b-9dbe-76d2f055cbed)
- 2026-12-24 16:29:30: Pod/noprogram-595fddb85c-477bg: Failed 6x; last message: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 16:26:37
- Owner: Deployment/noprogram (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/noprogram-595fddb85c (revision 1, created at 2026-12-24 16:26:37, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | StartError, exit 128, end 2026-12-24 16:29:30 | cpu=10m, memory=8Mi | memory=32Mi |

- app, message of the last termination: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 16:26:38 |  |
| Initialized | True |  | 2026-12-24 16:26:37 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:26:37 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:26:37 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 16:26:37 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:31 | kubelet is posting ready status |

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
| triagem-lab/noprogram-595fddb85c-477bg | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-l5mt8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-p9lnk | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-7hksq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-7zzw7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-cph4f | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-dc9nz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-wf577 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 16:26:19 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-24 16:26:21 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 16:26:31 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 16:26:37 | Pod/noprogram-595fddb85c-477bg | pod created |
| 2026-12-24 16:26:37 | Pod/noprogram-595fddb85c-477bg | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-477bg to triagem-worker2 |
| 2026-12-24 16:26:37 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-477bg |
| 2026-12-24 16:26:38 | Pod/noprogram-595fddb85c-477bg | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 16:26:51 | Pod/noprogram-595fddb85c-477bg | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 999ms (13.871s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 16:29:30 | container/app | previous run ended: StartError, exit 128, end 2026-12-24 16:29:30 |
| 2026-12-24 16:29:30 | Pod/noprogram-595fddb85c-477bg | [Normal] Created: Container created (6x, first at 2026-12-24 16:26:51) |
| 2026-12-24 16:29:30 | Pod/noprogram-595fddb85c-477bg | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (6x, first at 2026-12-24 16:26:51) |
| 2026-12-24 16:29:30 | Pod/noprogram-595fddb85c-477bg | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 16:26:52) |
| 2026-12-24 16:30:35 | Pod/noprogram-595fddb85c-477bg | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-477bg_triagem-lab(61fc5290-3ee8-424b-9dbe-76d2f055cbed) (8x, first at 2026-12-24 16:26:53) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
