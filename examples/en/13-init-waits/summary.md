# Evidence: pod triagem-lab/initwait-8699d6c4b4-c245d

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:54
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/initwait-8699d6c4b4-c245d`, resolved as Pod triagem-lab/initwait-8699d6c4b4-c245d
  - Pod triagem-lab/initwait-8699d6c4b4-c245d exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-c245d, container wait-db

Init container wait-db has been running for 26 min without finishing, and the pod's containers only start after it ends; the last line of its log is: waiting for db:5432.

Evidence:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-22T16:29:52Z`
- `evidence.json` `/collectedAt`: `2026-12-22T16:55:54Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L312`: `2026-12-22T16:55:50.089813665Z waiting for db:5432`

Next steps (the commands only read):

- follow its log to see whether it is waiting or making progress: `kubectl -n triagem-lab logs initwait-8699d6c4b4-c245d -c wait-db -f --tail=20`
- see its command and arguments, which say what it waits for: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-c245d`
- if it waits for a dependency, such as a database or another Service, check that its Service exists and has ready endpoints: `kubectl -n triagem-lab get service,endpointslices`
- see whether the init container came with a new revision: `kubectl -n triagem-lab rollout history deployment/initwait`

## Key facts

- 2026-12-22 13:29:40: condition Initialized=False (ContainersNotInitialized)
- 2026-12-22 13:29:40: condition Ready=False (ContainersNotReady)
- 2026-12-22 13:29:40: condition ContainersReady=False (ContainersNotReady)

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 13:29:40
- Owner: Deployment/initwait (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/initwait-8699d6c4b4 (revision 1, created at 2026-12-22 13:29:40, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running since 2026-12-22 13:29:52 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-22 13:29:40 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:29:40 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:29:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:29:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:29:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:29:39 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 218 Mi | 3.7% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-lgh46 | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-sp4br | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-hpk62 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-mmvk2 | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7ccc546d87-m77wp | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-xxq4j | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-l59gr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-c245d | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:28 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 13:29:40 | Pod/initwait-8699d6c4b4-c245d | pod created |
| 2026-12-22 13:29:40 | Pod/initwait-8699d6c4b4-c245d | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-c245d to triagem-worker |
| 2026-12-22 13:29:40 | Pod/initwait-8699d6c4b4-c245d | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 13:29:40 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-c245d |
| 2026-12-22 13:29:52 | container/wait-db | current run started |
| 2026-12-22 13:29:52 | Pod/initwait-8699d6c4b4-c245d | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.104s (12.194s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 13:29:52 | Pod/initwait-8699d6c4b4-c245d | [Normal] Created: Container created |
| 2026-12-22 13:29:52 | Pod/initwait-8699d6c4b4-c245d | [Normal] Started: Container started |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### wait-db, current run

312 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/wait-db.log` (15912 bytes).

````
2026-12-22T16:55:50.089813665Z waiting for db:5432  [repeated 312 times]
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
