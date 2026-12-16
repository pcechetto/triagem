# Evidence: pod triagem-lab/crashloop-7c6cd645cc-hwdf5

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 13:46:48
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-16-gcd2e5a5-dirty
- Target received: `crashloop-7c6cd645cc-hwdf5`, resolved as Pod triagem-lab/crashloop-7c6cd645cc-hwdf5
  - namespace triagem-lab found by searching for "crashloop-7c6cd645cc-hwdf5" in all namespaces
  - Pod triagem-lab/crashloop-7c6cd645cc-hwdf5 exists

## Key facts

- 2026-12-16 13:45:32: container app: last termination Error, exit 1; 6 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 13:45:33: condition Ready=False (ContainersNotReady)
- 2026-12-16 13:45:33: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:46:41: Pod/crashloop-7c6cd645cc-hwdf5: BackOff 10x; last message: Back-off restarting failed container app in pod crashloop-7c6cd645cc-hwdf5_triagem-lab(1a691a6b-5692-4a17-8ee5-26c946e96d6f)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 13:39:44
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-7c6cd645cc (revision 1, created at 2026-12-16 13:39:44, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 6 | Error, exit 1, end 2026-12-16 13:45:32 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 13:39:44 |  |
| Initialized | True |  | 2026-12-16 13:39:44 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:45:33 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:45:33 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 13:39:44 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 13:39:27 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 13:39:27 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 13:39:27 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 13:39:39 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 5.8 Gi | 74 Mi | 1.3% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-bbbfs | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-hwdf5 | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-hksx7 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-r96ld | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 13:39:29 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 13:39:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 13:39:44 | Pod/crashloop-7c6cd645cc-hwdf5 | pod created |
| 2026-12-16 13:39:44 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-7c6cd645cc-hwdf5 to triagem-worker |
| 2026-12-16 13:39:44 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 13:39:44 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-hwdf5 |
| 2026-12-16 13:39:52 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.511s (8.307s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 13:45:32 | container/app | previous run started |
| 2026-12-16 13:45:32 | container/app | previous run ended: Error, exit 1, end 2026-12-16 13:45:32 |
| 2026-12-16 13:45:32 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Created: Container created (7x, first at 2026-12-16 13:39:52) |
| 2026-12-16 13:45:32 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Started: Container started (7x, first at 2026-12-16 13:39:52) |
| 2026-12-16 13:45:32 | Pod/crashloop-7c6cd645cc-hwdf5 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, first at 2026-12-16 13:39:53) |
| 2026-12-16 13:46:41 | Pod/crashloop-7c6cd645cc-hwdf5 | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-7c6cd645cc-hwdf5_triagem-lab(1a691a6b-5692-4a17-8ee5-26c946e96d6f) (10x, first at 2026-12-16 13:39:54) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (260 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (260 bytes).

````
2026-12-16T16:45:32.724355500Z error: DB_URL variable is missing
2026-12-16T16:45:32.724385209Z starting application
2026-12-16T16:45:32.724420459Z connecting to postgres://app:[MASKED]@db:5432/app
2026-12-16T16:45:32.724422625Z Authorization: Bearer [MASKED]
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
