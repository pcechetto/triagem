# Evidence: pod triagem-lab/oomkill-6bfff64ccd-qxmlh

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:59
- Timezone: America/Sao_Paulo (UTC-03:00)

## Key facts

- 2026-12-16 12:41:58: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-16 12:41:58: container app terminated: OOMKilled, exit 137
- 2026-12-16 12:41:59: condition Ready=False (ContainersNotReady)
- 2026-12-16 12:41:59: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:59: Pod/oomkill-6bfff64ccd-qxmlh: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-6bfff64ccd-qxmlh_triagem-lab(e2c5e140-a5a1-4a02-95c0-227c15b2a81b)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 12:41:58
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-6bfff64ccd (revision 1, created at 2026-12-16 12:41:38, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-16 12:41:58 | false | 1 | OOMKilled, exit 137, end 2026-12-16 12:41:58 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `SENHA_FAKE` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:58 |  |
| Initialized | True |  | 2026-12-16 12:41:58 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:59 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:59 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 12:41:58 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:04 | kubelet is posting ready status |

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
| triagem-lab/oomkill-6bfff64ccd-qxmlh | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-kh5t9 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-gdc8k | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-qzflp | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-5jhh6 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 12:40:54 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 12:41:04 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-cpztk |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | pod created |
| 2026-12-16 12:41:58 | container/app | previous run started |
| 2026-12-16 12:41:58 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 12:41:58 |
| 2026-12-16 12:41:58 | container/app | ended: OOMKilled, exit 137, end 2026-12-16 12:41:58 |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-qxmlh to triagem-worker2 |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, first at 2026-12-16 12:41:58) |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Created: Container created (2x, first at 2026-12-16 12:41:58) |
| 2026-12-16 12:41:58 | Pod/oomkill-6bfff64ccd-qxmlh | [Normal] Started: Container started (2x, first at 2026-12-16 12:41:58) |
| 2026-12-16 12:41:58 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-qxmlh |
| 2026-12-16 12:41:59 | Pod/oomkill-6bfff64ccd-qxmlh | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-qxmlh_triagem-lab(e2c5e140-a5a1-4a02-95c0-227c15b2a81b) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://dc9f30fbe63d29646fcd8caefe5dde2d0bc2ffc03fe5bf24e95a549ef5439c49
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
