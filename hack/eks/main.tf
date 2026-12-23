# EKS lab: a small real cluster, created for a test session and deleted at the end of it.
# Use it through hack/eks-lab.sh, which also deletes what the cluster itself creates in
# AWS (volumes, machines of Karpenter) and Terraform does not know about.
#
# IT COSTS MONEY while it exists: the control plane, three nodes, their disks and their
# public addresses. docs/development.md has the steps.

locals {
  name = "triagem-lab"

  # Subnets in the order of module.vpc.public_subnets. "small" shares the zone of "a".
  a     = module.vpc.public_subnets[0]
  b     = module.vpc.public_subnets[1]
  small = module.vpc.public_subnets[2]

  # Two nodes in one zone, because an EBS volume only moves inside its zone, and a third
  # in another. The scenarios choose a group by the label triagem-lab/group.
  node_groups = merge(
    {
      zone-a = { subnet = local.a, nodes = 2 }
      zone-b = { subnet = local.b, nodes = 1 }
    },
    var.small_subnet ? { small = { subnet = local.small, nodes = 1 } } : {},
  )
}

# Zones where the control plane and the nodes can be. EKS refuses use1-az3, of
# us-east-1; other regions do not have it.
data "aws_availability_zones" "usable" {
  state            = "available"
  exclude_zone_ids = ["use1-az3"]

  filter {
    name   = "opt-in-status"
    values = ["opt-in-not-required"]
  }
}

data "aws_ec2_instance_type_offerings" "node" {
  location_type = "availability-zone"

  filter {
    name   = "instance-type"
    values = [var.instance_type]
  }
}

locals {
  zones = slice(sort(setintersection(
    data.aws_availability_zones.usable.names,
    data.aws_ec2_instance_type_offerings.node.locations,
  )), 0, 2)
}

# Only public subnets, so there is no NAT gateway to pay for. The nodes have a public
# address to download images, and their security group accepts nothing from the internet.
module "vpc" {
  source  = "terraform-aws-modules/vpc/aws"
  version = "6.9.0"

  name = local.name
  cidr = "10.0.0.0/16"
  azs  = local.zones

  # The /28 has 16 addresses, and AWS keeps 5 of them.
  public_subnets          = ["10.0.0.0/20", "10.0.16.0/20", "10.0.32.0/28"]
  public_subnet_names     = ["${local.name}-a", "${local.name}-b", "${local.name}-small"]
  map_public_ip_on_launch = true
  enable_nat_gateway      = false

  manage_default_security_group = false
  manage_default_network_acl    = false
  manage_default_route_table    = false
}

module "eks" {
  source  = "terraform-aws-modules/eks/aws"
  version = "21.30.2"

  name               = local.name
  kubernetes_version = var.kubernetes_version
  # Never the extended support, which costs six times more per hour.
  upgrade_policy = { support_type = "STANDARD" }

  vpc_id                   = module.vpc.vpc_id
  subnet_ids               = [local.a, local.b]
  control_plane_subnet_ids = [local.a, local.b]

  endpoint_public_access       = true
  endpoint_public_access_cidrs = [var.allowed_cidr]

  # No KMS key and no log group: both cost, and a key takes days to be deleted. EKS
  # encrypts the Secrets with a key of its own.
  create_kms_key              = false
  encryption_config           = null
  enabled_log_types           = []
  create_cloudwatch_log_group = false
  enable_irsa                 = false # the pods use Pod Identity

  # Without a version, each one is the newest for this Kubernetes. There is no default
  # StorageClass on purpose: a new EKS cluster has none.
  addons = {
    vpc-cni                = { before_compute = true }
    eks-pod-identity-agent = { before_compute = true }
    kube-proxy             = {}
    coredns                = {}
    aws-ebs-csi-driver = {
      pod_identity_association = [{
        role_arn        = aws_iam_role.pod["ebs-csi"].arn
        service_account = "ebs-csi-controller-sa"
      }]
    }
  }

  # Without the repair of EKS, a broken node stays as the test left it.
  eks_managed_node_groups = { for name, group in local.node_groups : name => {
    subnet_ids         = [group.subnet]
    instance_types     = [var.instance_type]
    min_size           = group.nodes
    max_size           = group.nodes
    desired_size       = group.nodes
    labels             = { "triagem-lab/group" = name }
    taints             = name == "small" ? { only = { key = "triagem-lab/small-subnet", value = "true", effect = "NO_SCHEDULE" } } : null
    node_repair_config = { enabled = false }
  } }

  # Karpenter finds the security group of its nodes by this tag.
  node_security_group_tags = { "karpenter.sh/discovery" = local.name }

  # Who creates the cluster is its admin; the roles below are the analysts.
  enable_cluster_creator_admin_permissions = true
  access_entries = {
    # Reads nothing by itself. deploy/rbac-impersonate.yaml lets the group use --impersonate.
    analyst = {
      principal_arn     = aws_iam_role.person["analyst"].arn
      kubernetes_groups = ["triagem:analysts"]
    }
    # The read policy of AWS: no nodes, no Secrets.
    view = {
      principal_arn = aws_iam_role.person["view"].arn
      policy_associations = {
        view = {
          policy_arn   = "arn:aws:eks::aws:cluster-access-policy/AmazonEKSViewPolicy"
          access_scope = { type = "cluster" }
        }
      }
    }
  }
}

module "karpenter" {
  count   = var.karpenter ? 1 : 0
  source  = "terraform-aws-modules/eks/aws//modules/karpenter"
  version = "21.30.2"

  cluster_name                  = module.eks.cluster_name
  node_iam_role_name            = "${local.name}-karpenter-node" # hack/eks/karpenter.yaml has this name
  node_iam_role_use_name_prefix = false
}
