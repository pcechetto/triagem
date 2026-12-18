# Evidence: pod triagem-lab/oomkill-7df4bd888d-64vml

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-18 19:27:07
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.6.0
- Target received: `triagem-lab/oomkill-7df4bd888d-64vml`, resolved as Pod triagem-lab/oomkill-7df4bd888d-64vml
  - Pod triagem-lab/oomkill-7df4bd888d-64vml exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-64vml, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-64vml --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-64vml -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-18 19:26:00: container app: last termination OOMKilled, exit 137; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-18 19:26:01: condition Ready=False (ContainersNotReady)
- 2026-12-18 19:26:01: condition ContainersReady=False (ContainersNotReady)
- 2026-12-18 19:27:04: Pod/oomkill-7df4bd888d-64vml: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-64vml_triagem-lab(5c916140-e9a5-4d08-a76e-365af733689c)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-18 19:22:58
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-18 19:22:58, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | OOMKilled, exit 137, end 2026-12-18 19:26:00 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 19:22:59 |  |
| Initialized | True |  | 2026-12-18 19:22:58 |  |
| Ready | False | ContainersNotReady | 2026-12-18 19:26:01 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 19:26:01 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-18 19:22:58 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 19:22:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 19:22:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 19:22:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 19:22:53 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-64vml | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-xq5gg | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-6tmgn | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-wnnx6 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-gk7fq | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-18 19:22:41 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-18 19:22:43 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 19:22:53 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 19:22:58 | Pod/oomkill-7df4bd888d-64vml | pod created |
| 2026-12-18 19:22:58 | Pod/oomkill-7df4bd888d-64vml | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-64vml to triagem-worker2 |
| 2026-12-18 19:22:58 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-64vml |
| 2026-12-18 19:22:59 | Pod/oomkill-7df4bd888d-64vml | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-18 19:23:04 | Pod/oomkill-7df4bd888d-64vml | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.843s (4.843s including waiting). Image size: 18585591 bytes. |
| 2026-12-18 19:26:00 | container/app | previous run started |
| 2026-12-18 19:26:00 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-18 19:26:00 |
| 2026-12-18 19:26:00 | Pod/oomkill-7df4bd888d-64vml | [Normal] Created: Container created (6x, first at 2026-12-18 19:23:04) |
| 2026-12-18 19:26:00 | Pod/oomkill-7df4bd888d-64vml | [Normal] Started: Container started (6x, first at 2026-12-18 19:23:04) |
| 2026-12-18 19:26:00 | Pod/oomkill-7df4bd888d-64vml | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-18 19:23:04) |
| 2026-12-18 19:27:04 | Pod/oomkill-7df4bd888d-64vml | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-64vml_triagem-lab(5c916140-e9a5-4d08-a76e-365af733689c) (7x, first at 2026-12-18 19:23:05) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
