# Evidence: deploy triagem-lab/pending

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:07
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/pending`, resolved as Deployment triagem-lab/pending
  - Pod triagem-lab/pending does not exist
  - Deployment triagem-lab/pending exists

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Available=False, Progressing=True
- Pods of the Deployment: 1; collected: 1
- Pods Pending (Unschedulable): 1, without a node, revision 1
- Pod `pending-658cddc497-xmbf9`: Pending, 0/1 ready, 0 restart(s); last termination: none recorded
- Warning events: FailedScheduling 9x on Pod/pending-658cddc497-xmbf9, last at 2026-12-26 16:04:02
- Log of `app` (Pod/pending-658cddc497-xmbf9): never started (no status); no logs

### Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-26 16:03:32: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-26 16:03:31: current revision 1 created (app=busybox:1.36)
- 2026-12-26 16:04:02: Pod/pending-658cddc497-xmbf9: FailedScheduling 9x; last message: 0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodUnschedulable: Pod/pending-658cddc497-xmbf9

Pod pending-658cddc497-xmbf9: the pod cannot be scheduled: no node meets its requirements (2 Insufficient memory, 2 node(s) had untolerated taint(s)); the pod requests more memory than the nodes have free (app=64Gi); some nodes have taints the pod does not tolerate, and the scheduler does not say which ones.

Evidence:

- `pods/pending-658cddc497-xmbf9/evidence.json` `/pod/conditions/0/reason`: `Unschedulable`
- `pods/pending-658cddc497-xmbf9/evidence.json` `/pod/conditions/0/message`: `0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.`
- `pods/pending-658cddc497-xmbf9/evidence.json` `/pod/containers/0/requests/memory`: `64Gi`

Next steps (the commands shown only read; any change is up to you):

- compare the requests with what each node already has allocated: `kubectl describe nodes`
- then lower the requests, or add capacity to the cluster
- list the taints of each node: `kubectl get nodes -o 'custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key'`

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-26 16:03:30

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-26 16:03:32 | Deployment does not have minimum availability. |
| Progressing | True | ReplicaSetUpdated | 2026-12-26 16:03:31 | ReplicaSet "pending-658cddc497" is progressing. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| pending-658cddc497 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-26 16:03:31 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| Pending (Unschedulable) | 1 | not scheduled | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| pending-658cddc497-xmbf9 | Pending | 0/1 | 0 | Unschedulable | [pods/pending-658cddc497-xmbf9/summary.md](pods/pending-658cddc497-xmbf9/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:31 | ReplicaSet/pending-658cddc497 | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-26 16:03:31 | Deployment/pending | condition Progressing=True (ReplicaSetUpdated) |
| 2026-12-26 16:03:31 | Deployment/pending | [Normal] ScalingReplicaSet: Scaled up replica set pending-658cddc497 from 0 to 1 |
| 2026-12-26 16:03:31 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-xmbf9 |
| 2026-12-26 16:03:32 | Deployment/pending | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

- pod pending-658cddc497-xmbf9: real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
