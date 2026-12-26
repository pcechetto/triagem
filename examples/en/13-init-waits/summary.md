# Evidence: pod triagem-lab/initwait-8699d6c4b4-hsvvv

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 13:08:17
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0
- Target received: `triagem-lab/initwait-8699d6c4b4-hsvvv`, resolved as Pod triagem-lab/initwait-8699d6c4b4-hsvvv
  - Pod triagem-lab/initwait-8699d6c4b4-hsvvv exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`wait-db` running since 2026-12-26 13:05:24; `app` waiting (PodInitializing))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Initialized (ContainersNotInitialized), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: none in the API at the time of the collection
- Log of `wait-db`: 35 line(s) collected, 0 recognized as error lines
- Log of `app`: never started (PodInitializing); no logs

### Key facts

- 2026-12-26 13:05:09: condition Initialized=False (ContainersNotInitialized)
- 2026-12-26 13:05:09: condition Ready=False (ContainersNotReady)
- 2026-12-26 13:05:09: condition ContainersReady=False (ContainersNotReady)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-hsvvv, container wait-db

Init container wait-db has been running for 2 min without finishing, and the pod's containers only start after it ends; the last line of its log is: waiting for db:5432.

Evidence:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-26T16:05:24Z`
- `evidence.json` `/collectedAt`: `2026-12-26T16:08:17Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L35`: `2026-12-26T16:08:14.889788702Z waiting for db:5432`

Next steps (the commands shown only read; any change is up to you):

- follow its log to see whether it is waiting or making progress: `kubectl -n triagem-lab logs initwait-8699d6c4b4-hsvvv -c wait-db -f --tail=20`
- see its command and arguments, which say what it waits for: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-hsvvv`
- if it waits for a dependency, such as a database or another Service, check that its Service exists and has ready endpoints: `kubectl -n triagem-lab get service,endpointslices`
- see whether the init container came with a new revision: `kubectl -n triagem-lab rollout history deployment/initwait`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 13:05:09
- Owner: Deployment/initwait (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/initwait-8699d6c4b4 (revision 1, created at 2026-12-26 13:05:09, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running since 2026-12-26 13:05:24 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2026-12-26 13:05:09 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-26 13:05:09 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-26 13:05:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 13:05:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 13:05:09 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:08 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-bkgtz | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-pc5q9 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-hxbm9 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-hsvvv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-j7kqx | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-wtvnw | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-8vhxs | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-hlps2 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 13:04:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 13:05:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 13:05:09 | Pod/initwait-8699d6c4b4-hsvvv | pod created |
| 2026-12-26 13:05:09 | Pod/initwait-8699d6c4b4-hsvvv | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-hsvvv to triagem-worker |
| 2026-12-26 13:05:09 | Pod/initwait-8699d6c4b4-hsvvv | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 13:05:09 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-hsvvv |
| 2026-12-26 13:05:24 | container/wait-db | current run started |
| 2026-12-26 13:05:24 | Pod/initwait-8699d6c4b4-hsvvv | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.098s (14.987s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 13:05:24 | Pod/initwait-8699d6c4b4-hsvvv | [Normal] Created: Container created |
| 2026-12-26 13:05:24 | Pod/initwait-8699d6c4b4-hsvvv | [Normal] Started: Container started |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### wait-db, current run

35 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/wait-db.log` (1785 bytes).

````
2026-12-26T16:08:14.889788702Z waiting for db:5432  [repeated 35 times]
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
