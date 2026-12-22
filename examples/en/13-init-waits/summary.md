# Evidence: pod triagem-lab/initwait-8699d6c4b4-pcvzp

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:57:42
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `triagem-lab/initwait-8699d6c4b4-pcvzp`, resolved as Pod triagem-lab/initwait-8699d6c4b4-pcvzp
  - Pod triagem-lab/initwait-8699d6c4b4-pcvzp exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-pcvzp, container wait-db

Init container wait-db has been running for 36 min without finishing, and the pod's containers only start after it ends; the last line of its log is: waiting for db:5432.

Evidence:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-22T03:21:14Z`
- `evidence.json` `/collectedAt`: `2026-12-22T03:57:42Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L367`: `2026-12-22T03:57:41.822767128Z waiting for db:5432`

Next steps (the commands only read):

- follow its log to see whether it is waiting or making progress: `kubectl -n triagem-lab logs initwait-8699d6c4b4-pcvzp -c wait-db -f --tail=20`
- see its command and arguments, which say what it waits for: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-pcvzp`
- if it waits for a dependency, such as a database or another Service, check that its Service exists and has ready endpoints: `kubectl -n triagem-lab get service,endpointslices`
- see whether the init container came with a new revision: `kubectl -n triagem-lab rollout history deployment/initwait`

## Key facts

- 2026-12-22 00:18:52: condition Initialized=False (ContainersNotInitialized)
- 2026-12-22 00:18:52: condition Ready=False (ContainersNotReady)
- 2026-12-22 00:18:52: condition ContainersReady=False (ContainersNotReady)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 00:18:52
- Owner: Deployment/initwait (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/initwait-8699d6c4b4 (revision 1, created at 2026-12-22 00:18:52, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running since 2026-12-22 00:21:14 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-22 00:18:52 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:51:41 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:51:41 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:51:41 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:51:41 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-8bkhv | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-rp2cj | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-44k7n | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-v8bpv | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pcvzp | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-gqh84 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-8nc5r | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 00:18:40 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/initwait-8699d6c4b4-pcvzp | pod created |
| 2026-12-22 00:18:52 | Pod/initwait-8699d6c4b4-pcvzp | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-pcvzp to triagem-worker2 |
| 2026-12-22 00:18:52 | Pod/initwait-8699d6c4b4-pcvzp | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 00:18:52 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-pcvzp |
| 2026-12-22 00:21:14 | container/wait-db | current run started |
| 2026-12-22 00:21:14 | Pod/initwait-8699d6c4b4-pcvzp | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.385s (2m21.529s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 00:21:14 | Pod/initwait-8699d6c4b4-pcvzp | [Normal] Created: Container created |
| 2026-12-22 00:21:14 | Pod/initwait-8699d6c4b4-pcvzp | [Normal] Started: Container started |
| 2026-12-22 00:50:01 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 00:51:13 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (5x, first at 2026-12-22 00:20:02) |
| 2026-12-22 00:51:41 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (6x, first at 2026-12-22 00:18:50) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### wait-db, current run

367 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/wait-db.log` (18717 bytes).

````
2026-12-22T03:57:41.822767128Z waiting for db:5432  [repeated 367 times]
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
