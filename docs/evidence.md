# Evidence package (schemaVersion 3)

Reference for whoever reads the package: the development team and an AI assisting the analysis. The package holds **observed facts** from Kubernetes, collected with read-only access, and, apart from them, the **hypotheses** of fixed rules (`findings`). A hypothesis is not a confirmed root cause: it cites every value it rests on, so anyone can check it against the package.

The machine contract (JSON keys, file names, enum values and codes) is in English and only changes with a new `schemaVersion`, recorded in [`CHANGELOG.md`](../CHANGELOG.md). The texts (`text`, `summary.md`) are for reading and may change wording or language: automation must use `code` and the structured fields, never the text.

## Language

`language` (`en` or `pt-BR`) tells the language of the package texts, the same as `summary.md`. The default is English; Portuguese comes from `--lang pt-BR`, from `TRIAGEM_LANG=pt-BR` or from the system locale (see [install](install.md#language)). The language changes only these text fields:

- `keyFacts[].text`, `notes[].text` and `gaps[].text`;
- `findings[].text` and `findings[].nextSteps`;
- `resolution.resolved` and `resolution.steps`;
- `parameters.access`;
- `pod.containers[].logNote` and `pod.owners[].detail`;
- `deployment.podSelection` and `node.podSelection`.

Everything else (keys, codes, enums, values coming from Kubernetes, logs and raw files) is the same in both languages. The markers the collection inserts in the data are also fixed, in English: `[MASKED]`, `[MASKED: jwt]`, `[MASKED: aws key]`, `[MASKED: private key]` (masked credential), `[REDACTED]` (value redacted in the YAML), `[repeated N times]` (in the log excerpt) and, in `env[].source`, `literal, redacted` and `literal, empty`.

## Files

| File | For | Content |
|---|---|---|
| `summary.md` | people, the incident ticket | Hypotheses and key facts first, then pod or deployment, node, timeline, logs, gaps and notes. Times in the machine's timezone or in `--timezone`, named in the header with its UTC offset |
| `evidence.json` | AI, automation | The same data, structured, times in UTC. It is the recommended input for an AI |
| `raw/pod.yaml` | whoever needs the full spec | Pod object with `env[].value`, `command`, `args`, probes and lifecycle hooks (`exec`, `httpGet` path and headers) and annotations redacted or masked, and credentials masked in the messages of the status |
| `raw/deployment.yaml` | same | Deployment with the template redacted the same way |
| `raw/node.yaml` | node package only | Node object without `status.images`, annotations redacted or masked |
| `raw/logs/<container>.log` and `.previous.log` | whoever needs the full log | The last `parameters.tailLines` lines or, when they take more than `parameters.logByteLimit` bytes, fewer of them, with the `LogStartOmitted` gap. Credentials masked. An empty log produces no file |
| `alerts.json` | whoever looks for an app of a node that is down | Only from [`triagem serve`](webhook.md#a-node-that-goes-down), in the package of a node that lost contact: the alerts that this package answers, in `alerts[]` with `kind`, `target` (`<namespace>/<name>`), `source`, `alert`, `id`, `startsAt` and `receivedAt`. Alerts may be added after the collection, so it is a separate file |
| `pods/<pod>/` | deployment package | One full subpackage per problematic pod or, if there is none, for one healthy pod as a reference |

## Main fields of `evidence.json`

- `kind` (`pod`, `deploy` or `node`), `language`, `target`, `collectedAt`, `context`, `clusterVersion`, `cliVersion`.
- `keyFacts[]`: a selection of what is already in the package: abnormal container termination, container in waiting, `False` condition, pod status reason (e.g. `Evicted`), claim not bound, incomplete rollout, node under pressure, `Warning` events aggregated by object and reason, logs with error lines. Each item has `code` (table below), `category` (`container`, `pod`, `volume`, `deployment`, `node`, `event`, `log`), `text` and, when they apply, `object` (`Kind/name`, e.g. `Pod/api-1`), `container`, `condition` (condition type, e.g. `Ready`), `reason` (from Kubernetes, e.g. `OOMKilled`) and `at`. In a deployment package, the container and log facts of the collected pods are lifted here too, with `object` pointing to the pod, and so is each pod's own `Warning` event with the most occurrences, apart from `BackOff`, which often holds a cause no rule reads, such as `configmap "x" not found` or `FailedMount`.
- `findings[]`: hypotheses of the rules (see [Hypotheses](#hypotheses)). Each has `code`, `object`, `container` (when the rule is about one), `text`, `evidence[]` and `nextSteps[]` (read-only checks, such as `kubectl describe` or `kubectl logs`). In a deployment package, the hypotheses of the collected pods are lifted here, with `evidence[].file` pointing into `pods/<pod>/`.
- `resolution`: `input` (e.g. the name from the alert), `resolved`, `steps` (the path to the collected target) and, when a pod and a Deployment share the name in the namespace, `notCollected` (e.g. `["Deployment shop/web"]`): the pod comes first, and the Deployment is collected with `--type deploy`.
- `context`: the kubeconfig context. In packages collected by `triagem serve`, the name given in `--cluster-name`, or `in-cluster`.
- `trigger`: only in packages collected by [`triagem serve`](webhook.md), the alert that started the collection: `source` (`alertmanager` or `webhook`), `alert` (name), `id` (the fingerprint in Alertmanager), `startsAt`, `receivedAt` and `labels`. It comes from outside the cluster: credentials are masked, and the rules never use it as evidence.
- `pod.ready`: ready containers, counted like kubectl's `READY` column: the regular containers and the native sidecars (e.g. `1/2`). The same in `node.pods[].ready`.
- `pod.containers[]`: `init` (init container), `sidecar` (native sidecar: an init container with `restartPolicy: Always`, which keeps running beside the others), `state` (`type`: `running`, `waiting`, `terminated` or `unknown`), `lastTermination` (reason, exitCode, signal, `startedAt`, `finishedAt`), `restartCount`, `requests`, `limits`, `image` and `imageId` (digest actually running), `probes[]` (type, action, initialDelay, period, timeout, thresholds), `env[]` (`name` and `source`; never the value) and `logNote` (e.g. never started, log empty).
- `pod.owners[]`: ReplicaSet (revision, images, createdAt) and Deployment. Tells whether the pod comes from a recent rollout.
- `pod.deletionTimestamp`: only in a pod being deleted (`Terminating` in kubectl, while `phase` stays the same): when its grace period ends. A pod stays so on a node that lost contact, as only its kubelet can confirm that it ended.
- `pod.reason` and `pod.message`: set by the kubelet when it ends the pod, e.g. `Evicted` with the eviction message.
- `pod.claims[]`: the PersistentVolumeClaims of the pod's volumes (`persistentVolumeClaim` and `ephemeral`): `name`, `volume` (the volume in the pod spec), `missing` (the claim does not exist), `phase` (`Pending`, `Bound` or `Lost`), `storageClass`, `accessModes`, `requested`, `capacity` and `volumeName` (the bound PersistentVolume). Their events go into `events[]` with `object` `PersistentVolumeClaim/<name>`. A claim that cannot be read keeps only `name` and `volume`, plus the `ClaimNotRead` gap. `heldBy[]` appears only when an event says that the volume is still in use by pods of the namespace on another node (`FailedAttachVolume`): up to 3 of them, with `pod`, `phase`, `owner` (`Kind/name`), `node`, `nodeReady` (`True`, `False` or `Unknown`, for a node that lost contact) and `deletionTimestamp`. A pod that no longer exists is left out.
- `deployment`: replicas (`desired`, `ready`, `updated`, `available`, `unavailable`), `conditions`, `replicaSets[]` by revision (`current` marks the current one) and `podSelection` (criterion for the pods in `selectedPods`).
- `node`: `conditions`, `info` (kernel, os, kubelet, runtime, architecture), `allocation[]` (sum of requests and limits against allocatable, as in `kubectl describe node` 1.38: a pod with a container without a CPU or memory limit adds nothing to the sum of that limit, because it can use more than the others allow), `pods[]` and `podSelection`. In a pod package, `pods[]` holds only the same namespace, pods with restarts or not ready, the agent of the network plugin (recognized by the names of the common ones, such as `aws-node`, `calico-node`, `canal`, `cilium` and `kube-flannel`), and the largest by memory request; `podsOmitted` counts the rest.
- `pod.metrics` and `node.metrics`: current usage from metrics-server (`timestamp`, `window`, and `containers` by name or `usage`), in the units it reports: CPU in nanocores (`24905430n`), memory in Ki. `summary.md` shows them as `25m` and `148 Mi`.
- `events[]`: `object`, `container`, `type`, `reason`, `message`, `source`, `count`, `firstSeen` and `lastSeen`. `container` appears only when the event is about one container of the pod. It is left out of an event that Kubernetes made from many similar ones (its message starts with `(combined from similar events): `), as they may be of more than one container. In a pod package, routine node events are left out.
- `logs[]`: `file`, `lines` (total), `excerpt` (last distinct lines; repeats become `[repeated N times]`, ignoring timestamps), `errorLines` (lines with error, erro, fatal, panic, exception, caused by or traceback before the excerpt, as `L<n>: text`) and `sameAsPrevious`: `excerpt` and `errorLines` are the ones of the previous run, ignoring timestamps, and were left out.
- `gaps[]`: what could **not** be collected and why, each with `code` and `text`.
- `parameters`: collection limits (`tailLines`, `logByteLimit`, `excerptLines`, `maxPods`) and the access used (`access`).
- `notes[]`: rules for interpreting what is missing, with `code` and `text`.
- `rawFiles[]` and `subpackages[]`: relative paths of the raw files and the subpackages.

## Hypotheses

The rules live in `internal/diagnose` and read only the package, never the cluster. The pod rules run on pod packages; `NodeNotReady` and `NodeUnderPressure` run on the node (the target of a node package, or the pod's node). A deployment package lifts the hypotheses of its pods, those about a node once for each node, with the names of its pods. Each item of `evidence[]` is a citation:

- `file`: the package file, `evidence.json` or `raw/...` (relative to the package root);
- `path`: a JSON pointer ([RFC 6901](https://www.rfc-editor.org/rfc/rfc6901)) into `evidence.json`, e.g. `/pod/containers/0/lastTermination/reason`, or `L<n>` for line n of a raw text file;
- `value`: the value there, as text (numbers and booleans too; long texts are truncated at 200 characters with `…`).

A citation is valid when reading `path` in `file` gives `value`; the tests check that for every citation (`diagnose.Resolve`). The criteria below are the whole rule: a hypothesis appears only when they hold.

| Code | Raised when | Cites |
|---|---|---|
| `PodUnschedulable` | pod without a node, with condition `PodScheduled=False` (`Unschedulable`) or a `FailedScheduling` Warning event, unless every reason of the scheduler is about volumes and `VolumeClaimNotBound` explains it | scheduler message (from the condition; the event only when its message differs) and, for `Insufficient <resource>`, the containers' requests; for a volume that only some nodes can use, the phase and the `volumeName` of the claims. The text splits the scheduler's reasons (resources, taints, node affinity, pod affinity, volumes, cordon, host ports), those that rule out more nodes first |
| `VolumeClaimNotBound` | a claim of the pod does not exist, is `Lost`, or is `Pending` with a Warning event of its own (or a `FailedBinding` event) or a volume reason of the scheduler | `missing` or `phase`, `storageClass`, the claim's latest event and the scheduler message. The text tells a missing claim, a StorageClass that does not exist, no class with no default, a provisioner failure and a lost volume apart. `object` is the claim |
| `PodEvicted` | pod with `reason` `Evicted` | `reason`, `message` (or the `Evicted` event), the node and, when the eviction names a pressure that the pod's node still reports, that node condition. The text tells a rejection on arrival (`The node had condition`), node pressure (`The node was low on resource`), the ephemeral-storage limit and an emptyDir `sizeLimit` apart |
| `ImagePullFailing` | container in waiting with `ImagePullBackOff`, `ErrImagePull`, `InvalidImageName` or `ErrImageNeverPull` | reason, image, state message and the `Failed to pull image` event. The text tells a missing image or tag, refused credentials and an unreachable registry apart, from those messages |
| `MemoryLimitExceeded` | last termination or current termination with reason `OOMKilled` | reason, exit code, `finishedAt`, `limits.memory` (or, without a limit, the node) and `restartCount`. The text says how long ago it was: Kubernetes keeps the last termination for as long as the next run lasts, which may be weeks |
| `LivenessProbeFailing` | `Unhealthy` Warning event with `Liveness probe failed`, about a container with a liveness probe that has restarted. One for each container; an event that does not tell its container counts for all of them. A check that `errored` does not count: the kubelet ignores its result. The kubelet's `Killing` event for that probe is also required or, without it, a last run that ended like a kill: exit code 0, 137 or 143, not `OOMKilled` or `ContainerStatusUnknown`, after at least `initialDelaySeconds + (failureThreshold - 1) × periodSeconds` (or with an unknown duration), while the probe was failing. It was not failing when the last failed check was more than `(failureThreshold - 1) × periodSeconds` (or `timeoutSeconds`, when longer) + 35 s before the end, or + 10 min when that check came at a time when the kubelet kills, as the pod may have a long `terminationGracePeriodSeconds`; when the last failed check is of a run before, the time counts from the start of the run, with `initialDelaySeconds` and 2 periods more. It was not failing either when the first failed check came after the run. Nor did the probe end the run when the kubelet sent no `Killing` event since it started. That is only taken as known when the event cannot be missing: the run ended up to 30 min before the collection (an event lasts 1 h by default), the package has fewer than 25 events of the kubelet about the pod (it drops events after that) and, in a pod older than 1 h, one of them is the `Started` event of the restart. A `terminationGracePeriodSeconds` over 30 min is the exception: the event may have expired. Any other end is of the container itself, which is `ContainerCrashing` or `ContainerCompletesInLoop`. A pod that ended (`Failed` or `Succeeded`, as an evicted one) raises nothing: its containers are not restarted. Both hypotheses appear in two cases: the kubelet killed the container before, but not in the last run, which was too short for a kill, ended long after the last failed check, or ended with another code after the time of the `Killing` event; and the last run ended with another code within 2 s of a failed check, at a time when the kubelet kills, without its `Killing` event. The app may have answered the SIGTERM with that code, or crashed: the package does not tell which, and the kubelet does not send all the events of a long loop | event message and count, probe action, `restartCount` |
| `StartupProbeFailing` | `Unhealthy` Warning event with `Startup probe failed`, about a container with a startup probe that has restarted. One for each container, as in `LivenessProbeFailing`. The restart needs the same proof as in `LivenessProbeFailing`, and the last run also has a maximum, `initialDelaySeconds + (failureThreshold + 1) × periodSeconds` (or `timeoutSeconds`, when longer) + 35 s to stop: after it the probe has succeeded and does not run any more. With a sign of a kill (the `Killing` event, or a check that failed during the last run when the kubelet already kills), the time to stop is up to 10 min, as the pod may have a long `terminationGracePeriodSeconds`; a `Killing` event during the last run needs no maximum. An event during the last run also tells that it was not the startup probe: a `Killing` event for the liveness probe, or a check of the liveness or readiness probe of the same container, as they only run after the startup probe succeeds | event message and count, probe action, `initialDelaySeconds`, `failureThreshold`, `periodSeconds` and `restartCount`; the text gives the time the probe allows the app to start (`initialDelaySeconds + failureThreshold × periodSeconds`). With the kubelet's `Killing` event (`failed startup probe, will be restarted`), it also cites that event and, when the last run was long enough for a kill, the last exit code, which is often 0 (`Completed`) for an app that handles SIGTERM: the kubelet stopped it. `ContainerCrashing` leaves these restarts out, except in the two cases above |
| `ReadinessProbeFailing` | `Unhealthy` Warning event with `Readiness probe failed` or `errored`, about a container with a readiness probe that is running and not ready. One for each container, as in `LivenessProbeFailing`. A check that `errored` only because the container had already exited does not count | event message and count, probe action, condition `Ready=False`, container `ready` |
| `ContainerCrashing` | container in `CrashLoopBackOff`, or just `terminated` with the same exit code as the time before (the kubelet may take about a minute to report the back-off), whose last termination had an exit code other than 0, not `OOMKilled`, and whose restarts no other rule explains (memory, liveness, startup) | state, exit code, reason, `restartCount` and the last error line of the log of the run that ended (`raw/logs/<container>.previous.log`, or `<container>.log` while `terminated`, `L<n>`). Exit codes 126 and 127 get their own text. So does 137 (SIGKILL): the container was killed, but the code does not tell by whom, so the text gives the likely causes (its memory limit, which it cites, or the node; also the kubelet, when the container has a liveness or startup probe, the run lasted long enough for a probe kill and, for a startup probe, not longer than its maximum, with up to 10 min to stop, and no event tells that the probe was not failing when the run ended, with the same 10 min, or that the kubelet did not kill the container, as in `LivenessProbeFailing`). `MemoryLimitExceeded` stays only for a reported `OOMKilled`. And so does 143 (SIGTERM): the container was asked to stop, by the kubelet for a liveness or startup probe under the same condition (it cites the probe), or else by a process of the container. With another code and a check that failed as the run ended, the text says that it may also be the kubelet |
| `ContainerCompletesInLoop` | a container (or native sidecar; not a regular init container) whose last termination had exit code 0, in `CrashLoopBackOff` or just `terminated` with code 0 again, whose restarts no other rule explains (memory, liveness, startup). A container with a liveness or startup probe raises nothing when the run that ended lasted at least `initialDelaySeconds + (failureThreshold - 1) × periodSeconds` of that probe (and, for a startup probe, at most the maximum of `StartupProbeFailing`, with 35 s to stop), or its duration is unknown: a probe kill of an app that handles SIGTERM also ends with code 0, and its events may have expired. It is raised when the events tell that the probe did not end the run, as in `LivenessProbeFailing`: the time of a failed check during that run (by default, about 1 minute before the end), or no `Killing` event when it cannot be missing | state, exit code and reason (`Completed`), `restartCount`, the `BackOff` event with its count and the last line of the log of the run that ended (same file choice as `ContainerCrashing`). The next steps tell a task that ends (Job or CronJob; for a pod without an owner, `restartPolicy`; for a native sidecar, a regular init container) from a server that does not stay in the foreground |
| `ConfigMapOrSecretMissing` | a container in waiting with `CreateContainerConfigError` whose state message or `Failed` event says a ConfigMap or Secret was not found (`configmap "x" not found`, `secret "x" not found`) or lacks a key (`couldn't find key k in ConfigMap ns/x`); or a `FailedMount` Warning event that says the same about a volume, while a container still waits in `ContainerCreating` or `PodInitializing`. Another configuration error, such as `runAsNonRoot`, raises nothing | state reason and message, the `Failed` or `FailedMount` event (with its count), and the `env[].source` that references the missing object. triagem never reads ConfigMaps or Secrets: the hypothesis rests on what the kubelet reported |
| `VolumeNotMounting` | a container waits in `ContainerCreating` or `PodInitializing`, and the latest Warning event about a volume of the pod is `FailedAttachVolume`, `FailedMount` or `FailedMapVolume`, unless it is about a ConfigMap or Secret (`ConfigMapOrSecretMissing`) or something later shows that the volume was attached or mounted (`SuccessfulAttachVolume`, `PodReadyToStartContainers`, an image pull, or an event of the pod sandbox, such as `FailedCreatePodSandBox`: the kubelet creates it after the volumes). One for each volume. The text tells a volume still attached to another node (and, with `heldBy`, for which pod and why), a CSI driver whose controller does not answer or that is not registered on the node, a path that does not exist or is of another type, and the error of the `mount` command | the event's message and count, since when the pod has a node (condition `PodScheduled`) and `collectedAt`, the reason the container waits and, for a volume attached to another node, `volumeName`, `accessModes` and the fields of `heldBy` |
| `PodSandboxFailing` | a `FailedCreatePodSandBox` Warning event of the pod, while no container runs, the pod has not ended and nothing shows that the sandbox was created: condition `PodReadyToStartContainers=True`, or a later `Pulling`, `Pulled`, `Created` or `Started` event. A later event about a volume that fails also leaves it out: the kubelet started again from the volumes, and `VolumeNotMounting` explains it. So does a node whose `NodeNotReady` says that its network plugin (CNI) is not working, when the network is what failed: it is the same cause. The sandbox holds the network of the pod, and the kubelet creates it after the volumes and before any container. The text tells the network from the rest. Network: no free IP address, an agent of the plugin that does not answer or did not start, a credential of the plugin that was refused, a plugin that is not on the node, an invalid bandwidth annotation. Rest: a RuntimeClass whose handler the node does not have, the image of the sandbox (`pause`). Any other error is quoted. The messages of the AWS, Calico, Cilium and flannel plugins, of CRI-O and of cri-dockerd come from their source, and were not tested in a real cluster. Without the event there is no hypothesis: it expires after 1 hour, and a pod that lost its sandbox while the plugin is not on the node may only get `SandboxChanged`, as the old sandbox cannot be removed either | the event's message, the node, since when the pod has no sandbox (condition `PodReadyToStartContainers` or, in an older Kubernetes, `PodScheduled`) and `collectedAt`, and the reason the container waits or, for a pod that was running and lost its sandbox, its exit code. For the network, the pod of the plugin on the node (`node.pods[]`) when it is not ready or was restarted; without a free IP address, the pods the node has and accepts (`node.allocation[]`); for an annotation or a RuntimeClass, its line in `raw/pod.yaml` |
| `InitContainerNotFinishing` | pod in `Pending` with an init container (not a native sidecar) whose state is `running` since at least 1 minute before `collectedAt`, unless the pod's node lost contact (`Ready=Unknown`): the status is then only the last one reported. Kubernetes sets no time limit on init containers; the text gives how long it has been running, so a long migration can be told from a wait | the init container's `startedAt`, `collectedAt`, the message of condition `Initialized=False`, a container waiting in `PodInitializing` and the last line of its log (`raw/logs/<container>.log`, `L<n>`). An init container that fails is restarted, and `ContainerCrashing` explains that |
| `NodeNotReady` | node condition `Ready` with status other than `True`. With `Unknown`, the node lost contact: the control plane has not heard from its kubelet for about 50 seconds, and the statuses of its pods are the last ones reported. With `False`, the kubelet still reports and says why, such as a network plugin (CNI) that is not working. It comes first: the other hypotheses of the pod stay, but on a node that lost contact they describe the last status reported | condition status, reason, message and `lastTransition`, `collectedAt`, the `node.kubernetes.io/unreachable` or `not-ready` taints, the `NodeNotReady` event, `node.unschedulable` for a cordoned node and, for a pod that cannot finish its deletion, `pod.deletionTimestamp` |
| `NodeUnderPressure` | node condition `MemoryPressure`, `DiskPressure` or `PIDPressure` with status `True`, unless `PodEvicted` already cites it | condition type, status and message, the matching `node.kubernetes.io/*-pressure` taint and, for memory, allocatable and current usage. `object` is the node. The kubelet's eviction thresholds are not in the package (reading them needs `nodes/proxy`), so the next steps point to them |

## Codes

A code never changes meaning. New codes may appear without a new `schemaVersion`; automation must tolerate an unknown code.

### Facts (`keyFacts[].code`)

| Code | When it appears |
|---|---|
| `PodUnscheduled` | pod with no node assigned |
| `ContainerAbnormalTermination` | the container's last termination had an exit code other than 0 or a reason other than Completed (`reason`, e.g. `OOMKilled`) |
| `ContainerWaiting` | container in waiting with a relevant reason (`reason`, e.g. `CrashLoopBackOff`, `ImagePullBackOff`) |
| `ContainerTerminated` | container terminated now with an exit code other than 0 |
| `PodConditionFalse` | pod condition `False` (`condition`, `reason`) |
| `PodStatusReason` | the pod has a status reason, e.g. `Evicted` (`reason`) |
| `ClaimNotBound` | a claim of the pod does not exist or is not `Bound` (`reason` holds the phase) |
| `DeploymentReplicasNotReady` | fewer ready replicas than desired |
| `DeploymentConditionFalse` | deployment condition `False` (`condition`, `reason`) |
| `DeploymentCurrentRevision` | creation of the current revision (ReplicaSet and images) |
| `NodeConditionAbnormal` | node not Ready or under pressure (`condition`, `reason`) |
| `NodeUnschedulable` | node cordoned |
| `WarningEvent` | Warning events aggregated by object and reason |
| `LogErrorLines` | log with error lines before the final excerpt |

### Hypotheses (`findings[].code`)

| Code | Meaning |
|---|---|
| `PodUnschedulable` | the scheduler finds no node for the pod |
| `ImagePullFailing` | the image of a container cannot be pulled |
| `MemoryLimitExceeded` | a container was killed for memory (OOMKilled) |
| `LivenessProbeFailing` | the kubelet restarts a container because its liveness probe fails |
| `StartupProbeFailing` | the kubelet restarts a container because its startup probe fails before the app is up |
| `ReadinessProbeFailing` | a container is not ready because its readiness probe fails |
| `ContainerCrashing` | a container exits with an error and is restarted in a loop |
| `ContainerCompletesInLoop` | a container ends with code 0 and is restarted in a loop, as `restartPolicy` is `Always` |
| `VolumeClaimNotBound` | a PersistentVolumeClaim of the pod has no volume, so the pod waits |
| `PodEvicted` | the kubelet evicted or rejected the pod |
| `NodeNotReady` | a node lost contact with the control plane, or its kubelet reports that it is not ready |
| `NodeUnderPressure` | a node reports memory, disk or PID pressure |
| `ConfigMapOrSecretMissing` | a container or a volume references a ConfigMap, Secret or key that was not found, so the pod does not start |
| `VolumeNotMounting` | a volume of the pod cannot be attached to its node or mounted there, so the pod does not start |
| `PodSandboxFailing` | the node cannot create the sandbox of the pod, which holds its network (the network plugin failed, for example), so no container starts |
| `InitContainerNotFinishing` | an init container has been running for a while without finishing, and the pod's containers wait for it |

### Notes (`notes[].code`)

| Code | Meaning |
|---|---|
| `TimestampsUTC` | JSON times are in UTC |
| `EventsExpire` | events expire; a missing event proves nothing |
| `LastTerminationOnly` | only the last termination of each container is kept |
| `ValuesRedacted` | env values redacted and credentials masked |
| `PodStatusStale` | only when a node lost contact (`Ready=Unknown`): the phase and the container states of its pods are the last ones its kubelet reported. In a deployment package, one note for each such node of the collected pods |
| `FindingsAreHypotheses` | hypotheses come from fixed rules, cite their evidence and are not a confirmed root cause |
| `ReadOnlyNoDiagnosis` | retired in v0.4.0, when the rules arrived; no longer emitted |

### Gaps (`gaps[].code`)

| Code | Meaning |
|---|---|
| `RawManifestFailed` | raw YAML of the object not produced |
| `EventsNotListed` | events of an object not listed |
| `EventsExpired` | no events left for a pod that was already removed |
| `InvalidSelector` | invalid deployment selector |
| `ReplicaSetsNotListed` | deployment ReplicaSets not listed. The pods are then recognized by the name of their ReplicaSet (`<deployment>-<pod-template-hash>`), and the text tells it, and how many pods could not be told apart. When none is recognized, `podsTotal` is 0 and `podSelection` says that the pods are not known |
| `OwnerNotRead` | ReplicaSet or Deployment owning the pod not read |
| `PodsNotListed` | pods of the deployment or the node not listed |
| `PodNotCollected` | deployment pod not collected |
| `NodeNotRead` | the pod's node not read |
| `ClaimNotRead` | a PersistentVolumeClaim of the pod not read (e.g. RBAC from before v0.5.0, without `persistentvolumeclaims`) |
| `VolumeHolderNotRead` | the pod that keeps a volume attached to another node, or that node, not read |
| `MetricsUnavailable` | no real CPU and memory usage: metrics-server missing, no permission, or no sample of that pod or node (a pod that is not running has none) |
| `LogUnavailable` | a container log unavailable. One gap covers all the logs of the pod without permission to read them, or when its node lost contact and the kubelet does not answer the first one within 5 seconds |
| `LogStartOmitted` | the last `tailLines` lines of a container log take more than `logByteLimit` bytes: the package has the end of the log, with fewer lines |
| `LogEndMissing` | the end of a container log over `logByteLimit` could not be read, or its last line alone is larger: the last lines in the package are not the last ones of the container |
| `PodGone` | the requested pod no longer exists; the Deployment derived from the name was collected |
| `LogsLostWithPod` | logs lost with the pod's removal |
| `ClusterVersionUnavailable` | cluster version not obtained |

## How to read what is missing

1. Events expire (1h by default in the kube-apiserver). No event does not mean the fact did not happen.
2. Kubernetes keeps only the last termination of each container. Earlier restarts show only in `restartCount`.
3. The logs of a removed pod are lost. The `LogsLostWithPod` gap records it when the target was a pod that no longer exists.
4. Real CPU and memory usage exists only with metrics-server and permission on `metrics.k8s.io`. Without them, there is the `MetricsUnavailable` gap and only requests and limits.

## What never leaves the cluster

Environment variable values; secrets and configmaps, which the client-side guard blocks (and, with `--impersonate`, the RBAC too); and recognized credentials in logs, messages of events and statuses, `command`, `args`, probes and lifecycle hooks (`exec`, `httpGet` path and headers) and annotations: Bearer and Basic, the other schemes of an `Authorization` header (`Token`, `ApiKey`, `Splunk`, `GenieKey`, `Negotiate`, `NTLM`), the pairs of `Cookie` and `Set-Cookie`, JWT, password in a URL, with or without a user, a token as the user of an `http` or `https` URL (`https://<token>@host`), AWS keys, private keys, and the value of a name with `password`, `passwd`, `senha`, `secret`, `token`, `api_key`, `access_key` or `private_key` in it, or that ends in `pass`, `pwd` or `credential` (`DB_PASS`, `dbPass`, `DBPASS`, not `bypass` or `compass`). The value may come after `=` or `:`, in quotes or not, also in a list (`"password":["..."]`) and in JSON inside a log line, as an option of a command (`--password <value>`, in one text or in two items of `args`), or in an environment variable that a program printed (`{"name":"DB_PASSWORD","value":"..."}`). What the short names also mean stays: the result of a test (`pass=5`, `pass: 98%`, `pass=true`), a URL (`proxy_pass=http://...`) and a folder (`pwd=/app`, `credentials=/etc/key.json`), and the message of a shell without the program (`sshpass: command not found`). So a `pass` of up to three digits gets through, and with it the rest of its list (`"pass":["5","..."]`). The pairs of a cookie end at a space that does not come after a `;`, at a quote and at a backslash: the cookies after that get through (`a=b, sid=...`, `prefs={"x":1}; sid=...`), and so do the ones after a first item with no `=` or with another character in its name (`a[1]=...`) and a list of cookies as objects (`[{"name":"sid","value":"..."}]`). The same happens to a value of these schemes of `Authorization` with no digit and less than 16 characters, which may be a word (`authorization: token expired`), and to the user of a URL with less than 16 characters. A path is masked too (`--password-file <path>`). In a message of Kubernetes, `token: <text>` stays, because there it is a sentence, and so does `credentials: <text>` in any text. A value without quotes ends at a space, `,`, `;`, `&` or `}`: the rest of a password with one of them gets through. Masking is pattern-based: a credential in an unknown format may get through, so logs still call for care when forwarded.
