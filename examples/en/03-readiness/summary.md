# Evidence: pod triagem-lab/readiness-855686655b-mlsr9

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 07:47:41
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.0
- Target received: `triagem-lab/readiness-855686655b-mlsr9`, resolved as Pod triagem-lab/readiness-855686655b-mlsr9
  - Pod triagem-lab/readiness-855686655b-mlsr9 exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 1/2 (`sidecar` running since 2026-12-25 07:45:01)
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 25x on Pod/readiness-855686655b-mlsr9, last at 2026-12-25 07:46:50
- Log of `web`: 19 line(s) collected, 0 recognized as error lines
- Log of `sidecar`: 1 line(s) collected, 0 recognized as error lines

### Key facts

- 2026-12-25 07:44:47: condition Ready=False (ContainersNotReady)
- 2026-12-25 07:44:47: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:46:50: Pod/readiness-855686655b-mlsr9: Unhealthy 25x; last message: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ReadinessProbeFailing: Pod/readiness-855686655b-mlsr9, container sidecar

Container sidecar is not ready because its readiness probe fails (cat: can't open '/tmp/ready': No such file or directory), so the Services that select the pod send it no traffic, unless they set publishNotReadyAddresses: the probe (exec cat /tmp/ready) likely checks a state the app has not reached, or the wrong port or path.

Evidence:

- `evidence.json` `/events/12/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/12/count`: `25`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Next steps (the commands shown only read; any change is up to you):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod readiness-855686655b-mlsr9`
- see what the container is logging: `kubectl -n triagem-lab logs readiness-855686655b-mlsr9 -c sidecar`
- check that the pod is out of its Services' endpoints: `kubectl -n triagem-lab get endpointslices -o wide`

## Pod

- Phase: Running
- Ready containers: 1/2
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-25 07:44:47
- Owner: Deployment/readiness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/readiness-855686655b (revision 1, created at 2026-12-25 07:44:47, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running since 2026-12-25 07:44:55 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running since 2026-12-25 07:45:01 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - no probes
- **sidecar**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | True |  | 2026-12-25 07:44:47 |  |
| Ready | False | ContainersNotReady | 2026-12-25 07:44:47 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:44:47 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-25 07:44:47 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:43 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-8n95c | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-wv5mt | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-czfkn | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-6kqdj | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-gjnf5 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-mlsr9 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-m7kjn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 07:44:33 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 07:44:43 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 07:44:47 | Pod/readiness-855686655b-mlsr9 | pod created |
| 2026-12-25 07:44:47 | Pod/readiness-855686655b-mlsr9 | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-mlsr9 to triagem-worker |
| 2026-12-25 07:44:47 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-mlsr9 |
| 2026-12-25 07:44:48 | Pod/readiness-855686655b-mlsr9 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-25 07:44:55 | container/web | current run started |
| 2026-12-25 07:44:55 | Pod/readiness-855686655b-mlsr9 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.382s (6.805s including waiting). Image size: 21832241 bytes. |
| 2026-12-25 07:44:55 | Pod/readiness-855686655b-mlsr9 | [Normal] Created: Container created |
| 2026-12-25 07:44:55 | Pod/readiness-855686655b-mlsr9 | [Normal] Started: Container started |
| 2026-12-25 07:44:55 | Pod/readiness-855686655b-mlsr9 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-25 07:45:01 | container/sidecar | current run started |
| 2026-12-25 07:45:01 | Pod/readiness-855686655b-mlsr9 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.081s (6.491s including waiting). Image size: 1906887 bytes. |
| 2026-12-25 07:45:01 | Pod/readiness-855686655b-mlsr9 | [Normal] Created: Container created |
| 2026-12-25 07:45:01 | Pod/readiness-855686655b-mlsr9 | [Normal] Started: Container started |
| 2026-12-25 07:46:50 | Pod/readiness-855686655b-mlsr9 | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (25x, first at 2026-12-25 07:45:01) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

19 lines in total; below, the last 19 distinct ones (repeats condensed). Full log in `raw/logs/web.log` (1960 bytes).

````
2026-12-25T10:44:55.230793480Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-25T10:44:55.230806856Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-25T10:44:55.231121677Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-25T10:44:55.233557442Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-25T10:44:55.237678196Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-25T10:44:55.237729284Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-25T10:44:55.237789082Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-25T10:44:55.238632367Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-25T10:44:55.239047614Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-25T10:44:55.242250950Z 2026/12/25 10:44:55 [notice] 1#1: using the "epoll" event method
2026-12-25T10:44:55.242254784Z 2026/12/25 10:44:55 [notice] 1#1: nginx/1.27.5
2026-12-25T10:44:55.242255534Z 2026/12/25 10:44:55 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-25T10:44:55.242256034Z 2026/12/25 10:44:55 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-25T10:44:55.242256659Z 2026/12/25 10:44:55 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-25T10:44:55.242258784Z 2026/12/25 10:44:55 [notice] 1#1: start worker processes
2026-12-25T10:44:55.242297538Z 2026/12/25 10:44:55 [notice] 1#1: start worker process 37
2026-12-25T10:44:55.242417924Z 2026/12/25 10:44:55 [notice] 1#1: start worker process 38
2026-12-25T10:44:55.242419049Z 2026/12/25 10:44:55 [notice] 1#1: start worker process 39
2026-12-25T10:44:55.242419591Z 2026/12/25 10:44:55 [notice] 1#1: start worker process 40
````

### sidecar, current run

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/sidecar.log` (47 bytes).

````
2026-12-25T10:45:01.771434988Z sidecar started
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
