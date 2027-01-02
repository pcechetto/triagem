#!/usr/bin/env bash
# Rancher lab: a real Rancher and a K3s cluster registered in it, in two containers, to
# check how triagem reaches a cluster through Rancher. Apart from the kind lab: it downloads
# about 1 GB and needs about 4 GB of memory. CI: .github/workflows/rancher-e2e.yml.
#
#   hack/rancher-lab.sh up           creates both, registers the cluster and writes the kubeconfigs
#   hack/rancher-lab.sh extension    installs bin/rancher-extension (make rancher-extension) in that Rancher
#   hack/rancher-lab.sh catalog      puts the image of make rancher-catalog where that Rancher finds it
#   hack/rancher-lab.sh down         deletes the containers, the network and the kubeconfigs
#
# Effects: CHANGES THE LOCAL MACHINE (two privileged containers and a network in Docker,
# with ports only on 127.0.0.1, and the folder $DIR). The passwords are random.
# Needs docker, kubectl, curl, jq and openssl.
#
# Kubeconfigs in $DIR. Each one of Rancher has two contexts: "downstream", through the
# address of Rancher, and "downstream-direct", the Authorized Cluster Endpoint.
#   direct.config    admin of the cluster, without Rancher
#   owner.config     cluster owner in Rancher
#   reader.config    reads the whole cluster: roles "View All Projects" and "View Nodes"
#   project.config   read-only member of one project, with the namespace triagem-lab
set -euo pipefail

RANCHER_IMAGE="${RANCHER_IMAGE:-rancher/rancher:v2.16.0}"
K3S_IMAGE="${K3S_IMAGE:-rancher/k3s:v1.37.2-k3s1}"
DIR="${DIR:-$HOME/.kube/triagem-rancher}"
NET=triagem-rancher SERVER=triagem-rancher-server K3S=triagem-rancher-k3s FILES=triagem-rancher-files REGISTRY=triagem-rancher-registry
SUBNET=172.30.50.0/24 SERVER_IP=172.30.50.2 K3S_IP=172.30.50.3 FILES_IP=172.30.50.4 REGISTRY_IP=172.30.50.5
URL=https://127.0.0.1:8443

