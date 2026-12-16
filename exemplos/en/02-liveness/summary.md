# Evidence: pod triagem-lab/liveness-7f5857cbdf-mnnwn

> Automated read-only collection. Contains only observed data, no diagnosis.

- Collected at: 2026-12-16 12:41:57
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.2.3-6-g0feff32-dirty
- Target received: `triagem-lab/liveness-7f5857cbdf-mnnwn`, resolved as Pod triagem-lab/liveness-7f5857cbdf-mnnwn
  - Pod triagem-lab/liveness-7f5857cbdf-mnnwn exists

## Key facts

- 2026-12-16 12:41:53: Pod/liveness-7f5857cbdf-mnnwn: Unhealthy 2x; last message: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Phase: Running
- Ready containers: 1/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 12:41:38
- Owner: Deployment/liveness (revision 1, replicas ready 1/1, updated 1) → ReplicaSet/liveness-7f5857cbdf (revision 1, created at 2026-12-16 12:41:38, replicas ready 1/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running since 2026-12-16 12:41:54 | true | 1 | Completed, exit 0, end 2026-12-16 12:41:53 | cpu=20m, memory=16Mi | memory=64Mi |

### Container configuration

- **web**: image `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/nao-existe (initial delay 3s, period 5s, timeout 1s, failures 2)
  - env: `SENHA_FAKE` (literal, redacted)

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | True |  | 2026-12-16 12:41:43 |  |
| ContainersReady | True |  | 2026-12-16 12:41:43 |  |
| PodScheduled | True |  | 2026-12-16 12:41:38 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:03 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 5.8 Gi | 74 Mi | 1.3% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-7mtch | Running | 0/1 | 1 | Error | 8 Mi |
| triagem-lab/liveness-7f5857cbdf-mnnwn | Running | 1/1 | 1 | Completed | 16 Mi |
| kube-system/kindnet-5nf7d | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-md28c | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 12:40:53 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 12:41:03 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 12:41:38 | Pod/liveness-7f5857cbdf-mnnwn | pod created |
| 2026-12-16 12:41:38 | Pod/liveness-7f5857cbdf-mnnwn | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7f5857cbdf-mnnwn to triagem-worker |
| 2026-12-16 12:41:38 | ReplicaSet/liveness-7f5857cbdf | [Normal] SuccessfulCreate: Created pod: liveness-7f5857cbdf-mnnwn |
| 2026-12-16 12:41:39 | Pod/liveness-7f5857cbdf-mnnwn | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 12:41:43 | container/web | previous run started |
| 2026-12-16 12:41:43 | Pod/liveness-7f5857cbdf-mnnwn | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.48s (4.48s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 12:41:53 | container/web | previous run ended: Completed, exit 0, end 2026-12-16 12:41:53 |
| 2026-12-16 12:41:53 | Pod/liveness-7f5857cbdf-mnnwn | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (2x, first at 2026-12-16 12:41:48) |
| 2026-12-16 12:41:53 | Pod/liveness-7f5857cbdf-mnnwn | [Normal] Killing: Container web failed liveness probe, will be restarted |
| 2026-12-16 12:41:54 | container/web | current run started |
| 2026-12-16 12:41:54 | Pod/liveness-7f5857cbdf-mnnwn | [Normal] Created: Container created (2x, first at 2026-12-16 12:41:43) |
| 2026-12-16 12:41:54 | Pod/liveness-7f5857cbdf-mnnwn | [Normal] Started: Container started (2x, first at 2026-12-16 12:41:43) |
| 2026-12-16 12:41:54 | Pod/liveness-7f5857cbdf-mnnwn | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### web, current run

19 lines in total; below, the last 19 distinct ones (repeats condensed). Full log in `raw/logs/web.log` (1960 bytes).

````
2026-12-16T15:41:54.069181128Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-16T15:41:54.069298671Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-16T15:41:54.069568051Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-16T15:41:54.072218221Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-16T15:41:54.075849490Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-16T15:41:54.075882116Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-16T15:41:54.075935408Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-16T15:41:54.076750464Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-16T15:41:54.077090428Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-16T15:41:54.080123312Z 2026/12/16 15:41:54 [notice] 1#1: using the "epoll" event method
2026-12-16T15:41:54.080128688Z 2026/12/16 15:41:54 [notice] 1#1: nginx/1.27.5
2026-12-16T15:41:54.080130063Z 2026/12/16 15:41:54 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-16T15:41:54.080130604Z 2026/12/16 15:41:54 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-16T15:41:54.080131188Z 2026/12/16 15:41:54 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-16T15:41:54.080133479Z 2026/12/16 15:41:54 [notice] 1#1: start worker processes
2026-12-16T15:41:54.080173230Z 2026/12/16 15:41:54 [notice] 1#1: start worker process 37
2026-12-16T15:41:54.080290357Z 2026/12/16 15:41:54 [notice] 1#1: start worker process 38
2026-12-16T15:41:54.080291649Z 2026/12/16 15:41:54 [notice] 1#1: start worker process 39
2026-12-16T15:41:54.080292190Z 2026/12/16 15:41:54 [notice] 1#1: start worker process 40
````

### web, previous run (previous)

44 lines in total; below, the last 30 distinct ones (repeats condensed). Full log in `raw/logs/web.previous.log` (4566 bytes).

````
2026-12-16T15:41:43.575904387Z 2026/12/16 15:41:43 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-16T15:41:43.575906304Z 2026/12/16 15:41:43 [notice] 1#1: start worker processes
2026-12-16T15:41:43.575953805Z 2026/12/16 15:41:43 [notice] 1#1: start worker process 37
2026-12-16T15:41:43.576020765Z 2026/12/16 15:41:43 [notice] 1#1: start worker process 38
2026-12-16T15:41:43.576277773Z 2026/12/16 15:41:43 [notice] 1#1: start worker process 39
2026-12-16T15:41:43.576604533Z 2026/12/16 15:41:43 [notice] 1#1: start worker process 40
2026-12-16T15:41:48.966755559Z 2026/12/16 15:41:48 [error] 38#38: *1 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-16T15:41:53.968315062Z 10.244.1.1 - - [16/Dec/2026:15:41:53 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-16T15:41:53.968343729Z 2026/12/16 15:41:53 [error] 37#37: *2 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-16T15:41:53.972748932Z 2026/12/16 15:41:53 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-16T15:41:53.972770307Z 2026/12/16 15:41:53 [notice] 37#37: gracefully shutting down
2026-12-16T15:41:53.972772516Z 2026/12/16 15:41:53 [notice] 37#37: exiting
2026-12-16T15:41:53.972969269Z 2026/12/16 15:41:53 [notice] 37#37: exit
2026-12-16T15:41:53.972973061Z 2026/12/16 15:41:53 [notice] 40#40: gracefully shutting down
2026-12-16T15:41:53.972974186Z 2026/12/16 15:41:53 [notice] 40#40: exiting
2026-12-16T15:41:53.972990311Z 2026/12/16 15:41:53 [notice] 40#40: exit
2026-12-16T15:41:53.973062813Z 2026/12/16 15:41:53 [notice] 38#38: gracefully shutting down
2026-12-16T15:41:53.973065604Z 2026/12/16 15:41:53 [notice] 38#38: exiting
2026-12-16T15:41:53.973138564Z 2026/12/16 15:41:53 [notice] 39#39: gracefully shutting down
2026-12-16T15:41:53.973142272Z 2026/12/16 15:41:53 [notice] 38#38: exit
2026-12-16T15:41:53.973158939Z 2026/12/16 15:41:53 [notice] 39#39: exiting
2026-12-16T15:41:53.973264524Z 2026/12/16 15:41:53 [notice] 39#39: exit
2026-12-16T15:41:53.987574653Z 2026/12/16 15:41:53 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-16T15:41:53.987587279Z 2026/12/16 15:41:53 [notice] 1#1: worker process 39 exited with code 0
2026-12-16T15:41:53.987588487Z 2026/12/16 15:41:53 [notice] 1#1: worker process 40 exited with code 0
2026-12-16T15:41:53.987593070Z 2026/12/16 15:41:53 [notice] 1#1: signal 29 (SIGIO) received
2026-12-16T15:41:53.991525682Z 2026/12/16 15:41:53 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-16T15:41:53.991532224Z 2026/12/16 15:41:53 [notice] 1#1: worker process 37 exited with code 0
2026-12-16T15:41:53.991535557Z 2026/12/16 15:41:53 [notice] 1#1: worker process 38 exited with code 0
2026-12-16T15:41:53.991639267Z 2026/12/16 15:41:53 [notice] 1#1: exit
````

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Read-only collection with no diagnosis: the package records observed facts and collection gaps.
