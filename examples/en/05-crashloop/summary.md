# Evidence: pod triagem-lab/crashloop-7c6cd645cc-nzg2q

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 23:08:58
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.0
- Target received: `crashloop-7c6cd645cc-nzg2q`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-nzg2q
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-nzg2q" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-nzg2q exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-nzg2q, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `raw/logs/app.previous.log` `L1`: `2026-12-23T02:07:40.047393633Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-nzg2q -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-nzg2q`

## Key facts

- 2026-12-22 23:07:40: container app: last termination Error, exit 1; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-22 23:07:40: condition Ready=False (ContainersNotReady)
- 2026-12-22 23:07:40: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:08:56: Pod/crashloop-7c6cd645cc-nzg2q: BackOff 7x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-nzg2q_triagem-lab(69f120b6-b214-47b4-a4c7-cdbbfbf93eec)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 23:04:36
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-22 23:04:36, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Error, exit 1, end 2026-12-22 23:07:40 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 23:04:36 |  |
| Initialized | True |  | 2026-12-22 23:04:36 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:07:40 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:07:40 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 23:04:36 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:31 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-kl7c4 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-nzg2q | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-rk69n | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-gv9vj | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-p6d9s | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 23:04:19 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-22 23:04:21 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 23:04:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 23:04:36 | Pod/crashloop-7c6cd645cc-nzg2q | pod created |
| 2026-12-22 23:04:36 | Pod/crashloop-7c6cd645cc-nzg2q | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-nzg2q to triagem-worker |
| 2026-12-22 23:04:36 | Pod/crashloop-7c6cd645cc-nzg2q | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 23:04:36 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-nzg2q |
| 2026-12-22 23:04:40 | Pod/crashloop-7c6cd645cc-nzg2q | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.399s (3.399s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 23:07:39 | Pod/crashloop-7c6cd645cc-nzg2q | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 23:04:41) |
| 2026-12-22 23:07:40 | container/app | previous run started |
| 2026-12-22 23:07:40 | container/app | previous run ended: Error, exit 1, end 2026-12-22 23:07:40 |
| 2026-12-22 23:07:40 | Pod/crashloop-7c6cd645cc-nzg2q | [Normal] Created: Container created (6x, first at 2026-12-22 23:04:40) |
| 2026-12-22 23:07:40 | Pod/crashloop-7c6cd645cc-nzg2q | [Normal] Started: Container started (6x, first at 2026-12-22 23:04:40) |
| 2026-12-22 23:08:56 | Pod/crashloop-7c6cd645cc-nzg2q | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-nzg2q_triagem-lab(69f120b6-b214-47b4-a4c7-cdbbfbf93eec) (7x, first at 2026-12-22 23:04:42) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-23T02:07:40.047393633Z error: DB_URL variable is missing
2026-12-23T02:07:40.047411026Z starting application
2026-12-23T02:07:40.047547170Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-23T02:07:40.047548213Z Authorization: Bearer [MASKED]
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
