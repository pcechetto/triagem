# Evidence: pod triagem-lab/oomkill-7df4bd888d-g87n5

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 23:06:43
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-g87n5, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-g87n5 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-g87n5 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-16 23:06:40: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 23:06:41: container app terminated: OOMKilled, exit 137
- 2026-12-16 23:06:41: condition Ready=False (ContainersNotReady)
- 2026-12-16 23:06:41: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 23:06:41: Pod/oomkill-7df4bd888d-g87n5: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-g87n5_triagem-lab(ad59603e-a401-40be-a62c-cefe4a7774e6)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 23:06:39
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 23:02:15, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-16 23:06:41 | false | 1 | OOMKilled, exit 137, end 2026-12-16 23:06:40 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 23:06:40 |  |
| Initialized | True |  | 2026-12-16 23:06:39 |  |
| Ready | False | ContainersNotReady | 2026-12-16 23:06:41 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 23:06:41 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 23:06:39 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 23:01:58 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 23:01:58 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 23:01:58 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 23:02:11 | kubelet is posting ready status |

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
| triagem-lab/oomkill-7df4bd888d-g87n5 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-flrvc | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-4mmmv | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-g7ssr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-5brpg | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 23:02:01 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 23:02:11 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 23:02:15 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-cvf6r |
| 2026-12-16 23:06:39 | Pod/oomkill-7df4bd888d-g87n5 | pod created |
| 2026-12-16 23:06:39 | Pod/oomkill-7df4bd888d-g87n5 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-g87n5 to triagem-worker |
| 2026-12-16 23:06:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-g87n5 |
| 2026-12-16 23:06:40 | container/app | previous run started |
| 2026-12-16 23:06:40 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 23:06:40 |
| 2026-12-16 23:06:40 | Pod/oomkill-7df4bd888d-g87n5 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, first at 2026-12-16 23:06:40) |
| 2026-12-16 23:06:40 | Pod/oomkill-7df4bd888d-g87n5 | [Normal] Created: Container created (2x, first at 2026-12-16 23:06:40) |
| 2026-12-16 23:06:41 | container/app | ended: OOMKilled, exit 137, end 2026-12-16 23:06:41 |
| 2026-12-16 23:06:41 | Pod/oomkill-7df4bd888d-g87n5 | [Normal] Started: Container started (2x, first at 2026-12-16 23:06:40) |
| 2026-12-16 23:06:41 | Pod/oomkill-7df4bd888d-g87n5 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-g87n5_triagem-lab(ad59603e-a401-40be-a62c-cefe4a7774e6) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://0984358cc49b6ed8f5d37f038def06a5e9b9ca85ddebb8cabe3a0ed7ba171fd9
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
