# Evidence: pod triagem-lab/crashloop-77bb5f6585-7mtch

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-6-g0feff32-dirty
- Target received: `crashloop-77bb5f6585-7mtch`, resolved as Pod triagem-lab/crashloop-77bb5f6585-7mtch
  - namespace triagem-lab found by searching for "crashloop-77bb5f6585-7mtch" in all namespaces
  - Pod triagem-lab/crashloop-77bb5f6585-7mtch exists

## Key facts

- 2026-12-16 12:41:47: container app: last termination Error, exit 1; 1 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 12:41:48: condition Ready=False (ContainersNotReady)
- 2026-12-16 12:41:48: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:49: Pod/crashloop-77bb5f6585-7mtch: BackOff 2x; last message: Back-off restarting failed container app in pod crashloop-77bb5f6585-7mtch_triagem-lab(25827525-7c56-45e9-b9d9-e9acc9f33396)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 12:41:38
- Owner: Deployment/crashloop (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/crashloop-77bb5f6585 (revision 1, created at 2026-12-16 12:41:38, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 1 | Error, exit 1, end 2026-12-16 12:41:47 | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
  - env: `SENHA_FAKE` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:48 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:48 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 12:41:38 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:03 | kubelet is posting ready status |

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
| triagem-lab/crashloop-77bb5f6585-7mtch | Running | 0/1 | 1 | Error | 8 Mi |
| triagem-lab/liveness-7f5857cbdf-mnnwn | Running | 1/1 | 1 | Completed | 16 Mi |
| kube-system/kindnet-5nf7d | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-md28c | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 12:40:53 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 12:41:03 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 12:41:38 | Pod/crashloop-77bb5f6585-7mtch | pod created |
| 2026-12-16 12:41:38 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-77bb5f6585-7mtch to triagem-worker |
| 2026-12-16 12:41:38 | ReplicaSet/crashloop-77bb5f6585 | [Normal] SuccessfulCreate: Created pod: crashloop-77bb5f6585-7mtch |
| 2026-12-16 12:41:39 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-16 12:41:47 | container/app | previous run started |
| 2026-12-16 12:41:47 | container/app | previous run ended: Error, exit 1, end 2026-12-16 12:41:47 |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.491s (7.913s including waiting). Image size: 1906887 bytes. |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Created: Container created (2x, first at 2026-12-16 12:41:47) |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Started: Container started (2x, first at 2026-12-16 12:41:47) |
| 2026-12-16 12:41:47 | Pod/crashloop-77bb5f6585-7mtch | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-16 12:41:49 | Pod/crashloop-77bb5f6585-7mtch | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-77bb5f6585-7mtch_triagem-lab(25827525-7c56-45e9-b9d9-e9acc9f33396) (2x, first at 2026-12-16 12:41:48) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, current run

Same content as the previous run, ignoring timestamps. Full log in `raw/logs/app.log` (257 bytes).

### app, previous run (previous)

4 lines in total; below, the last 4 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (257 bytes).

````
2026-12-16T15:41:47.846618113Z iniciando aplicação
2026-12-16T15:41:47.846880744Z conectando em postgres://app:[MASKED]@db:5432/app
2026-12-16T15:41:47.846882911Z Authorization: Bearer [MASKED]
2026-12-16T15:41:47.846618196Z erro: variavel DB_URL ausente
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