down() {
  # Only what exists is deleted, so that any error of Docker ends the script here, with the
  # kubeconfigs of the lab that is still there.
  local containers network
  containers="$(docker ps -aq --filter "name=^/?($SERVER|$K3S|$FILES|$REGISTRY)\$")"
  network="$(docker network ls -q --filter "name=^$NET\$")"
  # shellcheck disable=SC2086 # one argument per container
  [[ -z "$containers" ]] || docker rm -fv $containers >/dev/null
  [[ -z "$network" ]] || docker network rm "$network" >/dev/null
  if [[ -d "$DIR" ]]; then rm -f "$DIR"/*.config "$DIR"/*.password "$DIR"/ca.pem; rmdir "$DIR"; fi
}

# api <token> <method> <path> [json]: the token goes in a file descriptor, not in the arguments.
api() {
  local token="$1" method="$2" path="$3" body="${4:-}"
  curl -sS --fail-with-body --cacert "$DIR/ca.pem" --connect-to "$SERVER_IP:443:127.0.0.1:8443" -X "$method" \
    -H @<(printf 'Authorization: Bearer %s' "$token") -H 'Content-Type: application/json' \
    ${body:+--data @<(printf '%s' "$body")} "https://$SERVER_IP$path"
}

login() { # <user>: its password is in $DIR/<user>.password
  local body; body="$(jq -n --arg u "$1" --rawfile p "$DIR/$1.password" '{type:"localProvider",username:$u,password:$p,responseType:"json"}')"
  # The second address is the one of the versions before /v1-public, such as 2.10.
  local path
  for path in /v1-public/login "/v3-public/localProviders/local?action=login"; do
    curl -sS --fail --cacert "$DIR/ca.pem" --connect-to "$SERVER_IP:443:127.0.0.1:8443" -H 'Content-Type: application/json' \
      --data @<(printf '%s' "$body") "https://$SERVER_IP$path" 2>/dev/null | jq -er .token && return 0
  done
  echo "login of $1 refused" >&2; return 1
}

# wait_for <what> <seconds> <command>: until it succeeds, or until Rancher stops.
wait_for() {
  local what="$1" i; local -i max="$2"; shift 2
  for ((i = 0; i < max; i += 3)); do
    "$@" >/dev/null 2>&1 && return 0
    if [[ "$(docker inspect -f '{{.State.Running}}' "$SERVER")" == false ]]; then
      echo "the container of Rancher stopped while waiting for $what: see docker logs $SERVER" >&2; exit 1
    fi
    sleep 3
  done
  echo "timeout waiting for $what" >&2; exit 1
}

k() { kubectl --kubeconfig "$DIR/direct.config" "$@"; }

up() {
  if docker network inspect "$NET" >/dev/null 2>&1; then
    echo "the lab already exists; delete it first: hack/rancher-lab.sh down" >&2; exit 1
  fi
  mkdir -p "$DIR"; chmod 700 "$DIR"; umask 077
  local u
  for u in admin owner reader project; do openssl rand -hex 16 | tr -d '\n' > "$DIR/$u.password"; done
  docker network create --subnet "$SUBNET" "$NET" >/dev/null

  # The cluster asks the webhook of Rancher (kube-api-auth, on port 6440 of the node) about
  # the tokens it does not know: this is what the direct endpoint needs.
  local conf; conf="$(mktemp -d)"; mkdir -p "$conf/rancher/k3s"
  cat > "$conf/rancher/k3s/webhook.yaml" <<'YAML'
apiVersion: v1
kind: Config
clusters:
- name: Default
  cluster: {insecure-skip-tls-verify: true, server: "http://127.0.0.1:6440/v1/authenticate"}
users:
- name: Default
  user: {insecure-skip-tls-verify: true}
current-context: webhook
contexts:
- name: webhook
  context: {user: Default, cluster: Default}
YAML
  cat > "$conf/rancher/k3s/config.yaml" <<YAML
node-name: k3s
node-ip: $K3S_IP
tls-san: [127.0.0.1]
disable: [traefik]
kube-apiserver-arg: ["authentication-token-webhook-config-file=/etc/rancher/k3s/webhook.yaml"]
YAML
  docker create --name "$K3S" --hostname k3s --privileged --network "$NET" --ip "$K3S_IP" --tmpfs /run --tmpfs /var/run \
    -p 127.0.0.1:6550:6443 "$K3S_IMAGE" server >/dev/null
  docker cp -q "$conf/rancher" "$K3S:/etc/" # the image does not have this folder
  rm -r "$conf"
  docker start "$K3S" >/dev/null

  # Rancher pulls the images of ghcr.io from the registry of "catalog" first, if it is there.
  docker create --name "$SERVER" --privileged --network "$NET" --ip "$SERVER_IP" -p 127.0.0.1:8443:443 \
    --env-file <(printf 'CATTLE_BOOTSTRAP_PASSWORD=%s\nCATTLE_SERVER_URL=https://%s\n' "$(cat "$DIR/admin.password")" "$SERVER_IP") \
    "$RANCHER_IMAGE" >/dev/null
  local reg; reg="$(mktemp -d)"; mkdir -p "$reg/rancher/k3s"
  printf 'mirrors:\n  ghcr.io:\n    endpoint: ["http://%s:5000"]\n' "$REGISTRY_IP" > "$reg/rancher/k3s/registries.yaml"
  docker cp -q "$reg/rancher" "$SERVER:/etc/" # the image does not have this folder
  rm -r "$reg"
  docker start "$SERVER" >/dev/null

  wait_for "K3s" 120 docker exec "$K3S" kubectl get node k3s
  docker exec "$K3S" cat /etc/rancher/k3s/k3s.yaml | sed 's|https://127.0.0.1:6443|https://127.0.0.1:6550|' > "$DIR/direct.config"
  wait_for "Rancher" 600 curl -fsSk "$URL/ping"
  wait_for "the certificate of Rancher" 120 sh -c "curl -fsSk $URL/v3/settings/cacerts | jq -er '.value | select(length > 0)' > '$DIR/ca.pem'"
  wait_for "the login of Rancher" 300 login admin
  local admin; admin="$(login admin)"

  # Without this, the login page of the UI is the one of the first access, for the admin only.
  api "$admin" PUT /v3/settings/first-login '{"value":"false"}' >/dev/null

  # Registered as "Generic" in the UI: this object, and then a manifest applied in the cluster.
  wait_for "the API of clusters" 300 api "$admin" GET /v1/provisioning.cattle.io.clusters
  api "$admin" POST /v1/provisioning.cattle.io.clusters '{"type":"provisioning.cattle.io.cluster",
    "metadata":{"namespace":"fleet-default","name":"downstream"},"spec":{}}' >/dev/null
  cluster_id() { api "$admin" GET /v1/provisioning.cattle.io.clusters/fleet-default/downstream | jq -er .status.clusterName; }
  wait_for "the ID of the cluster" 120 cluster_id
  local id; id="$(cluster_id)"
  manifest() { api "$admin" GET "/v3/clusterregistrationtokens?clusterId=$id" | jq -er '.data[0].manifestUrl | select(length > 0)'; }
  wait_for "the registration manifest" 120 manifest
  local path; path="$(manifest)"; path="/${path#https://*/}"
  api "$admin" GET "$path" | k apply -f - >/dev/null
  active() { api "$admin" GET "/v3/clusters/$id" | jq -e '.state == "active"'; }
  wait_for "the cluster to be active in Rancher" 600 active

  # The direct endpoint is turned on only now: Rancher turns it off when it finds out that
  # the cluster is a K3s. It then installs kube-api-auth in the cluster.
  local spec; spec="$(api "$admin" GET "/v3/clusters/$id" | jq '.localClusterAuthEndpoint = {enabled: true}')"
  api "$admin" PUT "/v3/clusters/$id" "$spec" >/dev/null
  wait_for "kube-api-auth" 180 sh -c "kubectl --kubeconfig '$DIR/direct.config' -n cattle-system get daemonset kube-api-auth -o jsonpath='{.status.numberReady}' | grep -qx 1"

  # Rancher checks each new namespace with a webhook, which starts after the registration.
  wait_for "the webhook of Rancher in the cluster" 180 k create namespace triagem-lab
  local project; project="$(api "$admin" POST /v3/projects "{\"type\":\"project\",\"name\":\"lab\",\"clusterId\":\"$id\"}" | jq -r .id)"
  k annotate --overwrite namespace triagem-lab "field.cattle.io/projectId=$project" >/dev/null

  local uid role
  for u in owner reader project; do
    uid="$(jq -n --arg u "$u" --rawfile p "$DIR/$u.password" '{type:"user",username:$u,password:$p,mustChangePassword:false,enabled:true}' |
      { read -rd '' b || true; api "$admin" POST /v3/users "$b"; } | jq -r .id)"
    api "$admin" POST /v3/globalrolebindings "{\"type\":\"globalRoleBinding\",\"globalRoleId\":\"user-base\",\"userId\":\"$uid\"}" >/dev/null
    case "$u" in owner) role=cluster-owner ;; reader) role="projects-view nodes-view" ;; project) role="" ;; esac
    for r in $role; do
      api "$admin" POST /v3/clusterroletemplatebindings "{\"type\":\"clusterRoleTemplateBinding\",\"clusterId\":\"$id\",\"userId\":\"$uid\",\"roleTemplateId\":\"$r\"}" >/dev/null
    done
    [[ -n "$role" ]] || api "$admin" POST /v3/projectroletemplatebindings "{\"type\":\"projectRoleTemplateBinding\",\"projectId\":\"$project\",\"userId\":\"$uid\",\"roleTemplateId\":\"read-only\"}" >/dev/null
  done
  for u in owner reader project; do kubeconfig "$id" "$u"; done
  echo "Rancher lab ready: cluster $id, kubeconfigs in $DIR"
}

