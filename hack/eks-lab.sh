#!/usr/bin/env bash
# EKS lab: a real cluster in a personal AWS account, for what kind cannot show. It is
# created for a test session and deleted at the end of it. Not in CI.
#
#   hack/eks-lab.sh plan [-var name=value]...  shows what would change in AWS, and saves the plan
#   hack/eks-lab.sh up                         applies the saved plan and writes the kubeconfig
#   hack/eks-lab.sh access-key                 creates the key of the test user, and the kubeconfigs of the two roles
#   hack/eks-lab.sh apply <file>               applies a manifest of hack/eks/scenarios
#   hack/eks-lab.sh stop-kubelet <node> [min]  the node loses contact, and comes back after 20 minutes
#   hack/eks-lab.sh webhook <version> [helm options]    installs the published chart and an Alertmanager
#   hack/eks-lab.sh karpenter                  installs Karpenter (plan with -var karpenter=true first)
#   hack/eks-lab.sh rancher                    installs a Rancher in the cluster
#   hack/eks-lab.sh down                       deletes everything, and then checks
#   hack/eks-lab.sh check                      lists what still exists in AWS; fails if there is something
#
# Effects: "up", "access-key" and "down" CHANGE THE AWS ACCOUNT, and the lab COSTS MONEY
# until "down" ends. "plan" and "check" only read. The others CHANGE THE LAB CLUSTER. In
# this machine, only the folder $DIR and hack/eks (state and plan, which git ignores).
# test/ekslab tests every command with simulated programs.
#
# Every command uses the profile $AWS_PROFILE_NAME and the kubeconfig in $DIR, never the
# current ones. An account other than the one in terraform.tfvars is refused, and so is a
# region ($REGION, us-east-2 by default) other than the one of the lab.
# Needs terraform, aws (2.32 or newer), kubectl, helm, curl and jq.
#
# Kubeconfigs in $DIR, each with one context:
#   admin.config     triagem-lab           who created the cluster
#   analyst.config   triagem-lab-analyst   only the group triagem:analysts, for --impersonate
#   view.config      triagem-lab-view      the read policy of AWS, without nodes
set -euo pipefail

AWS_PROFILE_NAME="${AWS_PROFILE_NAME:-triagem-lab}"
DIR="${DIR:-$HOME/.kube/triagem-eks}"
KARPENTER_VERSION=1.15.5 RANCHER_VERSION=2.16.0 CERT_MANAGER_VERSION=v1.22.0
NAME=triagem-lab
VCPU_QUOTA=L-1216C47A
REGION="${REGION:-us-east-2}" # the only one of an account created in Brazil with the new sign-up of AWS
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

tf() { env -u AWS_PROFILE terraform -chdir="$ROOT/hack/eks" "$@"; }
aws_() { aws --profile "$AWS_PROFILE_NAME" --region "$REGION" --no-cli-pager "$@"; }
k() { kubectl --kubeconfig "$DIR/admin.config" "$@"; }
helm_() { helm --kubeconfig "$DIR/admin.config" "$@"; }
die() { echo "$*" >&2; exit 1; }

# In another region, Terraform does not find what it created, and forgets it: it would stay,
# and cost. The kubeconfig also has the region, for when the state is not here.
same_region() {
  local state="$ROOT/hack/eks/terraform.tfstate" regions=''
  if [[ -s "$state" ]]; then
    regions="$(jq -r '[.resources[]?.instances[]?.attributes.arn? // empty | split(":")[3] | select(. != "")] | unique | join(" ")' "$state")"
  fi
  if [[ -z "$regions" && -s "$DIR/admin.config" ]]; then
    regions="$(sed -nE 's/.*arn:aws[a-z-]*:eks:([a-z0-9-]+):.*/\1/p' "$DIR/admin.config" | sort -u | paste -sd ' ' -)"
  fi
  [[ -z "$regions" || "$regions" == "$REGION" ]] || die "the lab is in $regions, not in $REGION: run again with REGION=$regions"
}

