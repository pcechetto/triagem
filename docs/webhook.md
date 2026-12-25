# Webhook mode (`triagem serve`)

`triagem serve` receives alerts over HTTP and collects the evidence of their targets right away, while the events and the previous logs still exist. The packages are the same the CLI writes, plus the [`trigger`](evidence.md#main-fields-of-evidencejson) key with the alert. They stay in a folder on the server, and a person lists and downloads them.

The chart and Alertmanager (v0.35.1) are tested together in a kind cluster, not yet in a managed one such as EKS. The Zabbix and Datadog examples follow their documentation, but have not been tested against the real tools yet.

## Install in the cluster

With Helm. The chart creates the RBAC, so whoever installs it needs permission to create ClusterRoles.

```sh
kubectl create namespace triagem
(umask 077; openssl rand -hex 32 > alert-token; openssl rand -hex 32 > read-token)
kubectl -n triagem create secret generic triagem-tokens --from-file=alert-token --from-file=read-token

helm install triagem oci://ghcr.io/pcechetto/charts/triagem --version 0.15.1 \
  --namespace triagem --set existingSecret=triagem-tokens,clusterName=<cluster>
```

Then configure [Alertmanager](#alertmanager) with the alert token, hand the read token to whoever handles the incidents, and do not leave the two files around.

What the chart installs:

- **One pod,** with the image `ghcr.io/pcechetto/triagem` (amd64 and arm64): no shell, nonroot, read-only root filesystem. It fits the `restricted` Pod Security level.
- **A ServiceAccount** that can only impersonate `triagem:read`. Alone, it reads nothing. The rules are the same of `deploy/rbac-read.yaml` and `deploy/rbac-impersonate.yaml`.
- **A volume** of 5Gi for the packages. `helm uninstall` deletes it; to keep the packages, use your own claim in `persistence.existingClaim`.
- **A ClusterIP Service.** There is no Ingress: people reach it with `kubectl port-forward`.

The chart never creates nor receives tokens. All values are in [`values.yaml`](https://github.com/pcechetto/triagem/blob/main/charts/triagem/values.yaml); the ones most likely to change:

| Value | Default | For |
|---|---|---|
| `serve.cooldown`, `serve.keep`, `serve.maxAge`, `serve.maxSize` | `30m`, `200`, `168h`, `4Gi` | the limits described in [Run outside the chart](#run-outside-the-chart) |
| `clusterName` | none | the cluster name in the packages; without it they only say `in-cluster` |
| `serve.timezone`, `serve.lang` | `UTC`, `en` | `summary.md` |
| `persistence.size`, `persistence.storageClass` | `5Gi`, the cluster's default | the volume. Keep `serve.maxSize` below its size |
| `nodeLostSeconds` | `30` | seconds until the pod is replaced when [its node goes down](#when-triagem-runs-on-that-node) |
| `rbac.metrics` | `false` | also read CPU and memory usage from metrics-server |
| `networkPolicy.enabled`, `networkPolicy.from` | `false` | accept requests only from these sources, e.g. the namespace of Alertmanager. `kubectl port-forward` keeps working |

To list and download:

```sh
kubectl -n triagem port-forward svc/triagem 8080:8080
curl -H "Authorization: Bearer $(cat read-token)" http://localhost:8080/v1/packages
```

To upgrade, keeping your values:

```sh
helm upgrade triagem oci://ghcr.io/pcechetto/charts/triagem --version 0.15.1 \
  --namespace triagem --reset-then-reuse-values
```

Prefer it to `--reuse-values`, which also keeps the old defaults and leaves out the values that are new in the chart. The packages stay in the volume, the pod is replaced, and the collections that were waiting in the queue are lost.

To check, before installing, that the image and the chart were built by this repository (with [GitHub CLI](https://cli.github.com)):

```sh
gh attestation verify oci://ghcr.io/pcechetto/triagem:v0.15.1 -R pcechetto/triagem
gh attestation verify oci://ghcr.io/pcechetto/charts/triagem:0.15.1 -R pcechetto/triagem
```

## Run outside the chart

The server needs:

- **The read RBAC:** `deploy/rbac-read.yaml` and `deploy/rbac-impersonate.yaml` applied, and a credential allowed to impersonate `triagem:read`. Inside a cluster, the ServiceAccount of the pod is used. The server always impersonates; there is no option to turn that off. The address of Rancher does not accept it: use the context of the [direct access](install.md#rancher), or the chart, which runs inside the cluster and does not go through Rancher.
- **Two different tokens,** each in a file, with at least 32 characters:

```sh
(umask 077; openssl rand -hex 32 > alert-token; openssl rand -hex 32 > read-token)
triagem serve --alert-token-file alert-token --read-token-file read-token --output-dir ./packages
```

| Token | Lives in | Can |
|---|---|---|
| alert | the monitoring tool | start collections |
| read | whoever handles the incident | list and download packages |

Someone with access to the monitoring tool can therefore not read logs through triagem. The files are read again on each request, so a new token needs no restart.

Before listening, the server runs the checks of `triagem doctor --impersonate` and stops if one fails.

| Flag | Default | Meaning |
|---|---|---|
| `--listen` | `:8080` | address and port |
| `--cluster-name` | the context | name of the cluster in the packages |
| `--cooldown` | `30m` | time without collecting the same workload again. [Another alert](#limits) of it does not wait so long |
| `--keep` | `200` | packages kept; the oldest are removed |
| `--max-age` | `168h` | age after which a package is removed |
| `--max-size` | `4Gi` | total size of the packages; the oldest are removed. The newest always stays |
| `--tls-cert`, `--tls-key` | none | serve HTTPS; the files are read again when they change |

The global flags also apply: `--output-dir`, `--max-pods`, `--tail`, `--timeout` (per collection), `--timezone` and `--lang`.

Without TLS, tokens and packages travel in clear text. Keep the address inside the cluster and reach it with `kubectl port-forward`, or use `--tls-cert`.

## Endpoints

| Endpoint | Token | Purpose |
|---|---|---|
| `POST /v1/alertmanager` | alert | the webhook format of Alertmanager (version 4) |
| `POST /v1/collect` | alert | a generic format, for tools where you write the JSON |
| `GET /v1/packages` | read | lists the packages, newest first. `alsoFor` has the pods whose alerts went into the package of [their node](#a-node-that-goes-down) |
| `GET /v1/packages/{name}` | read | downloads one package as `.tar.gz` |
| `GET /healthz`, `GET /readyz` | none | probes. `/readyz` answers 503 while the package folder does not accept writes: in the chart, the pod leaves the Service, and Alertmanager sends the alerts again. A full volume does not count, as the oldest packages give room to the new one |

The token goes in the `Authorization: Bearer <token>` header.

```sh
curl -H "Authorization: Bearer $(cat read-token)" http://localhost:8080/v1/packages
curl -H "Authorization: Bearer $(cat read-token)" -OJ http://localhost:8080/v1/packages/<name>
```

### Responses to an alert

The answer comes before the collection, with what was `accepted` and what was `skipped`, and why:

| Status | When |
|---|---|
| 202 | request understood. Alerts without a known target, resolved, in the cooldown or already in the package of a lost node are in `skipped`. An accepted alert with a `reason` is collected some minutes later |
| 400 | invalid JSON, unsupported format or, in `/v1/collect`, an invalid target |
| 401 | missing or wrong token for that endpoint |
| 413 | body larger than 8 MiB. Alertmanager takes 1 to 2 KiB for each alert of a group; if yours has thousands, set `max_alerts` in its `webhook_configs` |
| 503 | queue full. Alertmanager sends the group again, and what was already answered gives its place to the rest |

Alertmanager does not repeat after a 4xx, so the server log has each refusal (`alert refused`) with the reason. Skipped alerts are also there.

## Alertmanager

```yaml
receivers:
  - name: triagem
    webhook_configs:
      - url: http://triagem.triagem.svc:8080/v1/alertmanager
        send_resolved: false
        http_config:
          authorization:
            type: Bearer
            credentials_file: /etc/alertmanager/secrets/triagem/alert-token
route:
  routes:
    - receiver: triagem
      matchers: ['severity=~"warning|critical"']
      continue: true   # the other receivers still get the alert
```

The target comes from the labels of each alert, in this order:

1. `namespace` and `pod`;
2. `namespace` and `deployment`;
3. `node`.

Two details of how Prometheus fills those labels:

- `exported_namespace` and `exported_pod` win over `namespace` and `pod`. Without `honor_labels`, Prometheus renames the labels of the metric to `exported_*`, and `pod` is the exporter.
- `pod` is ignored when it is kube-state-metrics or node-exporter and the alert also names another object, such as `deployment`, `node` or `statefulset`: the alert is about that object.

Alerts about a StatefulSet, DaemonSet, Job, HorizontalPodAutoscaler or PodDisruptionBudget itself, such as `KubeStatefulSetReplicasMismatch`, are skipped: triagem collects pods, Deployments and nodes. The alerts about their pods, such as `KubePodCrashLooping` and `KubePodNotReady`, bring the pod and are collected.

The alerts of node-exporter, such as `NodeFilesystemAlmostOutOfSpace`, do not name the node: their `pod` is the exporter, and that pod is what triagem collects. To collect the node instead, add the `node` label when scraping. In kube-prometheus-stack:

```yaml
prometheus-node-exporter:
  prometheus:
    monitor:
      relabelings:
        - sourceLabels: [__meta_kubernetes_pod_node_name]
          targetLabel: node
```

### A node that goes down

All the pods of the node alert at the same time: `KubePodNotReady` fires for each one, and it does not have the `node` label, so an inhibition rule in Alertmanager cannot tie it to the alert of the node. The server does it:

- The alerts of the pods go into **one package, the one of the node**, when all there is to say about them is that their node lost contact (`Ready=Unknown`, hypothesis `NodeNotReady`). `alerts.json` in the package and `alsoFor` in the list tell which pods.
- A pod that also has **another hypothesis**, such as a crash from before, keeps a package of its own. A kill for memory does not count if it was more than an hour before the node went down and the container ran since then.
- The workload does not enter the cooldown: if the pod that replaces it fails on another node, it is collected, also when both alerts come in the same notification.
- An alert about the **Deployment** keeps its package, because it is about the replicas that do not start elsewhere.
- A node that answers but is not ready (`Ready=False`) is not grouped: the logs of its pods can still be read, and they are in the package of each pod.

To find the package of an app: `curl ... /v1/packages | jq '.packages[] | select((.target | startswith("shop/api")) or ((.alsoFor // [])[] | startswith("shop/api")))'`.

#### An alert that does not wait 15 minutes

`KubeNodeNotReady` and `KubePodNotReady` of kube-prometheus only fire after 15 minutes. A cloud provider may replace the machine before that and delete the Node object, and the evidence goes with it. A rule of your own collects the node while it is still there:

```yaml
- alert: NodeLostContact
  expr: kube_node_status_condition{job="kube-state-metrics", condition="Ready", status="unknown"} == 1
  for: 2m
  labels:
    severity: warning
```

#### When triagem runs on that node

- **The alerts are not lost.** Alertmanager tries again while triagem does not answer, and delivers them when it is back.
- **The pod is replaced after 30 seconds** (`nodeLostSeconds` in the chart), not after the 5 minutes Kubernetes waits by default.
- **The new pod needs the volume.** The default one is `ReadWriteOnce`: it stays with the lost node until that node returns or is removed from the cluster, and the new pod waits for it. The packages are safe, but triagem is away meanwhile. If that is not acceptable, choose one:

| Choice | How | Cost |
|---|---|---|
| No volume | `persistence.enabled=false` | starts on another node right away, but loses the packages each time the pod is replaced, also in an upgrade |
| A volume that more than one node can use | `persistence.existingClaim` with a `ReadWriteMany` claim, such as EFS or NFS | one more component in the cluster |

To run triagem away from the nodes that matter most, use `nodeSelector` or `affinity`.

## Generic format: `POST /v1/collect`

```json
{"target": "shop/api-7c9f8d6b5-x2k4q", "kind": "auto", "alert": "High error rate", "id": "12345"}
```

- `target` (required): `<namespace>/<name>` or only `<name>`, resolved like in `triagem collect`. The namespace may also come in `namespace`.
- `kind`: `auto` (default: pod, then deployment), `pod`, `deploy` or `node`.
- `alert`, `id` and `labels` (an object of texts): optional, recorded in the package.

### Zabbix (not tested)

A media type of type Webhook, with the parameters `url`, `token`, `target`, `alert` and `id`. Fill `target` with the macro that has the pod name in your items, for example a tag: `{EVENT.TAGS.namespace}/{EVENT.TAGS.pod}`.

```js
var p = JSON.parse(value), req = new HttpRequest();
req.addHeader('Content-Type: application/json');
req.addHeader('Authorization: Bearer ' + p.token);
var body = req.post(p.url, JSON.stringify({target: p.target, alert: p.alert, id: p.id}));
if (req.getStatus() !== 202) {
    throw 'triagem: HTTP ' + req.getStatus() + ' ' + body;
}
return 'OK';
```

### Datadog (not tested)

In the Webhooks integration, with the header `{"Authorization": "Bearer <alert token>"}` and this payload, for monitors grouped by `kube_namespace` and `pod_name`:

```json
{"target": "$TAGS[kube_namespace]/$TAGS[pod_name]", "alert": "$EVENT_TITLE", "id": "$ID"}
```

Datadog sends webhooks from its own network, so it would have to reach the server from outside the cluster. Do not expose it without TLS and a restriction by source address.

## Limits

- **One collection per workload in the cooldown.** The pods of a Deployment count as one workload, so a Deployment with 20 failing pods gives one package. The name of the pod tells the Deployment; when its hash has only digits, as in the pods of a CronJob, the ReplicaSet or the Job is the workload. A target that does not exist, or an access that is denied, releases the workload, and the alert of another of its pods is collected.
- **Another alert of the workload is a new problem.** An alert with another name, that started after the last package, is collected in the cooldown too, 5 minutes after that package at the earliest. The alerts that fire together still have one package.
- **A collection that fails because the API server does not answer** (or answers with 429 or 5xx) is tried again after 30 seconds, 2 minutes and 5 minutes. The log says when it gives up, and which other alerts of the workload were waiting for that collection; the next notification of each one then starts again.
- **A collection interrupted halfway** leaves a package with what was read, and its `gaps` say what is missing. It is tried again after the same times while the next package has less missing, and only then it is written: there may be more than one package of the same alert, and the newest is the best one. Logs and metrics that are missing do not count, as they fail for other reasons.
- **Two collections at a time, 1000 waiting.** The queue and the cooldown are in memory: a restart loses the collections that were waiting, also to be tried again. One replica only.
- **One package for a node that lost contact,** with the alerts of its pods. See [A node that goes down](#a-node-that-goes-down).
- **On SIGTERM,** the collections in progress have 20 s to finish.
- **Cleanup** only touches directories with a package name. If the volume fills up before `--max-size`, the oldest packages give room to the new one.
- **The names in an alert are not trusted:** anything that is not a valid Kubernetes name is refused. Labels are masked like the rest of the package, and limited to 50, with 256 characters each.
- **The server log** (JSON, stderr) has the alert name, the target and the result of each collection, never tokens or the alert body.
