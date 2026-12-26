# Evidence: pod triagem-lab/nodelost-7c748d696c-56h24

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 17:50:43
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.
- Phase: Running, on node triagem-worker2
- Ready containers: 2/2
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Ready
- Warning events: NodeNotReady 1x on Pod/nodelost-7c748d696c-56h24, last at 2026-12-26 17:50:43
- Log of `app`: could not be read
- Log of `agent`: could not be read

### Key facts

- 2026-12-26 17:50:43: condition Ready=False (no reason)
- 2026-12-26 17:50:43: node triagem-worker2: condition Ready=Unknown (NodeStatusUnknown)
- 2026-12-26 17:50:43: Pod/nodelost-7c748d696c-56h24: NodeNotReady 1x; last message: Node is not ready

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### NodeNotReady: Node/triagem-worker2

Node triagem-worker2 lost contact with the control plane <1 min ago (Kubelet stopped posting node status): likely the machine is off, its kubelet stopped, or the network between them failed; the phase and the container states of its pods are the last ones reported.

Evidence:

- `evidence.json` `/node/conditions/3/status`: `Unknown`
- `evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `evidence.json` `/node/conditions/3/lastTransition`: `2026-12-26T20:50:43Z`
- `evidence.json` `/collectedAt`: `2026-12-26T20:50:43Z`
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
- Created at: 2026-12-26 17:49:56
- Owner: Deployment/nodelost (revision 1, replicas ready 2/2, updated 2) → ReplicaSet/nodelost-7c748d696c (revision 1, created at 2026-12-26 17:49:56, replicas ready 0/2) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | running since 2026-12-26 17:49:56 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |
| agent | running since 2026-12-26 17:49:56 | true | 0 | - | cpu=5m, memory=8Mi | memory=16Mi |

### Container configuration

- **app**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes
- **agent**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - no probes

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:49:56 |  |
| Initialized | True |  | 2026-12-26 17:49:56 |  |
| Ready | False |  | 2026-12-26 17:50:43 |  |
| ContainersReady | True |  | 2026-12-26 17:49:56 |  |
| PodScheduled | True |  | 2026-12-26 17:49:56 |  |

## Pod's node: triagem-worker2

- Taints: node.kubernetes.io/unreachable:NoSchedule, node.kubernetes.io/unreachable:NoExecute

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | Unknown | NodeStatusUnknown | 2026-12-26 17:50:43 | Kubelet stopped posting node status. |
| DiskPressure | Unknown | NodeStatusUnknown | 2026-12-26 17:50:43 | Kubelet stopped posting node status. |
| PIDPressure | Unknown | NodeStatusUnknown | 2026-12-26 17:50:43 | Kubelet stopped posting node status. |
| Ready | Unknown | NodeStatusUnknown | 2026-12-26 17:50:43 | Kubelet stopped posting node status. |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 280m | 7.0% | 0 | 0.0% |
| memory | 5.8 Gi | 314 Mi | 5.3% | 912 Mi | 15.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 29 | 26.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

> Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-ssths | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-kxtsp | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p8fr8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-9p7rh | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-52rhm | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6d25p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6rqnl | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-77mvc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-dmpcg | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jf4vb | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xlrhp | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-4k5vt | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5nh9p | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/nodelost-7c748d696c-56h24 | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/nodelost-7c748d696c-grd4l | Running | 2/2 | 0 | - | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5qxbd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9dnf7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bcbzn | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cxts7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d6tlp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-fmlwv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftl6n | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gwrs4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-hgq4g | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-jcxs5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-s8hn7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-trd7j | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/volume-holder | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | pod created |
| 2026-12-26 17:49:56 | container/app | current run started |
| 2026-12-26 17:49:56 | container/agent | current run started |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | [Normal] Scheduled: Successfully assigned triagem-lab/nodelost-7c748d696c-56h24 to triagem-worker2 |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | [Normal] Created: Container created |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | [Normal] Started: Container started |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | [Normal] Created: Container created |
| 2026-12-26 17:49:56 | Pod/nodelost-7c748d696c-56h24 | [Normal] Started: Container started |
| 2026-12-26 17:49:56 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-56h24 |
| 2026-12-26 17:49:56 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-grd4l |
| 2026-12-26 17:50:43 | Pod/nodelost-7c748d696c-56h24 | [Warning] NodeNotReady: Node is not ready |
| 2026-12-26 17:50:43 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |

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