# Terraform refuses another account by itself. The aws commands do not: an empty account
# would look like a lab that was deleted.
same_account() {
  local want got
  want="$(account)"
  got="$(aws_ sts get-caller-identity --query Account --output text)" || die "cannot tell the AWS account of the profile $AWS_PROFILE_NAME"
  [[ "$got" == "$want" ]] || die "the profile $AWS_PROFILE_NAME is in the account $got, and the lab is in $want (hack/eks/terraform.tfvars)"
}

account() {
  local file="$ROOT/hack/eks/terraform.tfvars" id=''
  if [[ -f "$file" ]]; then id="$(sed -nE 's/^[[:space:]]*account_id[[:space:]]*=[[:space:]]*"([0-9]{12})".*/\1/p' "$file")"; fi
  [[ -n "$id" ]] || die "copy hack/eks/terraform.tfvars.example to terraform.tfvars and fill in the account"
  echo "$id"
}

# The address of this machine on the internet, the only one the API server accepts.
address() { curl -fsS -4 --max-time 10 https://checkip.amazonaws.com; }

plan() {
  same_region
  same_account
  local ip; ip="$(address)"
  rm -f "$ROOT"/hack/eks/*.tfplan
  tf init -input=false -lockfile=readonly >/dev/null
  tf plan -input=false -var "aws_profile=$AWS_PROFILE_NAME" -var "region=$REGION" -var "allowed_cidr=$ip/32" -out=unchecked.tfplan "$@"
  enough_vcpus
  mv "$ROOT/hack/eks/unchecked.tfplan" "$ROOT/hack/eks/lab.tfplan" # the only one that up applies
}

# EC2 starts no machine over the vCPU quota of the account, which is low in a new one: the
# nodes would not come, and the cluster would cost anyway. The plan only gets the name that up
# looks for after this, even if someone interrupts it.
enough_vcpus() {
  local saved machines type nodes vcpus limit quota need=0
  refuse() { rm -f "$ROOT/hack/eks/unchecked.tfplan"; die "$* The plan was discarded."; }
  saved="$(tf show -json unchecked.tfplan)" || refuse "Cannot read the plan."
  machines="$(jq -r '[.resource_changes[]? | select(.type == "aws_eks_node_group") | .change.after // empty | {type: .instance_types[0], nodes: .scaling_config[0].max_size}]
    | group_by(.type)[] | "\(.[0].type) \(map(.nodes) | add)"' <<<"$saved")"
  [[ -n "$machines" ]] || refuse "The plan has no node."
  while read -r type nodes; do
    vcpus="$(aws_ ec2 describe-instance-types --instance-types "$type" --query 'InstanceTypes[0].VCpuInfo.DefaultVCpus' --output text </dev/null)" || refuse "Cannot tell the vCPUs of $type."
    [[ "$vcpus" =~ ^[0-9]+$ ]] || refuse "Cannot tell the vCPUs of $type: $vcpus."
    need=$((need + nodes * vcpus))
  done <<<"$machines"
  if [[ "$(jq -r .variables.karpenter.value <<<"$saved")" == true ]]; then
    limit="$(sed -nE 's/^ *limits: \{cpu: ([0-9]+)\}.*/\1/p' "$ROOT/hack/eks/karpenter.yaml")"
    [[ -n "$limit" ]] || refuse "hack/eks/karpenter.yaml has no CPU limit."
    need=$((need + limit))
  fi
  quota="$(vcpu_quota)" || refuse "Cannot tell the vCPU quota of the account."
  quota="${quota%.*}"
  [[ "$quota" =~ ^[0-9]+$ ]] || refuse "Cannot tell the vCPU quota of the account: $quota."
  ((need <= quota)) || refuse "The lab needs $need vCPUs, and this account can use $quota at a time in $REGION. Ask AWS for more (12 is enough for every part), and plan again after the answer:
  aws service-quotas request-service-quota-increase --service-code ec2 --quota-code $VCPU_QUOTA --desired-value 12 --profile $AWS_PROFILE_NAME --region $REGION
"
  echo "The lab needs $need vCPUs, and the account can use $quota."
}

# The quota of on-demand machines of the common families. AWS answers NoSuchResource when the
# account still has the default value.
vcpu_quota() {
  local answer
  if answer="$(aws_ service-quotas get-service-quota --service-code ec2 --quota-code "$VCPU_QUOTA" --query Quota.Value --output text 2>&1)"; then
    echo "${answer##*$'\n'}" # without the warnings of the CLI
  elif [[ "$answer" == *NoSuchResource* ]]; then
    aws_ service-quotas get-aws-default-service-quota --service-code ec2 --quota-code "$VCPU_QUOTA" --query Quota.Value --output text
  else
    echo "$answer" >&2
    return 1
  fi
}

private_dir() { mkdir -p "$DIR"; chmod 700 "$DIR"; }

admin_kubeconfig() {
  private_dir
  (umask 077; aws_ eks update-kubeconfig --name "$NAME" --alias "$NAME" --kubeconfig "$DIR/admin.config" >/dev/null)
}

up() {
  local planned
  [[ -f "$ROOT/hack/eks/lab.tfplan" ]] || die "run hack/eks-lab.sh plan first, and read it"
  same_region
  planned="$(tf show -json lab.tfplan | jq -r .variables.region.value)"
  [[ "$planned" == "$REGION" ]] || die "the plan is for $planned, not for $REGION: run again with REGION=$planned"
  tf apply -input=false lab.tfplan
  rm "$ROOT/hack/eks/lab.tfplan"
  admin_kubeconfig
  k wait --for=condition=Ready nodes --all --timeout=5m
  k apply -f "$ROOT/scenarios/00-namespace.yaml" -f "$ROOT/hack/eks/scenarios/00-storageclass.yaml"
  echo "The lab is on, and costs money until: hack/eks-lab.sh down"
  echo "export KUBECONFIG=$DIR/admin.config   # context $NAME"
}

# A person without SSO: a key that can only become one of the two roles. The files stay in
# $DIR, not in ~/.aws, and the kubeconfigs point to them. Run again, it keeps the key,
# unless AWS does not have it any more: the user was deleted with the lab of another session.
access_key() {
  same_region
  same_account
  private_dir # before the key: AWS shows its secret only once
  local user role arns key known; user="$(tf output -raw user_name)"; arns="$(tf output -json role_arns)"
  local config="$DIR/aws-config" credentials="$DIR/aws-credentials"
  umask 077
  if [[ -s "$credentials" ]]; then
    known="$(aws_ iam list-access-keys --user-name "$user" --query 'AccessKeyMetadata[].AccessKeyId' --output text)"
    key="$(sed -n 's/^aws_access_key_id = //p' "$credentials")"
    if [[ -z "$key" ]] || ! grep -qwF -- "$key" <<<"$known"; then
      echo "AWS does not have the key in $credentials any more: creating another"
      rm "$credentials"
    fi
  fi
  if [[ ! -s "$credentials" ]]; then
    key="$(aws_ iam create-access-key --user-name "$user" --query AccessKey --output json)"
    printf '%s' "$key" |
      jq -r '"[triagem-lab-person]\naws_access_key_id = \(.AccessKeyId)\naws_secret_access_key = \(.SecretAccessKey)"' > "$credentials"
  fi
  : > "$config"
  for role in analyst view; do
    printf '[profile %s]\nrole_arn = %s\nsource_profile = triagem-lab-person\nregion = %s\nduration_seconds = 900\n\n' \
      "$NAME-$role" "$(jq -r --arg r "$role" '.[$r]' <<<"$arns")" "$REGION" >> "$config"
  done
  for role in analyst view; do
    local i ok='' # AWS takes some seconds to accept a new key
    for ((i = 0; i < 12; i++)); do
      if AWS_CONFIG_FILE="$config" AWS_SHARED_CREDENTIALS_FILE="$credentials" aws --profile "$NAME-$role" --region "$REGION" eks update-kubeconfig \
        --name "$NAME" --alias "$NAME-$role" --kubeconfig "$DIR/$role.config" >/dev/null 2>"$DIR/error"; then ok=1; break; fi
      sleep 5
    done
    [[ -n "$ok" ]] || { cat "$DIR/error" >&2; exit 1; }
    kubectl --kubeconfig "$DIR/$role.config" config set-credentials \
      "$(kubectl --kubeconfig "$DIR/$role.config" config view -o jsonpath='{.users[0].name}')" \
      --exec-env="AWS_CONFIG_FILE=$config" --exec-env="AWS_SHARED_CREDENTIALS_FILE=$credentials" >/dev/null
  done
  rm -f "$DIR/error"
  k apply -f "$ROOT/deploy/rbac-read.yaml" -f "$ROOT/deploy/rbac-impersonate.yaml"
}

apply() {
  local registry=''
  if grep -q REGISTRY/ "$1"; then registry="$(tf output -raw registry)"; fi
  sed "s|REGISTRY/|$registry/|" "$1" | k apply -f -
}

# The machine and its containers go on, only the kubelet stops: to Kubernetes, the node lost
# contact, and to AWS it is healthy, so nobody replaces it. systemd starts it again later.
stop_kubelet() {
  local node="$1" minutes="${2:-20}" pod
  [[ "$minutes" =~ ^[0-9]+$ ]] || die "minutes: $minutes"
  pod="$(k create -o name -f - <<YAML
apiVersion: v1
kind: Pod
metadata:
  generateName: stop-kubelet-
  namespace: kube-system
spec:
  nodeName: $node
  hostPID: true
  restartPolicy: Never
  tolerations: [{operator: Exists}]
  containers:
    - name: stop
      image: busybox:1.36
      securityContext: {privileged: true}
      command:
        - nsenter
        - --target=1
        - --mount
        - --uts
        - --ipc
        - --net
        - --pid
        - --
        - sh
        - -c
        - systemd-run --on-active=${minutes}min systemctl start kubelet && systemctl stop kubelet
YAML
)"
  echo "$pod: the kubelet of $node stops now and starts again in $minutes minutes"
  k wait --for=condition=Ready=Unknown "node/$node" --timeout=3m
}

