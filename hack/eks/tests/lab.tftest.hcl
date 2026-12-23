# Plans the lab with a simulated AWS: no account, no credentials and no cost.
# terraform -chdir=hack/eks test

mock_provider "aws" {
  mock_data "aws_availability_zones" {
    defaults = { names = ["us-east-2a", "us-east-2b", "us-east-2c"] }
  }
  mock_data "aws_ec2_instance_type_offerings" {
    defaults = { locations = ["us-east-2c", "us-east-2b", "us-east-2f"] }
  }
  mock_data "aws_iam_policy_document" {
    defaults = { json = "{\"Version\":\"2012-10-17\",\"Statement\":[]}" }
  }
  mock_data "aws_partition" {
    defaults = { partition = "aws", dns_suffix = "amazonaws.com" }
  }
  mock_data "aws_caller_identity" {
    defaults = { account_id = "111122223333", arn = "arn:aws:iam::111122223333:user/someone" }
  }
  mock_data "aws_iam_session_context" {
    defaults = { issuer_arn = "arn:aws:iam::111122223333:user/someone" }
  }
  mock_data "aws_ssm_parameter" {
    defaults = { value = "1.37.0-20261201", insecure_value = "1.37.0-20261201" }
  }
}

variables {
  account_id   = "111122223333"
  allowed_cidr = "203.0.113.7/32"
}

run "default" {
  command = plan

  assert {
    condition     = local.zones == tolist(["us-east-2b", "us-east-2c"])
    error_message = "Two zones that have both the control plane and the instance type: ${jsonencode(local.zones)}"
  }
  assert {
    condition     = length(module.vpc.natgw_ids) == 0
    error_message = "A NAT gateway costs money and the lab does not need it."
  }
  assert {
    condition     = toset(keys(module.eks.eks_managed_node_groups)) == toset(["zone-a", "zone-b"])
    error_message = "Node groups: ${jsonencode(keys(module.eks.eks_managed_node_groups))}"
  }
  assert {
    condition     = aws_iam_user.person.name == "triagem-lab-person" && aws_iam_user.person.force_destroy == false
    error_message = "hack/eks-lab.sh down deletes the keys of triagem-lab-person. With force_destroy, Terraform makes a call that the free plan of AWS denies."
  }
  assert {
    condition     = length(module.karpenter) == 0 && length(aws_iam_role_policy_attachment.ebs_csi) == 1
    error_message = "By default, no Karpenter, and an EBS driver that works."
  }
}

run "every_part" {
  command = plan

  variables {
    small_subnet        = true
    karpenter           = true
    ebs_csi_permissions = false
  }

  assert {
    condition     = toset(keys(module.eks.eks_managed_node_groups)) == toset(["zone-a", "zone-b", "small"])
    error_message = "Node groups: ${jsonencode(keys(module.eks.eks_managed_node_groups))}"
  }
  assert {
    condition     = length(module.karpenter) == 1 && length(aws_iam_role_policy_attachment.ebs_csi) == 0
    error_message = "Karpenter on, and the EBS driver without permissions."
  }
}

run "open_to_the_internet" {
  command = plan

  variables {
    allowed_cidr = "0.0.0.0/0"
  }

  expect_failures = [var.allowed_cidr]
}

run "not_an_account" {
  command = plan

  variables {
    account_id = "my-account"
  }

  expect_failures = [var.account_id]
}

run "open_to_a_network" {
  command = plan

  variables {
    allowed_cidr = "203.0.113.0/24"
  }

  expect_failures = [var.allowed_cidr]
}
