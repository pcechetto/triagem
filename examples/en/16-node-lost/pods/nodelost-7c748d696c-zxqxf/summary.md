# Evidence: pod triagem-lab/nodelost-7c748d696c-zxqxf

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 15:39:42
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.
- Phase: Running, on node triagem-worker2
- Ready containers: 2/2
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Ready
- Warning events: NodeNotReady 1x on Pod/nodelost-7c748d696c-zxqxf, last at 2026-12-26 15:39:37
- Log of `app`: could not be read
- Log of `agent`: could not be read

### Key facts

- 2026-12-26 15:39:37: condition Ready=False (no reason)
- 2026-12-26 15:39:37: node triagem-worker2: condition Ready=Unknown (NodeStatusUnknown)
- 2026-12-26 15:39:37: Pod/nodelost-7c748d696c-zxqxf: NodeNotReady 1x; last message: Node is not ready

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### NodeNotReady: Node/triagem-worker2

Node triagem-worker2 lost contact with the control plane <1 min ago (Kubelet stopped posting node status): likely the machine is off, its kubelet stopped, or the network between them failed; the phase and the container states of its pods are the last ones reported.

Evidence:

- `evidence.json` `/node/conditions/3/status`: `Unknown`
- `evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `evidence.json` `/node/conditions/3/lastTransition`: `2026-12-26T18:39:37Z`
- `evidence.json` `/collectedAt`: `2026-12-26T18:39:42Z`
- `evidence.json` `/node/taints/0`: `node.kubernetes.io/unreachable:NoSchedule`
- `evidence.json` `/node/taints/1`: `node.kubernetes.io/unreachable:NoExecute`
- `evidence.json` `/events/12/message`: `Node triagem-worker2 status is now: NodeNotReady`

Next steps (the commands shown only read; any change is up to you):

- see whether other nodes are not ready too, which points to the network or the control plane instead of this machine: `kubectl get nodes`
- see the node's conditions, taints and events: `kubectl describe node triagem-worker2`
- check that the machine is on and, on it, the kubelet: `systemctl status kubelet`, `journalctl -u kubelet -n 100`
- see what runs on the node: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker2`

## Pod

> Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.

- Phase: Running
- Ready containers: 2/2
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-26 15:38:49
- Owner: Deployment/nodelost (revision 1, replicas ready 0/2, updated 2) → ReplicaSet/nodelost-7c748d696c (revision 1, created at 2026-12-26 15:38:49, replicas ready 0/2) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running since 2026-12-26 15:38:49 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |
| agent | running since 2026-12-26 15:38:49 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
- **agent**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:38:49 |  |
| Initialized | True |  | 2026-12-26 15:38:49 |  |
| Ready | False |  | 2026-12-26 15:39:37 |  |
| ContainersReady | True |  | 2026-12-26 15:38:49 |  |
| PodScheduled | True |  | 2026-12-26 15:38:49 |  |

## Pod's node: triagem-worker2

- Taints: node.kubernetes.io/unreachable:NoSchedule, node.kubernetes.io/unreachable:NoExecute

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | Unknown | NodeStatusUnknown | 2026-12-26 15:39:37 | Kubelet stopped posting node status. |
| DiskPressure | Unknown | NodeStatusUnknown | 2026-12-26 15:39:37 | Kubelet stopped posting node status. |
| PIDPressure | Unknown | NodeStatusUnknown | 2026-12-26 15:39:37 | Kubelet stopped posting node status. |
| Ready | Unknown | NodeStatusUnknown | 2026-12-26 15:39:37 | Kubelet stopped posting node status. |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 245m | 6.1% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 368 Mi | 6.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 12 | 10.9% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

> Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-x76wk | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-hz8vk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-l2dr6 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-f7trb | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-xs9h2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5tzrj | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kccdc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/nodelost-7c748d696c-sxdd7 | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/nodelost-7c748d696c-zxqxf | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/volume-holder | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 15:34:09 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 15:34:19 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | pod created |
| 2026-12-26 15:38:49 | container/app | current run started |
| 2026-12-26 15:38:49 | container/agent | current run started |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | [Normal] Scheduled: Successfully assigned triagem-lab/nodelost-7c748d696c-zxqxf to triagem-worker2 |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | [Normal] Created: Container created |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | [Normal] Started: Container started |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | [Normal] Created: Container created |
| 2026-12-26 15:38:49 | Pod/nodelost-7c748d696c-zxqxf | [Normal] Started: Container started |
| 2026-12-26 15:38:49 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-sxdd7 |
| 2026-12-26 15:38:49 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-zxqxf |
| 2026-12-26 15:39:37 | Pod/nodelost-7c748d696c-zxqxf | [Warning] NodeNotReady: Node is not ready |
| 2026-12-26 15:39:37 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |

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
