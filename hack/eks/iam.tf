# The people who use the lab: two roles, and a user with an access key that can only
# become one of them, as in a team without SSO. Terraform does not create the key,
# because it would stay in the state: hack/eks-lab.sh access-key does.

resource "aws_iam_role" "person" {
  for_each = toset(["analyst", "view"])

  name                 = "${local.name}-${each.key}"
  max_session_duration = 3600
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Action    = "sts:AssumeRole"
      Principal = { AWS = "arn:aws:iam::${var.account_id}:root" }
    }]
  })
}

# What "aws eks update-kubeconfig" needs. The rest is up to the cluster.
resource "aws_iam_role_policy" "describe_cluster" {
  for_each = aws_iam_role.person

  name = "describe-cluster"
  role = each.value.name
  policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Action = "eks:DescribeCluster", Resource = module.eks.cluster_arn }]
  })
}

resource "aws_iam_user" "person" {
  name          = "${local.name}-person"
  force_destroy = false # with true, Terraform calls iam:DeleteLoginProfile, which the free plan denies. hack/eks-lab.sh down deletes the keys
}

resource "aws_iam_user_policy" "assume" {
  name = "assume-the-roles-of-the-lab"
  user = aws_iam_user.person.name
  policy = jsonencode({
    Version   = "2012-10-17"
    Statement = [{ Effect = "Allow", Action = "sts:AssumeRole", Resource = [for r in aws_iam_role.person : r.arn] }]
  })
}

# Roles of pods, given by Pod Identity.
resource "aws_iam_role" "pod" {
  for_each = toset(["ebs-csi", "app"])

  name = "${local.name}-${each.key}"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Action    = ["sts:AssumeRole", "sts:TagSession"]
      Principal = { Service = "pods.eks.amazonaws.com" }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "ebs_csi" {
  count = var.ebs_csi_permissions ? 1 : 0

  role       = aws_iam_role.pod["ebs-csi"].name
  policy_arn = "arn:aws:iam::aws:policy/AmazonEBSCSIDriverPolicyV2"
}

# The application of the pod-identity scenario: it has a role, and the role allows nothing.
resource "aws_eks_pod_identity_association" "app" {
  cluster_name    = module.eks.cluster_name
  namespace       = "triagem-lab"
  service_account = "aws-app"
  role_arn        = aws_iam_role.pod["app"].arn
}

# Images of the ecr scenario. Both are empty: one answers that the tag does not exist, the
# other refuses the nodes before that.
resource "aws_ecr_repository" "app" {
  for_each = toset(["app", "denied"])

  name         = "${local.name}/${each.key}"
  force_delete = true
}

resource "aws_ecr_repository_policy" "denied" {
  repository = aws_ecr_repository.app["denied"].name
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Sid       = "NobodyPulls"
      Effect    = "Deny"
      Principal = "*"
      Action    = ["ecr:BatchGetImage", "ecr:GetDownloadUrlForLayer", "ecr:BatchCheckLayerAvailability"]
    }]
  })
}
