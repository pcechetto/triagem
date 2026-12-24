# Evidence: pod triagem-lab/noprogram-595fddb85c-nxh4z

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 18:20:36
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1-5-g9eb7dea
- Target received: `triagem-lab/noprogram-595fddb85c-nxh4z`, resolved as Pod triagem-lab/noprogram-595fddb85c-nxh4z
  - Pod triagem-lab/noprogram-595fddb85c-nxh4z exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` StartError, exit 128, end 2026-12-24 18:19:03
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Failed 6x on Pod/noprogram-595fddb85c-nxh4z, last at 2026-12-24 18:19:03; BackOff 8x on Pod/noprogram-595fddb85c-nxh4z, last at 2026-12-24 18:20:27
- Log of `app`: empty
- Log of the previous run of `app`: empty

### Key facts

- 2026-12-24 18:19:03: container app: last termination StartError, exit 128; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-24 18:16:10: condition Ready=False (ContainersNotReady)
- 2026-12-24 18:16:10: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:20:27: Pod/noprogram-595fddb85c-nxh4z: BackOff 8x; last message: Back-off restarting failed container app in pod noprogram-595fddb85c-nxh4z_triagem-lab(bf115074-1d56-4ca6-87a4-968568b9a37e)
- 2026-12-24 18:19:03: Pod/noprogram-595fddb85c-nxh4z: Failed 6x; last message: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerNotStarting: Pod/noprogram-595fddb85c-nxh4z, container app

Container app does not start: the program "/app/server" is not in the container: the image does not have it, or a volume mounted over its directory hides it.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-nxh4z`
- check the path in the image, for example in its Dockerfile; a line of a shell, with cd or &&, needs sh -c before it
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 18:16:10
- Owner: Deployment/noprogram (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/noprogram-595fddb85c (revision 1, created at 2026-12-24 18:16:10, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | StartError, exit 128, end 2026-12-24 18:19:03 | cpu=10m, memory=8Mi | memory=32Mi |

- app, message of the last termination: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:11 |  |
| Initialized | True |  | 2026-12-24 18:16:10 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:16:10 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:16:10 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:16:10 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:10 | Pod/noprogram-595fddb85c-nxh4z | pod created |
| 2026-12-24 18:16:10 | Pod/noprogram-595fddb85c-nxh4z | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-nxh4z to triagem-worker |
| 2026-12-24 18:16:10 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-nxh4z |
| 2026-12-24 18:16:11 | Pod/noprogram-595fddb85c-nxh4z | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 18:16:22 | Pod/noprogram-595fddb85c-nxh4z | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.078s (10.93s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 18:19:03 | container/app | previous run ended: StartError, exit 128, end 2026-12-24 18:19:03 |
| 2026-12-24 18:19:03 | Pod/noprogram-595fddb85c-nxh4z | [Normal] Created: Container created (6x, first at 2026-12-24 18:16:22) |
| 2026-12-24 18:19:03 | Pod/noprogram-595fddb85c-nxh4z | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (6x, first at 2026-12-24 18:16:22) |
| 2026-12-24 18:19:03 | Pod/noprogram-595fddb85c-nxh4z | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 18:16:22) |
| 2026-12-24 18:20:27 | Pod/noprogram-595fddb85c-nxh4z | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-nxh4z_triagem-lab(bf115074-1d56-4ca6-87a4-968568b9a37e) (8x, first at 2026-12-24 18:16:23) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
