# Evidence: pod triagem-lab/crashloop-7c6cd645cc-cqnct

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:57:39
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `crashloop-7c6cd645cc-cqnct`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-cqnct
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-cqnct" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-cqnct exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-cqnct, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `12`
- `raw/logs/app.previous.log` `L4`: `2026-12-22T03:56:11.580693572Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-cqnct -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-cqnct`

## Key facts

- 2026-12-22 00:56:11: container app: last termination Error, exit 1; 12 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-22 00:56:11: condition Ready=False (ContainersNotReady)
- 2026-12-22 00:56:11: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:54:21: Pod/crashloop-7c6cd645cc-cqnct: BackOff 33x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-cqnct_triagem-lab(725bc57c-c4ac-47ef-9cde-86ce15cd3151)
- 2026-12-22 00:19:16: Pod/crashloop-7c6cd645cc-cqnct: Failed 3x; last message: Error: ImagePullBackOff

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 00:18:52
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-22 00:18:52, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 12 | Error, exit 1, end 2026-12-22 00:56:11 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:56:11 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:56:11 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:54:31 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:54:31 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:54:31 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:54:31 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 800 Mi | 13.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-77lsj | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-cqnct | Running | 0/1 | 12 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-wksrj | Running | 0/1 | 12 | Completed | 16 Mi |
| kube-system/kindnet-2hhn6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-7djhz | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7bcb4c4c96-7h2hg | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-sq459 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 00:18:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/crashloop-7c6cd645cc-cqnct | pod created |
| 2026-12-22 00:18:52 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-cqnct to triagem-worker |
| 2026-12-22 00:18:52 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 00:18:52 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-cqnct |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] Failed: Failed to pull image "busybox:1.36": failed to pull and unpack image "docker.io/library/busybox:1.36": failed to resolve reference "docker.io/library/busybox:1.36": failed to authorize: failed to fetch anonymous token: Get "https://auth.docker.io/token?scope=%5BREDACTED%5D&service=%5BREDACTED%5D": net/http: TLS handshake timeout |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] Failed: Error: ErrImagePull |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] BackOff: Back-off pulling image "busybox:1.36" |
| 2026-12-22 00:19:16 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] Failed: Error: ImagePullBackOff |
| 2026-12-22 00:30:29 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Started: Container started (8x, first at 2026-12-22 00:19:30) |
| 2026-12-22 00:35:41 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Created: Container created (9x, first at 2026-12-22 00:19:30) |
| 2026-12-22 00:53:18 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:02) |
| 2026-12-22 00:54:21 | Pod/crashloop-7c6cd645cc-cqnct | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-cqnct_triagem-lab(725bc57c-c4ac-47ef-9cde-86ce15cd3151) (33x, first at 2026-12-22 00:19:31) |
| 2026-12-22 00:54:21 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:36) |
| 2026-12-22 00:54:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady (3x, first at 2026-12-22 00:18:51) |
| 2026-12-22 00:56:11 | container/app | previous run started |
| 2026-12-22 00:56:11 | container/app | previous run ended: Error, exit 1, end 2026-12-22 00:56:11 |
| 2026-12-22 00:56:11 | Pod/crashloop-7c6cd645cc-cqnct | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (13x, first at 2026-12-22 00:19:30) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-22T03:56:11.580662739Z starting application
2026-12-22T03:56:11.580672322Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-22T03:56:11.580673864Z Authorization: Bearer [MASKED]
2026-12-22T03:56:11.580693572Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
