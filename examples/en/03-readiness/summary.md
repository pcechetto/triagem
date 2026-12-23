# Evidence: pod triagem-lab/readiness-855686655b-fqzzm

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 23:07:33
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.11.0
- Target received: `triagem-lab/readiness-855686655b-fqzzm`, resolved as Pod triagem-lab/readiness-855686655b-fqzzm
  - Pod triagem-lab/readiness-855686655b-fqzzm exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ReadinessProbeFailing: Pod/readiness-855686655b-fqzzm, container sidecar

Container sidecar is not ready because its readiness probe fails (cat: can't open '/tmp/ready': No such file or directory), so the pod gets no traffic from its Services: the probe (exec cat /tmp/ready) likely checks a state the app has not reached, or the wrong port or path.

Evidence:

- `evidence.json` `/events/12/message`: `Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory`
- `evidence.json` `/events/12/count`: `25`
- `evidence.json` `/pod/containers/1/probes/0/action`: `exec cat /tmp/ready`
- `evidence.json` `/pod/conditions/2/status`: `False`
- `evidence.json` `/pod/containers/1/ready`: `false`

Next steps (the commands only read):

- see the probe settings and the recent events: `kubectl -n triagem-lab describe pod readiness-855686655b-fqzzm`
- see what the container is logging: `kubectl -n triagem-lab logs readiness-855686655b-fqzzm -c sidecar`
- check that the pod is out of its Services' endpoints: `kubectl -n triagem-lab get endpointslices -o wide`

## Key facts

- 2026-12-22 23:04:36: condition Ready=False (ContainersNotReady)
- 2026-12-22 23:04:36: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:06:42: Pod/readiness-855686655b-fqzzm: Unhealthy 25x; last message: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory

## Pod

- Phase: Running
- Ready containers: 1/2
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 23:04:36
- Owner: Deployment/readiness (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/readiness-855686655b (revision 1, created at 2026-12-22 23:04:36, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running since 2026-12-22 23:04:45 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running since 2026-12-22 23:04:51 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - no probes
- **sidecar**: image `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - readiness: exec cat /tmp/ready (initial delay 0s, period 5s, timeout 1s, failures 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 23:04:36 |  |
| Initialized | True |  | 2026-12-22 23:04:36 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:04:36 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:04:36 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-22 23:04:36 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:32 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 170 Mi | 2.9% | 384 Mi | 6.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-gwbqz | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| triagem-lab/startup-ccfb9f6d9-jg7bh | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-thssb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-mxkp8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-nplrf | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-fqzzm | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-896hk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-8xjnz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 23:04:22 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 23:04:32 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 23:04:36 | Pod/readiness-855686655b-fqzzm | pod created |
| 2026-12-22 23:04:36 | Pod/readiness-855686655b-fqzzm | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-855686655b-fqzzm to triagem-worker2 |
| 2026-12-22 23:04:36 | Pod/readiness-855686655b-fqzzm | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 23:04:36 | ReplicaSet/readiness-855686655b | [Normal] SuccessfulCreate: Created pod: readiness-855686655b-fqzzm |
| 2026-12-22 23:04:45 | container/web | current run started |
| 2026-12-22 23:04:45 | Pod/readiness-855686655b-fqzzm | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.355s (8.612s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 23:04:45 | Pod/readiness-855686655b-fqzzm | [Normal] Created: Container created |
| 2026-12-22 23:04:45 | Pod/readiness-855686655b-fqzzm | [Normal] Started: Container started |
| 2026-12-22 23:04:45 | Pod/readiness-855686655b-fqzzm | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 23:04:51 | container/sidecar | current run started |
| 2026-12-22 23:04:51 | Pod/readiness-855686655b-fqzzm | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 972ms (6.129s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 23:04:51 | Pod/readiness-855686655b-fqzzm | [Normal] Created: Container created |
| 2026-12-22 23:04:51 | Pod/readiness-855686655b-fqzzm | [Normal] Started: Container started |
| 2026-12-22 23:06:42 | Pod/readiness-855686655b-fqzzm | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/ready': No such file or directory  (25x, first at 2026-12-22 23:04:51) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

19 lines in total; below, the last 19 distinct ones (repeats condensed). Full log in `raw/logs/web.log` (1960 bytes).

````
2026-12-23T02:04:45.559125325Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-23T02:04:45.559134116Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-23T02:04:45.559340639Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-23T02:04:45.561372333Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-23T02:04:45.565069628Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-23T02:04:45.565127373Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-23T02:04:45.565192492Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-23T02:04:45.565942175Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-23T02:04:45.566296769Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-23T02:04:45.569565352Z 2026/12/23 02:04:45 [notice] 1#1: using the "epoll" event method
2026-12-23T02:04:45.569682717Z 2026/12/23 02:04:45 [notice] 1#1: nginx/1.27.5
2026-12-23T02:04:45.569684675Z 2026/12/23 02:04:45 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-23T02:04:45.569685717Z 2026/12/23 02:04:45 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-23T02:04:45.569686342Z 2026/12/23 02:04:45 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-23T02:04:45.569686925Z 2026/12/23 02:04:45 [notice] 1#1: start worker processes
2026-12-23T02:04:45.569687383Z 2026/12/23 02:04:45 [notice] 1#1: start worker process 37
2026-12-23T02:04:45.569687841Z 2026/12/23 02:04:45 [notice] 1#1: start worker process 38
2026-12-23T02:04:45.569734254Z 2026/12/23 02:04:45 [notice] 1#1: start worker process 39
2026-12-23T02:04:45.569842411Z 2026/12/23 02:04:45 [notice] 1#1: start worker process 40
````

### sidecar, current run

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/sidecar.log` (47 bytes).

````
2026-12-23T02:04:51.717653496Z sidecar started
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
