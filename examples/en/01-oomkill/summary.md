# Evidence: pod triagem-lab/oomkill-7df4bd888d-7hdfv

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:41:20
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/oomkill-7df4bd888d-7hdfv`, resolved as Pod triagem-lab/oomkill-7df4bd888d-7hdfv
  - Pod triagem-lab/oomkill-7df4bd888d-7hdfv exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 4
- Last termination: `app` OOMKilled, exit 137, end 2027-01-01 22:40:10
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/oomkill-7df4bd888d-7hdfv, last at 2027-01-01 22:41:17
- Log of `app`: empty
- Log of the previous run of `app`: empty

### Key facts

- 2027-01-01 22:40:10: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2027-01-01 22:40:11: condition Ready=False (ContainersNotReady)
- 2027-01-01 22:40:11: condition ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:41:17: Pod/oomkill-7df4bd888d-7hdfv: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-7hdfv_triagem-lab(d14e5e3b-46c2-434c-ad0d-4ae552b3c007)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-7hdfv, container app

Container app was killed for using more memory than its limit (64Mi), 1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2027-01-02T01:40:10Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-7hdfv --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-7hdfv -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2027-01-01 22:38:38
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2027-01-01 22:38:38, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2027-01-01 22:40:10 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:38 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:40:11 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:40:11 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:38:38 |  |

## Pod's node: triagem-worker2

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
| cpu | 4 | 315m | 7.9% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-qkd54 | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-7hdfv | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| triagem-lab/rollout-657959664b-7bn9d | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7crb8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7wnw6 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7xsn7 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gvbxp | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kcgbf | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-w7pgf | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-2qqpf | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nwr2p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-fjxpq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-jlmk4 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-d2g65 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-442xf | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6dbnq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bzrtm | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cflcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kn5mc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qjrwq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xl6k4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zf66v | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-gfcfn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-6mvzp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2027-01-01 22:38:38 | Pod/oomkill-7df4bd888d-7hdfv | pod created |
| 2027-01-01 22:38:38 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7hdfv to triagem-worker2 |
| 2027-01-01 22:38:38 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7hdfv |
| 2027-01-01 22:38:39 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2027-01-01 22:38:43 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.578s (4.578s including waiting). Image size: 18585591 bytes. |
| 2027-01-01 22:40:10 | container/app | previous run started |
| 2027-01-01 22:40:10 | container/app | previous run ended: OOMKilled, exit 137, end 2027-01-01 22:40:10 |
| 2027-01-01 22:40:10 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Created: Container created (5x, first at 2027-01-01 22:38:43) |
| 2027-01-01 22:40:10 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Started: Container started (5x, first at 2027-01-01 22:38:43) |
| 2027-01-01 22:40:10 | Pod/oomkill-7df4bd888d-7hdfv | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2027-01-01 22:38:44) |
| 2027-01-01 22:41:17 | Pod/oomkill-7df4bd888d-7hdfv | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7hdfv_triagem-lab(d14e5e3b-46c2-434c-ad0d-4ae552b3c007) (6x, first at 2027-01-01 22:38:45) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
