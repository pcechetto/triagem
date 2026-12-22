# Evidence: pod triagem-lab/pvc-7d4775484d-kr4dj

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:53
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/pvc-7d4775484d-kr4dj`, resolved as Pod triagem-lab/pvc-7d4775484d-kr4dj
  - Pod triagem-lab/pvc-7d4775484d-kr4dj exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### VolumeClaimNotBound: PersistentVolumeClaim/pvc-data

PersistentVolumeClaim pvc-data asks for StorageClass does-not-exist, which does not exist, so no volume is provisioned for it and the pod waits.

Evidence:

- `evidence.json` `/pod/claims/0/phase`: `Pending`
- `evidence.json` `/pod/claims/0/storageClass`: `does-not-exist`
- `evidence.json` `/events/2/message`: `storageclass.storage.k8s.io "does-not-exist" not found`
- `evidence.json` `/pod/conditions/0/message`: `0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found`

Next steps (the commands only read):

- see the claim's status and events: `kubectl -n triagem-lab describe pvc pvc-data`
- list the classes the cluster has (the default one is marked): `kubectl get storageclass`
- storageClassName cannot change in an existing claim: create the claim again with an existing class, or create the missing class

## Key facts

- pod without an assigned node (phase Pending)
- PersistentVolumeClaim pvc-data (volume data) in phase Pending
- 2026-12-22 13:29:40: condition PodScheduled=False (Unschedulable)
- 2026-12-22 13:54:50: PersistentVolumeClaim/pvc-data: ProvisioningFailed 102x; last message: storageclass.storage.k8s.io "does-not-exist" not found
- 2026-12-22 13:53:45: Pod/pvc-7d4775484d-kr4dj: FailedScheduling 20x; last message: 0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: not scheduled
- QoS: Burstable
- Created at: 2026-12-22 13:29:40
- Owner: Deployment/pvc (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/pvc-7d4775484d (revision 1, created at 2026-12-22 13:29:40, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | unknown | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: never started (no status); no logs

### PersistentVolumeClaims

| Volume | Claim | Phase | StorageClass | Access modes | Requested | PersistentVolume |
|---|---|---|---|---|---|---|
| data | pvc-data | Pending | does-not-exist | ReadWriteOnce | 1Gi | - |

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodScheduled | False | Unschedulable | 2026-12-22 13:29:40 | 0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:40 | Pod/pvc-7d4775484d-kr4dj | pod created |
| 2026-12-22 13:29:40 | ReplicaSet/pvc-7d4775484d | [Normal] SuccessfulCreate: Created pod: pvc-7d4775484d-kr4dj |
| 2026-12-22 13:53:45 | Pod/pvc-7d4775484d-kr4dj | [Warning] FailedScheduling: 0/4 nodes are available: pod has unbound immediate PersistentVolumeClaims. not found (20x, first at 2026-12-22 13:29:40) |
| 2026-12-22 13:54:50 | PersistentVolumeClaim/pvc-data | [Warning] ProvisioningFailed: storageclass.storage.k8s.io "does-not-exist" not found (102x, first at 2026-12-22 13:29:39) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
