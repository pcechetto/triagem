# Evidence: deploy triagem-lab/crashloop

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-18 11:21:03
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.5.0-dirty
- Target received: `crashloop`, resolved as Deployment triagem-lab/crashloop
  - namespace triagem-lab found by searching for "crashloop" in all namespaces
  - Pod triagem-lab/crashloop does not exist
  - Deployment triagem-lab/crashloop exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-7c6cd645cc-6k2cj, container app

Pod crashloop-7c6cd645cc-6k2cj: container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `pods/crashloop-7c6cd645cc-6k2cj/evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `pods/crashloop-7c6cd645cc-6k2cj/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/crashloop-7c6cd645cc-6k2cj/evidence.json` `/pod/containers/0/lastTermination/reason`: `Error`
- `pods/crashloop-7c6cd645cc-6k2cj/evidence.json` `/pod/containers/0/restartCount`: `5`
- `pods/crashloop-7c6cd645cc-6k2cj/raw/logs/app.previous.log` `L4`: `2026-12-18T14:19:39.415933004Z error: DB_URL variable is missing`

Next steps (the commands only read):

- read the whole log of the previous run: `kubectl -n triagem-lab logs crashloop-7c6cd645cc-6k2cj -c app --previous`
- check the configuration the app expects: the pod's evidence.json lists 1 environment variable(s) of the container (names and sources, values redacted) under `/pod/containers/0/env`
- see the command, arguments and recent events: `kubectl -n triagem-lab describe pod crashloop-7c6cd645cc-6k2cj`

## Key facts

- deployment with 0 of 1 replicas ready
- 2026-12-18 11:19:39: condition Available=False (MinimumReplicasUnavailable)
- 2026-12-18 11:16:32: current revision 1 created (app=busybox:1.36)
- 2026-12-18 11:19:39: pod crashloop-7c6cd645cc-6k2cj: container app: last termination Error, exit 1; 5 restart(s)
- pod crashloop-7c6cd645cc-6k2cj: container app in waiting: CrashLoopBackOff

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 1
- Strategy: RollingUpdate
- Created at: 2026-12-18 11:16:32

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-18 11:16:32 | ReplicaSet "crashloop-7c6cd645cc" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-18 11:19:39 | Deployment does not have minimum availability. |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| crashloop-7c6cd645cc | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-18 11:16:32 |

### Collected pods

problematic pods (not ready, with restarts or Pending): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| crashloop-7c6cd645cc-6k2cj | Running | 0/1 | 5 | Error | [pods/crashloop-7c6cd645cc-6k2cj/summary.md](pods/crashloop-7c6cd645cc-6k2cj/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-18 11:16:32 | ReplicaSet/crashloop-7c6cd645cc | ReplicaSet created (revision 1: app=busybox:1.36) |
| 2026-12-18 11:16:32 | Deployment/crashloop | condition Progressing=True (NewReplicaSetAvailable) |
| 2026-12-18 11:16:32 | Deployment/crashloop | [Normal] ScalingReplicaSet: Scaled up replica set crashloop-7c6cd645cc from 0 to 1 |
| 2026-12-18 11:16:32 | ReplicaSet/crashloop-7c6cd645cc | [Normal] SuccessfulCreate: Created pod: crashloop-7c6cd645cc-6k2cj |
| 2026-12-18 11:19:39 | Deployment/crashloop | condition Available=False (MinimumReplicasUnavailable) |

## Collection gaps

None.

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
