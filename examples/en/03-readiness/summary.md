# Evidence: pod triagem-lab/readiness-855686655b-t74kl

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:57:29
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.14.0
- Target received: `triagem-lab/readiness-855686655b-t74kl`, resolved as Pod triagem-lab/readiness-855686655b-t74kl
  - Pod triagem-lab/readiness-855686655b-t74kl exists

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 1/2 (`sidecar` running since 2026-12-24 19:53:47)
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Unhealthy 25x on Pod/readiness-855686655b-t74kl, last at 2026-12-24 19:55:39
- Log of `web`: 19 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback
- Log of `sidecar`: 1 line(s) collected, 0 with error, erro, fatal, panic, exception, caused by or traceback

### Key facts

- 2026-12-24 19:53:08: condition Ready=False (ContainersNotReady)
- 2026-12-24 19:53:08: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:55:39: Pod/readiness-855686655b-t74kl: Unhealthy 25x; last message: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ReadinessProbeFailing: Pod/readiness-855686655b-t74kl, container sidecar

Container sidecar is not ready because its readiness probe fails (cat: can't open '/tmp/ready': No such file or directory), so the pod gets no traffic from its Services: the probe (exec cat /tmp/ready) likely checks a state the app has not reached, or the wrong port or path.

Evidence:

- `evidence.json` `/events/12/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/12/count`: `25`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod readiness-855686655b-t74kl`
- see what the container is logging: `kubectl -n triagem-lab logs readiness-855686655b-t74kl -c sidecar`
- check that the pod is out of its Services' endpoints: `kubectl -n triagem-lab get endpointslices -o wide`

## Pod

- Phase: Running
- Ready containers: 1/2
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 19:53:08
- Owner: Deployment/readiness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/readiness-855686655b (revision 1, created at 2026-12-24 19:53:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running since 2026-12-24 19:53:14 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running since 2026-12-24 19:53:47 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - no probes
- **sidecar**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/readiness-855686655b-t74kl | pod created |
| 2026-12-24 19:53:08 | Pod/readiness-855686655b-t74kl | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-t74kl to triagem-worker2 |
| 2026-12-24 19:53:08 | Pod/readiness-855686655b-t74kl | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 19:53:08 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-t74kl |
| 2026-12-24 19:53:14 | container/web | current run started |
| 2026-12-24 19:53:14 | Pod/readiness-855686655b-t74kl | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 979ms (5.674s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 19:53:14 | Pod/readiness-855686655b-t74kl | [Normal] Created: Container created |
| 2026-12-24 19:53:14 | Pod/readiness-855686655b-t74kl | [Normal] Started: Container started |
| 2026-12-24 19:53:14 | Pod/readiness-855686655b-t74kl | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 19:53:47 | container/sidecar | current run started |
| 2026-12-24 19:53:47 | Pod/readiness-855686655b-t74kl | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 966ms (33.086s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 19:53:47 | Pod/readiness-855686655b-t74kl | [Normal] Created: Container created |
| 2026-12-24 19:53:47 | Pod/readiness-855686655b-t74kl | [Normal] Started: Container started |
| 2026-12-24 19:55:39 | Pod/readiness-855686655b-t74kl | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (25x, first at 2026-12-24 19:53:47) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

19 lines in total; below, the last 19 distinct ones (repeats condensed). Full log in `raw/logs/web.log` (1960 bytes).

````
2026-12-24T22:53:14.333084299Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-24T22:53:14.333091382Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-24T22:53:14.333395889Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-24T22:53:14.335714582Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-24T22:53:14.338938672Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-24T22:53:14.338994957Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-24T22:53:14.339045035Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-24T22:53:14.339772369Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-24T22:53:14.340127203Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-24T22:53:14.343129652Z 2026/12/24 22:53:14 [notice] 1#1: using the "epoll" event method
2026-12-24T22:53:14.343133401Z 2026/12/24 22:53:14 [notice] 1#1: nginx/1.27.5
2026-12-24T22:53:14.343134193Z 2026/12/24 22:53:14 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T22:53:14.343134693Z 2026/12/24 22:53:14 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T22:53:14.343135276Z 2026/12/24 22:53:14 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T22:53:14.343155857Z 2026/12/24 22:53:14 [notice] 1#1: start worker processes
2026-12-24T22:53:14.343182479Z 2026/12/24 22:53:14 [notice] 1#1: start worker process 37
2026-12-24T22:53:14.343336712Z 2026/12/24 22:53:14 [notice] 1#1: start worker process 38
2026-12-24T22:53:14.343339086Z 2026/12/24 22:53:14 [notice] 1#1: start worker process 39
2026-12-24T22:53:14.343339670Z 2026/12/24 22:53:14 [notice] 1#1: start worker process 40
````

### sidecar, current run

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/sidecar.log` (47 bytes).

````
2026-12-24T22:53:47.450389441Z sidecar started
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
