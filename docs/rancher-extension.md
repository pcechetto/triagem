# Rancher extension

[Em português](rancher-extension.pt-BR.md)

Collects the evidence of a pod, a Deployment or a node from inside Rancher, with no terminal, kubeconfig or installation on your computer. It says what may be wrong, with the evidence, and downloads the same package as the CLI.

**It needs Rancher 2.10 or later.** The version is at the bottom left of the Rancher page. Rancher 2.6 has no extensions, and the ones of 2.7 to 2.9 have another format. With those versions, use the CLI [through Rancher](install.md#rancher).

- [How to use it](#how-to-use-it), for operations
- [How to install it](#how-to-install-it), for the Rancher admin

## How to use it

### From a pod, a Deployment or a node

In the list, open the ⋮ menu of the row and choose **Collect evidence**. The page of the pod, Deployment or node has the same menu, at the top right.

![Menu of a pod in Rancher, with "Collect evidence" at the end](images/rancher-menu.png)

### From the name in the alert

Open the cluster, choose **triagem** in the menu on the left, paste the name as it came in the alert and click **Collect evidence**. With the namespace (`namespace/name`) the search is faster.

### The result

![Result of a collection: what was observed and, below it, what may be wrong, with what to do](images/rancher-result.png)

1. **What was observed** comes first in every collection, with or without a problem: the state, the restarts, the last termination, the conditions, the Warning events and the number of error lines in each log. What could not be read is said so, never shown as zero or none.
2. **What may be wrong** appears below, only when a fixed rule applies. It is not a confirmed cause: check the evidence before you act.
3. **What could not be read** is as important: what is listed there was not checked.
4. **Download package (.zip)** has everything, to attach to the ticket. **Copy summary** copies the text, to paste in it.

The package has parts of the logs of the application. Send it only to people who may see them.

Nothing is changed in the cluster: the page only reads, with your own access in Rancher.

### Messages

| Message | What to do |
|---|---|
| Your Rancher session has ended | Log in to Rancher again and repeat |
| Your user has no access to this cluster, or cannot read this target | Ask the Rancher admin for access |
| Your user cannot search all the namespaces | Write the namespace too: `namespace/name` |
| More than one namespace has this name | Choose one of those in the message and write `namespace/name` |
| Kubernetes cut the name of this pod, and it may be of more than one Deployment | Write the name of one of the Deployments in the message |
| Not found | Check the name and the cluster. A pod that was replaced has another name: use the Deployment. A node may have been replaced too: see the list of nodes |
| No pod or Deployment has this name, and your user cannot read the nodes | Check the name. For a StatefulSet, DaemonSet, Job or CronJob, write the name of one of its pods. For a node, ask the Rancher admin for access to the nodes |
| The cluster did not answer through Rancher | Check the VPN, and whether the cluster is Active in Rancher |

The first collection of each browser tab downloads the collector, 11 MB, and may take some seconds. The next ones do not.

## How to install it

One installation in Rancher serves all its clusters. Nothing is installed in them.

### Before you accept it

- **Every Rancher extension runs with the session of the person who has Rancher open,** so the code of an extension could do whatever that person can. Rancher does not limit it. Only install extensions whose origin you can check.
- **This one only reads.** The collector makes only GET requests, and refuses to read Secrets and ConfigMaps or to open a shell, a proxy or a port-forward in a pod. Values of environment variables are redacted. It calls no address outside Rancher, has no telemetry and stores nothing in the browser.
- **You can check the origin.** The code is open, and the image has an attestation that says which commit and which workflow made it:

  ```sh
  gh attestation verify oci://ghcr.io/pcechetto/triagem-rancher:0.18.0 -R pcechetto/triagem   # [L]
  ```

- **It gives no access to anyone.** Each person reads what their roles already allow. For a full package, `View All Projects` and `View Nodes` in the cluster are enough. A member of only one project gets the package without the data of the node, and the page says so.

### What it needs

- Rancher 2.10 or later.
- A Rancher admin.
- The `local` cluster, where Rancher runs, must be able to pull the image from `ghcr.io`. Without internet access, copy it to your registry and use that address:

  ```sh
  docker buildx imagetools create --tag registry.example.com/tools/triagem-rancher:0.18.0 ghcr.io/pcechetto/triagem-rancher:0.18.0   # writes to your registry
  ```

  Keep `triagem-rancher` as the last part of the name: Rancher makes the address of the catalog from it.

### Install

1. **Extensions**, in the menu on the left > ⋮ at the top right > **Manage Extension Catalogs** > **Import Extension Catalog**.
2. In **Catalog Image Reference**, `ghcr.io/pcechetto/triagem-rancher:0.18.0`, without a `v` before the version > **Load**.

   ![Window to import the catalog, with the address of the image](images/rancher-import.png)

3. Back in **Extensions** > **Available**, open the ⋮ menu of **triagem** > **Install**. In older versions, such as 2.10, the buttons are on the card itself. Rancher marks it as "Third-Party" because it is not from SUSE.
4. When it ends, click **Reload**, or reload the page of the browser. Other people see it when they reload theirs.

If **triagem** is not in the list, Rancher read the catalog before it was ready, and only tries again after some minutes. In the `local` cluster, **Apps** > **Repositories** > ⋮ of `triagem-rancher-charts` > **Refresh**.

It creates, all in the `local` cluster: a Deployment and a Service (`triagem-rancher`, `triagem-rancher-svc`) and a UIPlugin (`triagem`) in the namespace `cattle-ui-plugin-system`, and a repository (`triagem-rancher-charts`). Keep the catalog installed: Rancher may download the extension from it again.

### Update

1. In the `local` cluster, namespace `cattle-ui-plugin-system`: Deployment `triagem-rancher` > **Edit Config** > change the version in **Container Image** > **Save**.
2. **Apps** > **Repositories** > ⋮ of `triagem-rancher-charts` > **Refresh**.
3. **Extensions** > **Installed** > ⋮ of **triagem** > **Upgrade** (**Update** in older versions), and reload the page.

### Remove

1. **Extensions** > **Installed** > ⋮ of **triagem** > **Uninstall**.
2. ⋮ at the top right > **Manage Extension Catalogs** > ⋮ of `triagem-rancher` > **Uninstall**.

In this order, nothing is left.

### Problems

| What happens | Why, and what to do |
|---|---|
| "Unable to determine image name" | The version has a `v`. Use `0.18.0` |
| The catalog does not become Active | The `local` cluster cannot pull the image. See the events of the pod in `cattle-ui-plugin-system` |
| triagem is not in **Available** | **Refresh** the repository, as above |
| It is installed, but not in the menu of the clusters | Reload the page of the browser |
| "The collector could not be downloaded", and **Detail** has `Content Security Policy` | The `ui-csp-policy` setting of Rancher, which exists since 2.16, was changed to restrict `script-src`. The collector is WebAssembly: add `'wasm-unsafe-eval'` to `script-src`. The default policy does not block it |

Checked in a lab with Rancher v2.16.0, in Docker and installed with Helm, and v2.10.3, in Docker, with local users. Not checked: users of an external directory (AD, LDAP, SSO). The extension does not take part in the login, so it should make no difference.
