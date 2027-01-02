# Development

Legend: [L] read-only, [M] changes the local machine, [C] changes the lab cluster, [AWS] creates or deletes in an AWS account, which costs money.

## Unit tests

Only Go is needed. The tests use the client-go fake clientset and golden files:

```sh
make test          # [L] go test ./...
```

CI (`.github/workflows/ci.yml`) also runs `go vet` and `staticcheck` (with and without the `e2e` tag), `govulncheck`, a build for Linux, macOS and Windows, `helm lint` and a rehearsal of the publication of the images and the chart. The Rancher extension is compiled and tested there too, without a Rancher; the browser tests are in a workflow of their own, [below](#rancher-extension).

When a change touches what they test (the collector, the scenarios, the RBAC, `go.mod`), CI also runs `make cluster` and `make e2e` in two kind clusters: Kubernetes 1.33, the oldest version supported, and 1.37, the one of the lab. The job `changes` has the list of files. `make e2e-node` and `make webhook-e2e` only run on the workstation.

To update the golden files after changing the format of the summary or the JSON: `go test ./internal/report -update` [M], then review the diff. A change in the JSON golden (`evidence_oom.golden.json`) is a contract change and goes into `CHANGELOG.md`. The summary has one golden per language (`summary_*.golden.md` and `summary_*.pt-BR.golden.md`).

The diagnosis rules (`internal/diagnose`) are tested against real lab packages copied once from `examples/en` (or from an exploratory lab) into `internal/diagnose/testdata/`, plus synthetic cases for what the lab does not reproduce. Every test checks that each citation resolves to the value it quotes (`diagnose.Resolve`). A new rule needs: its code in `internal/evidence/codes.go`, its row and criterion in `docs/evidence.md` and its row in the two READMEs (`TestCodesDocumented`), a positive and a negative test, and, when the lab can reproduce it, a scenario in `scenarios/` with its expected code in `test/e2e`.

Every user-facing phrase goes through `internal/i18n`: the English text is the key, and `internal/i18n/pt_br.go` holds the Portuguese translation. `TestCatalogs` fails if a phrase has no translation, if the format verbs differ, or if a translation is no longer used.

## Local lab

kind on Colima, with eighteen failure scenarios in the `triagem-lab` namespace (`scenarios/`). The cluster has a control plane and three workers; the third, `triagem-worker3`, always reports `MemoryPressure=True` for the eviction and node pressure scenarios: `make cluster` (`hack/cluster.sh`) sets its kubelet's eviction threshold to the VM memory minus 64Mi, and a taint keeps the other scenarios off it.

```sh
brew install go colima docker kind kubectl helm            # [M]
make help                                                  # [L] lists the targets
colima start --cpu 4 --memory 6 --disk 40 --vm-type vz     # [M]
make cluster                                               # [C] creates the kind cluster and waits for the nodes and the pressure worker
make rbac && make rbac-check                               # [C] applies the RBAC and the lab SA; [L] checks it with kubectl auth can-i
make e2e                                                   # [C] applies the scenarios and the RBAC, then collects as the lab SA with --impersonate
make metrics                                               # [C] optional: installs metrics-server (pinned) and deploy/rbac-metrics.yaml; run make e2e again to check the real usage
make e2e-node                                              # [C] pauses triagem-worker2 for about 1 min and checks the packages of a node that lost contact
make webhook-e2e                                           # [C][M] webhook mode: image, Helm chart and Alertmanager in the lab, and an alert from end to end
make examples                                              # [C][M] regenerates examples/en, examples/pt-BR and the presentation pages (deletes 1 lab pod, pauses a worker)
make build && bin/triagem doctor --context kind-triagem    # [M] builds; [L] checks access
make clean-scenarios                                       # [C] deletes the triagem-lab namespace
make clean-cluster                                         # [C] deletes the whole kind cluster
colima stop                                                # [M]
```

`make cluster` waits for the nodes to be Ready and for `triagem-worker3` to report `MemoryPressure`: scenarios applied before that may show `FailedScheduling` caused by the not-ready taint, or a pod evicted seconds after it started instead of rejected on arrival. `KIND_IMAGE=kindest/node:v1.33.12@sha256:... make cluster` creates it with another version of Kubernetes; the images that CI uses are in `ci.yml`. It also raises `fs.inotify.max_user_instances` of the Docker machine to 1024 [M], which lasts until the machine restarts: below that, the `oomkill` scenario may report `Error` instead of `OOMKilled`. After a restart, create the cluster again.

`deploy/lab-sa.yaml` is only for the lab: the ServiceAccount has no read access of its own, only impersonation, and the e2e proves that without impersonation it reads nothing. `make kubeconfig-sa` [M] writes its kubeconfig to `~/.kube/triagem-sa.config`, with a 1-hour token.

`make e2e-node` [C] is apart from `make e2e` because it takes a node down: `hack/node-down.sh` pauses the container of `triagem-worker2` (`docker pause`, as a machine that hangs), waits for `Ready=Unknown` and resumes it at the end, also when the test fails. If it is interrupted, `hack/node-down.sh up` brings the node back.

### Webhook mode

- `make image` [M] builds the image from the Linux package of `make release`, for the architecture of the machine. The `Dockerfile` compiles nothing: the image has the same binary as the release.
- `make webhook` [C][M] loads the image in kind and installs `charts/triagem` in the `triagem` namespace, which enforces the `restricted` Pod Security level, with an Alertmanager (`hack/alertmanager.yaml`) that sends its alerts to it. The tokens are random and stay in the cluster.
- `make webhook-e2e` [C][M] also creates an alert through the Alertmanager API and checks the package, the cooldown, the tokens, the permissions of the ServiceAccount and that the packages survive a new pod.
- `test/chart` renders the chart with `helm` and compares its RBAC with `deploy/rbac-*.yaml`: change both together. Without `helm` installed the test is skipped, except in CI.

### Rancher extension

`rancher-extension/` is the page that a Rancher user sees, made with the official tool (`@rancher/shell`, Vue 3). The menu of a pod, a Deployment or a node opens the page with the target in its address, and the page collects right away; it is also in the menu of each cluster, with a field for the name that came in the alert. `pkg/triagem/target.ts`, `view.ts` and `text.ts` have no import from Rancher, so their tests run in plain Node, over the packages of `examples/`. `Triagem.vue` only shows text (no `v-html`): names, events and logs come from the cluster.

```sh
make rancher-extension-test   # [L] unit tests of the page; needs Node 24
make rancher-extension        # [M] bin/rancher-extension/, in the layout Rancher downloads; installs about 500 MB of npm packages the first time
make rancher-e2e              # [C] installs it in the Rancher lab (make rancher-lab) and uses it in a real browser
make rancher-catalog          # [M] the image that an admin imports, for this architecture
```

The browser tests need the browser once: `cd rancher-extension && npx playwright install chromium-headless-shell firefox` [M]. They use Chromium; `E2E_BROWSERS="chromium firefox"` runs them in both. The Firefox of Playwright 1.66.1 does not start on macOS 27: there, leave it to CI. With `SHOTS=<folder>` they save screenshots. When one fails, what its page showed and requested is in `bin/rancher-e2e`.

`.github/workflows/rancher-e2e.yml` runs `make rancher-lab` and `make rancher-e2e` in both browsers, in Rancher 2.10.3 (the oldest version supported) and 2.16.0 (the one of the lab), in the pull requests that change the page, the collector or the lab. The merge does not require it, and a release does. For another version: `gh workflow run rancher-e2e.yml -f rancher=v2.x.y -f k3s=v1.x.y-k3s1`, with a K3s that this Rancher accepts.

- The npm packages only compile the page: of about 1,800, a few helper files of the compiler end up in it. `.npmrc` stops them from running scripts when installed.
- `overrides` in `package.json` forces the fixed version of packages with a security advisory, because `@rancher/shell` pins older ones. After updating `@rancher/shell`, remove the ones it no longer needs. To check a change there, build the same version before and after: if `plugin/*.js` is the same, so is what the user gets. `elliptic` has no fixed version; it is only a polyfill the page does not use.
- `RANCHER_IMAGE` and `K3S_IMAGE` choose other versions in `make rancher-lab`, e.g. `rancher/rancher:v2.10.3` with `rancher/k3s:v1.31.14-k3s1`.

#### Catalog image

The image has a Helm repository with one chart, whose only object is the UIPlugin that tells Rancher where the files are, and a small file server (`cmd/rancher-catalog`). `hack/rancher-catalog.sh` puts it together. `make rancher-e2e` does not go through it, to be faster; to test it as an admin does, by the pages of Rancher:

```sh
make rancher-catalog VERSION=v0.x.y && hack/rancher-lab.sh catalog      # [C] puts the image where the Rancher of the lab finds it
cd rancher-extension
IMAGE=ghcr.io/pcechetto/triagem-rancher:0.x.y node --test e2e/catalog.test.mjs   # [C] imports, installs and removes
```

`NEXT=<image>` adds an update to it. With a version that is already published, skip the first line.

- The tag has no `v`: the import page of Rancher does not understand another format.
- The version the page declares comes from the build. If it is not the installed one, Rancher asks to reload the page forever.
- After SIGTERM the server still answers for 5 seconds. Without that, a refresh right after an update of the image waits 30 seconds for the old pod and fails.

#### Collector

`cmd/triagem-web` is the collection compiled to WebAssembly, for the page of the Rancher extension. It reuses `internal/collect`, `internal/diagnose` and `internal/report`, so the page and the CLI give the same package; `internal/web` has what differs: the requests use the Rancher session of the person, the package is a .zip in memory, and the errors say what to do without naming commands. The read-only guard is the same.

```bash
make web-test         # [L] tests the bridge with the page and internal/web compiled to WebAssembly; needs Node
make web              # [M] bin/web/triagem.wasm.gz (about 11 MB) and the loader of Go; fails over the 30 MB that Rancher accepts per file
```

### Rancher lab

A real Rancher and a K3s cluster registered in it, in two containers, for what depends on the address of Rancher. Apart from the kind cluster: it downloads about 1 GB and uses about 4 GB of memory, so delete the kind cluster first on a small VM.

```sh
make rancher-lab              # [C] about 2 minutes after the download; kubeconfigs in ~/.kube/triagem-rancher
make clean-rancher-lab        # [C] deletes the containers and the kubeconfigs
```

`hack/rancher-lab.sh` says what each kubeconfig can do. The answers of Rancher that the tests use (`internal/doctor/doctor_test.go`) came from this lab; when Rancher changes them, take the new ones here.

### EKS lab

A real EKS cluster, for what kind cannot show: access by IAM, EBS volumes, the AWS network plugin, a node that AWS deletes, Karpenter. `hack/eks/` has the Terraform and `hack/eks-lab.sh` the steps.

**It costs money from `make eks-lab` until `make clean-eks-lab` ends:** the control plane, three `m7i-flex.large` nodes, their disks and their public addresses. It is made for one test session, created at the start and deleted at the end. Use a personal account only for tests, never the one of a company or a customer, and set a budget alert in it first.

**The account.** AWS has [two sign-ups](https://docs.aws.amazon.com/accounts/latest/reference/sign-up-for-aws.html), and the lab is made for the new one: you sign in with an AWS Builder ID, there is no root user and no IAM user with a console password, and the free plan [denies some calls](https://docs.aws.amazon.com/accounts/latest/reference/scps-and-rcps-for-projects.html). The account works in only one region, [chosen by the country of the address](https://docs.aws.amazon.com/accounts/latest/reference/project-regions.html). For Brazil it is `us-east-2`, the default of the lab. For another one, put `REGION=<region>` before every command below.

1. Turn on MFA in the Builder ID.
2. In [AWS Settings](https://settings.aws.com), check the region and take note of the account ID.
3. Create a monthly budget of what you accept to spend, **without counting credits**: by default they count, and the alarm stays near zero until they end. It warns hours later, and stops nothing. What protects is `make eks-check`.

Once per machine and account:

```sh
brew install hashicorp/tap/terraform awscli jq                                 # [M] the AWS CLI must be 2.32 or newer
aws login --profile triagem-lab                                                # [M] temporary credentials, from the session of the browser. Answer us-east-2 to the region: the default is another
cp hack/eks/terraform.tfvars.example hack/eks/terraform.tfvars                  # [M] then write the account ID in it; Terraform refuses any other account
make eks-check                                                                 # [L] before the first plan
aws service-quotas get-service-quota --service-code ec2 --quota-code L-1216C47A --profile triagem-lab --region us-east-2   # [L] vCPUs that can run at a time
```

- **`make eks-check` must say `Nothing left` in a new account.** If it lists something that came with the account, stop: the end of a session would look the same as a forgotten resource.
- **The vCPU quota of a new account may be too low.** The lab needs 6, 8 with `small_subnet`, and 4 more with Karpenter. `make eks-plan` compares, and discards the plan when they do not fit. A request for more changes the account, and AWS may refuse it.

Each session:

```sh
make eks-check                                      # [L] nothing left from another session
make eks-plan                                       # [L] what will be created; read it
make eks-lab                                        # [AWS] about 15 to 20 minutes
export KUBECONFIG=~/.kube/triagem-eks/admin.config  # only in this terminal; your kubeconfig does not change
make eks-e2e                                        # [C] the scenarios of kind, without the two of the pressure node
hack/eks-lab.sh apply hack/eks/scenarios/<file>     # [C] what only happens in AWS; each file says what it needs
make clean-eks-lab                                  # [AWS] deletes everything, and ends with make eks-check
```

`hack/eks-lab.sh` without a command lists the others: the kubeconfigs of two people who are not admins, a node that loses contact, the published chart, Karpenter and Rancher.

- **Parts that are off by default** are variables: `make eks-plan VARS="-var small_subnet=true"`, then `make eks-lab` again. A later plan without the variable removes that part.
- **`make eks-lab` only applies the plan that `make eks-plan` saved,** so what was read is what is created.
- **The order of `down` matters.** The volumes and the machines of Karpenter were created by the cluster, not by Terraform. They are deleted first, while the cluster still works; without it they would stay, and cost. The keys of the test user also go first: AWS does not delete a user that has one.
- **If `make eks-lab` stops in the middle,** what it created is on, and costs: run `make clean-eks-lab`. It works without a kubeconfig, without a cluster, and with a cluster that is not ready yet.
- **`make eks-check` lists the whole region,** with or without the tag of the lab, and an error of AWS is not taken for an empty list. It stops when the profile is in another account, or when the lab is in another region. The session ends when it says `Nothing left`, with the region and the account; only then are the kubeconfigs deleted.
- **The API server only accepts the address you had at `make eks-plan`.** If it changes, plan and apply again.
- **The repository is public.** The packages of this lab have the account ID, instance IDs and addresses: keep them out of it, and change those values in the fixtures made from them.

`terraform -chdir=hack/eks test` [L] plans the lab against a simulated AWS, without an account. `test/ekslab` [L] runs every command of the script with simulated `aws`, `terraform`, `kubectl` and `helm`, an incomplete `up` and a `down` that fails included, and has the list of the resource types that the lab may create. Both run in CI.

## Branches

`main` is the only permanent branch and every release tag comes from it. Each change goes through a short branch and a pull request:

```sh
git switch -c <short-name> main               # [M] e.g. ci-install, release-v0.x.y
git push -u origin <short-name>               # then open the pull request
```

- GitHub refuses direct pushes to `main`. The merge requires `ci-ok`, the check that sums up the tests and the installers, and no approval.
- Squash only: one pull request becomes one commit on `main`, and the branch is deleted.

## Dependencies

- **Updates:** Dependabot (`.github/dependabot.yml`) opens weekly pull requests for the Go modules, the actions and the base image. They need the same green CI, and a person merges them. The versions of `govulncheck` and `staticcheck` and the images used only in tests are updated by hand.
- **Vulnerabilities:** `.github/workflows/security.yml` runs `govulncheck` every Monday on `main` and on the latest release; GitHub sends an email if it fails. By hand: `gh workflow run security.yml`. GitHub turns off scheduled workflows after 60 days without activity in the repository, and they are turned on again in the Actions tab.

## Release

A pull request (`release-v0.x.y`) dates the CHANGELOG, updates the pinned version in the install guides (the installer example and the RBAC address), in `docs/webhook.md` and in `docs/rancher-extension.md` and its Portuguese version and regenerates `examples/` with `make examples VERSION=v0.x.y`. Before the merge, when the extension, the collector or `internal/` changed since the last release, `rancher-e2e` must be green for that code: `gh workflow run rancher-e2e.yml --ref release-v0.x.y`. If GitHub cannot run it, run `make rancher-lab` and `make rancher-e2e` on the workstation, in both versions.

After the merge, with the CI of `main` green:

```sh
git switch main && git pull --ff-only
git tag v0.x.y && git push origin v0.x.y      # triggers .github/workflows/release.yml
```

The workflow runs the tests and `govulncheck`, runs `make release` with the release URL written into the installers, generates the build provenance attestations and publishes `dist/` and the presentation pages (`examples/presentation.html` in English, `examples/presentation.pt-BR.html` in Portuguese) on the release. Locally, `make release VERSION=v0.x.y` [M] builds the same `dist/`: one package per platform (binary, installer, license, third-party notices, changelog, security policy, READMEs, the user guides, the examples and the RBAC manifests), `install.sh`, `install.ps1` and `SHA256SUMS`. To publish somewhere else (an internal server, for example), use `make release DIST_URL=<address>` and publish the whole folder. Without a URL written in, the one-command mode requires `TRIAGEM_URL=<address>` (or `$env:TRIAGEM_URL`).

The binaries are static (`CGO_ENABLED=0`) and run on any Linux distribution.

`THIRD_PARTY_NOTICES`, in the packages and in the image, has the licenses of the code inside the binary. `hack/notices.sh` generates it at each build from the modules in use, so it is not in the repository, and the build fails if a module has no license.

There is no code signing yet (Authenticode on Windows, Apple notarization); it would remove the SmartScreen and Gatekeeper warnings that the installers work around today.

### Images and chart

After the release, `.github/workflows/publish.yml` takes the Linux packages from it, checks their SHA256 and attestation, and runs `hack/publish.sh`, which publishes the image `ghcr.io/pcechetto/triagem:v0.x.y` (amd64 and arm64) and the chart `oci://ghcr.io/pcechetto/charts/triagem` with version `0.x.y`, and the catalog image of the Rancher extension, `ghcr.io/pcechetto/triagem-rancher:0.x.y`. All get an attestation. The versions in `Chart.yaml` are placeholders: the script fills them in.

The extension is built in a job of its own, without permission to write: that is where the npm packages run.

- A published version is never replaced. If something fails halfway, `gh workflow run publish.yml -f version=v0.x.y` does what is missing, with the script of main and the chart and packages of the tag.
- CI runs the same script on every pull request, with a registry that only exists in that job.
- A new package may start private in GHCR; the first two of this repository were public from the first version. Check with `docker pull` after `docker logout ghcr.io`.

### Installers

`.github/workflows/install.yml` runs `install.sh` and `install.ps1` on Linux (x86 and ARM64), macOS (Apple Silicon and Intel) and Windows. It covers the one-line command, the downloaded package, an update, the uninstall and a package that does not match `SHA256SUMS`, which must be refused.

- On every push to main and on pull requests, with packages built from the commit.
- After each release, with the published files. A failure there does not undo the release.
- By hand: `gh workflow run install.yml -f version=v0.x.y`, with the latest version.

Apple Silicon only runs by hand for now: GitHub often has no runner for it, and each attempt takes 15 minutes to give up. Without `version`, the run by hand builds the packages from the branch (`gh workflow run install.yml --ref <branch>`). Before a tag, or when the installer changes, run the check on a Mac with Apple Silicon:

```sh
make release VERSION=v0.x.y DIST_URL=http://127.0.0.1:8765      # [M] recreates dist/
python3 -m http.server 8765 --bind 127.0.0.1 --directory dist   # in another terminal
hack/install-check.sh http://127.0.0.1:8765 v0.x.y              # [L]
```

The check itself is in `hack/install-check.sh` and `hack/install-check.ps1`. The first also runs on your machine, because it only writes to a temporary folder:

```sh
hack/install-check.sh https://github.com/pcechetto/triagem/releases/latest/download v0.x.y   # [L]
```

The second changes the user PATH, so it only runs in CI.

Each stage of `install-check.sh` has a limit of 180 seconds (`INSTALL_CHECK_LIMIT`). At the limit, the check fails with the name of the stage and the commands that were still running. In CI, the local server has 60 seconds to answer and the whole step has 8 minutes, below the 10 of the job. A job that ends without a log, with the step still in progress, points to the runner and not to the check: run it again.
