# Evidence: pod triagem-lab/sandbox-865b6874bf-gfcfn

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2027-01-01 22:43:07
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.18.1
- Target received: `triagem-lab/sandbox-865b6874bf-gfcfn`, resolved as Pod triagem-lab/sandbox-865b6874bf-gfcfn
  - Pod triagem-lab/sandbox-865b6874bf-gfcfn exists

## What was observed

- Phase: Pending, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (ContainerCreating))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: PodReadyToStartContainers (PodSandboxNotReady), Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: FailedCreatePodSandBox 20x on Pod/sandbox-865b6874bf-gfcfn, last at 2027-01-01 22:42:53
- Log of `app`: never started (ContainerCreating); no logs

### Key facts

- 2027-01-01 22:38:40: condition PodReadyToStartContainers=False (PodSandboxNotReady)
- 2027-01-01 22:38:40: condition Ready=False (ContainersNotReady)
- 2027-01-01 22:38:40: condition ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:42:53: Pod/sandbox-865b6874bf-gfcfn: FailedCreatePodSandBox 20x; last message: (combined from similar events): Failed to create pod sandbox: rpc error: code =  … 7ec8fa65d8d8ce9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### PodSandboxFailing: Pod/sandbox-865b6874bf-gfcfn

The pod does not start: for 4 min, node triagem-worker2 has not been able to create its sandbox, which holds its network and comes before any container: the bandwidth annotation of the pod is not valid (resource is unreasonably small (< 1kbit)).

Evidence:

- `evidence.json` `/events/13/message`: `(combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "33999ae98e1d8b57bd1a75ed5658d9e0eb40bef1d980a3fbb7ec8fa65d8d8ce9": g…`
- `evidence.json` `/pod/nodeName`: `triagem-worker2`
- `evidence.json` `/pod/conditions/0/lastTransition`: `2027-01-02T01:38:40Z`
- `evidence.json` `/collectedAt`: `2027-01-02T01:43:07Z`
- `evidence.json` `/pod/containers/0/state/reason`: `ContainerCreating`
- `raw/pod.yaml` `L5`: `kubernetes.io/ingress-bandwidth: "1"`

Next steps (the commands shown only read; any change is up to you):

- see the annotations of the pod: `kubectl -n triagem-lab get pod sandbox-865b6874bf-gfcfn -o jsonpath='{.metadata.annotations}'`
- fix kubernetes.io/ingress-bandwidth or kubernetes.io/egress-bandwidth in the pod template: a quantity of bits per second, such as 10M
- see the events of the pod: `kubectl -n triagem-lab describe pod sandbox-865b6874bf-gfcfn`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2027-01-01 22:38:40
- Owner: Deployment/sandbox (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/sandbox-865b6874bf (revision 1, created at 2027-01-01 22:38:40, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (ContainerCreating) | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: never started (ContainerCreating); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | False | PodSandboxNotReady | 2027-01-01 22:38:40 | no pod sandbox exists |
| Initialized | True |  | 2027-01-01 22:38:40 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:38:40 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:38:40 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:38:40 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 315m | 7.9% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-qkd54 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-7bn9d | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7crb8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7wnw6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7xsn7 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gvbxp | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kcgbf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-w7pgf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-926br | Running | 0/1 | 3 | OOMKilled | 32 Mi |
| kube-system/kindnet-2qqpf | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nwr2p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-fjxpq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-jlmk4 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-d2g65 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-442xf | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6dbnq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bzrtm | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cflcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kn5mc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qjrwq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xl6k4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zf66v | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-gfcfn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-6mvzp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2027-01-01 22:38:40 | Pod/sandbox-865b6874bf-gfcfn | pod created |
| 2027-01-01 22:38:40 | Pod/sandbox-865b6874bf-gfcfn | [Normal] Scheduled: Successfully assigned triagem-lab/sandbox-865b6874bf-gfcfn to triagem-worker2 |
| 2027-01-01 22:38:40 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "5ede6aa4b7e729ea73776fef19cde0563a349740fca1032cf81fc2bd4e7ccea1": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:38:40 | ReplicaSet/sandbox-865b6874bf | [Normal] SuccessfulCreate: Created pod: sandbox-865b6874bf-gfcfn |
| 2027-01-01 22:38:52 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "2772f303c138d3161352023aa25bbcfc387047a2822a4575bcfaa81b5fc84869": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:05 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "d6e4fe7a6e5704010350bc754152db4afed273048ddeb65edc5955962351571c": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:16 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "6014e22a31c746469994c462ba2b8725bf47d906d4cf567042805a63ab815665": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:29 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "50d00844a47f503e876fc03194d12083355c5cb8f641d9b624f8f7a46a844047": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:40 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "c851025715599945c1a33e1b0b2ff8ea3690bd732cd2ba5eef5efed63dfaf3b5": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:39:53 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "866adffc2f63c05954c36c4a1479bce2d1da89a95ebc62b8e17b1d5b42b5a8f0": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:40:04 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "af17d7f44710f96e67073ebb301b5dbd72a074a1e0aff0a20552c7e6435be522": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:40:18 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "1dc2e1a273f55719cab02d302678b8fb2254e485d6231b6f2e0df627a8320845": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) |
| 2027-01-01 22:42:53 | Pod/sandbox-865b6874bf-gfcfn | [Warning] FailedCreatePodSandBox: (combined from similar events): Failed to create pod sandbox: rpc error: code = Unknown desc = failed to setup network for sandbox "33999ae98e1d8b57bd1a75ed5658d9e0eb40bef1d980a3fbb7ec8fa65d8d8ce9": get cni namespace options: reading pod bandwidth annotations: resource is unreasonably small (< 1kbit) (11x, first at 2027-01-01 22:40:30) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
