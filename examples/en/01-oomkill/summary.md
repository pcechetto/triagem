# Evidence: pod triagem-lab/oomkill-7df4bd888d-r94lq

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 18:35:39
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.3.0-1-g09a384e-dirty
- Target received: `triagem-lab/oomkill-7df4bd888d-r94lq`, resolved as Pod triagem-lab/oomkill-7df4bd888d-r94lq
  - Pod triagem-lab/oomkill-7df4bd888d-r94lq exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-r94lq, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-r94lq --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-r94lq -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-16 18:34:08: container app: last termination OOMKilled, exit 137; 5 restart(s)
- 2026-12-16 18:35:38: container app terminated: OOMKilled, exit 137
- 2026-12-16 18:35:38: condition Ready=False (ContainersNotReady)
- 2026-12-16 18:35:38: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 18:35:38: Pod/oomkill-7df4bd888d-r94lq: BackOff 5x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-r94lq_triagem-lab(b471e374-7a74-4b7f-be18-d0936c2c05af)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 18:32:43
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 18:28:04, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-16 18:35:38 | false | 5 | OOMKilled, exit 137, end 2026-12-16 18:34:08 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 18:32:44 |  |
| Initialized | True |  | 2026-12-16 18:32:43 |  |
| Ready | False | ContainersNotReady | 2026-12-16 18:35:38 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 18:35:38 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 18:32:43 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 18:28:01 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 18:28:01 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 18:28:01 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 18:28:12 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 82 Mi | 1.4% | 64 Mi | 1.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 3 | 2.7% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-r94lq | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-4dsrl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-qlgqz | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 18:28:02 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 18:28:04 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hscd4 |
| 2026-12-16 18:28:12 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 18:32:43 | Pod/oomkill-7df4bd888d-r94lq | pod created |
| 2026-12-16 18:32:43 | Pod/oomkill-7df4bd888d-r94lq | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-r94lq to triagem-worker2 |
| 2026-12-16 18:32:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-r94lq |
| 2026-12-16 18:32:44 | Pod/oomkill-7df4bd888d-r94lq | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 18:32:48 | Pod/oomkill-7df4bd888d-r94lq | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.239s (4.239s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 18:34:07 | container/app | previous run started |
| 2026-12-16 18:34:08 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 18:34:08 |
| 2026-12-16 18:35:37 | Pod/oomkill-7df4bd888d-r94lq | [Normal] Created: Container created (6x, first at 2026-12-16 18:32:48) |
| 2026-12-16 18:35:37 | Pod/oomkill-7df4bd888d-r94lq | [Normal] Started: Container started (6x, first at 2026-12-16 18:32:48) |
| 2026-12-16 18:35:37 | Pod/oomkill-7df4bd888d-r94lq | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 18:32:49) |
| 2026-12-16 18:35:38 | container/app | ended: OOMKilled, exit 137, end 2026-12-16 18:35:38 |
| 2026-12-16 18:35:38 | Pod/oomkill-7df4bd888d-r94lq | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-r94lq_triagem-lab(b471e374-7a74-4b7f-be18-d0936c2c05af) (5x, first at 2026-12-16 18:32:50) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://56b855f2d5b436bcc94fb6a55bd0c7f080e10a1bdb5262f9595f8abc6f1ca614
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
