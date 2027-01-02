# Changelog

Changes to the evidence package format (`evidence.json`, file names) and other user-visible changes. The package format is a contract: it only breaks with a new `schemaVersion`.

## v0.18.1 (2027-01-01)

### Changed

- In the page of the Rancher extension, the same hypothesis about many pods of a Deployment comes once, with the names of the pods, as in `summary.md` since v0.17.0. Before, 5 replicas with the same crash were 5 equal cards.

### Fixed

- The page of the Rancher extension did not show what could not be read of the pods of a Deployment: for a member of one project, it did not say that the node and the metrics were missing. It was only in `summary.md` and in `podGaps[]` of `evidence.json`. The page now has the same list as `summary.md`. The package format does not change.

## v0.18.0 (2026-12-26)

### Added

- `evidence.json` now has, in codes and fields, what only the texts told. `schemaVersion` stays 3, and the collection makes no other request:
  - `podGaps[]`, in the package of a Deployment: what could not be collected of its pods, with their names. Before, `gaps` could be empty while the log of a pod was missing, and whoever read only that file did not know.
  - the key fact `LivenessProbeNotRun`: a liveness probe that cannot start, which the kubelet ignores. It was only in `summary.md`, in the terminal and in the page of the Rancher extension.
  - `pod.containers[].logNoteCodes[]`: why a container has no log.
  - `pod.owners[].desired`, `ready` and `updated`: the replicas of the ReplicaSet and of the Deployment of the pod.

### Changed

- The same key fact about many pods of a Deployment comes once in `summary.md` and in the terminal, with the names of the pods and the range of the times, restarts and occurrences: `5 to 6x`. Before, 5 replicas in the same crash loop took 15 lines. `evidence.json` does not change: it has one for each pod.

### Fixed

- More credentials are masked in logs, messages, `command` and `args`: the password of `redis-cli -a`, `ldapsearch -w` (and the other `ldap*` commands) and `sshpass -p`, `encryption_key=`, `pwd <value>` in a sentence, the tokens of npm, Hugging Face and Stripe, the path of a Slack webhook and the signature of an Azure SAS. The marker is `[MASKED]`, and the package format does not change.

## v0.17.0 (2026-12-26)

### Added

- The package of a Deployment counts all its pods, and not only the collected ones, by state, revision and node: 9 of 28 replicas not ready, all on the same node, now shows without opening each pod. It is a table in `summary.md`, one line for each state in the terminal and at the start of `summary.md`, and the new `deployment.podGroups` in `evidence.json`. `schemaVersion` stays 3, and the collection makes no other request.

### Changed

- The same hypothesis about many pods of a Deployment comes once in `summary.md` and in the terminal, with the names of the pods. Before, 5 replicas with the same crash repeated it 5 times. `evidence.json` does not change: it has one for each pod.
- When the problematic pods of a Deployment do not fit in `--max-pods`, the choice also tells apart the pods not ready with and without restarts, and then the revisions and the nodes. Before, all the pods not ready were one state, and a pod in a crash loop that was running at that moment could take the place of the ones that never get ready.
- The healthy pod collected as a reference of a Deployment is now the newest, which in a rollout is usually of the new revision. Before, it was the first by name, and the end of the name is random.

### Fixed

- The pods that a scale-down removes were counted as problematic, and took the slots of `--max-pods`: a healthy app that went from 28 to 10 replicas had 18 of them. They are now apart in `deployment.podSelection`, and only go into the package when there is a slot left. The ones still there more than 5 minutes after their grace period are a problem, as before.

## v0.16.0 (2026-12-26)

### Added

