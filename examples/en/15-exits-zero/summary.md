# Evidence: pod triagem-lab/exitszero-6765dbb7cb-7xqvc

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-21 22:22:44
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.8.0
- Target received: `triagem-lab/exitszero-6765dbb7cb-7xqvc`, resolved as Pod triagem-lab/exitszero-6765dbb7cb-7xqvc
  - Pod triagem-lab/exitszero-6765dbb7cb-7xqvc exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-7xqvc, container app

Container app ends with code 0 (Completed) and is restarted in a loop (5 restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the last line of the last run is: batch finished: 120 records.

Evidence:

- `evidence.json` `/pod/containers/0/state/termination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-7xqvc_triagem-lab(3017d2b0-f5d8-4bf7-bcf8-fc83ea0c8110)`
- `evidence.json` `/events/10/count`: `7`
- `raw/logs/app.log` `L1`: `2026-12-22T01:21:33.808509307Z batch finished: 120 records`

Next steps (the commands only read):

- read the whole log of the last run: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-7xqvc -c app`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-7xqvc`
- if it is a task that ends (batch, migration, script), run it as a Job or CronJob: the pods of a Deployment restart their containers even when they end with code 0
- if it is a server, check that its command keeps it in the foreground: a process that goes to the background (daemon mode) or an entrypoint script that returns ends the container with code 0

## Key facts

- 2026-12-21 22:21:34: condition Ready=False (ContainersNotReady)
- 2026-12-21 22:21:34: condition ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:21:34: Pod/exitszero-6765dbb7cb-7xqvc: BackOff 7x; last message: Back-off restarting failed container app in pod exitszero-6765dbb7cb-7xqvc_triagem-lab(3017d2b0-f5d8-4bf7-bcf8-fc83ea0c8110)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-21 22:18:28
- Owner: Deployment/exitszero (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/exitszero-6765dbb7cb (revision 1, created at 2026-12-21 22:18:28, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: Completed, exit 0, end 2026-12-21 22:21:33 | false | 5 | Completed, exit 0, end 2026-12-21 22:20:12 | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:29 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:21:34 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:21:34 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-l4bsp | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-49c5c | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7xqvc | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-k2k9z | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-7jpqp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-glc67 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/exitszero-6765dbb7cb-7xqvc | pod created |
| 2026-12-21 22:18:28 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-7xqvc to triagem-worker |
| 2026-12-21 22:18:28 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-7xqvc |
| 2026-12-21 22:18:29 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-21 22:18:39 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.046s (10.194s including waiting). Image size: 1906887 bytes. |
| 2026-12-21 22:20:12 | container/app | previous run started |
| 2026-12-21 22:20:12 | container/app | previous run ended: Completed, exit 0, end 2026-12-21 22:20:12 |
| 2026-12-21 22:21:33 | container/app | ended: Completed, exit 0, end 2026-12-21 22:21:33 |
| 2026-12-21 22:21:33 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Created: Container created (6x, first at 2026-12-21 22:18:39) |
| 2026-12-21 22:21:33 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Started: Container started (6x, first at 2026-12-21 22:18:39) |
| 2026-12-21 22:21:33 | Pod/exitszero-6765dbb7cb-7xqvc | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2026-12-21 22:18:39) |
| 2026-12-21 22:21:34 | Pod/exitszero-6765dbb7cb-7xqvc | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-7xqvc_triagem-lab(3017d2b0-f5d8-4bf7-bcf8-fc83ea0c8110) (7x, first at 2026-12-21 22:18:40) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.log` (59 bytes).

````
2026-12-22T01:21:33.808509307Z batch finished: 120 records
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- previous log of container app unavailable: unable to retrieve container logs for containerd://857004789ad4c1ac88230eb68d04fad0e713a65fac5a0775aa00af7974a268e8

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
