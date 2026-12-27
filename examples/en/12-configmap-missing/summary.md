# Evidence: pod triagem-lab/configmap-7d9f8c569f-k7d24

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 23:32:14
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.0
- Target received: `triagem-lab/configmap-7d9f8c569f-k7d24`, resolved as Pod triagem-lab/configmap-7d9f8c569f-k7d24
  - Pod triagem-lab/configmap-7d9f8c569f-k7d24 exists

## What was observed

- Phase: Pending, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CreateContainerConfigError))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Failed 26x on Pod/configmap-7d9f8c569f-k7d24, last at 2026-12-26 23:28:39
- Log of `app`: never started (CreateContainerConfigError); no logs

### Key facts

- container app in waiting: CreateContainerConfigError: configmap "app-settings" not found
- 2026-12-26 23:23:22: condition Ready=False (ContainersNotReady)
- 2026-12-26 23:23:22: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:28:39: Pod/configmap-7d9f8c569f-k7d24: Failed 26x; last message: Error: configmap "app-settings" not found

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-k7d24, container app

Container app does not start: it references ConfigMap app-settings, not found in namespace triagem-lab.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/8/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Next steps (the commands shown only read; any change is up to you):

- check whether ConfigMap app-settings exists in the namespace: `kubectl -n triagem-lab get configmap app-settings`
- if a deploy step creates it (Helm, Kustomize, External Secrets or another operator), check that step for this namespace; triagem does not read ConfigMaps or Secrets
- see whether the reference came with a new revision: `kubectl -n triagem-lab rollout history deployment/configmap`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 23:23:22
- Owner: Deployment/configmap (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/configmap-7d9f8c569f (revision 1, created at 2026-12-26 23:23:22, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CreateContainerConfigError) | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted), `DB_HOST` (configMap app-settings/db-host)
  - logs: never started (CreateContainerConfigError); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:22 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:22 | containers with unready status: [app] |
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
| cpu | 4 | 270m | 6.8% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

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
| 2026-12-26 23:23:22 | Pod/configmap-7d9f8c569f-k7d24 | pod created |
| 2026-12-26 23:23:22 | Pod/configmap-7d9f8c569f-k7d24 | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-k7d24 to triagem-worker |
| 2026-12-26 23:23:22 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-k7d24 |
| 2026-12-26 23:23:23 | Pod/configmap-7d9f8c569f-k7d24 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 23:23:31 | Pod/configmap-7d9f8c569f-k7d24 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.021s (8.666s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 23:28:25 | Pod/configmap-7d9f8c569f-k7d24 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (24x, first at 2026-12-26 23:23:32) |
| 2026-12-26 23:28:39 | Pod/configmap-7d9f8c569f-k7d24 | [Warning] Failed: Error: configmap "app-settings" not found (26x, first at 2026-12-26 23:23:31) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
