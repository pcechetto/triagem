# Evidence: pod triagem-lab/crashloop-7c6cd645cc-5fnlm

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 22:58:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0-dirty
- Target received: `crashloop-7c6cd645cc-5fnlm`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-5fnlm
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-5fnlm" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-5fnlm exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-5fnlm, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-17T01:57:47.440196904Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-5fnlm -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-5fnlm`

## Key facts

- 2026-12-16 22:57:47: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 22:57:47: condition Ready=False (ContainersNotReady)
- 2026-12-16 22:57:47: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 22:58:57: Pod/crashloop-7c6cd645cc-5fnlm: BackOff 7x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-5fnlm_triagem-lab(b851e9bb-5052-43bc-9981-e73e31899833)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 22:54:40
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-16 22:54:40, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-16 22:57:47 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 22:54:40 |  |
| Initialized | True |  | 2026-12-16 22:54:40 |  |
| Ready | False | ContainersNotReady | 2026-12-16 22:57:47 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 22:57:47 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 22:54:40 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 22:54:13 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 22:54:13 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 22:54:13 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 22:54:26 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 90 Mi | 1.5% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-pdzjn | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5fnlm | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-htltz | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-mmffj | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-4rzb8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 22:54:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 22:54:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 22:54:40 | Pod/crashloop-7c6cd645cc-5fnlm | pod created |
| 2026-12-16 22:54:40 | Pod/crashloop-7c6cd645cc-5fnlm | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-5fnlm to triagem-worker |
| 2026-12-16 22:54:40 | Pod/crashloop-7c6cd645cc-5fnlm | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 22:54:40 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-5fnlm |
| 2026-12-16 22:54:49 | Pod/crashloop-7c6cd645cc-5fnlm | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.302s (9.291s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 22:57:47 | container/app | previous run started |
| 2026-12-16 22:57:47 | container/app | previous run ended: Error, exit 1, end 2026-12-16 22:57:47 |
| 2026-12-16 22:57:47 | Pod/crashloop-7c6cd645cc-5fnlm | [Normal] Created: Container created (6x, first at 2026-12-16 22:54:49) |
| 2026-12-16 22:57:47 | Pod/crashloop-7c6cd645cc-5fnlm | [Normal] Started: Container started (6x, first at 2026-12-16 22:54:49) |
| 2026-12-16 22:57:47 | Pod/crashloop-7c6cd645cc-5fnlm | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 22:54:50) |
| 2026-12-16 22:58:57 | Pod/crashloop-7c6cd645cc-5fnlm | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-5fnlm_triagem-lab(b851e9bb-5052-43bc-9981-e73e31899833) (7x, first at 2026-12-16 22:54:51) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-17T01:57:47.440175363Z starting application
2026-12-17T01:57:47.440183446Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-17T01:57:47.440185071Z Authorization: Bearer [MASKED]
2026-12-17T01:57:47.440196904Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
