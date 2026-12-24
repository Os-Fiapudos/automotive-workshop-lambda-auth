terraform {
  required_version = ">= 1.16"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "6.75.0"
    }
  }

  # Partial configuration: the pipeline passes bucket, key (lambda-auth/<env>.tfstate) and
  # region with -backend-config (README, "Deploy"). `terraform init -backend=false` for
  # validation needs none of it.
  backend "s3" {}
}

provider "aws" {
  region = var.aws_region

  default_tags {
    tags = {
      project     = "automotive-workshop"
      component   = "lambda-auth"
      environment = var.environment
      managed-by  = "terraform"
    }
  }
}
