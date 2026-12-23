output "cluster_name" {
  value = module.eks.cluster_name
}

output "region" {
  value = var.region
}

output "role_arns" {
  description = "Roles of the people who use the lab"
  value       = { for k, r in aws_iam_role.person : k => r.arn }
}

output "user_name" {
  value = aws_iam_user.person.name
}

output "registry" {
  description = "Takes the place of REGISTRY in hack/eks/scenarios/ecr.yaml"
  value       = split("/", aws_ecr_repository.app["app"].repository_url)[0]
}

output "karpenter_queue" {
  value = var.karpenter ? module.karpenter[0].queue_name : ""
}