- The terminal shows the result of a collection: what was observed and the hypotheses or, when no rule matched, the key facts. Before, it only had the path of the package. It goes to stderr, without colors or control characters that came in a log; stdout still has only the line with the path.
- The terminal shows the progress: the target, the context and the `--timeout` when the collection starts, and each pod of a Deployment.
- Tab completes the contexts of the kubeconfig in `--context`, and the values of `--type` and `--lang`. It never calls the cluster. How to turn it on in each shell: [Completion](docs/install.md#completion).
- The error for a `--kubeconfig` file that does not exist says what to do.

### Fixed

- Tab offered the files of the folder as the target of a collection.

## v0.15.1 (2026-12-25)

### Added

- More credentials are masked: the tokens of GitHub, GitLab, Slack and Google wherever they are, the password of `curl -u <user>:<password>` and `mysql -p<password>`, `passphrase=`, and the session ids of `JSESSIONID=`, `session_id=` and the like. New markers: `[MASKED: github token]`, `[MASKED: gitlab token]`, `[MASKED: slack token]` and `[MASKED: google key]`.

### Fixed

- The package of a Deployment did not say what was missing in its pods: with their logs refused, `summary.md` had "None." in the collection gaps and the terminal said nothing. Both now have the gaps of the pods, with their names. `evidence.json` does not change: the gaps of a pod are in its own `pods/<pod>/evidence.json`.

## v0.15.0 (2026-12-25)

### Added

- Hypothesis `SidecarNotStarted`: the containers of the pod wait for a native sidecar that does not pass its startup probe. Before the first restart, nothing said it. The text gives how much is left of the time that the probe allows.
- Hypothesis `ReadinessGateNotMet`: the containers are ready, and the pod is not, because of a condition of its `readinessGates` that another controller has to set.
- `LivenessProbeFailing` is raised as soon as the kubelet starts to stop the container, and not only after the restart, which a long `terminationGracePeriodSeconds` delays.
- The facts in `summary.md` say when the liveness probe of a container does not run, such as one that calls a program that the image does not have. The kubelet ignores that, and the pod looks healthy.
- `ImagePullFailing` tells when the registry limited the pulls (`toomanyrequests`) and when it does not have the repository (`name unknown`).
- `ContainerCrashing` and `ContainerExitedWithError` name the signal of exit codes 139 (SIGSEGV) and 134 (SIGABRT).
- Hypothesis `RemovalHeldByFinalizer`: a pod that is being deleted has no container left to stop, and stays in `Terminating` because of its finalizers, which the text names. New optional field `pod.finalizers` in `evidence.json`; `schemaVersion` stays 3.
- The events of the StatefulSet, DaemonSet or Job that owns a pod are collected with it, such as a `FailedCreate` because of a quota or a `BackoffLimitExceeded`. They need only the permission to list events, which triagem already has: the owner itself is not read.

### Fixed

- With only the name of a pod and a namespace in the context, a Deployment there with the name derived from the pod was collected, and the package said that the pod no longer existed, even with the pod alive in another namespace. The pod is now looked for in all namespaces first. If it is gone and more than one namespace has that Deployment, the CLI lists them and asks for the namespace, as it did without one in the context. Without permission to search, the package says that it could not check.
- A number without quotes in `image.tag` of a values file became another tag: `20261224` was `2.0261224e+07`, and `1.10` was `1.1`, which may be another image. The chart now refuses a number and says to put it in quotes. In the command line, use `--set-string` instead of `--set`.
- A pod with the namespace in the target that was alive in another namespace became the Deployment of the same name in the wrong one. It is now an error, with the pod that was found and the command to collect it.
- For a pod that is not in the cluster, the package said that it no longer existed and that its logs were lost, also when it was the pod of another cluster, with a Deployment of the same name. It now looks for the ReplicaSet in the name of the pod: without it, the text says to check the context. With the Deployment in more than one namespace, that ReplicaSet also tells which one to collect.
- The terminal shows what was collected and the context, and says when the pod of the target was not found. This was only in the package.
- A target that is not found as a pod but is a Deployment, or the opposite, was only "not found". The error now names it, with the command. The commands in the errors repeat `--context` and `--kubeconfig`.
- A target pasted with quotes, punctuation or upper case letters, as `<namespace>:<name>`, as `<namespace>/<type>/<name>` or as the kubelet writes it was not found. A command that is missing, a target in two words and a context that does not exist now get an answer that says what to write.
- Pods being deleted took the place of the ones with a problem in the package of a Deployment, and nothing said that they were being deleted. They now come last, unless their removal is stuck, and `summary.md` shows `Terminating`. New optional field `deleting` in `evidence.json`; `schemaVersion` stays 3.
- With many pods in one state, such as `Pending` or `Evicted`, `--max-pods` left out the ones that crash. The most severe pod of each state now comes first. When no pod has a problem now, a healthy one goes along as reference.
- A container in a loop raised no hypothesis when the collection caught it running, between two crashes. `ContainerCrashing` and `ContainerCompletesInLoop` now see it, and say that it is running.
- `ContainerCrashing` and `ContainerExitedWithError` said that the command of the container was not found (127) or not executable (126). It is a command that the container ran, and the text now cites the last line of the log, which names it.
- `ImagePullFailing` said that the registry did not have an image that was only not built for the architecture of the node.
- `ReadinessProbeFailing` was raised for a pod being deleted.
- The hypotheses about a probe had empty parentheses when its command fails without a message, such as `test -f`. They now say that it wrote nothing.
- The error of a node that is not found names the nodes with that name in part, such as without the domain, or with that address. The one of `<namespace>/statefulset/<name>`, and of the other types that are not collected, says to pass one of the pods.
- `triagem doctor` said that a target without a namespace is searched in all of them without checking the permission to list Deployments, which the search also needs. It also checks the one to list ReplicaSets.
- The hypotheses and the counts of the log missed many errors, such as `KeyError`, `CRITICAL`, `[emerg]`, `permission denied` or a colored `ERROR`, and took for an error lines such as `0 errors`, `"error":null` or an `info` line about an error page. The level of a line in JSON, logfmt or klog now decides, and the patterns are in `docs/evidence.md`. The exception that ends a Python traceback is quoted, and not what `npm`, `make`, SQLAlchemy, Node, gunicorn, haproxy, Go or .NET say after the cause. For redis, pydantic and Spring Boot, the text also has the lines that tell it. A line that declares `INFO`, `DEBUG` or `TRACE` is quoted only when there is no other, and still counts.
- `ContainerCrashing` said that the log had no line of error when it had no log, and did not show the last line of the log when no pattern matched it. It now does both.
- `ContainerCrashing` said that a container exits on its own when a restart of the node had lost its status (`Unknown`, code 255).
- A container that ended a few times while it started, and has been `Ready` for a while since, was still "restarted in a loop" for an hour. The text now says that it may be over, also for a liveness or startup probe, when it has been `Ready` for more than 5 min and for more than twice what its last run took.
- With codes 126 and 127, the text cited the last line of the log as if it were of the shell. It now looks for the line that names the command, tells a missing library apart, and without that line only says what the code usually means.
- `ImagePullFailing` said that the node could not reach a registry whose TLS certificate it refused, or that answers in HTTP, and that an image could not be pulled with `imagePullPolicy: Never`, which forbids pulling it. It also tells when the kubelet could not read the pull Secret, when a proxy asks for authentication, and when the server of tokens answers 404. For Docker Hub, the command to check the certificate had a host that is not the one of the registry.
- `PodUnschedulable` said that a taint that the scheduler does not name was the one of the control plane, that a claim in use by another pod (`ReadWriteOncePod`) was not bound, and that the anti-affinity of other pods was the one of the pod. It also said so of the taint of any role, such as `infra`. It did not explain `topologySpreadConstraints`, nor a node at its limit of volumes, a volume that does not exist and a node without space for one.
- `ConfigMapOrSecretMissing` was raised after the ConfigMap or Secret had been created and mounted, and showed only one of the volumes that failed. It now has all of them, and says how long ago the last failure of the older ones was.
- `MemoryLimitExceeded` blamed the limit of the container when the node had run out of memory at the same time (`SystemOOM`), and the node when the limit was the one of the pod. `ContainerCrashing` did the same for a container killed with code 137. With more than one possible limit, the text now has all of them. New optional field `pod.limits` in `evidence.json`; `schemaVersion` stays 3.
- `ReadinessProbeFailing` was raised from a check of the run before. When the command of a readiness or startup probe does not exist in the container, the text now says so, and the startup one, which never restarts the container, raises `StartupProbeFailing`. The text also says so when it is the shell of the probe that does not find the program (`sh: curl: not found`), which counts as a failed check.
- `PodEvicted` said to compare inodes and process IDs with the requests, which nobody makes.
- A program of another architecture (`exec format error`) is now explained.
- `VolumeClaimNotBound` said that a pod that was running with a `Lost` claim was waiting for it, and named a PersistentVolume without a name.
- A node condition that is good when `True`, such as the `NetworkingReady` of EKS, was a key fact as if it were bad.
- `summary.md` shows the message of a container in waiting in the key facts, shows `<nil>`, `<none>` and other text in angle brackets when it is rendered, and cuts in the middle a line of log with more than 2000 characters, which the raw file keeps whole.
- The note of a container with a `postStart` hook that is still running said that it had never started.

## v0.14.0 (2026-12-24)

### Added

- Gap `EphemeralContainerOmitted`: the pod has containers added with `kubectl debug`. Their logs are not collected and their state is only in `raw/pod.yaml`, which nothing told. `schemaVersion` stays 3.
- `logs[].errorLineCount` in `evidence.json`: the number of error lines in the whole collected log. `errorLines` leaves out those in the excerpt, so an error at the end of the log was not counted anywhere. `schemaVersion` stays 3.

### Changed

- `summary.md` and the page of the Rancher extension start with what was observed, in every collection: state, restarts, last termination, conditions, Warning events and error lines of each log, with the values. What could not be read is said so. It replaces "No abnormal termination, bad condition or Warning event recorded" and, in the page, "No known problem was recognized".
- The hypotheses come below the facts, and their section only appears when a rule applies.
- The ClusterRoles and ClusterRoleBindings of the chart have a `:` between the namespace and the release: `triagem-triagem-webhook-read` is now `triagem:triagem-webhook-read`. The release `prod` in the namespace `triagem` and the release `triagem` in `triagem-prod` had the same names, and the second one could not be installed. `helm upgrade` creates the new ones and deletes the old ones. If something of yours refers to the old names, change it.
- The packages of the release bring `examples/`, which the README links to.
- The collection of a Deployment reads what its pods share only once: the Deployment, its ReplicaSets, a node with its pods, events and metrics, and the volume claims. With 5 pods on one node it makes about half of the requests, which is faster on a slow network. The packages of these pods now show each of these objects as it was when it was first read; a node is read again if its kubelet does not answer.

### Fixed

- The mask let through a password in an XML element (`<password>...</password>`), in the address of Oracle (`jdbc:oracle:thin:user/<password>@host`), in the `AccountKey=` of Azure and in a sentence (`with password <value>`). In a sentence, only a value with at least 8 characters, letters and digits is masked: the other ones may be a word of the error.
- `env[].source` said `literal, empty` for a variable that comes from a file of a volume. It is now `fileKeyRef <volume>/<path>/<key>`, and `unknown` for a kind of source that the CLI does not know.
- An event written without times, as some controllers do, became a key fact of the year 1 and was not in the timeline. It now has the time at which it was created.
- `node.pods[]` in a pod package left out the `Pending` pods of other namespaces, while `podSelection` says that it has the pods that are not ready.
- `lastReason` in `node.pods[]` and `deployment.selectedPods[]` was `PodInitializing` for a pod whose init container cannot start. It is now the reason of the init container, such as `ImagePullBackOff`.
- On a node whose timezone is not UTC, `summary.md` said that the log lines were in UTC, and the hypotheses did not separate the timestamp from the line: they quoted it, and missed the causes that they recognize by the text of a line.
- A pod removed while the collection was starting ended in an error. The package is now of its Deployment, as for a pod that was already gone.
- A pod of a CronJob that no longer exists could be taken for one of a Deployment with the same name: the minute in its name may look like the hash of a ReplicaSet. The CLI now looks for that ReplicaSet and, without it, says that the target was not found. In `triagem serve`, the alert of one no longer puts the other in the cooldown.
- `/readyz` of `triagem serve` answered 200 when the package folder did not accept writes, and the packages were lost. It is now 503, and Alertmanager sends the alerts again. A full volume does not count.
- Ctrl-C during a collection wrote a partial package and exited with code 0, as if it were complete. The package stays, and the CLI now says that it is partial and exits with an error.
- The package of a target with a very long name was collected and not written, as the name of its directory did not fit in the file system. The middle of the target is now left out of that name.
- The Rancher extension only said that something unexpected happened for a target without a name, such as `lab/`, and for a pod name cut by Kubernetes that may be of more than one Deployment. It now says what to write.
- The chart did not install with a release, a namespace or a name in the values (`existingSecret`, `serviceAccount.name`, `persistence.existingClaim`, `persistence.storageClass`) made only of digits: Kubernetes received a number where it expects a text.
- A number in `clusterName` became `%!s(int64=123)` in the packages. The chart now refuses a number there and in the names above, and says to put it in quotes: the values file may already have changed it, as `0123` loses the zero.
- A null value in `serve`, or one missing after `helm upgrade --reuse-values`, became an empty flag or a zero, and the server did not start. The default of the program now applies. Zero is still a value.
- In the packages of the release, the READMEs and the changelog had links to files that are not there.
- The page of the Rancher extension froze while it collected long logs, and with the longest ones the collection reached the limit of one minute and left pods out. The mask of credentials now runs each of its patterns only on the lines that have a word that the pattern needs, and its output is the same. Ten logs of 1 MiB take about 2 s, instead of 16 s; logs with a credential in every line are still slow. The CLI and `triagem serve` are faster too.

## v0.13.1 (2026-12-24)

### Added

- `deployment.podsActive` in `evidence.json`: the pods of the Deployment that did not end and are not being deleted. `schemaVersion` stays 3.

### Fixed

- The mask took the first word of an error for a credential when the name before it looked like one: `mkdir /etc/passwd: not a directory` became `mkdir /etc/passwd: [MASKED] a directory`. The known errors of the system now stay.
- A target without a namespace, with a Rancher token that expired or a user that is not a member of the cluster: the error now says so, with the next step. It used to ask for the namespace, which did not help.
- `PodCreationFailing` was not raised when the Deployment had more old pods, such as evicted ones, than the package takes (`--max-pods`).
- `PodCreationFailing` was raised for a paused Deployment with all of its pods, some not ready, when the ReplicaSets could not be listed: a paused Deployment keeps an old condition. The pods are now compared with its replicas.
- A container whose `postStart` hook fails had no hypothesis before its first restart, nor between two runs, while Kubernetes reports `PostStartHookError`. Both are now `ContainerCrashing`. In a loop, the hook was also left out while the kubelet stopped the next run, which takes up to the grace period in each turn, and the text blamed the memory of the node.
- `ContainerCrashing` and `ContainerExitedWithError` now give the cause when the interpreter of a script (`#!`) or the library loader of a binary is not in the image. They only gave the exit code.
- `ContainerNotStarting` was not raised on nodes with CRI-O, which reports `CreateContainerError`, and with crun it only quoted the message. It now gives the cause with runc and crun, under containerd and CRI-O.
- `triagem serve` did not read the events of the kubelet about a static pod on a node that lost contact, and could leave out a pod that had another problem.
- `restarts` in `node.pods[]` and `deployment.selectedPods[]` no longer counts the restarts of an init container that finished with code 0. A healthy pod was listed as one with restarts.

## v0.13.0 (2026-12-24)

### Added

- Gaps `LogStartOmitted` and `LogEndMissing`: which part of a log over `parameters.logByteLimit` is not in the package. `schemaVersion` stays 3.
- Three hypotheses, for cases that had none or only a general one. `schemaVersion` stays 3:
  - `PodCreationFailing`: Kubernetes refuses to create pods of a Deployment. The text tells a ResourceQuota with no room, a ResourceQuota that requires requests or limits, the PodSecurity level of the namespace and a ServiceAccount that does not exist apart, and quotes any other message. It also appears when only part of the replicas exists, and not for the events of a problem that ended, nor when all the pods exist. The text tells how long ago the last refusal was. It is the first hypothesis about the Deployment itself (`object` is `Deployment/<name>`);
  - `ContainerNotStarting`: the container runtime cannot start a container (`StartError`, code 128). With `CrashLoopBackOff` this was `ContainerCrashing`: whoever filters by that code has to add the new one. The text tells a program that is not in the container, a name with no executable file in the `PATH`, a file that cannot be executed and a mount of a file over a directory (or the opposite) apart, and quotes any other message;
  - `ContainerExitedWithError`: a container ended with an error and was not restarted, as in a Job that fails, with the exit code and the last error line of its log. For codes 137 and 143 it gives the possible causes, those with an event first. A pod that Kubernetes ended (`Evicted`, `DeadlineExceeded`) or that is being deleted does not raise it.

### Changed

- `install.sh` refuses an argument it does not know. Any argument other than `--uninstall` used to install, `--help` and a typo in `--uninstall` included. `--help` now shows the options and changes nothing.

### Fixed

- A log whose last `--tail` lines take more than 5 MiB came without its end, which is where the error usually is, and nothing said so. Now triagem asks again for fewer lines until the end fits, and a gap says that the start was left out, or why the end could not be read.
- A Deployment whose ReplicaSets could not be listed was reported with no pods. The pods are now recognized by the name of their ReplicaSet, and the gap says so. When that is not possible, the package says that the pods are not known.
- The restarts of a native sidecar now count in the choice of the pods of a Deployment: a pod whose only problem was its sidecar was left out as healthy.
- Pods that ended, such as old evicted ones, no longer take the place of a pod that fails now in the package of a Deployment. They come last among the problematic ones.
- The package of a static pod (`etcd`, `kube-apiserver`) had none of the events of its kubelet, which writes them with another UID. The probe hypotheses depend on them.
- `ContainerCrashing` now says when the kubelet stopped the container because its `postStart` hook failed, and cites the event. It used to blame the memory of the node, or a process of the container. This includes a container that ends with code 0, which was `ContainerCompletesInLoop`. When the event does not tell whether the hook ended the last run, both hypotheses give it as one more possible cause.
- The next steps of `MemoryLimitExceeded` now fit a container that was not restarted, as the one of a Job: `kubectl logs` without `--previous`, which failed, and no `kubectl top`, which has nothing to show.
- `ImagePullFailing` now says that the name of the image may be wrong, besides the credentials, when the pull fails with `repository does not exist or may require authorization`: the message is the same for both. With `no basic auth credentials` in it, as with ECR, the cause is still the credentials.
- In Portuguese, the text of `VolumeNotMounting` said "espera pelo o volume". Now it is "aguarda o volume".
- `install.sh` with bash on macOS: it created `~/.bash_profile` even with a `~/.bash_login` or a `~/.profile`, which bash then stopped reading, with the PATH and the variables in it. The PATH line now goes to the one that bash reads. If a previous version did this to you, an update shows the command that joins the two files.
- `install.sh` with zsh: the PATH line goes to the `.zshrc` of `ZDOTDIR`, when there is one. It used to go to `~/.zshrc`, which zsh does not read in that case.
- `install.sh` with a startup file that cannot be written, as those generated by Nix: it ended with a raw error after installing. It now says that triagem is installed and shows the line to add.
- `install.sh` tests the new binary before it replaces the installed one. The package of another system used to replace a version that worked.
- `curl ... | sh` with a download that was cut could install half of it, or nothing, and end with 0. Now nothing runs, and it ends with an error.
- `curl ... | sh` in a folder with a file called `sh` and another called `triagem` installed that `triagem`, without checking the SHA256.
- Page of the Rancher extension, with only the name of the target: when the Rancher session has ended, or the user is not a member of the cluster, the page now says so. It used to ask for the namespace.
- Page of the Rancher extension: the name of a node that the user cannot read, or that the cluster did not answer about, is no longer "not found". The page tells which of the two it was.
- Page of the Rancher extension: a node that no longer exists is now "not found". It was "Something unexpected happened".
- Page of the Rancher extension: **Collect evidence** again, without a change in the field, repeats the same collection. After the menu of a node or of a Deployment, it forgot the type and could collect a pod with the same name.
- Page of the Rancher extension: the Back button to the page without a target now empties it. The old result stayed on the screen.

## v0.12.0 (2026-12-24)

### Added

- `events[].container`: the container of the pod that the event is about, when Kubernetes tells it. `schemaVersion` stays 3.

### Changed

- `LivenessProbeFailing` and `ReadinessProbeFailing` are now one for each container, as `StartupProbeFailing` already was. With two containers, they came together, with an empty `container`.

### Fixed

- In a pod with more than one container, a failed check of one no longer counts for the others: a container that ends on its own was blamed on the probe of its neighbor.
- `LivenessProbeFailing` and `StartupProbeFailing` now compare the time of the events with the run that ended, and no longer blame the probe when:
  - the last failed check was long before the end, as one while the app started and an end 20 minutes later. It is `ContainerCrashing` with code 137 or 143 and, with code 0, `ContainerCompletesInLoop`, which used to raise nothing after a run that long;
  - the container was restarted long ago and a check fails now, or the kubelet lost the container (`ContainerStatusUnknown`);
  - the kubelet sent no `Killing` event, in a recent run and with too few events for one to be missing: a check that fails at each start of the app no longer explains why the app ended minutes later;
  - the kubelet killed the container for the liveness probe, and the startup probe had only failed before it succeeded;
  - the check `errored`, as when its command is not in the image: the kubelet ignores the result;
  - the pod was evicted or ended.
- A container that the kubelet killed for a probe in a run before, and that now ends with an error of its own, gets both hypotheses. The error line of the log was hidden.
- The probe hypotheses were missing when Kubernetes combined the events of the failed checks into one (`(combined from similar events)`), as when each message has another port.
- A probe with a very high `failureThreshold` made the times negative, in the rules and in the text.
- More credentials are now masked. These reached the package: `Authorization` with the schemes `Token`, `ApiKey`, `Splunk`, `GenieKey`, `Negotiate` and `NTLM`; the pairs of `Cookie` and `Set-Cookie`; a token as the user of a URL (`https://<token>@host`); a list of values (`"password":["..."]`); and names that end in `pass` or `pwd` without a separator (`DBPASS=`, `SSHPASS=`). `BYPASS=`, `COMPASS=` and `git@host` stay. Packages collected before this version may have them: check before you forward one.
- The guard that blocks requests for secrets and configmaps read the wrong part of the path when the address of the cluster has `/api/v1/` in it, as behind a gateway (`https://<host>/api/v1/clusters/<id>`), and would have let one through. triagem never asks for them: the guard is the second barrier. Rancher addresses (`/k8s/clusters/<id>`) were not affected.
- `ImagePullFailing` no longer takes a word in the name of the image, in an address or in a digest for the cause. An image such as `auth-denied`, a tag such as `1.403` or a digest with `403` in it was enough to blame the credentials, and `haproxy-tls:1.2` to blame the network. It also reads the event into which Kubernetes combines many similar pull errors.
- `PodSandboxFailing`: when the program of the network plugin is not on the node, the page of the Rancher extension did not show the command of the step (`ls -l /opt/cni/bin`) in the part for the terminal.
- `ImagePullFailing` finds the cause when the name of the image ends as a credential does (`db-pass:1.2`, `sshpass:1.10`): the mask hides the tag in the message of the event, and the event was left out.

## v0.11.1 (2026-12-23)

### Changed

- `triagem collect <node>`: when the name is not found as a pod or a Deployment, the error now shows the command that collects a node, `triagem node <node>`. It used to say only that triagem collects nodes.
- The sum of the limits of a node (`node.allocation[]`) no longer counts the CPU or memory limits of a pod when one of its containers has none for that resource: such a pod has no real limit. The sum of a node can be lower than in v0.11.0. It is the rule of `kubectl describe node` in Kubernetes 1.38, and came with its libraries. Requests and hypotheses do not change.

### Fixed

- The hint for an expired AWS session (`aws sso login`) never appeared: it depended on a text that only the AWS CLI writes, on the terminal, and that is not in the error. Now it appears when the AWS CLI fails, there is one for the other login commands of a kubeconfig, and one for a kubeconfig with the full path of a command that is not there, Windows included.
- `StartupProbeFailing` and `LivenessProbeFailing` no longer blame the probe for a container that exits on its own. One failed check while the app started was enough, and it hid `ContainerCrashing`, with the error line of the log. Now the kubelet must say that it killed the container, or the last run must have ended like a kill: exit code 0, 137 or 143, at a time when the probe can kill. An app that fails one check while it starts, runs for 20 minutes and then crashes with another code is now `ContainerCrashing`. Both hypotheses appear when the kubelet killed the container before but the last run was too short for that, and when the last run ended with another code just as a check failed, without an event that tells which it was. Found with a Rancher pod that ended after 4 s, with a probe that waits 110 s.
- `LivenessProbeFailing` and `StartupProbeFailing` now recognize the event of the kubelet when it kills a native sidecar, which has another text.
- Credentials in more formats are now masked. These reached the package: a password in a URL without a user (`redis://:<password>@host`) or with an `@`; a value in single quotes, with a space or with a quote in it; JSON inside a log line (`{\"password\":\"...\"}`); `--password <value>`, also as two items of `command` or `args`; a token in the path of an `httpGet` probe or hook; and a credential in an annotation whose name does not suggest one. Packages collected before this version may have them: check before you forward one.
- Values of more names are now masked: the ones that end in `pass`, `pwd` or `credential` (`DB_PASS=`, `dbPwd:`, `--pass`), and an environment variable that a program printed (`{"name":"DB_PASSWORD","value":"..."}`). `pass=5 fail=0`, `pwd=/app` and `bypass=all` stay. Annotations and probe headers with these names are redacted whole. Packages collected before this version may have them.
- The error lines of the current run of a container were left out of `evidence.json` and `summary.md`, as the same content as the previous run, when the two runs ended with the same lines after different errors. Now `sameAsPrevious` also compares the error lines.
- `summary.md` of a Deployment whose pods could not be listed no longer has an empty "Collected pods" section. The reason is in the collection gaps, as before.
- `triagem doctor` said that metrics.k8s.io was missing in the cluster, or that there was no permission, when it could not check. Now it says that the check failed, and why.
- `triagem serve`: when a collection was given up, the other alerts of the workload that waited for it were dropped without a line in the log. Now there is one for each.
- With `--lang` given twice, the last one counts, as with the other options. It was the first.

## v0.11.0 (2026-12-22)

### Added

- Rancher extension, for those who do not use a terminal: "Collect evidence" in the menu of a pod, a Deployment or a node, and a page in each cluster for the name that came in the alert. It shows the hypotheses, what to do and what could not be read, in English or Portuguese, and downloads the same package as the CLI, as a `.zip`. It runs in the browser, with the Rancher session of the person and the same read-only guard: nothing is installed in the clusters. An admin imports the image `ghcr.io/pcechetto/triagem-rancher` once in Rancher (2.10 or later): [guide](https://github.com/pcechetto/triagem/blob/main/docs/rancher-extension.md). In the package, `parameters.access` says that the collection used the Rancher session; `schemaVersion` stays 3.

## v0.10.1 (2026-12-22)

### Fixed

- Clusters behind Rancher: the next step after an error is now the right one. An expired token, which Rancher answers with a 403, says to download the kubeconfig again; it used to say that a permission was missing. A user who is not a member of the cluster, and a kubeconfig that needs the Rancher CLI, have their own text; the second used to say to install the AWS CLI.
- `triagem doctor --impersonate` and `triagem serve` through the address of Rancher: one failure that says that Rancher does not accept the impersonation, and what to use. `doctor` used to say that the user could impersonate, and then failed each permission.
- Install guide: `--impersonate` does not work through the address of Rancher; it works in the context of the Authorized Cluster Endpoint. New section about Rancher, with the roles that are enough. Checked in a lab with Rancher v2.16.0.

## v0.10.0 (2026-12-22)

### Added

- Hypothesis `PodSandboxFailing`: a pod does not start because its node cannot create its sandbox, which holds the network of the pod (`FailedCreatePodSandBox`). It says for how long and why: no free IP address, the agent of the network plugin (CNI) does not answer, its credential was refused, the plugin is not on the node, the bandwidth annotation is not valid, the RuntimeClass asks for a handler the node does not have, or the image of the sandbox cannot be pulled. It also covers a pod that was running and lost its sandbox, as after a restart of the node. When `NodeNotReady` already says that the network plugin of the node is not working, only that one is raised. New code; `schemaVersion` stays 3. Lab scenario `14-sandbox-network`.
- `node.pods[]` in the package of a pod always has the agent of the network plugin of its node (`aws-node`, `calico-node`, `canal`, `cilium`, `kube-flannel` and others), also when it is healthy. When it is not ready or was restarted, `PodSandboxFailing` says so. No new read and no new permission: the collection already lists the pods of the node.

## v0.9.1 (2026-12-22)

### Changed

- `triagem serve`: another alert of a workload in the cooldown, with another name and started after the last package, is collected 5 minutes after that package at the earliest. It used to be skipped for the whole `--cooldown`, 30 minutes by default, and Alertmanager only notifies again after hours. The response has it in `accepted`, with the time it waits in `reason`.

### Fixed

- `triagem serve` left out alerts with a problem of their own:
  - when the pod of a lost node and the one that replaces it, or their Deployment, alerted in the same notification, only the first alert was answered;
  - with more alerts than the queue holds, each new notification of Alertmanager filled the queue with the ones that were already in the package of their node;
  - a notification larger than 1 MiB was refused with 413, which Alertmanager does not send again. The limit is now 8 MiB.
- `triagem serve`: with a lost node, an alert in the generic format without `kind` took a whole collection instead of the short check, and `alerts.json` had `auto` as its `kind`. It now has `pod`.
- `triagem serve`: when the API server stopped answering halfway, the incomplete package counted as done and the workload entered the cooldown. It is now tried again while the next package has less missing. The same goes for a request that the client's own rate limit refuses near the deadline, which was not tried again.
- `triagem serve`: while a node was being collected, every other alert waited for it, and the wait counted in their `--timeout`. Now only the alerts about the same node wait, and the deadline starts with the collection.
- `--timeout` did not limit two reads, of the APIs the cluster has and of its version: with an API server that stopped answering, a collection took longer than its deadline. The gaps now also name `--timeout` when the client gives up shortly before it.
- `VolumeNotMounting` blamed a volume that was mounted in the meantime, when the pod then failed to get its network (`FailedCreatePodSandBox`). There is no hypothesis for that yet: the event is in the package.
- `PodUnschedulable` did not recognize the reason that Kubernetes 1.37 gives for a volume that only other nodes can use (`didn't match PersistentVolume's node affinity`), nor two others about volumes. With the claims bound, it now names the volume and shows how to see from where it can be used, instead of sending to the claims.
- `MemoryLimitExceeded` says how long ago the container was killed, and cites `finishedAt`. It looked recent even when it was weeks old, because Kubernetes keeps the last termination while the container runs. In `triagem serve`, such an old one no longer takes a pod out of the package of its lost node.
- Chart: a toleration of your own for `node.kubernetes.io/not-ready` or `unreachable` now replaces the one of `nodeLostSeconds`. With both, Kubernetes uses the shortest.

## v0.9.0 (2026-12-22)

### Added

- `triagem serve`: when a node loses contact, the alerts of its pods go into one package, the one of the node, instead of one package for each app that says the same. `alerts.json` in the package and `alsoFor` in `GET /v1/packages` tell which pods. A pod with another hypothesis keeps its own package. In the lab, a node with 60 apps gives 7 packages in 16 seconds; before, it gave 70 in 167 seconds, and an unrelated alert waited behind them.
- Hypothesis `VolumeNotMounting`: a pod does not start because a volume cannot be attached to its node or mounted there. It says why and for how long: the volume is still attached to another node (which pod holds it, and whether that node lost contact, the pod is being deleted or a rolling update blocks itself), the CSI driver does not answer or is not on the node, the path does not exist, or the `mount` command failed.
- `pod.claims[].heldBy[]`: when Kubernetes says that a volume of the pod is still in use on another node (`Multi-Attach error`, or `Waiting for detach` in recent versions), the pods that hold it, their node and whether that node is ready. `summary.md` shows it below the claims. It takes one read for each of those pods and nodes, with the permissions the collection already has, and the gap `VolumeHolderNotRead` says when one failed.
- Chart value `nodeLostSeconds` (30): when the node triagem runs on goes down, its pod is replaced after 30 seconds instead of 5 minutes. The [webhook guide](docs/webhook.md#a-node-that-goes-down) says what happens to its volume and to the alerts meanwhile, and has an alert for a lost node that does not wait 15 minutes.

### Fixed

- `triagem serve`: a collection that fails because the API server does not answer is tried again after 30 seconds, 2 minutes and 5 minutes. It used to be lost until Alertmanager notified again, which takes 12 hours with the defaults of kube-prometheus.

## v0.8.0 (2026-12-21)

### Added

- Hypothesis `NodeNotReady`: a node lost contact with the control plane (`Ready=Unknown`), or its kubelet reports that it is not ready (`Ready=False`) and says why. It comes first in the packages of the node and of its pods, says for how long, and cites the condition, the taints and the event. The other hypotheses of the pod stay. A deployment package shows it once for each node, with the names of its pods; the same now goes for `NodeUnderPressure`, which came once for each pod.
- Note `PodStatusStale`, only when a node lost contact (`Ready=Unknown`): the phase and the container states of its pods are the last ones its kubelet reported. `summary.md` repeats it above the statuses, which looked current (`Running`, `1/1`), in the pod, node and deployment packages.
- `pod.deletionTimestamp`, in a pod being deleted (`Terminating` in kubectl): when its grace period ends. About 5 minutes after a node loses contact, Kubernetes marks its pods for deletion, and they stay so until the node returns.

### Fixed

- **Security:** credentials in the messages of events and statuses went into the package without a mask: the output of a probe, the arguments of a `mount`, or the termination message of a container, which with `terminationMessagePolicy: FallbackToLogsOnError` is the end of its log. They are now masked with the patterns of the logs, in `evidence.json`, `summary.md` and `raw/*.yaml`. In a sentence written by Kubernetes, `token: unauthorized` is not a credential and stays. Packages collected before may have such a credential: check them before you share them.
- With a machine that was off or unreachable, the collection of its pods took the whole `--timeout` and left out the node, which was the cause: the API server waits about 30 seconds for each log of such a node. The node is now read before the logs, and when it lost contact only the first log is tried, for 5 seconds. Without an answer, one gap says that the kubelet did not answer, instead of `an error on the server ("unknown")` for each log.
- `ContainerCrashing` said that a container that ends with code 137 "exits on its own". The code means SIGKILL: something killed it. The text now says so and gives the likely causes: the container's memory limit (Kubernetes sometimes reports an OOM kill as `Error` instead of `OOMKilled`), the node's memory, or a liveness or startup probe. The hypothesis cites the memory limit or the node, and its next steps look for who killed the container. Its code does not change: `MemoryLimitExceeded` stays only for a reported `OOMKilled`.
- `ContainerCrashing` said the same of code 143, which means SIGTERM: something asked the container to stop. The text now points to the liveness or startup probe that may have made the kubelet stop it, and cites that probe, or else to a process of the container (a script, a supervisor or a `timeout` command).

## v0.7.0 (2026-12-21)

### Added

- Hypothesis `ContainerCompletesInLoop`: a container ends with code 0 and is restarted in a loop, because its pod's `restartPolicy` is `Always` (every pod of a Deployment, StatefulSet, DaemonSet or ReplicaSet). It cites the exit code and reason, `restartCount`, the `BackOff` event and the last line of the run that ended, and the next steps tell a task that ends (Job or CronJob) from a server that does not stay in the foreground. A container with a liveness or startup probe raises nothing when the run lasted long enough for a probe kill, since an app that handles SIGTERM also ends with code 0 and the probe's events may have expired. New code; `schemaVersion` stays 3. Lab scenario `12-exits-zero`.
- Hypothesis `StartupProbeFailing`: the kubelet restarts a container because its startup probe fails before the app is up. It cites the `Unhealthy` event, the probe and its timing, and says how long the probe gives the app to start (`initialDelaySeconds + failureThreshold × periodSeconds`). With the kubelet's `Killing` event, it also explains that the last termination, often `Completed` with code 0, is the kubelet stopping the container; `ContainerCrashing` no longer reads those restarts as the app exiting on its own. New code; `schemaVersion` stays 3. Lab scenario `11-startup-probe`.
- Hypothesis `InitContainerNotFinishing`: an init container has been running for at least 1 minute while the pod is `Pending`, so the pod's containers wait in `PodInitializing`. It cites when the init container started, the condition `Initialized=False` and the last line of its log, says for how long it has been running, and suggests read-only checks. Native sidecars are left out, and so is a pod whose node lost contact (`Ready=Unknown`), as its status is only the last one reported. New code; `schemaVersion` stays 3. Lab scenario `10-init-waits`.
- Hypothesis `ConfigMapOrSecretMissing`: a container waits in `CreateContainerConfigError` because a ConfigMap, a Secret or one of their keys it references was not found, or a volume of the pod cannot be mounted for the same reason while the containers wait to be created. It cites the kubelet's message, the `Failed` or `FailedMount` event and the `env[].source` that holds the reference, and suggests read-only checks. triagem still never reads ConfigMaps or Secrets. New code; `schemaVersion` stays 3. Lab scenario `09-configmap-missing`.
- `collect` accepts kubectl's `<type>/<name>` form, with the namespace in `-n`: `pod/<pod>` (also `po/` and `pods/`), `deploy/<deployment>` (also `deployment/`, `deployments/` and `deployment.apps/`) and `node/<node>`; `pod`, `deploy` and `node` accept their own type. Before, `pod/x` was taken as namespace `pod`. A namespace with one of these names is still reached with `-n`.
- `triagem doctor` accepts `-n <namespace>` and, without it, uses the context's namespace: the permissions are checked there, so access limited to some namespaces no longer fails the doctor while the collection works. A line says whether targets without a namespace can be searched in all namespaces. With neither, the checks stay cluster-wide, and the hint for a missing `list pods` points to `-n`.

### Changed

- The key facts of a deployment package now include, for each collected pod, the pod's own `Warning` event with the most occurrences, apart from `BackOff`, which only restates the crash loop. The deployment summary missed these events, and the cause of a failure no rule covers is often there, such as a `FailedMount` of a volume that times out.
- `pod.ready` and `node.pods[].ready` count like kubectl's `READY` column, native sidecars included: a pod with a crashing sidecar showed `1/1` where kubectl shows `1/2`. A native sidecar (an init container with `restartPolicy: Always`) gets `sidecar: true` in `pod.containers[]` (new optional field; `schemaVersion` stays 3) and `(sidecar)` in `summary.md`, instead of `(init)`.
- Long event and pod messages in the key facts are cut in the middle, not at the end, so the cause stays: `failed to create containerd task: … no such file or directory: unknown`. `summary.md` shows the termination message of each container below the containers table.
- `--tail`, `--max-pods` and `--timeout` must be at least 1 (above zero for `--timeout`): a negative `--tail` reached the API as a rejected request, and `--max-pods 0` collected no pod without a word. Without any kubeconfig, the error says where to put one, instead of client-go's `KUBERNETES_MASTER`.
- A target without a namespace, with access to only some namespaces, now says that the search across namespaces is not allowed and to pass `<namespace>/<name>` or `-n`, instead of the API's `forbidden` and a hint to run the doctor.
- Without `pods/log`, the pod gets one `LogUnavailable` gap that names the missing permission, instead of one `unknown` per log.
- When `--timeout` ends a collection, the messages say so. A failed collection adds a hint: `the collection reached --timeout (5s) before finishing: check VPN and proxy (HTTPS_PROXY/NO_PROXY), or raise --timeout`. In a partial package, the gaps that read `context deadline exceeded` now read `--timeout of 10ms reached`, also in the pod subpackages, and the terminal says the package is partial. In `triagem serve`, the `collection failed` log line gets a `timeout` field when the timeout ended the collection.
- When a pod and a Deployment have the same name in the namespace, the pod is still collected first, and the package now says the Deployment was left out: `resolution.notCollected` in `evidence.json` (new optional field, e.g. `["Deployment shop/web"]`; `schemaVersion` stays 3), a line under the target in `summary.md`, and a note in the terminal that points to `--type deploy`. `triagem pod` and `--type pod` ask for the pod and get no note.
- A target that exists neither as a pod nor as a Deployment now says that triagem collects pods, Deployments and nodes, and that a StatefulSet, DaemonSet, Job or CronJob is collected through one of its pods. A target written like kubectl's `statefulset/db` names the kind.

### Fixed

- The timeline of `summary.md` showed `1969-12-31 21:00:00: previous run started` (west of UTC) for a container that never ran: the runtime reports the Unix epoch as its start. Such times are left out of `summary.md`; `evidence.json` keeps the value Kubernetes reported.
- The name of a replaced pod of a Deployment with a long name now leads to the Deployment, in `collect` and in webhook alerts. Kubernetes cuts pod names to 63 characters, and with a Deployment name of about 47 characters or more the cut removes the `-<hash>-` the derivation looked for: the old name gave `not found`. A 63-character name that no longer exists is now matched against the Deployments of the namespace (or of all namespaces, without one); more than one match is an error that names them. In the webhook, alerts for pods of the same ReplicaSet now share the cooldown.
- `ReadinessProbeFailing` was raised for a container in a crash loop, ahead of the right hypothesis: once the container exits, the kubelet reports the readiness probe as errored (`container is in CONTAINER_EXITED state`). With a liveness probe, the same event raised `LivenessProbeFailing` and hid `ContainerCrashing`. A probe that errored only because the container was stopped no longer counts, and the readiness rule only looks at running containers.

## v0.6.2 (2026-12-20)

### Fixed

- Since v0.6.0, `triagem collect`, `pod`, `deploy` and `node` failed with `invalid path in package` when `--output-dir` was left at its default (`./triagem-out`), or started with `./` or had `..` or `//` in it. With v0.6.0 or v0.6.1, pass `--output-dir triagem-out` (without `./`) or an absolute path.
- Chart: `helm upgrade --reuse-values` from v0.6.0 to v0.6.1 left `--max-size` empty, and the server did not start. Without the value, the server now uses its default (`4Gi`). With the v0.6.1 chart, use `--reset-then-reuse-values`.

## v0.6.1 (2026-12-19)

### Fixed: webhook mode

- Alerts of different workloads were taken for the same one when their names start alike (`backup-postgres-x2k4q` and `backup-mongodb-9fjwl`), and the second was skipped during the cooldown. A pod name now only counts as one of a Deployment when its hash and suffix have the characters Kubernetes uses. In the CLI, `triagem collect` no longer derives a wrong Deployment from such names.
- With the volume full, every new collection failed until the packages reached `--max-age`. The new `--max-size` (`serve.maxSize` in the chart, default `4Gi`) limits the total size, and a write without space removes the oldest packages and tries again.
- Alerts about a StatefulSet, DaemonSet, Job and others, which arrive with the pod of kube-state-metrics, made the server look for that pod in the wrong namespace. They are now skipped, and the reason says why.
- Refused alerts (400 and 413) are now in the server log, with the reason.

### Changed

- The chart only schedules the pod on Linux nodes (`nodeSelector`).
- The packages and the image bring `THIRD_PARTY_NOTICES`, with the licenses of the Go modules in the binary.
- The packages bring `docs/evidence.md`, `CHANGELOG.md` and `SECURITY.md`, which the guides link to.

## v0.6.0 (2026-12-18)

### Added: webhook mode

`triagem serve` receives alerts over HTTP (Alertmanager, or a generic JSON), collects their targets and keeps the packages for download. It always impersonates the read identity and needs two tokens, one to send alerts and one to download. See [`docs/webhook.md`](docs/webhook.md).

Additive: `schemaVersion` stays 3.

- Container image `ghcr.io/pcechetto/triagem` (amd64 and arm64), with the same binary of the release packages, and a Helm chart in `oci://ghcr.io/pcechetto/charts/triagem`. The pod fits the `restricted` Pod Security level, and its ServiceAccount can only impersonate the read identity.
- `context` in those packages is the name given in `--cluster-name` (`clusterName` in the chart), or `in-cluster`.
- New key `trigger`, only in packages collected by `triagem serve`: `source`, `alert`, `id`, `startsAt`, `receivedAt` and `labels` (masked). `summary.md` shows the alert in the header.

### Changed

- The temporary directory of a package being written is now `.partial-*` (it was `.parcial-*`).

### Fixed: collections right after a crash

- `ContainerCrashing` was not raised in the minute or so after a crash in which the kubelet still reports the container as `terminated`, before `CrashLoopBackOff`. It is now raised when the container ended twice in a row with the same exit code, and cites the log of the run that just ended.
- When the node no longer has the previous container, the kubelet answers `unable to retrieve container logs` with status 200, and the package recorded that as the log. It is now a `LogUnavailable` gap.

## v0.5.2 (2026-12-18)

### Changed

- `raw/node.yaml`: annotations whose name suggests a credential (`token`, `secret`, `password`...) are now `[REDACTED]`, as in `pod.yaml` and `deployment.yaml`.
- The packages bring `LICENSE` and the RBAC manifests for `--impersonate` (`deploy/`). The install guides moved to `docs/` inside the package, so the README links to them work.

### Documentation

- The install guide applies the RBAC from a URL: the old command only worked inside a clone of the repository.
- New [`SECURITY.md`](SECURITY.md): how to report a vulnerability in private.

## v0.5.1 (2026-12-18)

### Fixed: the reason why real CPU and memory usage is missing

Found by running the collection against a real metrics-server for the first time. Codes and JSON values do not change, only texts.

- Without metrics-server, the `MetricsUnavailable` gap of a collection with `--impersonate` blamed the permission on `metrics.k8s.io`. It now names metrics-server.
- With metrics-server working, a pod that is not running (Pending, evicted, between restarts) had a gap saying that metrics-server was missing. The gap now says that there is no sample of that pod.
- `summary.md` shows the current usage as `cpu=25m, memory=148 Mi` instead of `cpu=24905430n, memory=151528Ki`.

### Lab

`make metrics` installs a pinned metrics-server in the kind cluster; the e2e checks the usage with and without it.

## v0.5.0 (2026-12-16)

### Added: rules for unbound claims, evictions and node pressure

Still additive: `schemaVersion` stays 3.

- New hypotheses: `VolumeClaimNotBound` (the claim does not exist, its StorageClass does not exist, no class and no default, provisioner failure, lost volume), `PodEvicted` (rejected on arrival by a node condition, node pressure, ephemeral-storage limit, emptyDir `sizeLimit`) and `NodeUnderPressure` (memory, disk or PID). Node packages now get hypotheses too. The criteria are in [`docs/evidence.md`](docs/evidence.md#hypotheses).
- New key `pod.claims[]`: the PersistentVolumeClaims of the pod's volumes, with `missing`, `phase`, `storageClass`, `accessModes`, `requested`, `capacity` and `volumeName`. Their events go into `events[]` (`PersistentVolumeClaim/<name>`).
- New facts `PodStatusReason` (e.g. `Evicted`, with the kubelet's message) and `ClaimNotBound`; new gap `ClaimNotRead`; new fact category `volume`.
- `PodUnschedulable` is no longer raised when every reason of the scheduler is about volumes and `VolumeClaimNotBound` explains it.
- `summary.md` shows the pod's claims in a table.

### Changed: the read RBAC also reads PersistentVolumeClaims

`deploy/rbac-read.yaml` grants get, list and watch on `persistentvolumeclaims`. Where `--impersonate` is used, apply it again; without it, the package records the `ClaimNotRead` gap and the rest of the collection works. `triagem doctor` checks the new permission.

### Lab

The kind cluster has a third worker that always reports `MemoryPressure`, and two new scenarios: a claim with a StorageClass that does not exist and a pod rejected by the pressure worker. New examples: `09-pvc-pending`, `10-pod-evicted` and `11-node-pressure` (a node package).

## v0.4.0 (2026-12-16)

### Added: hypotheses that cite the evidence (`findings`)

Fixed rules now raise hypotheses from the collected data. Each one cites every value it rests on, so a person can check it; none is a confirmed root cause. The change is additive: `schemaVersion` stays 3, and readers that ignore unknown keys keep working.

- New key `findings[]` in `evidence.json`, always present (`[]` when no rule applies), with `code`, `object`, `container`, `text`, `evidence[]` (`file`, `path`, `value`) and `nextSteps[]`. `path` is a JSON pointer into `evidence.json` or `L<n>` for a line of a raw log. In a deployment package, the hypotheses of the collected pods are lifted with `file` pointing into `pods/<pod>/`.
- Codes: `PodUnschedulable`, `ImagePullFailing`, `MemoryLimitExceeded`, `LivenessProbeFailing`, `ReadinessProbeFailing`, `ContainerCrashing`. The exact criterion of each rule is in [`docs/evidence.md`](docs/evidence.md#hypotheses).
- `summary.md` opens with a "Hypotheses" section, before the key facts, with the evidence and read-only next steps.
- Note `ReadOnlyNoDiagnosis` is retired (no longer emitted); `FindingsAreHypotheses` takes its place.

## v0.3.0 (2026-12-16)

### Breaking: evidence package schemaVersion 3

The machine contract is now in English. Human-readable text is localized: English by default, Brazilian Portuguese on request (see Localization).

**Files**

| v0.2.x (schema 2) | schema 3 |
|---|---|
| `resumo.md` | `summary.md` |
| `evidencias.json` | `evidence.json` |
| `bruto/` | `raw/` |
| `bruto/no.yaml` | `raw/node.yaml` |

`pods/<pod>/` and `raw/logs/` keep their names. The package directory name (`<UTC>_<kind>_<target>`) is unchanged.

**Stable codes.** Every item in `keyFacts[]`, `notes[]` and `gaps[]` has a `code` from a closed set (listed in `docs/evidence.md`). Automation should match on `code` and the structured fields, never on `text`.

- `keyFacts[]` items: `code`, `category`, `object` (`Kind/name`), `container`, `condition`, `reason`, `text`, `at`.
- `notes[]` and `gaps[]` changed from strings to objects `{code, text}`.

**Enum values:** fact category `no` → `node`, `evento` → `event`; container state type `sem-status` → `unknown`.

**Keys**

| Schema 2 | Schema 3 |
|---|---|
| `tipo` (package) | `kind` |
| `alvo` | `target` |
| `coletadoEm` | `collectedAt` |
| `contexto` | `context` |
| `versaoCluster` | `clusterVersion` |
| `versaoCli` | `cliVersion` |
| `resolucao` {`entrada`, `resolvido`, `caminho`} | `resolution` {`input`, `resolved`, `steps`} |
| `parametros` {`tailLinhas`, `limiteBytesLog`, `linhasTrecho`, `maxPods`, `acesso`} | `parameters` {`tailLines`, `logByteLimit`, `excerptLines`, `maxPods`, `access`} |
| `notas` | `notes` |
| `fatosPrincipais` {`categoria`, `texto`, `quando`} | `keyFacts` {`code`, `category`, ..., `text`, `at`} |
| `no` (package) | `node` |
| `eventos` | `events` |
| `lacunas` | `gaps` |
| `arquivosBrutos` | `rawFiles` |
| `subpacotes` | `subpackages` |
| `nome` | `name` |
| `criadoEm` | `createdAt` |
| `condicoes` | `conditions` |
| `revisao` | `revision` |
| `imagens` | `images` |
| `desejadas` | `desired` |
| `prontas`, `prontos` | `ready` |
| `metricas` | `metrics` |
| `janela` | `window` |
| deployment: `estrategia`, `atualizadas`, `disponiveis`, `indisponiveis`, `criterioPods`, `podsSelecionados` | `strategy`, `updated`, `available`, `unavailable`, `podSelection`, `selectedPods` |
| replicaSet: `atual` | `current` |
| pod: `fase`, `no` | `phase`, `nodeName` |
| owner: `tipo`, `detalhe` | `kind`, `detail` |
| condition: `tipo`, `ultimaTransicao` | `type`, `lastTransition` |
| container: `imagem`, `imagemId`, `estado`, `ultimoTermino`, `obsLogs` | `image`, `imageId`, `state`, `lastTermination`, `logNote` |
| probe: `tipo`, `acao` | `type`, `action` |
| env: `nome`, `fonte` | `name`, `source` |
| state: `tipo`, `iniciadoEm`, `termino` | `type`, `startedAt`, `termination` |
| termination: `iniciadoEm`, `finalizadoEm` | `startedAt`, `finishedAt` |
| event: `objeto`, `tipo`, `origem`, `contagem`, `primeiro`, `ultimo` | `object`, `type`, `source`, `count`, `firstSeen`, `lastSeen` |
| log: `arquivo`, `linhas`, `trecho`, `erros`, `igualAoAnterior` | `file`, `lines`, `excerpt`, `errorLines`, `sameAsPrevious` |
| node: `capacidade`, `alocavel`, `alocacao`, `criterioPods`, `podsOmitidos`, `metricas` | `capacity`, `allocatable`, `allocation`, `podSelection`, `podsOmitted`, `metrics` |
| node info: `arquitetura` | `architecture` |
| allocation: `recurso`, `alocavel` | `resource`, `allocatable` |
| node pod: `fase`, `prontos`, `reasonRecente`, `requestMemoria` | `phase`, `ready`, `lastReason`, `memoryRequest` |
| node metrics: `uso` | `usage` |

Keys not listed (`schemaVersion`, `pod`, `deployment`, `logs`, `namespace`, `uid`, `reason`, `message`, `status`, `exitCode`, `restartCount`, `requests`, `limits`, `probes`, `env`, `owners`, `taints`, `qos`, ...) are unchanged.

### RBAC (breaking for clusters that applied the old manifests)

- Manifests: `deploy/rbac-leitura.yaml` → `deploy/rbac-read.yaml`, `deploy/rbac-impersonar.yaml` → `deploy/rbac-impersonate.yaml`, `deploy/rbac-metricas.yaml` → `deploy/rbac-metrics.yaml`.
- Objects: ClusterRoles and bindings `triagem-leitura`, `triagem-impersonar`, `triagem-metricas` → `triagem-read`, `triagem-impersonate`, `triagem-metrics`.
- Groups: the read identity `triagem:leitura` → `triagem:read` (sent by `--impersonate`); the analysts' group `triagem:analistas` → `triagem:analysts` (on EKS, update the access entry's `kubernetesGroups`).
- Migration: apply the new manifests, then delete the old objects:
  `kubectl delete clusterrolebinding triagem-leitura triagem-impersonar triagem-metricas --ignore-not-found` and
  `kubectl delete clusterrole triagem-leitura triagem-impersonar triagem-metricas --ignore-not-found`.

### Localization

- CLI messages, help, `summary.md` and the text fields of `evidence.json` are in English by default. Brazilian Portuguese is selected with `--lang pt-BR`, `TRIAGEM_LANG=pt-BR`, or a Portuguese system locale (`LC_ALL`, `LC_MESSAGES`, `LANG`; on Windows, the UI language). An unknown `TRIAGEM_LANG` value is an error.
- New key `language` (`en` or `pt-BR`) at the top of `evidence.json`. Only the text fields listed in `docs/evidence.md` change with the language; keys, codes, enums and raw files are identical.
- Markers inserted in the data are fixed English strings in every language: `[MASCARADO...]` → `[MASKED]`, `[MASKED: jwt]`, `[MASKED: aws key]`, `[MASKED: private key]`; `[REDIGIDO]` → `[REDACTED]`; `[repetida N vezes]` → `[repeated N times]`; env source `literal, valor redigido` → `literal, redacted` and `literal vazio` → `literal, empty`.
- `triagem doctor` prints localized status labels; on stdout, `pacote gerado: <dir>` is now `package written: <dir>` in English (scripts should take the text after the first `: `).

### Timezone

- `--timezone` defaults to the machine's zone instead of `America/Sao_Paulo`. The summary header still names it (e.g. `America/Sao_Paulo`), taken from `TZ` or from the `/etc/localtime` link; on Windows, where there is no IANA name, it shows `Local` with the UTC offset. `evidence.json` is unaffected: its times are always UTC.

### Installers

- `install.sh` and `install.ps1` speak English by default and Portuguese with the same rule as the CLI (`TRIAGEM_LANG`, then `LC_ALL`, `LC_MESSAGES` or `LANG`, then the Windows UI language). The single line of `install.cmd` is in English.
- The post-install check runs `triagem --lang en version`, so an invalid `TRIAGEM_LANG` is no longer reported as a binary that does not run.

### Development

- Make targets and variables in English: `cenarios` → `scenarios`, `exemplos` → `examples`, `limpar-cenarios` → `clean-scenarios`, `limpar-cluster` → `clean-cluster`, `VERSAO` → `VERSION`, `PLATAFORMAS` → `PLATFORMS`, `URL_DISTRIBUICAO` → `DIST_URL`. New `make help`, which is also the default target.
- `exemplos/` → `examples/` (`08-pod-substituido` → `08-pod-replaced`); the release asset `apresentacao.html` → `presentation.html`, now in English, with the Portuguese version in `presentation.pt-BR.html`. The alert and the command on the page come from each package, so they always match it.
- Scripts in `hack/` in English (`exemplos.sh` → `examples.sh`, `apresentacao.py` → `presentation.py`); `kubeconfig-sa.sh` takes `OUT` and `DURATION`.
- The installers' destination override `TRIAGEM_DESTINO` → `TRIAGEM_INSTALL_DIR`.
- Lab scenarios and test fixtures in English: label `triagem-scenario`, env `FAKE_PASSWORD=value-that-must-not-leak`, crashloop log lines and fake credentials. `hack/examples.sh` waits for each scenario to reach the state it shows (CrashLoopBackOff, restarts, ImagePullBackOff) before collecting, so the examples no longer depend on how long ago the scenarios were applied.

### Documentation

- `README.md` is now in English; the Portuguese version is `README.pt-BR.md`.
- `docs/evidencias.md` → `docs/evidence.md` (English). `docs/instalacao.md` → `docs/install.md` (English) and `docs/install.pt-BR.md`. The lab, tests and release process moved to `docs/development.md`.

### Fixed

- Credential masking: a value already masked by an earlier pattern is kept whole when it follows a secret-looking key. `token=<jwt>` used to become `token=[MASKED] jwt]` (same for AWS and private keys); it is now `token=[MASKED: jwt]`. Nothing leaked: only the marker text was broken.
- The help, `doctor` and `parameters.access` said the client-side guard allows "GET only"; it allows GET and HEAD, as the code always did.
