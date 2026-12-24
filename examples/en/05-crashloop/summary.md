# Evidence: pod triagem-lab/crashloop-7c6cd645cc-c4js2

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 16:29:37
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1
- Target received: `crashloop-7c6cd645cc-c4js2`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-c4js2
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-c4js2" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-c4js2 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-c4js2, container app

Container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `evidence.json` `/pod/containers/0/restartCount`: `4`
- `raw/logs/app.previous.log` `L4`: `2026-12-24T19:28:20.617154754Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-c4js2 -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-c4js2`

## Key facts

- 2026-12-24 16:28:20: container app: last termination Error, exit 1; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-24 16:28:20: condition Ready=False (ContainersNotReady)
- 2026-12-24 16:28:20: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:29:36: Pod/crashloop-7c6cd645cc-c4js2: BackOff 6x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-c4js2_triagem-lab(84442967-78f7-4a58-92f2-1c8d1500ec5d)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-24 16:26:36
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-24 16:26:36, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | Error, exit 1, end 2026-12-24 16:28:20 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 16:26:36 |  |
| Initialized | True |  | 2026-12-24 16:26:36 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:28:20 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:28:20 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 16:26:36 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:32 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/exitszero-6765dbb7cb-7k82j | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/liveness-7b94f5649c-4qkqx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-nvnvb | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c4js2 | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-wkfgp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-fb4nv | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 16:26:22 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 16:26:32 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 16:26:36 | Pod/crashloop-7c6cd645cc-c4js2 | pod created |
| 2026-12-24 16:26:36 | Pod/crashloop-7c6cd645cc-c4js2 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-c4js2 to triagem-worker |
| 2026-12-24 16:26:36 | Pod/crashloop-7c6cd645cc-c4js2 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 16:26:36 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-c4js2 |
| 2026-12-24 16:26:45 | Pod/crashloop-7c6cd645cc-c4js2 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.658s (8.614s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 16:28:20 | container/app | previous run started |
| 2026-12-24 16:28:20 | container/app | previous run ended: Error, exit 1, end 2026-12-24 16:28:20 |
| 2026-12-24 16:28:20 | Pod/crashloop-7c6cd645cc-c4js2 | [Normal] Created: Container created (5x, first at 2026-12-24 16:26:45) |
| 2026-12-24 16:28:20 | Pod/crashloop-7c6cd645cc-c4js2 | [Normal] Started: Container started (5x, first at 2026-12-24 16:26:45) |
| 2026-12-24 16:28:20 | Pod/crashloop-7c6cd645cc-c4js2 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (4x, first at 2026-12-24 16:26:45) |
| 2026-12-24 16:29:36 | Pod/crashloop-7c6cd645cc-c4js2 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-c4js2_triagem-lab(84442967-78f7-4a58-92f2-1c8d1500ec5d) (6x, first at 2026-12-24 16:26:46) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-24T19:28:20.617155588Z starting application
2026-12-24T19:28:20.617227517Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-24T19:28:20.617230226Z Authorization: Bearer [MASKED]
2026-12-24T19:28:20.617154754Z error: DB_URL variable is missing
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
