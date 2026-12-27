# Evidence: pod triagem-lab/noprogram-595fddb85c-glxnz

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:14
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `triagem-lab/noprogram-595fddb85c-glxnz`, resolved as Pod triagem-lab/noprogram-595fddb85c-glxnz
  - Pod triagem-lab/noprogram-595fddb85c-glxnz exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `app` StartError, exit 128, end 2026-12-26 23:29:13
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Failed 7x on Pod/noprogram-595fddb85c-glxnz, last at 2026-12-26 23:29:13; BackOff 11x on Pod/noprogram-595fddb85c-glxnz, last at 2026-12-26 23:31:17
- Log of `app`: empty
- Log of the previous run of `app`: empty

### Key facts

- 2026-12-26 23:29:13: container app: last termination StartError, exit 128; 6 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 23:23:24: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:23:24: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:31:17: Pod/noprogram-595fddb85c-glxnz: BackOff 11x; last message: Back-off restarting failed container app in pod noprogram-595fddb85c-glxnz_triagem-lab(ede6ba47-65ae-4f52-b763-2da3db2ffb9d)
- 2026-12-26 23:29:13: Pod/noprogram-595fddb85c-glxnz: Failed 7x; last message: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerNotStarting: Pod/noprogram-595fddb85c-glxnz, container app

Container app does not start: the program "/app/server" is not in the container: the image does not have it, or a volume mounted over its directory hides it.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Next steps (the commands shown only read; any change is up to you):

- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-glxnz`
- check the path in the image, for example in its Dockerfile; a line of a shell, with cd or &&, needs sh -c before it
- compare with the image of the previous revisions: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 23:23:24
- Owner: Deployment/noprogram (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/noprogram-595fddb85c (revision 1, created at 2026-12-26 23:23:24, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | StartError, exit 128, end 2026-12-26 23:29:13 | cpu=10m, memory=8Mi | memory=32Mi |

- app, message of the last termination: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:24 |  |
| Initialized | True |  | 2026-12-26 23:23:24 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:24 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:24 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:23:24 |  |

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
| cpu | 4 | 270m | 6.8% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 6 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 6 | Error | 8 Mi |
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

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:23:24 | Pod/noprogram-595fddb85c-glxnz | pod created |
| 2026-12-26 23:23:24 | Pod/noprogram-595fddb85c-glxnz | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-glxnz to triagem-worker |
| 2026-12-26 23:23:24 | Pod/noprogram-595fddb85c-glxnz | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 23:23:24 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-glxnz |
| 2026-12-26 23:23:34 | Pod/noprogram-595fddb85c-glxnz | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 955ms (10.447s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 23:29:13 | container/app | previous run ended: StartError, exit 128, end 2026-12-26 23:29:13 |
| 2026-12-26 23:29:13 | Pod/noprogram-595fddb85c-glxnz | [Normal] Created: Container created (7x, first at 2026-12-26 23:23:34) |
| 2026-12-26 23:29:13 | Pod/noprogram-595fddb85c-glxnz | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (7x, first at 2026-12-26 23:23:34) |
| 2026-12-26 23:29:13 | Pod/noprogram-595fddb85c-glxnz | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, first at 2026-12-26 23:23:35) |
| 2026-12-26 23:31:17 | Pod/noprogram-595fddb85c-glxnz | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-glxnz_triagem-lab(ede6ba47-65ae-4f52-b763-2da3db2ffb9d) (11x, first at 2026-12-26 23:23:36) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