webhook() {
  local version="${1:?version of the chart, e.g. 0.11.0}"; shift
  k create namespace triagem --dry-run=client -o yaml | k apply -f -
  k label namespace triagem pod-security.kubernetes.io/enforce=restricted --overwrite
  if ! k -n triagem get secret triagem-tokens >/dev/null 2>&1; then
    local tmp; tmp="$(mktemp -d)"
    (umask 077; openssl rand -hex 32 > "$tmp/alert-token"; openssl rand -hex 32 > "$tmp/read-token")
    k -n triagem create secret generic triagem-tokens --from-file="$tmp/alert-token" --from-file="$tmp/read-token"
    rm -r "$tmp"
  fi
  # No --wait: what the chart does in a cluster without a default StorageClass is part of the test.
  helm_ upgrade --install triagem oci://ghcr.io/pcechetto/charts/triagem --version "${version#v}" --namespace triagem \
    --set existingSecret=triagem-tokens,clusterName="$NAME" "$@"
  k apply -f "$ROOT/hack/alertmanager.yaml"
}

karpenter() {
  local queue; queue="$(tf output -raw karpenter_queue)"
  [[ -n "$queue" ]] || die "plan with -var karpenter=true, and up, first"
  helm_ upgrade --install karpenter oci://public.ecr.aws/karpenter/karpenter --version "$KARPENTER_VERSION" --namespace kube-system \
    --set settings.clusterName="$NAME",settings.interruptionQueue="$queue",replicas=1 --wait --timeout 5m
  k apply -f "$ROOT/hack/eks/karpenter.yaml"
  k wait --for=condition=Ready nodepool/triagem-lab --timeout=2m
}

