# Evidence: pod triagem-lab/crashloop-7c6cd645cc-784rw

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 23:06:39
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.5.0
- Target received: `crashloop-7c6cd645cc-784rw`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-784rw
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-784rw" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-784rw exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-784rw, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-17T02:05:10.344179426Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-784rw -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-784rw`

## Key facts

- 2026-12-16 23:05:10: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 23:05:10: condition Ready=False (ContainersNotReady)
- 2026-12-16 23:05:10: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 23:06:39: Pod/crashloop-7c6cd645cc-784rw: BackOff 7x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-784rw_triagem-lab(b0394e04-0b72-4297-8e20-d5a819495345)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-16 23:02:15
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-16 23:02:15, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-16 23:05:10 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 23:02:16 |  |
| Initialized | True |  | 2026-12-16 23:02:15 |  |
| Ready | False | ContainersNotReady | 2026-12-16 23:05:10 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 23:05:10 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 23:02:15 |  |

## Pod's node: triagem-worker2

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
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 5.8 Gi | 74 Mi | 1.3% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-xf6fc | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-784rw | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-p5cz4 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-2nxrz | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 23:02:01 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 23:02:11 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 23:02:15 | Pod/crashloop-7c6cd645cc-784rw | pod created |
| 2026-12-16 23:02:15 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-784rw to triagem-worker2 |
| 2026-12-16 23:02:15 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-784rw |
| 2026-12-16 23:02:16 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 23:02:24 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.405s (7.887s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 23:05:10 | container/app | previous run started |
| 2026-12-16 23:05:10 | container/app | previous run ended: Error, exit 1, end 2026-12-16 23:05:10 |
| 2026-12-16 23:05:10 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Created: Container created (6x, first at 2026-12-16 23:02:24) |
| 2026-12-16 23:05:10 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Started: Container started (6x, first at 2026-12-16 23:02:24) |
| 2026-12-16 23:05:10 | Pod/crashloop-7c6cd645cc-784rw | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 23:02:24) |
| 2026-12-16 23:06:39 | Pod/crashloop-7c6cd645cc-784rw | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-784rw_triagem-lab(b0394e04-0b72-4297-8e20-d5a819495345) (7x, first at 2026-12-16 23:02:25) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-17T02:05:10.344171264Z starting application
2026-12-17T02:05:10.344182008Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-17T02:05:10.344183965Z Authorization: Bearer [MASKED]
2026-12-17T02:05:10.344179426Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
