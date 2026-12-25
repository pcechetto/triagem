# Evidence: pod triagem-lab/pressure

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 09:38:36
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.1
- Target received: `triagem-lab/pressure`, resolved as Pod triagem-lab/pressure
  - Pod triagem-lab/pressure exists

## What was observed

- Phase: Failed (Evicted), on node triagem-worker3
- Ready containers: 0/1 (`app` unknown)
- Restarts: 0
- Last termination: none recorded
- Pod conditions: Kubernetes reported none
- Warning events: Evicted 1x on Pod/pressure, last at 2026-12-25 09:33:50; EvictionThresholdMet 25x on Node/triagem-worker3, last at 2026-12-25 09:37:44
- Log of `app`: never started (no status); no logs

### Key facts

- pod in phase Failed with reason Evicted: Pod was rejected: The node had condition: [MemoryPressure].
- 2026-12-25 09:33:44: node triagem-worker3: condition MemoryPressure=True (KubeletHasInsufficientMemory)
- 2026-12-25 09:37:44: Node/triagem-worker3: EvictionThresholdMet 25x; last message: Attempting to reclaim memory
- 2026-12-25 09:33:50: Pod/pressure: Evicted 1x; last message: The node had condition: [MemoryPressure].

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodEvicted: Pod/pressure

The kubelet of node triagem-worker3 rejected the pod on arrival because the node had condition MemoryPressure, so the pod never started.

Evidence:

- `evidence.json` `/pod/reason`: `Evicted`
- `evidence.json` `/pod/message`: `Pod was rejected: The node had condition: [MemoryPressure].`
- `evidence.json` `/pod/nodeName`: `triagem-worker3`
- `evidence.json` `/node/conditions/0/type`: `MemoryPressure`
- `evidence.json` `/node/conditions/0/status`: `True`

Next steps (the commands shown only read; any change is up to you):

- see the node's conditions, eviction events and allocated resources: `kubectl describe node triagem-worker3`
- see what runs on the node: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker3`
- compare with the kubelet's eviction thresholds (evictionHard in its configuration): a threshold set too high also causes this
- a pod without a controller is not recreated after an eviction: it must be created again

## Pod

- Phase: Failed (Evicted)
- Ready containers: 0/1
- Node: triagem-worker3
- QoS: BestEffort
- Created at: 2026-12-25 09:33:50
- Message: Pod was rejected: The node had condition: [MemoryPressure]. 

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | unknown | false | 0 | - | - | - |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: never started (no status); no logs

## Pod's node: triagem-worker3

- Taints: triagem-lab/pressure=true:NoSchedule, node.kubernetes.io/memory-pressure:NoSchedule

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | True | KubeletHasInsufficientMemory | 2026-12-25 09:33:44 | kubelet has insufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:45 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 100m | 2.5% | 0 | 0.0% |
| memory | 64 Mi | 50 Mi | 78.1% | 0 | 0.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 2 | 1.8% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| kube-system/kindnet-hnthl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-8fpw5 | Running | 1/1 | 0 | - | 0 |
| triagem-lab/pressure | Failed | 0/1 | 0 | Evicted | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 09:33:33 | Node/triagem-worker3 | [Normal] Starting: Starting kubelet. |
| 2026-12-25 09:33:35 | Node/triagem-worker3 | [Normal] Starting:  |
| 2026-12-25 09:33:44 | Node/triagem-worker3 | [Normal] NodeHasInsufficientMemory: Node triagem-worker3 status is now: NodeHasInsufficientMemory (5x, first at 2026-12-25 09:33:44) |
| 2026-12-25 09:33:45 | Node/triagem-worker3 | [Normal] NodeReady: Node triagem-worker3 status is now: NodeReady |
| 2026-12-25 09:33:50 | Pod/pressure | pod created |
| 2026-12-25 09:33:50 | Pod/pressure | [Warning] Evicted: The node had condition: [MemoryPressure].  |
| 2026-12-25 09:37:44 | Node/triagem-worker3 | [Warning] EvictionThresholdMet: Attempting to reclaim memory (25x, first at 2026-12-25 09:33:43) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
