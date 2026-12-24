# Evidence: pod triagem-lab/initwait-8699d6c4b4-st6xv

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:58:27
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0
- Target received: `triagem-lab/initwait-8699d6c4b4-st6xv`, resolved as Pod triagem-lab/initwait-8699d6c4b4-st6xv
  - Pod triagem-lab/initwait-8699d6c4b4-st6xv exists

## What was observed

- Phase: Pending, on node triagem-worker2
- Ready containers: 0/1 (`wait-db` running since 2026-12-24 19:53:45; `app` waiting (PodInitializing))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Initialized (ContainersNotInitialized), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: none in the API at the time of the collection
- Log of `wait-db`: 57 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback
- Log of `app`: never started (PodInitializing); no logs

### Key facts

- 2026-12-24 19:53:08: condition Initialized=False (ContainersNotInitialized)
- 2026-12-24 19:53:08: condition Ready=False (ContainersNotReady)
- 2026-12-24 19:53:08: condition ContainersReady=False (ContainersNotReady)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### InitContainerNotFinishing: Pod/initwait-8699d6c4b4-st6xv, container wait-db

Init container wait-db has been running for 4 min without finishing, and the pod's containers only start after it ends; the last line of its log is: waiting for db:5432.

Evidence:

- `evidence.json` `/pod/containers/0/state/startedAt`: `2026-12-24T22:53:45Z`
- `evidence.json` `/collectedAt`: `2026-12-24T22:58:27Z`
- `evidence.json` `/pod/conditions/1/message`: `containers with incomplete status: [wait-db]`
- `evidence.json` `/pod/containers/1/state/reason`: `PodInitializing`
- `raw/logs/wait-db.log` `L57`: `2026-12-24T22:58:25.961630146Z waiting for db:5432`

Next steps (the commands only read):

- follow its log to see whether it is waiting or making progress: `kubectl -n triagem-lab logs initwait-8699d6c4b4-st6xv -c wait-db -f --tail=20`
- see its command and arguments, which say what it waits for: `kubectl -n triagem-lab describe pod initwait-8699d6c4b4-st6xv`
- if it waits for a dependency, such as a database or another Service, check that its Service exists and has ready endpoints: `kubectl -n triagem-lab get service,endpointslices`
- see whether the init container came with a new revision: `kubectl -n triagem-lab rollout history deployment/initwait`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 19:53:08
- Owner: Deployment/initwait (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/initwait-8699d6c4b4 (revision 1, created at 2026-12-24 19:53:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| wait-db (init) | running since 2026-12-24 19:53:45 | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |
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
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | False | ContainersNotInitialized | 2026-12-24 19:53:08 | containers with incomplete status: [wait-db] |
| Ready | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 416 Mi | 7.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/initwait-8699d6c4b4-st6xv | pod created |
| 2026-12-24 19:53:08 | Pod/initwait-8699d6c4b4-st6xv | [Normal] Scheduled: Successfully assigned triagem-lab/initwait-8699d6c4b4-st6xv to triagem-worker2 |
| 2026-12-24 19:53:08 | Pod/initwait-8699d6c4b4-st6xv | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 19:53:08 | ReplicaSet/initwait-8699d6c4b4 | [Normal] SuccessfulCreate: Created pod: initwait-8699d6c4b4-st6xv |
| 2026-12-24 19:53:45 | container/wait-db | current run started |
| 2026-12-24 19:53:45 | Pod/initwait-8699d6c4b4-st6xv | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 994ms (36.572s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 19:53:45 | Pod/initwait-8699d6c4b4-st6xv | [Normal] Created: Container created |
| 2026-12-24 19:53:45 | Pod/initwait-8699d6c4b4-st6xv | [Normal] Started: Container started |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### wait-db, current run

57 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/wait-db.log` (2907 bytes).

````
2026-12-24T22:58:25.961630146Z waiting for db:5432  [repeated 57 times]
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
