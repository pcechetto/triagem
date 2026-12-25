# Evidence: pod triagem-lab/initwait-8699d6c4b4-2q5dt

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 07:49:22
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.0
- Target received: `triagem-lab/initwait-8699d6c4b4-2q5dt`, resolved as Pod triagem-lab/initwait-8699d6c4b4-2q5dt
  - Pod triagem-lab/initwait-8699d6c4b4-2q5dt exists

## What was observed

- Phase: Pending, on node triagem-worker2
- Ready containers: 0/1 (`wait-db` running since 2026-12-25 07:45:00; `app` waiting (PodInitializing))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Initialized (ContainersNotInitialized), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: none in the API at the time of the collection
- Log of `wait-db`: 53 line(s) collected, 0 recognized as error lines
- Log of `app`: never started (PodInitializing); no logs

### Key facts

- 2026-12-25 07:44:48: condition Initialized=False (ContainersNotInitialized)
- 2026-12-25 07:44:48: condition Ready=False (ContainersNotReady)
- 2026-12-25 07:44:48: condition ContainersReady=False (ContainersNotReady)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-2q5dt, container wait-db

Init container wait-db has been running for 4 min without finishing, and the pod's containers only start after it ends; the last line of its log is: waiting for db:5432.

Evidence:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-25T10:45:00Z`
- `evidence.json` `/collectedAt`: `2026-12-25T10:49:22Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L53`: `2026-12-25T10:49:21.292592516Z waiting for db:5432`

Next steps (the commands shown only read; any change is up to you):

- follow its log to see whether it is waiting or making progress: `kubectl -n triagem-lab logs initwait-8699d6c4b4-2q5dt -c wait-db -f --tail=20`
- see its command and arguments, which say what it waits for: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-2q5dt`
- if it waits for a dependency, such as a database or another Service, check that its Service exists and has ready endpoints: `kubectl -n triagem-lab get service,endpointslices`
- see whether the init container came with a new revision: `kubectl -n triagem-lab rollout history deployment/initwait`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-25 07:44:48
- Owner: Deployment/initwait (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/initwait-8699d6c4b4 (revision 1, created at 2026-12-25 07:44:48, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running since 2026-12-25 07:45:00 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-25 07:44:48 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 07:44:48 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:42 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-5trsj | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-sw5b2 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-szjp8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-pz6gl | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-f8bsf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-2q5dt | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-t8jvl | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-q8656 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 07:44:32 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 07:44:42 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 07:44:48 | Pod/initwait-8699d6c4b4-2q5dt | pod created |
| 2026-12-25 07:44:48 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-2q5dt to triagem-worker2 |
| 2026-12-25 07:44:48 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-25 07:44:48 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-2q5dt |
| 2026-12-25 07:45:00 | container/wait-db | current run started |
| 2026-12-25 07:45:00 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.018s (12.136s including waiting). Image size: 1906887 bytes. |
| 2026-12-25 07:45:00 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Created: Container created |
| 2026-12-25 07:45:00 | Pod/initwait-8699d6c4b4-2q5dt | [Normal] Started: Container started |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### wait-db, current run

53 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/wait-db.log` (2703 bytes).

````
2026-12-25T10:49:21.292592516Z waiting for db:5432  [repeated 53 times]
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
