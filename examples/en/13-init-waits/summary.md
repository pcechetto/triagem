# Evidence: pod triagem-lab/initwait-8699d6c4b4-gvgcn

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 18:20:33
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1-5-g9eb7dea
- Target received: `triagem-lab/initwait-8699d6c4b4-gvgcn`, resolved as Pod triagem-lab/initwait-8699d6c4b4-gvgcn
  - Pod triagem-lab/initwait-8699d6c4b4-gvgcn exists

## What was observed

- Phase: Pending, on node triagem-worker2
- Ready containers: 0/1 (`wait-db` running since 2026-12-24 18:16:24; `app` waiting (PodInitializing))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Initialized (ContainersNotInitialized), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: none in the API at the time of the collection
- Log of `wait-db`: 50 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback
- Log of `app`: never started (PodInitializing); no logs

### Key facts

- 2026-12-24 18:16:09: condition Initialized=False (ContainersNotInitialized)
- 2026-12-24 18:16:09: condition Ready=False (ContainersNotReady)
- 2026-12-24 18:16:09: condition ContainersReady=False (ContainersNotReady)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-gvgcn, container wait-db

Init container wait-db has been running for 4 min without finishing, and the pod's containers only start after it ends; the last line of its log is: waiting for db:5432.

Evidence:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-24T21:16:24Z`
- `evidence.json` `/collectedAt`: `2026-12-24T21:20:33Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L50`: `2026-12-24T21:20:29.806689681Z waiting for db:5432`

Next steps (the commands only read):

- follow its log to see whether it is waiting or making progress: `kubectl -n triagem-lab logs initwait-8699d6c4b4-gvgcn -c wait-db -f --tail=20`
- see its command and arguments, which say what it waits for: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-gvgcn`
- if it waits for a dependency, such as a database or another Service, check that its Service exists and has ready endpoints: `kubectl -n triagem-lab get service,endpointslices`
- see whether the init container came with a new revision: `kubectl -n triagem-lab rollout history deployment/initwait`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 18:16:09
- Owner: Deployment/initwait (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/initwait-8699d6c4b4 (revision 1, created at 2026-12-24 18:16:09, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running since 2026-12-24 18:16:24 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
| app | waiting (PodInitializing) | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **wait-db**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - env: `FAKE_PASSWORD` (literal, redacted)
- **app**: image `busybox:1.36`
  - no probes
  - logs: never started (PodInitializing); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:10 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-24 18:16:09 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-24 18:16:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:16:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:16:09 |  |

## Pod's node: triagem-worker2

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
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-x5ghk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-svcnr | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-jqfht | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-gvgcn | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-96sl7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-l9b5q | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 18:16:09 | Pod/initwait-8699d6c4b4-gvgcn | pod created |
| 2026-12-24 18:16:09 | Pod/initwait-8699d6c4b4-gvgcn | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-gvgcn to triagem-worker2 |
| 2026-12-24 18:16:09 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-gvgcn |
| 2026-12-24 18:16:10 | Pod/initwait-8699d6c4b4-gvgcn | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 18:16:24 | container/wait-db | current run started |
| 2026-12-24 18:16:24 | Pod/initwait-8699d6c4b4-gvgcn | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 972ms (13.9s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 18:16:24 | Pod/initwait-8699d6c4b4-gvgcn | [Normal] Created: Container created |
| 2026-12-24 18:16:24 | Pod/initwait-8699d6c4b4-gvgcn | [Normal] Started: Container started |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### wait-db, current run

50 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/wait-db.log` (2550 bytes).

````
2026-12-24T21:20:29.806689681Z waiting for db:5432  [repeated 50 times]
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
