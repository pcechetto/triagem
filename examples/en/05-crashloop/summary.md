# Evidence: pod triagem-lab/crashloop-7c6cd645cc-5trsj

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 07:49:19
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.0
- Target received: `crashloop-7c6cd645cc-5trsj`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-5trsj
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-5trsj" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-5trsj exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` Error, exit 1, end 2026-12-25 07:47:48
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 7x on Pod/crashloop-7c6cd645cc-5trsj, last at 2026-12-25 07:49:17
- Log of `app`: 4 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app`: 4 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-25 07:47:48: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-25 07:47:49: condition Ready=False (ContainersNotReady)
- 2026-12-25 07:47:49: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:49:17: Pod/crashloop-7c6cd645cc-5trsj: BackOff 7x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-5trsj_triagem-lab(dc25fab4-b8e3-4030-ad63-f7a56827a80c)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-5trsj, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-25T10:47:48.826743613Z error: DB_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-5trsj -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-5trsj`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-25 07:44:47
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-25 07:44:47, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-25 07:47:48 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | True |  | 2026-12-25 07:44:47 |  |
| Ready | False | ContainersNotReady | 2026-12-25 07:47:49 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:47:49 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 07:44:47 |  |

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
| triagem-lab/oomkill-7df4bd888d-9rtvk | Running | 0/1 | 5 | OOMKilled | 32 Mi |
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
| 2026-12-25 07:44:47 | Pod/crashloop-7c6cd645cc-5trsj | pod created |
| 2026-12-25 07:44:47 | Pod/crashloop-7c6cd645cc-5trsj | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-5trsj to triagem-worker2 |
| 2026-12-25 07:44:47 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-5trsj |
| 2026-12-25 07:44:48 | Pod/crashloop-7c6cd645cc-5trsj | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-25 07:44:57 | Pod/crashloop-7c6cd645cc-5trsj | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.813s (9.369s including waiting). Image size: 1906887 bytes. |
| 2026-12-25 07:47:48 | container/app | previous run started |
| 2026-12-25 07:47:48 | container/app | previous run ended: Error, exit 1, end 2026-12-25 07:47:48 |
| 2026-12-25 07:47:48 | Pod/crashloop-7c6cd645cc-5trsj | [Normal] Created: Container created (6x, first at 2026-12-25 07:44:57) |
| 2026-12-25 07:47:48 | Pod/crashloop-7c6cd645cc-5trsj | [Normal] Started: Container started (6x, first at 2026-12-25 07:44:57) |
| 2026-12-25 07:47:48 | Pod/crashloop-7c6cd645cc-5trsj | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-25 07:44:58) |
| 2026-12-25 07:49:17 | Pod/crashloop-7c6cd645cc-5trsj | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-5trsj_triagem-lab(dc25fab4-b8e3-4030-ad63-f7a56827a80c) (7x, first at 2026-12-25 07:44:59) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-25T10:47:48.826741697Z starting application
2026-12-25T10:47:48.826753863Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-25T10:47:48.826756071Z Authorization: Bearer [MASKED]
2026-12-25T10:47:48.826743613Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
