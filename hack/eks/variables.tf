variable "account_id" {
  description = "The AWS account of the lab. A personal one, only for tests: never the one of a company or a customer"
  type        = string

  validation {
    condition     = can(regex("^[0-9]{12}$", var.account_id))
    error_message = "The account ID has 12 digits."
  }
}

variable "allowed_cidr" {
  description = "The only address that reaches the API server from the internet, e.g. 203.0.113.7/32. hack/eks-lab.sh fills it in"
  type        = string

  validation {
    condition     = can(cidrhost(var.allowed_cidr, 0)) && endswith(var.allowed_cidr, "/32")
    error_message = "Use one IPv4 address, with /32."
  }
}

variable "aws_profile" {
  description = "Profile of the AWS CLI, only for the lab"
  type        = string
  default     = "triagem-lab"
}

variable "region" {
  description = "The new sign-up of AWS chooses the only region of the account by the country, and this is the one of Brazil. hack/eks-lab.sh has the same default"
  type        = string
  default     = "us-east-2"
}

variable "kubernetes_version" {
  type    = string
  default = "1.37"
}

variable "instance_type" {
  description = "Of every node. In the free plan of AWS only some types start: aws ec2 describe-instance-types --filters Name=free-tier-eligible,Values=true"
  type        = string
  default     = "m7i-flex.large"
}

# The parts below are off until a test needs them.

variable "small_subnet" {
  description = "Adds a node in a subnet with 11 addresses, for pods that get no IP"
  type        = bool
  default     = false
}

variable "karpenter" {
  description = "Adds the roles and the queue Karpenter needs. hack/eks-lab.sh karpenter installs it"
  type        = bool
  default     = false
}

variable "ebs_csi_permissions" {
  description = "false takes the AWS permissions from the EBS driver, for a claim whose volume cannot be created. Turn it on again before deleting the lab: without them the driver deletes no volume"
  type        = bool
  default     = true
}