# Reached by port-forward, so it needs no public address. With cert-manager, which the chart
# asks for, Rancher signs its own certificate and puts the CA in the kubeconfigs it gives.
rancher() {
  private_dir
  [[ -s "$DIR/rancher.password" ]] || (umask 077; openssl rand -hex 16 | tr -d '\n' > "$DIR/rancher.password")
  helm_ upgrade --install cert-manager oci://quay.io/jetstack/charts/cert-manager --version "$CERT_MANAGER_VERSION" \
    --namespace cert-manager --create-namespace --set crds.enabled=true --wait --timeout 5m
  helm_ upgrade --install rancher rancher --repo https://releases.rancher.com/server-charts/stable --version "$RANCHER_VERSION" \
    --namespace cattle-system --create-namespace --set replicas=1,ingress.enabled=false,hostname=localhost \
    --set-file bootstrapPassword="$DIR/rancher.password" --wait --timeout 10m
  echo "kubectl --kubeconfig $DIR/admin.config -n cattle-system port-forward deploy/rancher 8443:443"
  echo "https://localhost:8443, user admin, password in $DIR/rancher.password"
}

# When "up" stops early there may be no cluster, or one that is not ready and refuses a
# kubeconfig (CREATING, FAILED), and then there is nothing to empty. An error of AWS is
# never taken for that.
cluster_answers() {
  local status
  if ! status="$(aws_ eks describe-cluster --name "$NAME" --query cluster.status --output text 2>&1)"; then
    [[ "$status" == *ResourceNotFoundException* ]] || die "cannot tell whether the cluster exists: $status"
    return 1
  fi
  status="${status##*$'\n'}" # without the warnings of the CLI
  case "$status" in
    ACTIVE | UPDATING) return 0 ;;
    CREATING | FAILED | DELETING) echo "The cluster is $status: Terraform deletes it without emptying it first."; return 1 ;;
    *) die "cannot tell whether the cluster works: $status" ;;
  esac
}

