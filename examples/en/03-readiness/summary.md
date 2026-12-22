# Evidence: pod triagem-lab/readiness-855686655b-s8q74

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-21 22:21:17
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.8.0
- Target received: `triagem-lab/readiness-855686655b-s8q74`, resolved as Pod triagem-lab/readiness-855686655b-s8q74
  - Pod triagem-lab/readiness-855686655b-s8q74 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ReadinessProbeFailing: Pod/readiness-855686655b-s8q74, container sidecar

Container sidecar is not ready because its readiness probe fails (cat: can't open '/tmp/ready': No such file or directory), so the pod gets no traffic from its Services: the probe (exec cat /tmp/ready) likely checks a state the app has not reached, or the wrong port or path.

Evidence:

- `evidence.json` `/events/13/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/13/count`: `25`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod readiness-855686655b-s8q74`
- see what the container is logging: `kubectl -n triagem-lab logs readiness-855686655b-s8q74 -c sidecar`
- check that the pod is out of its Services' endpoints: `kubectl -n triagem-lab get endpointslices -o wide`

## Key facts

- 2026-12-21 22:18:28: condition Ready=False (ContainersNotReady)
- 2026-12-21 22:18:28: condition ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:20:35: Pod/readiness-855686655b-s8q74: Unhealthy 25x; last message: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory

## Pod

- Phase: Running
- Ready containers: 1/2
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-21 22:18:28
- Owner: Deployment/readiness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/readiness-855686655b (revision 1, created at 2026-12-21 22:18:28, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running since 2026-12-21 22:18:38 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running since 2026-12-21 22:18:44 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - no probes
- **sidecar**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:28 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-25bcg | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-q2mgb | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-4kldw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-gjdtf | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-976g2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-s8q74 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/readiness-855686655b-s8q74 | pod created |
| 2026-12-21 22:18:28 | Pod/readiness-855686655b-s8q74 | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-s8q74 to triagem-worker2 |
| 2026-12-21 22:18:28 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-s8q74 |
| 2026-12-21 22:18:29 | Pod/readiness-855686655b-s8q74 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-21 22:18:38 | container/web | current run started |
| 2026-12-21 22:18:38 | Pod/readiness-855686655b-s8q74 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.472s (9.118s including waiting). Image size: 21832241 bytes. |
| 2026-12-21 22:18:38 | Pod/readiness-855686655b-s8q74 | [Normal] Created: Container created |
| 2026-12-21 22:18:38 | Pod/readiness-855686655b-s8q74 | [Normal] Started: Container started |
| 2026-12-21 22:18:38 | Pod/readiness-855686655b-s8q74 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-21 22:18:44 | container/sidecar | current run started |
| 2026-12-21 22:18:44 | Pod/readiness-855686655b-s8q74 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 969ms (6.711s including waiting). Image size: 1906887 bytes. |
| 2026-12-21 22:18:44 | Pod/readiness-855686655b-s8q74 | [Normal] Created: Container created |
| 2026-12-21 22:18:44 | Pod/readiness-855686655b-s8q74 | [Normal] Started: Container started |
| 2026-12-21 22:20:35 | Pod/readiness-855686655b-s8q74 | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (25x, first at 2026-12-21 22:18:44) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

19 lines in total; below, the last 19 distinct ones (repeats condensed). Full log in `raw/logs/web.log` (1960 bytes).

````
2026-12-22T01:18:38.153300845Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-22T01:18:38.153307885Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-22T01:18:38.153922548Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-22T01:18:38.156274819Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-22T01:18:38.159558395Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-22T01:18:38.159627538Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-22T01:18:38.159680728Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-22T01:18:38.160400230Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-22T01:18:38.160774059Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-22T01:18:38.163863826Z 2026/12/22 01:18:38 [notice] 1#1: using the "epoll" event method
2026-12-22T01:18:38.163868533Z 2026/12/22 01:18:38 [notice] 1#1: nginx/1.27.5
2026-12-22T01:18:38.163869533Z 2026/12/22 01:18:38 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T01:18:38.163870158Z 2026/12/22 01:18:38 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T01:18:38.163871074Z 2026/12/22 01:18:38 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T01:18:38.163875198Z 2026/12/22 01:18:38 [notice] 1#1: start worker processes
2026-12-22T01:18:38.164037600Z 2026/12/22 01:18:38 [notice] 1#1: start worker process 37
2026-12-22T01:18:38.164039016Z 2026/12/22 01:18:38 [notice] 1#1: start worker process 38
2026-12-22T01:18:38.164039599Z 2026/12/22 01:18:38 [notice] 1#1: start worker process 39
2026-12-22T01:18:38.164040057Z 2026/12/22 01:18:38 [notice] 1#1: start worker process 40
````

### sidecar, current run

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/sidecar.log` (47 bytes).

````
2026-12-22T01:18:44.915620483Z sidecar started
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
