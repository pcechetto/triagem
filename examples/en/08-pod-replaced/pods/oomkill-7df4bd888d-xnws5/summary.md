# Evidence: pod triagem-lab/oomkill-7df4bd888d-xnws5

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 18:35:42
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-xnws5, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-xnws5 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-xnws5 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-16 18:35:40: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 18:35:41: container app terminated: OOMKilled, exit 137
- 2026-12-16 18:35:42: condition Ready=False (ContainersNotReady)
- 2026-12-16 18:35:42: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 18:35:42: Pod/oomkill-7df4bd888d-xnws5: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-xnws5_triagem-lab(5589c1f8-f948-4df1-8b49-3545d5eb5cb1)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 18:35:39
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 18:28:04, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-16 18:35:41 | false | 1 | OOMKilled, exit 137, end 2026-12-16 18:35:40 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 18:35:40 |  |
| Initialized | True |  | 2026-12-16 18:35:39 |  |
| Ready | False | ContainersNotReady | 2026-12-16 18:35:42 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 18:35:42 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 18:35:39 |  |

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
| triagem-lab/oomkill-7df4bd888d-xnws5 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-4dsrl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-qlgqz | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 18:28:02 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 18:28:04 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hscd4 |
| 2026-12-16 18:28:12 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 18:32:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-r94lq |
| 2026-12-16 18:35:39 | Pod/oomkill-7df4bd888d-xnws5 | pod created |
| 2026-12-16 18:35:39 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-xnws5 to triagem-worker2 |
| 2026-12-16 18:35:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-xnws5 |
| 2026-12-16 18:35:40 | container/app | previous run started |
| 2026-12-16 18:35:40 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 18:35:40 |
| 2026-12-16 18:35:41 | container/app | ended: OOMKilled, exit 137, end 2026-12-16 18:35:41 |
| 2026-12-16 18:35:41 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, first at 2026-12-16 18:35:40) |
| 2026-12-16 18:35:41 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Created: Container created (2x, first at 2026-12-16 18:35:40) |
| 2026-12-16 18:35:41 | Pod/oomkill-7df4bd888d-xnws5 | [Normal] Started: Container started (2x, first at 2026-12-16 18:35:40) |
| 2026-12-16 18:35:42 | Pod/oomkill-7df4bd888d-xnws5 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-xnws5_triagem-lab(5589c1f8-f948-4df1-8b49-3545d5eb5cb1) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://5098d21bc18ed010c40ed34a45650b316bc0ca0ede53cd30367c655806eb87dc
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
