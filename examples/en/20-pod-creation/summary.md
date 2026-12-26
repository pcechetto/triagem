# Evidence: deploy triagem-lab/noaccount

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 16:08:09
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/noaccount`, resolved as Deployment triagem-lab/noaccount
  - Pod triagem-lab/noaccount does not exist
  - Deployment triagem-lab/noaccount exists

## What was observed

- Replicas: desired 1, ready 0, updated 0, available 0, unavailable 1
- Deployment conditions: Progressing=True, Available=False, ReplicaFailure=True
- Pods of the Deployment: 0
- Warning events: FailedCreate 16x on ReplicaSet/noaccount-74fdd87986, last at 2026-12-26 16:06:16

### Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-26 16:03:33: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-26 16:03:32: current revision 1 created (app=busybox:1.36)
- 2026-12-26 16:06:16: ReplicaSet/noaccount-74fdd87986: FailedCreate 16x; last message: Error creating: pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodCreationFailing: Deployment/noaccount

Kubernetes refuses to create pods of Deployment noaccount (0 of 1 ready, last refusal 1 min ago): ServiceAccount does-not-exist does not exist in namespace triagem-lab.

Evidence:

- `evidence.json` `/deployment/conditions/2/reason`: `FailedCreate`
- `evidence.json` `/events/1/message`: `Error creating: pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found`
- `evidence.json` `/events/1/count`: `16`
- `evidence.json` `/events/1/lastSeen`: `2026-12-26T19:06:16Z`
- `evidence.json` `/deployment/ready`: `0`
- `evidence.json` `/deployment/desired`: `1`

Next steps (the commands shown only read; any change is up to you):

- see the ServiceAccounts of the namespace: `kubectl -n triagem-lab get serviceaccounts`
- then check the name in serviceAccountName of the pod template, and the deploy step that creates the ServiceAccount

## Deployment

- Replicas: desired 1, ready 0, updated 0, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-26 16:03:30

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetCreated | 2026-12-26 16:03:32 | Created new replica set "noaccount-74fdd87986" |
| Available | False | MinimumReplicasUnavailable | 2026-12-26 16:03:33 | Deployment does not have minimum availability. |
| ReplicaFailure | True | FailedCreate | 2026-12-26 16:03:32 | pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| noaccount-74fdd87986 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-26 16:03:32 |

### Collected pods

no pods found for the deployment.

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 16:03:32 | ReplicaSet/noaccount-74fdd87986 | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-26 16:03:32 | Deployment/noaccount | condition Progressing=True (NewReplicaSetCreated) |
| 2026-12-26 16:03:32 | Deployment/noaccount | condition ReplicaFailure=True (FailedCreate) |
| 2026-12-26 16:03:32 | Deployment/noaccount | [Normal] ScalingReplicaSet: Scaled up replica set noaccount-74fdd87986 from 0 to 1 |
| 2026-12-26 16:03:33 | Deployment/noaccount | condition Available=False (MinimumReplicasUnavailable) |
| 2026-12-26 16:06:16 | ReplicaSet/noaccount-74fdd87986 | [Warning] FailedCreate: Error creating: pods "noaccount-74fdd87986-" is forbidden: error looking up service account triagem-lab/does-not-exist: serviceaccount "does-not-exist" not found (16x, first at 2026-12-26 16:03:32) |

## Collection gaps

None.

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
