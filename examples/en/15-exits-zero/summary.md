# Evidence: pod triagem-lab/exitszero-6765dbb7cb-2lhqg

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:54
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/exitszero-6765dbb7cb-2lhqg`, resolved as Pod triagem-lab/exitszero-6765dbb7cb-2lhqg
  - Pod triagem-lab/exitszero-6765dbb7cb-2lhqg exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-2lhqg, container app

Container app ends with code 0 (Completed) and is restarted in a loop (9 restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the last line of the previous run is: batch finished: 120 records.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `9`
- `evidence.json` `/events/12/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-2lhqg_triagem-lab(d7ae7441-8a52-470d-9562-756c785a14af)`
- `evidence.json` `/events/12/count`: `25`
- `raw/logs/app.previous.log` `L1`: `2026-12-22T16:51:30.400741482Z batch finished: 120 records`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-2lhqg -c app --previous`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-2lhqg`
- if it is a task that ends (batch, migration, script), run it as a Job or CronJob: the pods of a Deployment restart their containers even when they end with code 0
- if it is a server, check that its command keeps it in the foreground: a process that goes to the background (daemon mode) or an entrypoint script that returns ends the container with code 0

## Key facts

- container app in waiting: CrashLoopBackOff
- 2026-12-22 13:51:30: condition Ready=False (ContainersNotReady)
- 2026-12-22 13:51:30: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:55:15: Pod/exitszero-6765dbb7cb-2lhqg: BackOff 25x; last message: Back-off restarting failed container app in pod exitszero-6765dbb7cb-2lhqg_triagem-lab(d7ae7441-8a52-470d-9562-756c785a14af)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 13:29:40
- Owner: Deployment/exitszero (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/exitszero-6765dbb7cb (revision 1, created at 2026-12-22 13:29:40, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 9 | Completed, exit 0, end 2026-12-22 13:51:30 | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:40 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:51:30 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:51:30 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:29:40 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:38:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:38:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:38:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:38:07 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5qrzt | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-2lhqg | Running | 0/1 | 9 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-thg4p | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-7m6d2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-cgwpg | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-mkd9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:25 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 13:29:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 13:29:40 | Pod/exitszero-6765dbb7cb-2lhqg | pod created |
| 2026-12-22 13:29:40 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-2lhqg to triagem-worker2 |
| 2026-12-22 13:29:40 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 13:29:40 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-2lhqg |
| 2026-12-22 13:29:50 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 4.202s (9.88s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 13:37:50 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (2x, first at 2026-12-22 13:32:20) |
| 2026-12-22 13:37:57 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 13:38:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, first at 2026-12-22 13:29:37) |
| 2026-12-22 13:46:29 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Created: Container created (9x, first at 2026-12-22 13:29:50) |
| 2026-12-22 13:46:29 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Started: Container started (9x, first at 2026-12-22 13:29:51) |
| 2026-12-22 13:51:30 | container/app | previous run started |
| 2026-12-22 13:51:30 | container/app | previous run ended: Completed, exit 0, end 2026-12-22 13:51:30 |
| 2026-12-22 13:51:30 | Pod/exitszero-6765dbb7cb-2lhqg | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (9x, first at 2026-12-22 13:29:52) |
| 2026-12-22 13:55:15 | Pod/exitszero-6765dbb7cb-2lhqg | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-2lhqg_triagem-lab(d7ae7441-8a52-470d-9562-756c785a14af) (25x, first at 2026-12-22 13:29:53) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (59 bytes).

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (59 bytes).

````
2026-12-22T16:51:30.400741482Z batch finished: 120 records
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
