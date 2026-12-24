# Evidence: deploy triagem-lab/nodelost

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 18:21:28
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1-5-g9eb7dea
- Target received: `triagem-lab/nodelost`, resolved as Deployment triagem-lab/nodelost
  - Pod triagem-lab/nodelost does not exist
  - Deployment triagem-lab/nodelost exists

## What was observed

- Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.
- Replicas: desired 2, ready 0, updated 2, available 0, unavailable 2
- Deployment conditions: Progressing=True, Available=False
- Pods of the Deployment: 2; collected: 2
- Pod `nodelost-7c748d696c-gtt95`: Running, 2/2 ready, 0 restart(s); last termination: none recorded
- Pod `nodelost-7c748d696c-xbsxg`: Running, 2/2 ready, 0 restart(s); last termination: none recorded
- Warning events: NodeNotReady 1x on Pod/nodelost-7c748d696c-gtt95, last at 2026-12-24 18:21:28; NodeNotReady 1x on Pod/nodelost-7c748d696c-xbsxg, last at 2026-12-24 18:21:28
- Log of `app` (Pod/nodelost-7c748d696c-gtt95): could not be read
- Log of `agent` (Pod/nodelost-7c748d696c-gtt95): could not be read
- Log of `app` (Pod/nodelost-7c748d696c-xbsxg): could not be read
- Log of `agent` (Pod/nodelost-7c748d696c-xbsxg): could not be read

### Key facts

- deployment with 0 of 2 replicas ready
- 2026-12-24 18:21:28: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-24 18:20:36: current revision 1 created (app=busybox:1.36, agent=busybox:1.36)
- 2026-12-24 18:21:28: Pod/nodelost-7c748d696c-gtt95: NodeNotReady 1x; last message: Node is not ready
- 2026-12-24 18:21:28: Pod/nodelost-7c748d696c-xbsxg: NodeNotReady 1x; last message: Node is not ready

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### NodeNotReady: Node/triagem-worker2

Pods nodelost-7c748d696c-gtt95, nodelost-7c748d696c-xbsxg: node triagem-worker2 lost contact with the control plane <1 min ago (Kubelet stopped posting node status): the machine is off, its kubelet stopped, or the network between them failed; the phase and the container states of its pods are the last ones reported.

Evidence:

- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/node/conditions/3/status`: `Unknown`
- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/node/conditions/3/reason`: `NodeStatusUnknown`
- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/node/conditions/3/message`: `Kubelet stopped posting node status.`
- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/node/conditions/3/lastTransition`: `2026-12-24T21:21:28Z`
- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/collectedAt`: `2026-12-24T21:21:28Z`
- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/node/taints/0`: `node.kubernetes.io/unreachable:NoSchedule`
- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/node/taints/1`: `node.kubernetes.io/unreachable:NoExecute`
- `pods/nodelost-7c748d696c-gtt95/evidence.json` `/events/12/message`: `Node triagem-worker2 status is now: NodeNotReady`

Next steps (the commands only read):

- see whether other nodes are not ready too, which points to the network or the control plane instead of this machine: `kubectl get nodes`
- see the node's conditions, taints and events: `kubectl describe node triagem-worker2`
- check that the machine is on and, on it, the kubelet: `systemctl status kubelet`, `journalctl -u kubelet -n 100`
- see what runs on the node: `kubectl get pods -A -o wide --field-selector spec.nodeName=triagem-worker2`

## Deployment

- Replicas: desired 2, ready 0, updated 2, available 0, unavailable 2
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-24 18:20:36

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-24 18:20:36 | ReplicaSet "nodelost-7c748d696c" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-24 18:21:28 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| nodelost-7c748d696c | 1 | true | 0/2 | app=busybox:1.36, agent=busybox:1.36 | 2026-12-24 18:20:36 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 2 of 2.

> Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| nodelost-7c748d696c-gtt95 | Running | 2/2 | 0 | - | [pods/nodelost-7c748d696c-gtt95/summary.md](pods/nodelost-7c748d696c-gtt95/summary.md) |
| nodelost-7c748d696c-xbsxg | Running | 2/2 | 0 | - | [pods/nodelost-7c748d696c-xbsxg/summary.md](pods/nodelost-7c748d696c-xbsxg/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 18:20:36 | ReplicaSet/nodelost-7c748d696c | ReplicaSet created (revision 1: app=busybox:1.36, agent=busybox:1.36) |
| 2026-12-24 18:20:36 | Deployment/nodelost | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-24 18:20:36 | Deployment/nodelost | [Normal] ScalingReplicaSet: Scaled up replica set nodelost-7c748d696c from 0 to 2 |
| 2026-12-24 18:20:36 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-gtt95 |
| 2026-12-24 18:20:36 | ReplicaSet/nodelost-7c748d696c | [Normal] SuccessfulCreate: Created pod: nodelost-7c748d696c-xbsxg |
| 2026-12-24 18:21:28 | Deployment/nodelost | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

None.

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
- Node triagem-worker2 lost contact with the control plane (Ready=Unknown): the phase and the container states of its pods are the last ones its kubelet reported, and may have changed since.
