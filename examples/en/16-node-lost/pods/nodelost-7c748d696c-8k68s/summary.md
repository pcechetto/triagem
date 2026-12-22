# Evidence: pod triagem-lab/nodelost-7c748d696c-8k68s

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:56:41
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### NodeNotReady: Node/triagem-worker2

Node triagem-worker2 lost contact with the control plane <1 min ago (Kubelet stopped posting node status): the machine is off, its kubelet stopped, or the network between them failed; the phase and the container states of its pods are the last ones reported.

Evidence:

- `evidence.json` `/node/conditions/3/status`: `Unknown`
- `evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `evidence.json` `/node/conditions/3/lastTransition`: `2026-12-22T16:56:41Z`
- `evidence.json` `/collectedAt`: `2026-12-22T16:56:41Z`
- `evidence.json` `/node/taints/0`: `node.kubernetes.io/unreachable:NoSchedule`
- `evidence.json` `/node/taints/1`: `node.kubernetes.io/unreachable:NoExecute`
- `evidence.json` `/events/14/message`: `Node triagem-worker2 status is now: NodeNotReady`

Next steps (the commands only read):

- see whether other nodes are not ready too, which points to the network or the control plane instead of this machine: `kubectl get nodes`
- see the node's conditions, taints and events: `kubectl describe node triagem-worker2`
- check that the machine is on and, on it, the kubelet: `systemctl status kubelet`, `journalctl -u kubelet -n 100`
- see what runs on the node: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker2`

## Key facts

- 2026-12-22 13:56:41: condition Ready=False (no reason)
- 2026-12-22 13:56:41: node triagem-worker2: condition Ready=Unknown (NodeStatusUnknown)
- 2026-12-22 13:56:41: Pod/nodelost-7c748d696c-8k68s: NodeNotReady 1x; last message: Node is not ready

## Pod

> Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.

- Phase: Running
- Ready containers: 2/2
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 13:55:55
- Owner: Deployment/nodelost (revision 1, replicas ready 0/2, updated 2) → ReplicaSet/nodelost-7c748d696c (revision 1, created at 2026-12-22 13:55:55, replicas ready 0/2) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running since 2026-12-22 13:55:55 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |
| agent | running since 2026-12-22 13:55:55 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
- **agent**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:55:55 |  |
| Initialized | True |  | 2026-12-22 13:55:55 |  |
| Ready | False |  | 2026-12-22 13:56:41 |  |
| ContainersReady | True |  | 2026-12-22 13:55:55 |  |
| PodScheduled | True |  | 2026-12-22 13:55:55 |  |

## Pod's node: triagem-worker2

- Taints: node.kubernetes.io/unreachable:NoSchedule, node.kubernetes.io/unreachable:NoExecute

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | Unknown | NodeStatusUnknown | 2026-12-22 13:56:41 | Kubelet stopped posting node status. |
| DiskPressure | Unknown | NodeStatusUnknown | 2026-12-22 13:56:41 | Kubelet stopped posting node status. |
| PIDPressure | Unknown | NodeStatusUnknown | 2026-12-22 13:56:41 | Kubelet stopped posting node status. |
| Ready | Unknown | NodeStatusUnknown | 2026-12-22 13:56:41 | Kubelet stopped posting node status. |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 245m | 6.1% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 368 Mi | 6.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

> Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5qrzt | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-2lhqg | Running | 0/1 | 9 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-thg4p | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-7m6d2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/nodelost-7c748d696c-8k68s | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/nodelost-7c748d696c-tzg8t | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/readiness-855686655b-cgwpg | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-mkd9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-holder | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:25 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 13:29:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 13:37:57 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 13:38:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, first at 2026-12-22 13:29:37) |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | pod created |
| 2026-12-22 13:55:55 | container/app | current run started |
| 2026-12-22 13:55:55 | container/agent | current run started |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | [Normal] Scheduled: Successfully assigned triagem-lab/nodelost-7c748d696c-8k68s to triagem-worker2 |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | [Normal] Created: Container created |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | [Normal] Started: Container started |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | [Normal] Created: Container created |
| 2026-12-22 13:55:55 | Pod/nodelost-7c748d696c-8k68s | [Normal] Started: Container started |
| 2026-12-22 13:55:55 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-tzg8t |
| 2026-12-22 13:55:55 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-8k68s |
| 2026-12-22 13:56:41 | Pod/nodelost-7c748d696c-8k68s | [Warning] NodeNotReady: Node is not ready |
| 2026-12-22 13:56:41 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (3x, first at 2026-12-22 13:32:20) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- logs of this pod unavailable: node triagem-worker2 lost contact with the control plane, and its kubelet did not answer

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
- Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.
