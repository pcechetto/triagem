# Evidence: deploy lab/crashloop

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-14 12:10:00
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `kind-triagem`
- triagem version: teste
- Target received: `crashloop-79d86df4bc-zzzzz`, resolved as Deployment lab/crashloop (derived from pod crashloop-79d86df4bc-zzzzz)
  - namespace lab found by searching for "crashloop-79d86df4bc-zzzzz" in all namespaces
  - Pod lab/crashloop-79d86df4bc-zzzzz does not exist

## What was observed

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Deployment conditions: Available=False
- Pods of the Deployment: 1; collected: 1
- Pods not ready, with restarts: 1, on node worker-1, revision 2
- Pod `crashloop-79d86df4bc-q8w2e`: Running, 0/1 ready, 6 restart(s); last termination: `app` Error, exit 1, end 2026-12-14 12:05:00
- Warning events: none in the API at the time of the collection
- Log of `app` (Pod/crashloop-79d86df4bc-q8w2e): 1 line(s) collected, 1 recognized as error lines
- Log of the previous run of `app` (Pod/crashloop-79d86df4bc-q8w2e): 1 line(s) collected, 1 recognized as error lines

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ContainerCrashing: Pod/crashloop-79d86df4bc-q8w2e, container app

Pod crashloop-79d86df4bc-q8w2e: container app exits on its own with code 1 and is restarted in a loop; the last error line of the previous run is: error: DB_URL variable is missing.

Evidence:

- `pods/crashloop-79d86df4bc-q8w2e/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `1`
- `pods/crashloop-79d86df4bc-q8w2e/raw/logs/app.previous.log` `L1`: `2026-12-14T15:05:00Z error: DB_URL variable is missing`

Next steps (the commands shown only read; any change is up to you):

- read the whole log of the previous run: `kubectl -n lab logs crashloop-79d86df4bc-q8w2e -c app --previous`

## Deployment

- Replicas: desired 1, ready 0, updated 1, available 0, unavailable 1
- Current revision: 2
- Strategy: RollingUpdate
- Created at: 2026-12-14 12:00:00

### Deployment conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-14 12:01:00 |  |

### ReplicaSets (newest revision first)

| ReplicaSet | Revision | Current | Ready | Images | Created at |
|---|---|---|---|---|---|
| crashloop-79d86df4bc | 2 | true | 0/1 | app=busybox:1.36 | 2026-12-14 12:05:00 |
| crashloop-5c7d9f8b6a | 1 | false | 0/0 | app=busybox:1.35 | 2026-12-14 12:00:00 |

### All the pods, by state

| State | Revision | Node | Pods |
|---|---|---|---|
| Not ready, with restarts | 2 | worker-1 | 1 |

### Collected pods

problematic pods (not ready, with restarts, Pending, stuck in their removal or ended): 1 of 1.

| Pod | Phase | Ready | Restarts | Last reason | Package |
|---|---|---|---|---|---|
| crashloop-79d86df4bc-q8w2e | Running | 0/1 | 6 | Error | [pods/crashloop-79d86df4bc-q8w2e/summary.md](pods/crashloop-79d86df4bc-q8w2e/summary.md) |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-14 12:00:00 | ReplicaSet/crashloop-5c7d9f8b6a | ReplicaSet created (revision 1: app=busybox:1.35) |
| 2026-12-14 12:01:00 | Deployment/crashloop | condition Available=False (MinimumReplicasUnavailable) |
| 2026-12-14 12:05:00 | ReplicaSet/crashloop-79d86df4bc | ReplicaSet created (revision 2: app=busybox:1.36) |

## Collection gaps

- pod lab/crashloop-79d86df4bc-zzzzz no longer exists in the cluster; collected Deployment crashloop, derived from the name
- pod crashloop-79d86df4bc-q8w2e: logs of this pod unavailable: no permission to get pods/log
