terraform {
  required_version = ">= 1.12"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.75"
    }
  }
}

# allowed_account_ids: with the credentials of another account, Terraform stops before
# reading or creating anything.
provider "aws" {
  profile             = var.aws_profile
  region              = var.region
  allowed_account_ids = [var.account_id]

  default_tags {
    tags = { Project = local.name }
  }
}
