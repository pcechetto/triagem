# Install

[Português](install.pt-BR.md)

Legend: [L] read-only, [M] changes the local machine, [C] changes the cluster.

triagem is a single binary. It needs no Go, no administrator rights and no changes to the clusters: it uses the kubeconfig you already have (EKS, Rancher or any other). Each package ships an installer that copies the binary, adjusts the PATH and checks that it runs.

Pick the package for your system:

| System | Package |
|---|---|
| WSL or Linux (x86) | `triagem_<version>_linux_amd64.tar.gz` |
| Linux ARM64 | `triagem_<version>_linux_arm64.tar.gz` |
| macOS Apple Silicon (M1 or newer) | `triagem_<version>_darwin_arm64.tar.gz` |
| macOS Intel | `triagem_<version>_darwin_amd64.tar.gz` |
| Windows | `triagem_<version>_windows_amd64.zip` |

The packages are in the [latest release](https://github.com/pcechetto/triagem/releases/latest). Every system can also install with a single command, without downloading the package by hand: the installer downloads the right package and checks its SHA256 before installing.

## 1. WSL

WSL is a separate Linux: use the kubeconfig and the AWS CLI from inside it, not the Windows ones.

**With the package downloaded** in the Windows browser, it is in `Downloads`:

```sh
cd /mnt/c/Users/<your-windows-user>/Downloads
tar -xzf triagem_<version>_linux_amd64.tar.gz           # [M]
sh triagem_<version>_linux_amd64/install.sh             # [M] installs in ~/.local/bin and adjusts the PATH
```

**With one command:**

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/latest/download/install.sh | sh   # [M]
```

The installer:
- copies the binary to `~/.local/bin`, without `sudo`;
- creates the `kubectl-triagem` link, so `kubectl triagem ...` works;
- adds `~/.local/bin` to the PATH in `~/.bashrc` (or `~/.zshrc`), if it is not there yet;
- if there is no `~/.kube/config` in WSL, shows where the Windows kubeconfig is and the command to copy it.

An EKS kubeconfig calls the `aws` command: install the AWS CLI inside WSL.

Run triagem from the Linux home (`cd ~`), not from `/mnt/c/...`. On a Windows drive, the package's 0700/0600 permissions do not apply and the folder may be synced to OneDrive; the CLI warns when that happens.

## 2. macOS

**With the package downloaded:** double-click the `.tar.gz` in `Downloads` to extract it. Then, in Terminal:

```sh
sh ~/Downloads/triagem_<version>_darwin_arm64/install.sh     # [M]
```

**With one command:**

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/latest/download/install.sh | sh   # [M]
```

The installer does the same as on WSL (`~/.local/bin`, `kubectl-triagem`, PATH in `~/.zshrc`). It also removes the Gatekeeper quarantine, because the binary is not signed and macOS would block the first run.

## 3. Windows (PowerShell, outside WSL)

**With the package downloaded:** right-click the `.zip`, choose **Extract All** and double-click `install.cmd` inside the extracted folder.

**With one command** (PowerShell):

```powershell
irm https://github.com/pcechetto/triagem/releases/latest/download/install.ps1 | iex   # [M]
```

The installer:
- copies `triagem.exe` and `kubectl-triagem.exe` to `%LOCALAPPDATA%\Programs\triagem`, without administrator rights;
- removes the "downloaded from the internet" mark (SmartScreen);
- adds the folder to the user PATH.

Open a new terminal after installing. CI runs this installer on Windows Server with PowerShell 5.1; SmartScreen and company policies (GPO) are not covered. If it fails, extract the `.zip` and run `triagem.exe` straight from the folder.

`install.cmd` runs `install.ps1` with `-ExecutionPolicy Bypass`, which applies only to that run and does not change the machine policy. If a company GPO enforces `AllSigned`, the script will be refused. In that case, install by hand: copy `triagem.exe` to a folder of yours and add that folder to the user PATH.

## 4. Check access (all systems)

```sh
triagem doctor --context <cluster>    # [L] checks the API, the credential and the permissions the collection uses
triagem --context <cluster> collect <name-from-the-alert>   # [M] writes the package to ./triagem-out
```

`doctor` uses SelfSubjectAccessReview, the same API as `kubectl auth can-i`, and writes nothing. It shows what is missing and its effect on the package. For example: without `pods/log`, the package has no logs. Only missing `list pods` prevents the collection.

If your access is limited to some namespaces, check one of them with `triagem doctor --context <cluster> -n <namespace>` (without `-n`, the context's namespace, or else all namespaces). The collection works there, as long as each target carries its namespace (`<namespace>/<name>` or `-n`): a target without one is searched in all namespaces, which needs `list pods` across the cluster.

Common problems:

| Symptom | Likely cause |
|---|---|
| `triagem: command not found` right after installing | Terminal opened before the installation: open a new one |
| `executable aws not found` | The EKS kubeconfig uses the AWS CLI, which is not in the PATH (on WSL, install it inside WSL) |
| Expired token or `Unauthorized` | EKS: `aws sso login`. Rancher: download the kubeconfig again |
| `no such host`, `i/o timeout` | VPN off or proxy. client-go honors `HTTPS_PROXY` and `NO_PROXY`; the cluster API address usually needs to be in `NO_PROXY` |
| `x509: certificate signed by unknown authority` | Corporate proxy inspecting TLS, or a kubeconfig for another cluster |

To remove: `sh install.sh --uninstall` (WSL and macOS) or `install.cmd -Uninstall` (Windows).

### Language

triagem speaks English unless it finds Portuguese, in this order: `--lang pt-BR` on the command, the `TRIAGEM_LANG` variable, the system locale (`LC_ALL`, `LC_MESSAGES` or `LANG` starting with `pt`) and, on Windows, the UI language. An unknown `TRIAGEM_LANG` value is an error, so a typo does not go unnoticed.

| System | What usually happens | To pin Portuguese |
|---|---|---|
| WSL | `LANG=C.UTF-8` by default: English | `echo 'export TRIAGEM_LANG=pt-BR' >> ~/.bashrc` [M] |
| macOS | Terminal sets `LANG` from the system region | `echo 'export TRIAGEM_LANG=pt-BR' >> ~/.zshrc` [M] |
| Windows | follows the Windows UI language | `setx TRIAGEM_LANG pt-BR` [M] (applies to new terminals) |

To check without changing anything: `triagem --help` [L] shows the help in the chosen language. The installers follow the same rule for their own messages.

### Read-only

Every request to the kube-apiserver goes through a guard in the client itself before leaving the machine. It allows only GET and HEAD and blocks secrets, configmaps, exec, attach, portforward and proxy, even if your credential allows them. The only exception is the SelfSubjectAccessReview POST used by `doctor`, which writes nothing. The cluster audit log records you as the one who collected.

### Installer security

For whoever needs to assess it before installing on a corporate machine.

**What the installers change** (current user only, no `sudo` or administrator):

| | WSL, Linux and macOS (`install.sh`) | Windows (`install.ps1`) |
|---|---|---|
| Binary | `~/.local/bin/triagem` and the `kubectl-triagem` link | `%LOCALAPPDATA%\Programs\triagem\` |
| PATH | one line marked `# triagem: PATH` in the shell rc, if missing | user PATH |
| System warnings | macOS: removes the quarantine from the installed binary only | removes the "downloaded from the internet" mark from the folder's `.exe` files only |

Both installers say so when they remove the quarantine or the mark. The binary is not signed; without that, Gatekeeper or SmartScreen blocks the first run. `install.cmd` runs `install.ps1` with `-ExecutionPolicy Bypass` for that process only, without changing the system policy.

**What they do not change:** nothing in the cluster, no service, scheduled task or system setting. The binary has no telemetry and talks only to the kube-apiserver in the kubeconfig. The kubeconfig exec plugin (for example, `aws eks get-token`) runs as it does with kubectl.

**Verify before installing.** The SHA256 the installer checks comes from the same release, so it protects the download, not the authorship. To check the authorship, download the package and verify the attestation. It proves the package was built by this repository's GitHub Actions, from the tag, and not on a personal machine:

```sh
gh attestation verify triagem_<version>_linux_amd64.tar.gz -R pcechetto/triagem   # [L]
tar -xzf triagem_<version>_linux_amd64.tar.gz && sh triagem_<version>_linux_amd64/install.sh   # [M]
```

**A pinned version instead of the latest.** The one-line command installs `latest`. To install exactly a version you already assessed:

```sh
curl -fsSL https://github.com/pcechetto/triagem/releases/download/v0.10.0/install.sh \
  | TRIAGEM_URL=https://github.com/pcechetto/triagem/releases/download/v0.10.0 sh   # [M]
```

**Remove:** `sh install.sh --uninstall` or `install.cmd -Uninstall`. The PATH line in the shell rc stays, so as not to break other tools; delete it by hand if you want.

## 5. Optional: enforcement by RBAC too (`--impersonate`)

For clusters where the cluster itself should limit the collection, the CLI can impersonate the `triagem` identity (group `triagem:read`). The kube-apiserver then authorizes each call as that identity, not as the analyst: even an admin reads only what the ClusterRole allows. The audit log records the real user and the impersonated identity. The client-side guard still applies.

The admin applies, once per cluster:

```sh
base=https://raw.githubusercontent.com/pcechetto/triagem/v0.10.0/deploy
kubectl apply -f $base/rbac-read.yaml        # [C] read ClusterRole + binding to the triagem:read group
curl -fsSLO $base/rbac-impersonate.yaml      # [M] who can impersonate that identity: adjust the group first
kubectl apply -f rbac-impersonate.yaml       # [C]
```

Use the version you have installed (`triagem version`). Packages since v0.5.2 also bring these files in `deploy/`, for machines without internet access.

In `rbac-impersonate.yaml`, adjust only the analysts' group:

- **EKS**: keep `triagem:analysts` and add that group to the access entry of the team's IAM role (`kubernetesGroups: ["triagem:analysts"]`).
- **Rancher**: replace it with the AD/LDAP group principal, in the format Rancher passes to the cluster (e.g. `activedirectory_group://CN=SRE,OU=Groups,DC=example,DC=local`). Not validated yet: the Rancher proxy must pass the impersonation headers on; if it does not, use the Authorized Cluster Endpoint.

Check and use:

```sh
kubectl auth can-i list pods -A   --as=triagem --as-group=triagem:read   # [L] yes
kubectl auth can-i get secrets -A --as=triagem --as-group=triagem:read   # [L] no
triagem --impersonate doctor --context <cluster>                            # [L]
triagem --impersonate --context <cluster> collect <target>                  # [M] writes the package locally
```

`deploy/rbac-read.yaml` is also the basis of the [webhook mode](webhook.md) (automatic runs from the alert), where there is no person behind the collection and the guarantee must come from the cluster. `deploy/rbac-metrics.yaml` [C] grants `metrics.k8s.io` (real CPU and memory usage) and is optional.
