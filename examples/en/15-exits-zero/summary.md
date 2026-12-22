# Evidence: pod triagem-lab/exitszero-6765dbb7cb-wksrj

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:57:43
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `triagem-lab/exitszero-6765dbb7cb-wksrj`, resolved as Pod triagem-lab/exitszero-6765dbb7cb-wksrj
  - Pod triagem-lab/exitszero-6765dbb7cb-wksrj exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-wksrj, container app

Container app ends with code 0 (Completed) and is restarted in a loop (12 restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the last line of the previous run is: batch finished: 120 records.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `12`
- `evidence.json` `/events/11/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-wksrj_triagem-lab(f5a40d29-a41a-4b65-9d36-e990fa39ebc7)`
- `evidence.json` `/events/11/count`: `35`
- `raw/logs/app.previous.log` `L1`: `2026-12-22T03:55:38.607151361Z batch finished: 120 records`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-wksrj -c app --previous`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-wksrj`
- if it is a task that ends (batch, migration, script), run it as a Job or CronJob: the pods of a Deployment restart their containers even when they end with code 0
- if it is a server, check that its command keeps it in the foreground: a process that goes to the background (daemon mode) or an entrypoint script that returns ends the container with code 0

## Key facts

- container app in waiting: CrashLoopBackOff
- 2026-12-22 00:55:38: condition Ready=False (ContainersNotReady)
- 2026-12-22 00:55:38: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:55:38: Pod/exitszero-6765dbb7cb-wksrj: BackOff 35x; last message: Back-off restarting failed container app in pod exitszero-6765dbb7cb-wksrj_triagem-lab(f5a40d29-a41a-4b65-9d36-e990fa39ebc7)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 00:18:52
- Owner: Deployment/exitszero (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/exitszero-6765dbb7cb (revision 1, created at 2026-12-22 00:18:52, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 12 | Completed, exit 0, end 2026-12-22 00:55:38 | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:53 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:55:38 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:55:38 | containers with unready status: [app] |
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
| 2026-12-22 00:18:52 | Pod/exitszero-6765dbb7cb-wksrj | pod created |
| 2026-12-22 00:18:52 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-wksrj to triagem-worker |
| 2026-12-22 00:18:52 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-wksrj |
| 2026-12-22 00:18:53 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 00:19:24 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.056s (31.759s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 00:35:16 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Created: Container created (9x, first at 2026-12-22 00:19:24) |
| 2026-12-22 00:35:16 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Started: Container started (9x, first at 2026-12-22 00:19:24) |
| 2026-12-22 00:53:18 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:02) |
| 2026-12-22 00:54:21 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:36) |
| 2026-12-22 00:54:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady (3x, first at 2026-12-22 00:18:51) |
| 2026-12-22 00:55:38 | container/app | previous run started |
| 2026-12-22 00:55:38 | container/app | previous run ended: Completed, exit 0, end 2026-12-22 00:55:38 |
| 2026-12-22 00:55:38 | Pod/exitszero-6765dbb7cb-wksrj | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (12x, first at 2026-12-22 00:19:25) |
| 2026-12-22 00:55:38 | Pod/exitszero-6765dbb7cb-wksrj | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-wksrj_triagem-lab(f5a40d29-a41a-4b65-9d36-e990fa39ebc7) (35x, first at 2026-12-22 00:19:26) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (59 bytes).

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (59 bytes).

````
2026-12-22T03:55:38.607151361Z batch finished: 120 records
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
