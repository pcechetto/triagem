# Evidence: pod triagem-lab/noprogram-595fddb85c-l2dr6

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 15:38:48
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/noprogram-595fddb85c-l2dr6`, resolved as Pod triagem-lab/noprogram-595fddb85c-l2dr6
  - Pod triagem-lab/noprogram-595fddb85c-l2dr6 exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` StartError, exit 128, end 2026-12-26 15:37:29
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Failed 6x on Pod/noprogram-595fddb85c-l2dr6, last at 2026-12-26 15:37:29; BackOff 8x on Pod/noprogram-595fddb85c-l2dr6, last at 2026-12-26 15:38:39
- Log of `app`: empty
- Log of the previous run of `app`: empty

### Key facts

- 2026-12-26 15:37:29: container app: last termination StartError, exit 128; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 15:34:26: condition Ready=False (ContainersNotReady)
- 2026-12-26 15:34:26: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:38:39: Pod/noprogram-595fddb85c-l2dr6: BackOff 8x; last message: Back-off restarting failed container app in pod noprogram-595fddb85c-l2dr6_triagem-lab(2a556cef-ac41-4af8-b47d-daecc1d1c96f)
- 2026-12-26 15:37:29: Pod/noprogram-595fddb85c-l2dr6: Failed 6x; last message: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerNotStarting: Pod/noprogram-595fddb85c-l2dr6, container app

Container app does not start: the program "/app/server" is not in the container: the image does not have it, or a volume mounted over its directory hides it.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands shown only read; any change is up to you):

- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-l2dr6`
- check the path in the image, for example in its Dockerfile; a line of a shell, with cd or &&, needs sh -c before it
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 15:34:26
- Owner: Deployment/noprogram (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/noprogram-595fddb85c (revision 1, created at 2026-12-26 15:34:26, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | StartError, exit 128, end 2026-12-26 15:37:29 | cpu=10m, memory=8Mi | memory=32Mi |

- app, message of the last termination: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:34:26 |  |
| Initialized | True |  | 2026-12-26 15:34:26 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:34:26 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:34:26 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 15:34:26 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:19 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-x76wk | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-hz8vk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-l2dr6 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-f7trb | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-xs9h2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5tzrj | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kccdc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 15:34:09 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 15:34:19 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 15:34:26 | Pod/noprogram-595fddb85c-l2dr6 | pod created |
| 2026-12-26 15:34:26 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-l2dr6 to triagem-worker2 |
| 2026-12-26 15:34:26 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 15:34:26 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-l2dr6 |
| 2026-12-26 15:34:36 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.006s (10.405s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 15:37:29 | container/app | previous run ended: StartError, exit 128, end 2026-12-26 15:37:29 |
| 2026-12-26 15:37:29 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Created: Container created (6x, first at 2026-12-26 15:34:36) |
| 2026-12-26 15:37:29 | Pod/noprogram-595fddb85c-l2dr6 | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (6x, first at 2026-12-26 15:34:36) |
| 2026-12-26 15:37:29 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-26 15:34:37) |
| 2026-12-26 15:38:39 | Pod/noprogram-595fddb85c-l2dr6 | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-l2dr6_triagem-lab(2a556cef-ac41-4af8-b47d-daecc1d1c96f) (8x, first at 2026-12-26 15:34:38) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
