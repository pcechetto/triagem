# Evidence: pod triagem-lab/pending-658cddc497-4qzxn

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 18:35:39
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodUnschedulable: Pod/pending-658cddc497-4qzxn

The pod cannot be scheduled: no node meets its requirements (1 node(s) had untolerated taint(s), 2 Insufficient memory); the pod requests more memory than the nodes have free (app=64Gi); some nodes have taints the pod does not tolerate (expected on control plane nodes).

Evidence:

- `evidence.json` `/pod/conditions/0/reason`: `Unschedulable`
- `evidence.json` `/pod/conditions/0/message`: `0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.`
- `evidence.json` `/pod/containers/0/requests/memory`: `64Gi`

Next steps (the commands only read):

- compare the requests with what each node already has allocated: `kubectl describe nodes`
- then lower the requests, or add capacity to the cluster
- list the taints of each node: `kubectl get nodes -o custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key`

## Key facts

- pod without an assigned node (phase Pending)
- 2026-12-16 18:28:04: condition PodScheduled=False (Unschedulable)
- 2026-12-16 18:32:44: Pod/pending-658cddc497-4qzxn: FailedScheduling 4x; last message: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: not scheduled
- QoS: Burstable
- Created at: 2026-12-16 18:28:04
- Owner: Deployment/pending (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/pending-658cddc497 (revision 1, created at 2026-12-16 18:28:04, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | unknown | false | 0 | - | cpu=10m, memory=64Gi | memory=64Gi |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: never started (no status); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodScheduled | False | Unschedulable | 2026-12-16 18:28:04 | 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 18:28:04 | Pod/pending-658cddc497-4qzxn | pod created |
| 2026-12-16 18:28:04 | Pod/pending-658cddc497-4qzxn | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 18:28:04 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-4qzxn |
| 2026-12-16 18:28:12 | Pod/pending-658cddc497-4qzxn | [Warning] FailedScheduling: 0/3 nodes are available: 1 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 18:32:44 | Pod/pending-658cddc497-4qzxn | [Warning] FailedScheduling: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. (2x, first at 2026-12-16 18:28:12) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
