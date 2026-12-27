# triagem

[Português](README.pt-BR.md)

Evidence collection CLI for Kubernetes incidents. From the name in an alert (pod, deployment or node), it writes a package with `summary.md` for people, `evidence.json` for automation or AI, and the raw files. It is read-only. Besides the facts, fixed rules raise [hypotheses](#hypotheses), such as a container killed for memory, a failing probe or a node that lost contact, and cite the evidence they rest on: file, JSON path and value.

## Install

A single binary for Linux (including WSL), macOS and Windows: no Go, no administrator rights and no changes to the clusters.

Linux, WSL or macOS:

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/latest/download/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://github.com/pcechetto/triagem/releases/latest/download/install.ps1 | iex
```

The installer downloads the package for your system from the [latest release](https://github.com/pcechetto/triagem/releases/latest), checks its SHA256 and installs it in your user folder. Without direct internet access, download the package in the browser and run the installer that comes inside it. CI runs the installers on Linux, macOS and Windows Server (PowerShell 5.1).

To update, run the same command. To install a pinned version instead of the latest, or to verify the attestation first, see [Installer security](docs/install.md#installer-security).

Then, in a new terminal:

```sh
triagem doctor --context <cluster>      # checks access; changes nothing
```

To complete commands, contexts and flags with Tab, see [Completion](docs/install.md#completion).

Per-system details and common problems: [`docs/install.md`](docs/install.md) ([em português](docs/install.pt-BR.md)).

## Usage

Copy the name from the alert and pick the cluster with `--context`:

| The alert has | Command |
|---|---|
| namespace and pod | `triagem --context <cluster> collect shop/api-7c9f8d6b5-x2k4q` |
| only the pod | `triagem --context <cluster> collect api-7c9f8d6b5-x2k4q` |
| namespace and deployment | `triagem --context <cluster> collect shop/api` |
| only the deployment | `triagem --context <cluster> collect api` |
| node | `triagem --context <cluster> node worker-03` |

kubectl's `<type>/<name>` form also works, with the namespace in `-n`: `pod/<pod>`, `deploy/<deployment>`, `deployment.apps/<deployment>` and `node/<node>`. A StatefulSet, DaemonSet, Job or CronJob is collected through one of its pods.

Target resolution:
1. an existing pod;
2. otherwise, an existing deployment;
3. otherwise, if the name has the `<deployment>-<hash>-<suffix>` format of a pod that was already replaced, the deployment derived from it. Events of the old pod are still looked up by name; its logs are gone. A hash with only digits may be of a pod of a CronJob: the deployment is only used if the ReplicaSet `<deployment>-<hash>` exists. A Deployment with a long name gets pods with 63-character names, cut by Kubernetes without the `-<hash>-`: for those, the deployment whose name matches the part kept.

Namespace, in order:
1. the target's (`shop/api`);
2. the one from `-n/--namespace`;
3. the context's, set by kubens or by `kubectl config set-context --current --namespace <ns>`. If the target is not there, it goes on to step 4 and the summary records it. A Deployment derived from the name of a replaced pod also comes from step 4;
4. a search across all namespaces. If the name exists in more than one, the CLI lists the candidates and asks for `-n`.

Without `--context`, the current-context is used.

Other commands:

```
triagem pod [<namespace>/]<pod> [-n <namespace>]
triagem deploy [<namespace>/]<deployment> [-n <namespace>]
triagem node [node/]<node>
triagem doctor
triagem serve      # webhook mode, see below
triagem version
```

The target may be pasted as it came: with quotes or punctuation around it, as `<namespace>:<name>`, as `<type>/<name>` or as the kubelet writes it, `<pod>_<namespace>(<uid>)`. If it is not there, the error says what the cluster has with that name, and the command to collect it. The terminal shows what was collected and the context: check both.

While it collects, the terminal shows the progress and, at the end, what was observed and the hypotheses; without a hypothesis, the key facts. The evidence, the next steps and the rest are in `summary.md`. All of this goes to stderr: stdout has only the line with the path of the package.

`pod` and `deploy` look only for that kind, like `collect --type pod|deploy`; `pod` still falls back to the derived deployment when the pod was replaced.

Global flags: `--context`, `--kubeconfig`, `--output-dir` (default `./triagem-out`), `--tail 500`, `--max-pods 5`, `--timezone` (default: the machine's), `--timeout 60s`, `--impersonate`, `--lang`. Ctrl-C keeps what was collected in a partial package and exits with an error. It also works as a kubectl plugin: `kubectl triagem collect ...`.

## Inside Rancher

For those who do not use a terminal, the Rancher extension adds "Collect evidence" to the menu of pods, Deployments and nodes, and a page to each cluster. It uses the Rancher session of the person, installs nothing in the clusters and downloads the same package. An admin installs it once in Rancher, 2.10 or later: [`docs/rancher-extension.md`](https://github.com/pcechetto/triagem/blob/main/docs/rancher-extension.md).

## Webhook mode

`triagem serve` receives alerts from Alertmanager, or a generic JSON from other tools, and collects right away, before the events expire and the previous logs are gone. The packages stay on the server, where you list and download them. It always uses `--impersonate` and two tokens: the one in the monitoring tool cannot read packages. How to run and configure it: [`docs/webhook.md`](docs/webhook.md). It installs with a Helm chart.

## The package

`./triagem-out/<UTC>_<kind>_<namespace>_<name>/` (node: `<UTC>_node_<name>/`), with 0700/0600 permissions. Two collections of the same target in the same second become `<name>-2`, `<name>-3`:

- `summary.md`: what was observed first, with the values, also when nothing is wrong; then the hypotheses, when a rule applies, the pod or deployment, the node, a timeline of events and terminations, log excerpts, collection gaps and notes. Times are in the machine's timezone, or in `--timezone` (an IANA name, such as `America/Sao_Paulo`), with the zone and the UTC offset in the header.
- `evidence.json`: the same data, structured and in UTC, for automation or AI. Facts, hypotheses, notes and gaps carry a stable `code`, which is what automation should match on, besides the readable `text`. Each hypothesis lists its evidence (file, JSON pointer or log line, and value) and read-only next steps.
- `raw/`: `pod.yaml` or `deployment.yaml` (redacted) or `node.yaml`, and the logs of each container (current and `previous`): the last `--tail` lines, with credentials masked.
- `pods/<pod>/`: in a deployment package, one subpackage per problematic pod (not ready, with restarts, Pending, stuck in its removal or ended), up to `--max-pods`, with the most severe of each state first, then of each revision and node; if none has a problem now, also the newest healthy pod as a reference. A pod in its normal removal, as in a scale-down, only takes a slot that is left. `summary.md` counts all the pods by state, revision and node.

Field and code reference, and how to read what is missing: [`docs/evidence.md`](docs/evidence.md). Format changes: [`CHANGELOG.md`](CHANGELOG.md). Real packages from the lab, with synthetic data, in both languages: [`examples/en/`](examples/en/) and [`examples/pt-BR/`](examples/pt-BR/).

## Hypotheses

Fixed rules read the package, never the cluster, and no AI is involved. A hypothesis is a likely cause to check first, not a confirmed root cause:

| Code | Meaning |
|---|---|
| `PodCreationFailing` | Kubernetes refuses to create pods of the Deployment: a full ResourceQuota, the PodSecurity level of the namespace or a ServiceAccount that does not exist, for example |
| `PodUnschedulable` | the scheduler finds no node for the pod |
| `ImagePullFailing` | the image of a container cannot be pulled |
| `MemoryLimitExceeded` | a container was killed for memory (OOMKilled) |
| `LivenessProbeFailing` | the kubelet restarts a container because its liveness probe fails |
| `StartupProbeFailing` | the kubelet restarts a container because its startup probe fails before the app is up |
| `ReadinessProbeFailing` | a container is not ready because its readiness probe fails |
| `ContainerCrashing` | a container exits with an error and is restarted in a loop |
| `ContainerNotStarting` | the container runtime cannot start a container: its program is not there or cannot be executed, or a mount is invalid, for example |
| `ContainerCompletesInLoop` | a container ends with code 0 and is restarted in a loop, as `restartPolicy` is `Always` |
| `ContainerExitedWithError` | a container ended with an error and was not restarted, so its pod ended as `Failed`, as in a Job that fails |
| `VolumeClaimNotBound` | a PersistentVolumeClaim of the pod has no volume, so the pod waits |
| `PodEvicted` | the kubelet evicted or rejected the pod |
| `NodeNotReady` | a node lost contact with the control plane, or its kubelet reports that it is not ready |
| `NodeUnderPressure` | a node reports memory, disk or PID pressure |
| `ConfigMapOrSecretMissing` | a container or a volume references a ConfigMap, Secret or key that was not found, so the pod does not start |
| `VolumeNotMounting` | a volume of the pod cannot be attached to its node or mounted there, so the pod does not start |
| `PodSandboxFailing` | the node cannot create the sandbox of the pod, which holds its network (the network plugin failed, for example), so no container starts |
| `InitContainerNotFinishing` | an init container has been running for a while without finishing, and the pod's containers wait for it |
| `SidecarNotStarted` | the pod's containers wait for a native sidecar that does not pass its startup probe |
| `ReadinessGateNotMet` | the containers are ready, but the pod waits for a condition of its `readinessGates`, which another controller sets |
| `RemovalHeldByFinalizer` | the pod is being deleted and has nothing left to stop, but its finalizers, which it names, keep it in `Terminating` |

The criterion of each rule and what it cites: [`docs/evidence.md`](docs/evidence.md).

## Language

Messages, help, `summary.md` and the text fields of `evidence.json` are in English by default, or in Brazilian Portuguese. The choice follows this order: `--lang pt-BR`, the `TRIAGEM_LANG=pt-BR` variable, the system locale (`LC_ALL`, `LC_MESSAGES` or `LANG` starting with `pt`; on Windows, the UI language) and, finally, English. The JSON contract (keys and codes) does not change with the language. The fixed headings of the help (`Usage`, `Flags`) and the command syntax errors are always in English.

## Security

- **Read-only on the client** (`internal/kube/readonly.go`): every request to the kube-apiserver goes through a guard before leaving the machine. It allows only GET and HEAD (plus the SelfSubjectAccessReview POST used by `doctor`, which writes nothing) and blocks secrets, configmaps, exec, attach, portforward and proxy, even if the credential allows them.
- **Credential:** by default, the analyst's own. The cluster audit log records who collected. The `parameters.access` field of the package records the mode used.
- **Redaction:** in `pod.yaml` and `deployment.yaml`, `env` values become `[REDACTED]` and the `last-applied-configuration` annotation is removed. `node.yaml` gets the same treatment for its annotations. Recognized credentials are masked in logs, in the messages of events and statuses (including the termination message of a container), `command`, `args`, probes and lifecycle hooks (`exec`, `httpGet` path and headers): Bearer, Basic and the other `Authorization` schemes, JWT, cookies, password or token in a URL, `jdbc:oracle:thin:user/<password>@host`, `<password>...</password>`, `password=`, `AccountKey=`, `DB_PASS=`, `DBPASS=`, `--password <value>`, `passphrase=`, `JSESSIONID=` and `session_id=`, `curl -u user:<password>`, `mysql -p<password>`, `redis-cli -a <password>`, `ldapsearch -w <password>`, `sshpass -p <password>`, the tokens of GitHub, GitLab, Slack, Google, npm, Hugging Face and Stripe, Slack webhooks, the signature of an Azure SAS (`sig=`), AWS and private keys. Headers such as `Authorization` and `Cookie`, and annotations with credential names (`token`, `secret`, `password`...), are redacted whole. Masking is pattern-based: unknown formats get through, for example a password as a bare argument (`myapp login <password>`). Only credentials are masked: personal data that the application writes in its log, such as an e-mail address, a CPF or a card number, stays as it is.
- **Package on disk:** 0700 directories and 0600 files. On WSL, write to the Linux home: under `/mnt/c/...` those permissions do not apply and the folder may sync to OneDrive (the CLI warns about it).
- **Installation:** no administrator rights, current user only. What changes on the machine and how to verify the attestation before installing: [Installer security](docs/install.md#installer-security).
- **Optional, `--impersonate`:** the CLI impersonates `triagem` (group `triagem:read`), and the cluster RBAC also limits the collection to get, list and watch, with no secrets or configmaps (`deploy/rbac-read.yaml` and `deploy/rbac-impersonate.yaml`). The webhook mode, which has no person behind each run, always requires it. `deploy/rbac-metrics.yaml` grants metrics access and is optional too.

Found a vulnerability? See [`SECURITY.md`](SECURITY.md).

## Development

Local lab with kind on Colima, failure scenarios, e2e tests, golden files and how to cut a release: [`docs/development.md`](https://github.com/pcechetto/triagem/blob/main/docs/development.md). Unit tests need only Go: `make test`.

## Roadmap

1. Collection (done): the evidence package described above.
2. Diagnosis rules that cite the evidence (done): the [hypotheses](#hypotheses) above, each with a lab scenario.
3. Webhook mode (done): server, container image and Helm chart, tested in kind with Alertmanager. Next: EKS, and real tests with Zabbix and Datadog.

License: [Apache-2.0](LICENSE).
