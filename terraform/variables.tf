variable "environment" {
  description = "homologacao or producao (D7: one function per environment)."
  type        = string

  validation {
    condition     = contains(["homologacao", "producao"], var.environment)
    error_message = "environment must be homologacao or producao."
  }
}

variable "aws_region" {
  description = "AWS region of the Learner Lab (proposal: us-east-1 — confirm in the lab)."
  type        = string
  default     = "us-east-1"
}

variable "package_path" {
  description = "Zip built by scripts/build.sh (binary named bootstrap, linux/arm64)."
  type        = string
  default     = "../build/function.zip"
}

variable "lab_role_name" {
  description = "IAM role the function runs as. The Learner Lab only allows LabRole (D1)."
  type        = string
  default     = "LabRole"
}

variable "state_bucket" {
  description = "S3 bucket holding the infrastructure states. When set, the subnets and the security group are read from automotive-workshop-infra-k8s and automotive-workshop-infra-db; when empty, pass them below."
  type        = string
  default     = ""
}

variable "cluster_state_key" {
  description = "State key of automotive-workshop-infra-k8s stacks/cluster."
  type        = string
  default     = "infra-k8s/cluster.tfstate"
}

variable "database_state_key" {
  description = "State key of automotive-workshop-infra-db."
  type        = string
  default     = "infra-db/database.tfstate"
}

variable "private_subnet_ids" {
  description = "Private subnets of the VPC (infra-k8s output private_subnet_ids). Used when state_bucket is empty."
  type        = list(string)
  default     = []
}

variable "lambda_security_group_id" {
  description = "Security group allowed into RDS (infra-db output lambda_security_group_id). Used when state_bucket is empty."
  type        = string
  default     = ""
}

variable "app_secret_name" {
  description = "Secrets Manager secret with JWT_SECRET (default automotive-workshop/<environment>/app, created by infra-k8s)."
  type        = string
  default     = ""
}

variable "database_secret_name" {
  description = "Secrets Manager secret with the read-only DATABASE_URL (default automotive-workshop/<environment>/database-lambda, created by infra-db)."
  type        = string
  default     = ""
}

variable "token_ttl" {
  description = "Customer token lifetime (D20: 1h)."
  type        = string
  default     = "1h"
}

variable "memory_size" {
  type    = number
  default = 128
}

variable "timeout_seconds" {
  type    = number
  default = 10
}

variable "log_retention_days" {
  type    = number
  default = 7
}
