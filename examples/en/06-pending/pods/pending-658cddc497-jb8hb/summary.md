# Evidence: pod triagem-lab/pending-658cddc497-jb8hb

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 13:46:48
- Timezone: America/Sao_Paulo (UTC-03:00)

## Key facts

- pod without an assigned node (phase Pending)
- 2026-12-16 13:39:44: condition PodScheduled=False (Unschedulable)
- 2026-12-16 13:44:05: Pod/pending-658cddc497-jb8hb: FailedScheduling 2x; last message: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: not scheduled
- QoS: Burstable
- Created at: 2026-12-16 13:39:44
- Owner: Deployment/pending (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/pending-658cddc497 (revision 1, created at 2026-12-16 13:39:44, replicas ready 0/1) → Pod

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
| PodScheduled | False | Unschedulable | 2026-12-16 13:39:44 | 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 13:39:44 | Pod/pending-658cddc497-jb8hb | pod created |
| 2026-12-16 13:39:44 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-jb8hb |
| 2026-12-16 13:44:05 | Pod/pending-658cddc497-jb8hb | [Warning] FailedScheduling: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. (2x, first at 2026-12-16 13:39:44) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
