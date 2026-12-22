# Evidence: pod triagem-lab/oomkill-7df4bd888d-z776f

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 20:21:21
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-z776f, container app

Container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-22T23:21:19Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-z776f --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-z776f -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-22 20:21:19: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-22 20:21:20: container app terminated: OOMKilled, exit 137
- 2026-12-22 20:21:21: condition Ready=False (ContainersNotReady)
- 2026-12-22 20:21:21: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 20:21:21: Pod/oomkill-7df4bd888d-z776f: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-z776f_triagem-lab(21982d2e-ac33-430e-a4ad-6e782f12499b)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 20:21:15
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-22 20:16:54, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-22 20:21:20 | false | 1 | OOMKilled, exit 137, end 2026-12-22 20:21:19 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 20:21:15 |  |
| Initialized | True |  | 2026-12-22 20:21:15 |  |
| Ready | False | ContainersNotReady | 2026-12-22 20:21:21 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 20:21:21 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 20:21:15 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 20:16:40 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 20:16:40 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 20:16:40 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 20:16:51 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-h2kwl | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-q6jxv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-cllsk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-z776f | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-mp54l | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-xttzw | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 20:16:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 20:16:51 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 20:16:54 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-tkp9t |
| 2026-12-22 20:21:15 | Pod/oomkill-7df4bd888d-z776f | pod created |
| 2026-12-22 20:21:15 | Pod/oomkill-7df4bd888d-z776f | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-z776f to triagem-worker |
| 2026-12-22 20:21:15 | Pod/oomkill-7df4bd888d-z776f | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 20:21:15 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-z776f |
| 2026-12-22 20:21:19 | container/app | previous run started |
| 2026-12-22 20:21:19 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-22 20:21:19 |
| 2026-12-22 20:21:19 | Pod/oomkill-7df4bd888d-z776f | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.375s (4.375s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 20:21:20 | container/app | ended: OOMKilled, exit 137, end 2026-12-22 20:21:20 |
| 2026-12-22 20:21:20 | Pod/oomkill-7df4bd888d-z776f | [Normal] Created: Container created (2x, first at 2026-12-22 20:21:19) |
| 2026-12-22 20:21:20 | Pod/oomkill-7df4bd888d-z776f | [Normal] Started: Container started (2x, first at 2026-12-22 20:21:19) |
| 2026-12-22 20:21:20 | Pod/oomkill-7df4bd888d-z776f | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-22 20:21:21 | Pod/oomkill-7df4bd888d-z776f | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-z776f_triagem-lab(21982d2e-ac33-430e-a4ad-6e782f12499b) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- previous log of container app unavailable: unable to retrieve container logs for containerd://573431d2782d4d13c42e0a3b6d28b989a35ea9fe3e9313b240c18ae44a510e33

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
