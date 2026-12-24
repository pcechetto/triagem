# Evidence: pod triagem-lab/noprogram-595fddb85c-skjjd

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 12:28:23
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.12.0-12-g94a8f86
- Target received: `triagem-lab/noprogram-595fddb85c-skjjd`, resolved as Pod triagem-lab/noprogram-595fddb85c-skjjd
  - Pod triagem-lab/noprogram-595fddb85c-skjjd exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerNotStarting: Pod/noprogram-595fddb85c-skjjd, container app

Container app does not start: the program "/app/server" is not in the container: the image does not have it, or a volume mounted over its directory hides it.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-skjjd`
- check the path in the image, for example in its Dockerfile; a line of a shell, with cd or &&, needs sh -c before it
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Key facts

- 2026-12-24 12:27:11: container app: last termination StartError, exit 128; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-24 12:24:18: condition Ready=False (ContainersNotReady)
- 2026-12-24 12:24:18: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 12:28:22: Pod/noprogram-595fddb85c-skjjd: BackOff 7x; last message: Back-off restarting failed container app in pod noprogram-595fddb85c-skjjd_triagem-lab(1e32c925-fcf3-46a3-a434-9bd0bbcc064e)
- 2026-12-24 12:27:11: Pod/noprogram-595fddb85c-skjjd: Failed 6x; last message: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 12:24:18
- Owner: Deployment/noprogram (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/noprogram-595fddb85c (revision 1, created at 2026-12-24 12:24:18, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | StartError, exit 128, end 2026-12-24 12:27:11 | cpu=10m, memory=8Mi | memory=32Mi |

- app, message of the last termination: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 12:24:18 |  |
| Initialized | True |  | 2026-12-24 12:24:18 |  |
| Ready | False | ContainersNotReady | 2026-12-24 12:24:18 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 12:24:18 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 12:24:18 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 12:11:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 12:11:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 12:11:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 12:11:49 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 114 Mi | 1.9% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-skjjd | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6krcc | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-66wch | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kc8t9 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-2hxzd | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-mmzz2 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 12:11:39 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 12:11:49 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 12:24:18 | Pod/noprogram-595fddb85c-skjjd | pod created |
| 2026-12-24 12:24:18 | Pod/noprogram-595fddb85c-skjjd | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-skjjd to triagem-worker |
| 2026-12-24 12:24:18 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-skjjd |
| 2026-12-24 12:27:11 | container/app | previous run ended: StartError, exit 128, end 2026-12-24 12:27:11 |
| 2026-12-24 12:27:11 | Pod/noprogram-595fddb85c-skjjd | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, first at 2026-12-24 12:24:18) |
| 2026-12-24 12:27:11 | Pod/noprogram-595fddb85c-skjjd | [Normal] Created: Container created (6x, first at 2026-12-24 12:24:18) |
| 2026-12-24 12:27:11 | Pod/noprogram-595fddb85c-skjjd | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (6x, first at 2026-12-24 12:24:18) |
| 2026-12-24 12:28:22 | Pod/noprogram-595fddb85c-skjjd | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-skjjd_triagem-lab(1e32c925-fcf3-46a3-a434-9bd0bbcc064e) (7x, first at 2026-12-24 12:24:20) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
