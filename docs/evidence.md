# Evidence package (schemaVersion 3)

Reference for whoever reads the package: the development team and an AI assisting the analysis. The package holds **observed facts** from Kubernetes, collected with read-only access. It holds no diagnosis.

The machine contract (JSON keys, file names, enum values and codes) is in English and only changes with a new `schemaVersion`, recorded in [`CHANGELOG.md`](../CHANGELOG.md). The texts (`text`, `summary.md`) are for reading and may change wording or language: automation must use `code` and the structured fields, never the text.

## Language

`language` (`en` or `pt-BR`) tells the language of the package texts, the same as `summary.md`. The default is English; Portuguese comes from `--lang pt-BR`, from `TRIAGEM_LANG=pt-BR` or from the system locale (see [install](install.md#language)). The language changes only these text fields:

- `keyFacts[].text`, `notes[].text` and `gaps[].text`;
- `resolution.resolved` and `resolution.steps`;
- `parameters.access`;
- `pod.containers[].logNote` and `pod.owners[].detail`;
- `deployment.podSelection` and `node.podSelection`.

Everything else (keys, codes, enums, values coming from Kubernetes, logs and raw files) is the same in both languages. The markers the collection inserts in the data are also fixed, in English: `[MASKED]`, `[MASKED: jwt]`, `[MASKED: aws key]`, `[MASKED: private key]` (masked credential), `[REDACTED]` (value redacted in the YAML), `[repeated N times]` (in the log excerpt) and, in `env[].source`, `literal, redacted` and `literal, empty`.

## Files

| File | For | Content |
|---|---|---|
| `summary.md` | people, the incident ticket | Key facts first, then pod or deployment, node, timeline, logs, gaps and notes. Times in the machine's timezone or in `--timezone`, named in the header with its UTC offset |
| `evidence.json` | AI, automation | The same data, structured, times in UTC. It is the recommended input for an AI |
| `raw/pod.yaml` | whoever needs the full spec | Pod object with `env[].value`, `command`, `args`, probes and lifecycle hooks (`exec` and `httpGet` headers) and sensitive annotations redacted or masked |
| `raw/deployment.yaml` | same | Deployment with the template redacted the same way |
| `raw/node.yaml` | node package only | Node object without `status.images` |
| `raw/logs/<container>.log` and `.previous.log` | whoever needs the full log | Up to `parameters.tailLines` lines, credentials masked. An empty log produces no file |
| `pods/<pod>/` | deployment package | One full subpackage per problematic pod or, if there is none, for one healthy pod as a reference |

## Main fields of `evidence.json`

- `kind` (`pod`, `deploy` or `node`), `language`, `target`, `collectedAt`, `context`, `clusterVersion`, `cliVersion`.
- `keyFacts[]`: a selection of what is already in the package: abnormal container termination, container in waiting, `False` condition, incomplete rollout, node under pressure, `Warning` events aggregated by object and reason, logs with error lines. Each item has `code` (table below), `category` (`container`, `pod`, `deployment`, `node`, `event`, `log`), `text` and, when they apply, `object` (`Kind/name`, e.g. `Pod/api-1`), `container`, `condition` (condition type, e.g. `Ready`), `reason` (from Kubernetes, e.g. `OOMKilled`) and `at`. In a deployment package, the container and log facts of the collected pods are lifted here too, with `object` pointing to the pod.
- `resolution`: `input` (e.g. the name from the alert), `resolved` and `steps` (the path to the collected target).
- `pod.containers[]`: `state` (`type`: `running`, `waiting`, `terminated` or `unknown`), `lastTermination` (reason, exitCode, signal, `startedAt`, `finishedAt`), `restartCount`, `requests`, `limits`, `image` and `imageId` (digest actually running), `probes[]` (type, action, initialDelay, period, timeout, thresholds), `env[]` (`name` and `source`; never the value) and `logNote` (e.g. never started, log empty).
- `pod.owners[]`: ReplicaSet (revision, images, createdAt) and Deployment. Tells whether the pod comes from a recent rollout.
- `deployment`: replicas (`desired`, `ready`, `updated`, `available`, `unavailable`), `conditions`, `replicaSets[]` by revision (`current` marks the current one) and `podSelection` (criterion for the pods in `selectedPods`).
- `node`: `conditions`, `info` (kernel, os, kubelet, runtime, architecture), `allocation[]` (sum of requests and limits against allocatable), `pods[]` and `podSelection`. In a pod package, `pods[]` holds only the same namespace, pods with restarts or not ready, and the largest by memory request; `podsOmitted` counts the rest.
- `events[]`: `object`, `type`, `reason`, `message`, `source`, `count`, `firstSeen` and `lastSeen`. In a pod package, routine node events are left out.
- `logs[]`: `file`, `lines` (total), `excerpt` (last distinct lines; repeats become `[repeated N times]`, ignoring timestamps), `errorLines` (lines with error, fatal, panic, exception, caused by or traceback before the excerpt, as `L<n>: text`) and `sameAsPrevious`.
- `gaps[]`: what could **not** be collected and why, each with `code` and `text`.
- `parameters`: collection limits (`tailLines`, `logByteLimit`, `excerptLines`, `maxPods`) and the access used (`access`).
- `notes[]`: rules for interpreting what is missing, with `code` and `text`.
- `rawFiles[]` and `subpackages[]`: relative paths of the raw files and the subpackages.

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
| `DeploymentReplicasNotReady` | fewer ready replicas than desired |
| `DeploymentConditionFalse` | deployment condition `False` (`condition`, `reason`) |
| `DeploymentCurrentRevision` | creation of the current revision (ReplicaSet and images) |
| `NodeConditionAbnormal` | node not Ready or under pressure (`condition`, `reason`) |
| `NodeUnschedulable` | node cordoned |
| `WarningEvent` | Warning events aggregated by object and reason |
| `LogErrorLines` | log with error lines before the final excerpt |

### Notes (`notes[].code`)

| Code | Meaning |
|---|---|
| `TimestampsUTC` | JSON times are in UTC |
| `EventsExpire` | events expire; a missing event proves nothing |
| `LastTerminationOnly` | only the last termination of each container is kept |
| `ValuesRedacted` | env values redacted and credentials masked |
| `ReadOnlyNoDiagnosis` | read-only collection, no diagnosis |

### Gaps (`gaps[].code`)

| Code | Meaning |
|---|---|
| `RawManifestFailed` | raw YAML of the object not produced |
| `EventsNotListed` | events of an object not listed |
| `EventsExpired` | no events left for a pod that was already removed |
| `InvalidSelector` | invalid deployment selector |
| `ReplicaSetsNotListed` | deployment ReplicaSets not listed |
| `OwnerNotRead` | ReplicaSet or Deployment owning the pod not read |
| `PodsNotListed` | pods of the deployment or the node not listed |
| `PodNotCollected` | deployment pod not collected |
| `NodeNotRead` | the pod's node not read |
| `MetricsUnavailable` | no real CPU and memory usage (metrics-server missing or no permission) |
| `LogUnavailable` | a container log unavailable |
| `PodGone` | the requested pod no longer exists; the Deployment derived from the name was collected |
| `LogsLostWithPod` | logs lost with the pod's removal |
| `ClusterVersionUnavailable` | cluster version not obtained |

## How to read what is missing

1. Events expire (1h by default in the kube-apiserver). No event does not mean the fact did not happen.
2. Kubernetes keeps only the last termination of each container. Earlier restarts show only in `restartCount`.
3. The logs of a removed pod are lost. The `LogsLostWithPod` gap records it when the target was a pod that no longer exists.
4. Real CPU and memory usage exists only with metrics-server and permission on `metrics.k8s.io`. Without them, there is the `MetricsUnavailable` gap and only requests and limits.

## What never leaves the cluster

Environment variable values; secrets and configmaps, which the client-side guard blocks (and, with `--impersonate`, the RBAC too); and recognized credentials in logs, `command`, `args`, probes and lifecycle hooks (`exec` and `httpGet` headers) and annotations: Bearer and Basic, JWT, user and password in a URL, AWS keys, private keys and `password`, `senha`, `secret`, `token`, `api_key` pairs with `=` or `:`. Masking is pattern-based: a credential in an unknown format may get through, so logs still call for care when forwarded.