# kubeconfig <cluster id> <user>: what the UI downloads, with the addresses of the Docker
# network changed to the ports on 127.0.0.1. The certificates are still checked.
kubeconfig() {
  local id="$1" u="$2" f="$DIR/$2.config" token
  token="$(login "$u")"
  ready() { api "$token" POST "/v3/clusters/$id?action=generateKubeconfig" | jq -er .config > "$f"; }
  wait_for "the kubeconfig of $u" 120 ready
  kubectl --kubeconfig "$f" config rename-context downstream-k3s downstream-direct >/dev/null
  sed -i.bak -e "s|https://$SERVER_IP/|$URL/|" -e "s|https://$K3S_IP:6443|https://127.0.0.1:6550|" "$f"; rm "$f.bak"
  kubectl --kubeconfig "$f" config use-context downstream >/dev/null
}

# extension: a web server with the files, in the network of the lab, and the object that
# tells Rancher to download them. The Helm chart of an extension creates this same object.
extension() {
  local dir=bin/rancher-extension version annotations
  version="$(jq -er .version "$dir/plugin/package.json")"
  annotations="$(jq -ec .rancher.annotations rancher-extension/pkg/triagem/package.json)"
  docker rm -fv "$FILES" >/dev/null 2>&1 || true
  docker create --name "$FILES" --network "$NET" --ip "$FILES_IP" busybox:1.37 httpd -f -p 80 -h /www >/dev/null
  docker cp -q "$dir" "$FILES:/www"
  docker start "$FILES" >/dev/null
  local ns=cattle-ui-plugin-system
  # Rancher keeps the files of a version it already has: delete it, to test the same version again.
  docker exec "$SERVER" kubectl -n "$ns" delete uiplugin triagem --ignore-not-found >/dev/null
  jq -n --arg v "$version" --arg ns "$ns" --arg url "http://$FILES_IP" --argjson m "$annotations" '{apiVersion:"catalog.cattle.io/v1",kind:"UIPlugin",
    metadata:{name:"triagem",namespace:$ns},spec:{plugin:{name:"triagem",version:$v,endpoint:$url,noCache:false,noAuth:false,metadata:$m}}}' |
    docker exec -i "$SERVER" kubectl apply -f - >/dev/null
  cached() { [[ "$(docker exec "$SERVER" kubectl -n "$ns" get uiplugin triagem -o jsonpath='{.status.cacheState} {.status.ready}')" == "cached true" ]]; }
  wait_for "Rancher to download the extension" 90 cached
  echo "extension $version installed in the lab: $URL"
}

# catalog: the image goes to a registry of the lab, which answers for ghcr.io. From there
# the import is by hand or by rancher-extension/e2e/catalog.test.mjs, as an admin does it.
catalog() {
  local version image
  version="$(ls bin/rancher-catalog/www/plugin)"; version="${version#triagem-}"
  image="pcechetto/triagem-rancher:$version"
  docker inspect "$REGISTRY" >/dev/null 2>&1 ||
    docker run -d --name "$REGISTRY" --network "$NET" --ip "$REGISTRY_IP" -p 127.0.0.1:5001:5000 \
      registry:3@sha256:5899cc96578f6bebce9d7cf8a910ced5f15b42ca5914544d2552ba8e89cfb92a >/dev/null
  ready() { curl -sf -o /dev/null http://127.0.0.1:5001/v2/; }
  wait_for "the registry of the lab" 30 ready
  docker tag "ghcr.io/$image" "localhost:5001/$image"
  docker push -q "localhost:5001/$image" >/dev/null
  echo "ghcr.io/$image"
}

case "${1:-}" in
  up) up ;;
  extension) extension ;;
  catalog) catalog ;;
  down) down ;;
  *) echo "usage: hack/rancher-lab.sh up|extension|catalog|down" >&2; exit 2 ;;
esac
