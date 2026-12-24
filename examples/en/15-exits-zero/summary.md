# Evidence: pod triagem-lab/exitszero-6765dbb7cb-2wfkr

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 18:20:35
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1-5-g9eb7dea
- Target received: `triagem-lab/exitszero-6765dbb7cb-2wfkr`, resolved as Pod triagem-lab/exitszero-6765dbb7cb-2wfkr
  - Pod triagem-lab/exitszero-6765dbb7cb-2wfkr exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` Completed, exit 0, end 2026-12-24 18:19:25
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 8x on Pod/exitszero-6765dbb7cb-2wfkr, last at 2026-12-24 18:20:35
- Log of `app`: 1 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback
- Log of the previous run of `app`: 1 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- container app in waiting: CrashLoopBackOff
- 2026-12-24 18:19:26: condition Ready=False (ContainersNotReady)
- 2026-12-24 18:19:26: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:20:35: Pod/exitszero-6765dbb7cb-2wfkr: BackOff 8x; last message: Back-off restarting failed container app in pod exitszero-6765dbb7cb-2wfkr_triagem-lab(f7698dca-d53d-47fb-abf5-1fae386c9a3e)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-2wfkr, container app

Container app ends with code 0 (Completed) and is restarted in a loop (5 restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the last line of the previous run is: batch finished: 120 records.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/9/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-2wfkr_triagem-lab(f7698dca-d53d-47fb-abf5-1fae386c9a3e)`
- `evidence.json` `/events/9/count`: `8`
- `raw/logs/app.previous.log` `L1`: `2026-12-24T21:19:25.397214208Z batch finished: 120 records`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-2wfkr -c app --previous`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-2wfkr`
- if it is a task that ends (batch, migration, script), run it as a Job or CronJob: the pods of a Deployment restart their containers even when they end with code 0
- if it is a server, check that its command keeps it in the foreground: a process that goes to the background (daemon mode) or an entrypoint script that returns ends the container with code 0

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 18:16:10
- Owner: Deployment/exitszero (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/exitszero-6765dbb7cb (revision 1, created at 2026-12-24 18:16:09, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2026-12-24 18:19:25 | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:10 |  |
| Initialized | True |  | 2026-12-24 18:16:10 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:19:26 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:19:26 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:16:10 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:10 | Pod/exitszero-6765dbb7cb-2wfkr | pod created |
| 2026-12-24 18:16:10 | Pod/exitszero-6765dbb7cb-2wfkr | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-2wfkr to triagem-worker |
| 2026-12-24 18:16:10 | Pod/exitszero-6765dbb7cb-2wfkr | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 18:16:10 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-2wfkr |
| 2026-12-24 18:16:21 | Pod/exitszero-6765dbb7cb-2wfkr | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 972ms (10.609s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 18:19:25 | container/app | previous run started |
| 2026-12-24 18:19:25 | container/app | previous run ended: Completed, exit 0, end 2026-12-24 18:19:25 |
| 2026-12-24 18:19:25 | Pod/exitszero-6765dbb7cb-2wfkr | [Normal] Created: Container created (6x, first at 2026-12-24 18:16:21) |
| 2026-12-24 18:19:25 | Pod/exitszero-6765dbb7cb-2wfkr | [Normal] Started: Container started (6x, first at 2026-12-24 18:16:21) |
| 2026-12-24 18:19:25 | Pod/exitszero-6765dbb7cb-2wfkr | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-24 18:16:21) |
| 2026-12-24 18:20:35 | Pod/exitszero-6765dbb7cb-2wfkr | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-2wfkr_triagem-lab(f7698dca-d53d-47fb-abf5-1fae386c9a3e) (8x, first at 2026-12-24 18:16:22) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (59 bytes).

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (59 bytes).

````
2026-12-24T21:19:25.397214208Z batch finished: 120 records
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