# What the cluster created in AWS and Terraform does not know: machines of Karpenter,
# volumes and load balancers. They go first, while the controllers that delete them still run.
empty_cluster() {
  [[ -s "$DIR/admin.config" ]] || admin_kubeconfig
  k get --raw /readyz >/dev/null || die "the API server does not answer. If the address of this machine changed, run plan (with the same -var) and up, and try again. To delete the lab without emptying the cluster first: SKIP_CLEANUP=1, and then delete in AWS what check lists"
  local karpenter; karpenter="$(k get crd nodepools.karpenter.sh --ignore-not-found -o name)"
  if [[ -n "$karpenter" ]]; then
    k delete nodepools.karpenter.sh --all --timeout=10m
    k wait --for=delete nodeclaims.karpenter.sh --all --timeout=10m
  fi
  # A node that lost contact never confirms that its pods ended, and its volumes stay
  # attached. This taint tells Kubernetes that the node will not come back.
  local node lost
  lost="$(k get nodes -o json | jq -r '.items[] | select(any(.status.conditions[]; .type == "Ready" and .status != "True")) | .metadata.name')"
  for node in $lost; do
    k taint node "$node" node.kubernetes.io/out-of-service=lab-deleted:NoExecute --overwrite
  done
  k get services -A -o json | jq -r '.items[] | select(.spec.type == "LoadBalancer") | "\(.metadata.namespace) \(.metadata.name)"' |
    while read -r ns name; do k -n "$ns" delete service "$name" --timeout=5m </dev/null; done
  k delete namespace triagem-lab triagem --ignore-not-found --timeout=8m
  local i volumes
  for ((i = 0; i < 36; i++)); do
    volumes="$(k get pv -o json | jq -r '.items[] | "\(.metadata.name) \(.spec.claimRef.namespace)/\(.spec.claimRef.name)"')"
    [[ -n "$volumes" ]] || return 0
    sleep 5
  done
  die "these volumes still exist. Delete their claims and run down again, or SKIP_CLEANUP=1 and delete them in AWS:"$'\n'"$volumes"
}

# Terraform does not know the keys, and AWS deletes no user that has one.
delete_keys() {
  local user="$NAME-person" answer owner key
  if ! answer="$(aws_ iam list-access-keys --user-name "$user" --query 'AccessKeyMetadata[].[UserName,AccessKeyId]' --output text 2>&1)"; then
    [[ "$answer" == *NoSuchEntity* ]] || die "cannot list the access keys of $user: $answer"
    return 0
  fi
  while read -r owner key; do # the other lines are warnings of the CLI
    if [[ "$owner" == "$user" ]]; then aws_ iam delete-access-key --user-name "$user" --access-key-id "$key" </dev/null; fi
  done <<<"$answer"
}

