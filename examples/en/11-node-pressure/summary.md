# Evidence: node triagem-worker3

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:58:26
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0

## What was observed

- Node conditions: MemoryPressure=True, DiskPressure=False, PIDPressure=False, Ready=True
- Unschedulable (cordon): false
- Taints: triagem-lab/pressure=true:NoSchedule, node.kubernetes.io/memory-pressure:NoSchedule
- Pods on the node: 3 (Failed 1, Running 2); with restarts: 0
- Warning events: EvictionThresholdMet 31x on Node/triagem-worker3, last at 2026-12-24 19:57:52

### Key facts

- 2026-12-24 19:52:52: node triagem-worker3: condition MemoryPressure=True (KubeletHasInsufficientMemory)
- 2026-12-24 19:57:52: Node/triagem-worker3: EvictionThresholdMet 31x; last message: Attempting to reclaim memory

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### NodeUnderPressure: Node/triagem-worker3

Node triagem-worker3 reports MemoryPressure: its available memory is below the kubelet's eviction threshold, so the kubelet evicts pods (first those using more memory than they request) and rejects new BestEffort pods, and a taint keeps new pods away; likely pods far above their memory requests, or processes outside Kubernetes.

Evidence:

- `evidence.json` `/node/conditions/0/type`: `MemoryPressure`
- `evidence.json` `/node/conditions/0/status`: `True`
- `evidence.json` `/node/conditions/0/message`: `kubelet has insufficient memory available`
- `evidence.json` `/node/taints/1`: `node.kubernetes.io/memory-pressure:NoSchedule`
- `evidence.json` `/node/allocatable/memory`: `64Mi`

Next steps (the commands only read):

- see the node's conditions, eviction events and allocated resources: `kubectl describe node triagem-worker3`
- see which pods use the most memory and compare with their requests: `kubectl top pods -A --sort-by=memory`
- see what runs on the node: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker3`
- compare with the kubelet's eviction thresholds (evictionHard in its configuration): a threshold set too high also causes this

## Node triagem-worker3

- Taints: triagem-lab/pressure=true:NoSchedule, node.kubernetes.io/memory-pressure:NoSchedule

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | True | KubeletHasInsufficientMemory | 2026-12-24 19:52:52 | kubelet has insufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 100m | 2.5% | 0 | 0.0% |
| memory | 64 Mi | 50 Mi | 78.1% | 0 | 0.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 2 | 1.8% | - | - |

### Node pods (by restarts)

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| kube-system/kindnet-j6ljr | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-kg9xt | Running | 1/1 | 0 | - | 0 |
| triagem-lab/pressure | Failed | 0/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:52:42 | Node/triagem-worker3 | [Normal] Starting: Starting kubelet. |
| 2026-12-24 19:52:42 | Node/triagem-worker3 | [Normal] NodeHasSufficientMemory: Node triagem-worker3 status is now: NodeHasSufficientMemory (3x, first at 2026-12-24 19:52:42) |
| 2026-12-24 19:52:42 | Node/triagem-worker3 | [Normal] NodeHasNoDiskPressure: Node triagem-worker3 status is now: NodeHasNoDiskPressure (3x, first at 2026-12-24 19:52:42) |
| 2026-12-24 19:52:42 | Node/triagem-worker3 | [Normal] NodeHasSufficientPID: Node triagem-worker3 status is now: NodeHasSufficientPID (3x, first at 2026-12-24 19:52:42) |
| 2026-12-24 19:52:42 | Node/triagem-worker3 | [Normal] NodeAllocatableEnforced: Updated Node Allocatable limit across pods |
| 2026-12-24 19:52:42 | Node/triagem-worker3 | [Normal] RegisteredNode: Node triagem-worker3 event: Registered Node triagem-worker3 in Controller |
| 2026-12-24 19:52:44 | Node/triagem-worker3 | [Normal] Starting:  |
| 2026-12-24 19:52:52 | Node/triagem-worker3 | [Normal] NodeHasInsufficientMemory: Node triagem-worker3 status is now: NodeHasInsufficientMemory (2x, first at 2026-12-24 19:52:52) |
| 2026-12-24 19:52:54 | Node/triagem-worker3 | [Normal] NodeReady: Node triagem-worker3 status is now: NodeReady |
| 2026-12-24 19:57:52 | Node/triagem-worker3 | [Warning] EvictionThresholdMet: Attempting to reclaim memory (31x, first at 2026-12-24 19:52:52) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
