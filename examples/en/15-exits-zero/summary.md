# Evidence: pod triagem-lab/exitszero-6765dbb7cb-5cc5m

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:43:06
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/exitszero-6765dbb7cb-5cc5m`, resolved as Pod triagem-lab/exitszero-6765dbb7cb-5cc5m
  - Pod triagem-lab/exitszero-6765dbb7cb-5cc5m exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Last termination: `app` Completed, exit 0, end 2027-01-01 22:41:42
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/exitszero-6765dbb7cb-5cc5m, last at 2027-01-01 22:43:06
- Log of `app`: 1 line(s) collected, 0 recognized as error lines
- Log of the previous run of `app`: 1 line(s) collected, 0 recognized as error lines

### Key facts

- container app in waiting: CrashLoopBackOff
- 2027-01-01 22:41:43: condition Ready=False (ContainersNotReady)
- 2027-01-01 22:41:43: condition ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:43:06: Pod/exitszero-6765dbb7cb-5cc5m: BackOff 6x; last message: Back-off restarting failed container app in pod exitszero-6765dbb7cb-5cc5m_triagem-lab(60beea5f-fefa-49c8-8af5-d7811191540e)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCompletesInLoop: Pod/exitszero-6765dbb7cb-5cc5m, container app

Container app ends with code 0 (Completed) and is restarted in a loop (5 restarts): its process finishes as if its work were done, but restartPolicy Always starts it again; the last line of the previous run is: batch finished: 120 records.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Completed`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/9/message`: `Back-off restarting failed container app in pod exitszero-6765dbb7cb-5cc5m_triagem-lab(60beea5f-fefa-49c8-8af5-d7811191540e)`
- `evidence.json` `/events/9/count`: `6`
- `raw/logs/app.previous.log` `L1`: `2027-01-02T01:41:42.884170829Z batch finished: 120 records`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs exitszero-6765dbb7cb-5cc5m -c app --previous`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod exitszero-6765dbb7cb-5cc5m`
- if it is a task that ends (batch, migration, script), run it as a Job or CronJob: the pods of a Deployment restart their containers even when they end with code 0
- if it is a server, check that its command keeps it in the foreground: a process that goes to the background (daemon mode) or an entrypoint script that returns ends the container with code 0

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2027-01-01 22:38:39
- Owner: Deployment/exitszero (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/exitszero-6765dbb7cb (revision 1, created at 2027-01-01 22:38:39, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, end 2027-01-01 22:41:42 | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:39 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:41:43 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:41:43 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:38:39 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 260m | 6.5% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-lqs8q | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-8cz5m | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-bvtsv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-5cc5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-4k4ts | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fhbnv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fm882 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-j66jn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-twmr8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-x7np4 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-zttfq | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-6nx9p | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-bpm4q | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-4b8rk | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9v48h | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f465l | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gsbmb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-h4k75 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lfgc7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lwlns | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rbhcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rk6wc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rpqc4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rzfdg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-sl2w4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-wbb8t | Running | 1/1 | 0 | - | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2027-01-01 22:38:39 | Pod/exitszero-6765dbb7cb-5cc5m | pod created |
| 2027-01-01 22:38:39 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Scheduled: Successfully assigned triagem-lab/exitszero-6765dbb7cb-5cc5m to triagem-worker |
| 2027-01-01 22:38:39 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2027-01-01 22:38:39 | ReplicaSet/exitszero-6765dbb7cb | [Normal] SuccessfulCreate: Created pod: exitszero-6765dbb7cb-5cc5m |
| 2027-01-01 22:38:49 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.001s (9.984s including waiting). Image size: 1906887 bytes. |
| 2027-01-01 22:41:42 | container/app | previous run started |
| 2027-01-01 22:41:42 | container/app | previous run ended: Completed, exit 0, end 2027-01-01 22:41:42 |
| 2027-01-01 22:41:42 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Created: Container created (6x, first at 2027-01-01 22:38:49) |
| 2027-01-01 22:41:42 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Started: Container started (6x, first at 2027-01-01 22:38:49) |
| 2027-01-01 22:41:42 | Pod/exitszero-6765dbb7cb-5cc5m | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, first at 2027-01-01 22:38:50) |
| 2027-01-01 22:43:06 | Pod/exitszero-6765dbb7cb-5cc5m | [Warning] BackOff: Back-off restarting failed container app in pod exitszero-6765dbb7cb-5cc5m_triagem-lab(60beea5f-fefa-49c8-8af5-d7811191540e) (6x, first at 2027-01-01 22:38:51) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (59 bytes).

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (59 bytes).

````
2027-01-02T01:41:42.884170829Z batch finished: 120 records
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
