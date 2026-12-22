# Evidence: pod triagem-lab/crashloop-7c6cd645cc-sp4br

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:50
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `crashloop-7c6cd645cc-sp4br`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-sp4br
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-sp4br" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-sp4br exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-sp4br, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `9`
- `raw/logs/app.previous.log` `L4`: `2026-12-22T16:51:08.363165064Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-sp4br -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-sp4br`

## Key facts

- 2026-12-22 13:51:08: container app: last termination Error, exit 1; 9 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-22 13:51:09: condition Ready=False (ContainersNotReady)
- 2026-12-22 13:51:09: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:54:53: Pod/crashloop-7c6cd645cc-sp4br: BackOff 23x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-sp4br_triagem-lab(2ec37150-29d2-4e05-a575-152134491681)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 13:29:39
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-22 13:29:39, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 9 | Error, exit 1, end 2026-12-22 13:51:08 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:39 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:51:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:51:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:29:39 |  |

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
| 2026-12-22 13:29:39 | Pod/crashloop-7c6cd645cc-sp4br | pod created |
| 2026-12-22 13:29:39 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-sp4br to triagem-worker |
| 2026-12-22 13:29:39 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-sp4br |
| 2026-12-22 13:29:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 13:29:40 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 13:29:49 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 4.012s (9.662s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 13:45:54 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Created: Container created (9x, first at 2026-12-22 13:29:50) |
| 2026-12-22 13:45:54 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Started: Container started (9x, first at 2026-12-22 13:29:51) |
| 2026-12-22 13:51:08 | container/app | previous run started |
| 2026-12-22 13:51:08 | container/app | previous run ended: Error, exit 1, end 2026-12-22 13:51:08 |
| 2026-12-22 13:51:08 | Pod/crashloop-7c6cd645cc-sp4br | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (9x, first at 2026-12-22 13:29:52) |
| 2026-12-22 13:54:53 | Pod/crashloop-7c6cd645cc-sp4br | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-sp4br_triagem-lab(2ec37150-29d2-4e05-a575-152134491681) (23x, first at 2026-12-22 13:29:53) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-22T16:51:08.363148814Z starting application
2026-12-22T16:51:08.363165605Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-22T16:51:08.363168355Z Authorization: Bearer [MASKED]
2026-12-22T16:51:08.363165064Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
