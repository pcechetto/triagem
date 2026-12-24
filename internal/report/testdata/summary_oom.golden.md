# Evidence: pod lab/oomkill-abc

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-14 12:10:00
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `kind-triagem`
- Cluster version: v1.35.0
- triagem version: teste

## What was observed

- Phase: Running, on node worker-1
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 3
- Last termination: `app` OOMKilled, exit 137, end 2026-12-14 12:02:03
- Pod conditions in False: ContainersReady (ContainersNotReady)
- Warning events: BackOff 5x on Pod/oomkill-abc, last at 2026-12-14 12:09:00
- Log of `app`: empty
- Log of the previous run of `app`: 52 line(s) collected, 1 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- 2026-12-14 12:02:03: container app: last termination OOMKilled, exit 137; 3 restart(s)
- container app in waiting: CrashLoopBackOff

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-abc, container app

Container app was killed for using more memory than its limit (64Mi), 7 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-14T15:02:03Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `3`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n lab top pod oomkill-abc --containers`
- see what the container did before it was killed: `kubectl -n lab logs oomkill-abc -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: worker-1
- QoS: Burstable
- Created at: 2026-12-14 12:00:00
- Owner: Deployment/oomkill (replicas ready 0/1, updated 1) → ReplicaSet/oomkill-rs (revision 3, created at 2026-12-14 12:00:00, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 3 | OOMKilled, exit 137, end 2026-12-14 12:02:03 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:0123456789ab`)
  - liveness: httpGet http :8080/actuator/health (initial delay 30s, period 10s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted), `DB_URL` (secret db/url)
  - logs: current log empty

### PersistentVolumeClaims

| Volume | Claim | Phase | StorageClass | Access modes | Requested | PersistentVolume |
|---|---|---|---|---|---|---|
| cache | oomkill-cache | Bound | standard | ReadWriteOnce | 1Gi | pvc-0a1b2c |

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| ContainersReady | False | ContainersNotReady | 2026-12-14 12:02:00 | containers with unready status: [app] |

## Pod's node: worker-1

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0, Debian GNU/Linux 13 (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| Ready | True | KubeletReady | - |  |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| memory | 5.8 Gi | 2.0 Gi | 34.6% | 3.0 Gi | 52.0% |

### Node pods (by restarts)

Listed: pods in namespace lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 41.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| lab/oomkill-abc | Running | 0/1 | 3 | OOMKilled | 32 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-14 12:00:00 | Pod/oomkill-abc | pod created |
| 2026-12-14 12:02:00 | container/app | previous run started |
| 2026-12-14 12:02:03 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-14 12:02:03 |
| 2026-12-14 12:09:00 | Pod/oomkill-abc | [Warning] BackOff: Back-off restarting failed container app \| pipe (5x, first at 2026-12-14 12:03:00) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, previous run (previous)

52 lines in total; below, the last 2 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (40 bytes).

Error lines before this excerpt:

````
L3: 2026-12-14T15:01:00Z ERROR falha ao conectar com password=[MASKED]
````

````
2026-12-14T15:01:30Z GET /healthz 200  [repeated 48 times]
2026-12-14T15:02:01Z alocando memória
````

## Collection gaps

- current log of container app unavailable: waiting
- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