down() {
  local resources=''
  same_region
  same_account
  if [[ -f "$ROOT/hack/eks/terraform.tfstate" ]]; then
    tf init -input=false -lockfile=readonly >/dev/null
    resources="$(tf state list)"
  fi
  if [[ -n "$resources" ]]; then
    local works=no
    if [[ -z "${SKIP_CLEANUP:-}" ]] && cluster_answers; then works=yes; fi
    if [[ "$works" = yes ]]; then empty_cluster; fi # not in the condition above, where bash ignores errors
    delete_keys
    # Without AUTO_APPROVE=1, Terraform asks before it deletes. The address only fills in the variable.
    tf destroy -var "aws_profile=$AWS_PROFILE_NAME" -var "region=$REGION" -var allowed_cidr=203.0.113.7/32 ${AUTO_APPROVE:+-auto-approve}
  fi
  rm -f "$ROOT"/hack/eks/*.tfplan
  check # stops here if something is left, which may still need the kubeconfigs
  if [[ -d "$DIR" ]]; then
    rm -f "$DIR"/*.config "$DIR"/*.password "$DIR"/aws-config "$DIR"/aws-credentials "$DIR"/error
    rmdir "$DIR" 2>/dev/null || echo "$DIR has other files, and stays"
  fi
}

# Everything in the region that costs money, with any tag or none: what was forgotten may
# not have the tag of the lab. An error of AWS is never taken for an empty list.
check() {
  local left=0 out where
  same_region
  same_account
  where="$REGION, account $(account)"
  list() {
    local what="$1"; shift
    out="$(aws_ "$@" --output text)" || die "cannot list: $what"
    if [[ -n "$out" && "$out" != None ]]; then printf '%s:\n%s\n' "$what" "$out"; left=1; fi
  }
  list "EKS clusters" eks list-clusters --query 'clusters'
  list "instances" ec2 describe-instances --filters Name=instance-state-name,Values=pending,running,stopping,stopped \
    --query 'Reservations[].Instances[].[InstanceId,InstanceType,State.Name]'
  list "volumes" ec2 describe-volumes --query 'Volumes[].[VolumeId,Size,State]'
  list "snapshots" ec2 describe-snapshots --owner-ids self --query 'Snapshots[].[SnapshotId,VolumeSize]'
  list "public addresses" ec2 describe-addresses --query 'Addresses[].[AllocationId,PublicIp]'
  list "NAT gateways" ec2 describe-nat-gateways --filter Name=state,Values=pending,available --query 'NatGateways[].NatGatewayId'
  list "network interfaces" ec2 describe-network-interfaces --query 'NetworkInterfaces[].[NetworkInterfaceId,Status,Description]'
  list "load balancers" elbv2 describe-load-balancers --query 'LoadBalancers[].LoadBalancerName'
  list "classic load balancers" elb describe-load-balancers --query 'LoadBalancerDescriptions[].LoadBalancerName'
  list "image repositories" ecr describe-repositories --query 'repositories[].repositoryName'
  list "queues" sqs list-queues --query 'QueueUrls'
  list "log groups" logs describe-log-groups --query 'logGroups[].logGroupName'
  list "networks of the lab" ec2 describe-vpcs --filters "Name=tag:Project,Values=$NAME" --query 'Vpcs[].VpcId'
  list "users of the lab" iam list-users --query "Users[?starts_with(UserName, '$NAME')].UserName"
  if ((left)); then die "The above still exists in $where."; fi
  echo "Nothing left in $where."
}

cmd="${1:-}"; shift || true
case "$cmd" in
  plan) plan "$@" ;;
  up) up ;;
  access-key) access_key ;;
  apply) apply "${1:?file}" ;;
  stop-kubelet) stop_kubelet "${1:?node}" "${2:-20}" ;;
  webhook) webhook "$@" ;;
  karpenter) karpenter ;;
  rancher) rancher ;;
  down) down ;;
  check) check ;;
  *) die "usage: $0 plan|up|access-key|apply|stop-kubelet|webhook|karpenter|rancher|down|check" ;;
esac
