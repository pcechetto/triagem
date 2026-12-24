# Evidence: pod triagem-lab/crashloop-7c6cd645cc-qnjc4

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:58:19
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0
- Target received: `crashloop-7c6cd645cc-qnjc4`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-qnjc4
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-qnjc4" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-qnjc4 exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` Error, exit 1, end 2026-12-24 19:56:50
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 7x on Pod/crashloop-7c6cd645cc-qnjc4, last at 2026-12-24 19:58:19
- Log of `app`: 4 line(s) collected, 1 with error, erro, fatal, panic, exception, caused by or traceback
- Log of the previous run of `app`: 4 line(s) collected, 1 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- 2026-12-24 19:56:50: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-24 19:56:50: condition Ready=False (ContainersNotReady)
- 2026-12-24 19:56:50: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:58:19: Pod/crashloop-7c6cd645cc-qnjc4: BackOff 7x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-qnjc4_triagem-lab(b96170a9-c1c2-4b29-95d7-3296242153ab)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-qnjc4, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L4`: `2026-12-24T22:56:50.126326689Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-qnjc4 -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-qnjc4`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 19:53:08
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-24 19:53:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-24 19:56:50 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:56:50 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:56:50 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Pod's node: triagem-worker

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
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-qnjc4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-84mll | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-9l2r5 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-6gpbp | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-jt9kp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/migration-t5jd2 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-bqmfm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-pt784 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:52:43 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/crashloop-7c6cd645cc-qnjc4 | pod created |
| 2026-12-24 19:53:08 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-qnjc4 to triagem-worker |
| 2026-12-24 19:53:08 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 19:53:08 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-qnjc4 |
| 2026-12-24 19:53:45 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 31.938s (36.416s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 19:56:50 | container/app | previous run started |
| 2026-12-24 19:56:50 | container/app | previous run ended: Error, exit 1, end 2026-12-24 19:56:50 |
| 2026-12-24 19:56:50 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Created: Container created (6x, first at 2026-12-24 19:53:45) |
| 2026-12-24 19:56:50 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Started: Container started (6x, first at 2026-12-24 19:53:45) |
| 2026-12-24 19:56:50 | Pod/crashloop-7c6cd645cc-qnjc4 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 19:53:45) |
| 2026-12-24 19:58:19 | Pod/crashloop-7c6cd645cc-qnjc4 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-qnjc4_triagem-lab(b96170a9-c1c2-4b29-95d7-3296242153ab) (7x, first at 2026-12-24 19:53:46) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-24T22:56:50.126297178Z starting application
2026-12-24T22:56:50.126306974Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-24T22:56:50.126308766Z Authorization: Bearer [MASKED]
2026-12-24T22:56:50.126326689Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
