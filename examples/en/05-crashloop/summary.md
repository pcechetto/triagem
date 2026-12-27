# Evidence: pod triagem-lab/crashloop-7c6cd645cc-rxrr7

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:10
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `crashloop-7c6cd645cc-rxrr7`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-rxrr7
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-rxrr7" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-rxrr7 exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 6
- Last termination: `app` Error, exit 1, end 2026-12-26 23:29:05
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 11x on Pod/crashloop-7c6cd645cc-rxrr7, last at 2026-12-26 23:31:30
- Log of `app`: 4 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app`: 4 line(s) collected, 1 recognized as error lines

### Key facts

- 2026-12-26 23:29:05: container app: last termination Error, exit 1; 6 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 23:29:05: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:29:05: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:31:30: Pod/crashloop-7c6cd645cc-rxrr7: BackOff 11x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-rxrr7_triagem-lab(a2f287ee-1923-45e7-b5a2-8caf4c102e52)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-rxrr7, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `raw/logs/app.previous.log` `L4`: `2026-12-27T02:29:05.241157406Z error: DB_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-rxrr7 -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-rxrr7`

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 23:23:22
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-26 23:23:22, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, end 2026-12-26 23:29:05 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:29:05 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:29:05 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 23:23:22 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 320m | 8.0% | 0 | 0.0% |
| memory | 5.8 Gi | 314 Mi | 5.3% | 896 Mi | 15.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 28 | 25.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 6 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-ntdtc | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:23:22 | Pod/crashloop-7c6cd645cc-rxrr7 | pod created |
| 2026-12-26 23:23:22 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-rxrr7 to triagem-worker |
| 2026-12-26 23:23:22 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-rxrr7 |
| 2026-12-26 23:23:23 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 23:23:30 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.261s (7.824s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 23:29:05 | container/app | previous run started |
| 2026-12-26 23:29:05 | container/app | previous run ended: Error, exit 1, end 2026-12-26 23:29:05 |
| 2026-12-26 23:29:05 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Created: Container created (7x, first at 2026-12-26 23:23:30) |
| 2026-12-26 23:29:05 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Started: Container started (7x, first at 2026-12-26 23:23:30) |
| 2026-12-26 23:29:05 | Pod/crashloop-7c6cd645cc-rxrr7 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, first at 2026-12-26 23:23:31) |
| 2026-12-26 23:31:30 | Pod/crashloop-7c6cd645cc-rxrr7 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-rxrr7_triagem-lab(a2f287ee-1923-45e7-b5a2-8caf4c102e52) (11x, first at 2026-12-26 23:23:32) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-27T02:29:05.241103826Z starting application
2026-12-27T02:29:05.241116742Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-27T02:29:05.241118950Z Authorization: Bearer [MASKED]
2026-12-27T02:29:05.241157406Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
