# The CPF/CNPJ authentication function (F3-07, D19): Go on provided.al2023/arm64, inside the
# VPC so it reaches RDS, reading its two credentials from Secrets Manager at cold start.
# The API Gateway route and the invoke permission live in automotive-workshop-infra-k8s
# stacks/edge (D5), which reads this stack's outputs.

data "terraform_remote_state" "cluster" {
  count   = var.state_bucket == "" ? 0 : 1
  backend = "s3"
  config = {
    bucket = var.state_bucket
    key    = var.cluster_state_key
    region = var.aws_region
  }
}

data "terraform_remote_state" "database" {
  count   = var.state_bucket == "" ? 0 : 1
  backend = "s3"
  config = {
    bucket = var.state_bucket
    key    = var.database_state_key
    region = var.aws_region
  }
}

locals {
  name                 = "automotive-workshop-auth-${var.environment}"
  private_subnet_ids   = var.state_bucket == "" ? var.private_subnet_ids : data.terraform_remote_state.cluster[0].outputs.private_subnet_ids
  security_group_id    = var.state_bucket == "" ? var.lambda_security_group_id : data.terraform_remote_state.database[0].outputs.lambda_security_group_id
  app_secret_name      = var.app_secret_name != "" ? var.app_secret_name : "automotive-workshop/${var.environment}/app"
  database_secret_name = var.database_secret_name != "" ? var.database_secret_name : "automotive-workshop/${var.environment}/database-lambda"
}

data "aws_iam_role" "lab_role" {
  name = var.lab_role_name
}

data "aws_secretsmanager_secret" "app" {
  name = local.app_secret_name
}

data "aws_secretsmanager_secret" "database" {
  name = local.database_secret_name
}

resource "aws_cloudwatch_log_group" "function" {
  name              = "/aws/lambda/${local.name}"
  retention_in_days = var.log_retention_days
}

resource "aws_lambda_function" "auth" {
  function_name    = local.name
  description      = "Customer authentication by CPF/CNPJ (automotive-workshop)"
  role             = data.aws_iam_role.lab_role.arn
  runtime          = "provided.al2023"
  architectures    = ["arm64"]
  handler          = "bootstrap"
  filename         = var.package_path
  source_code_hash = filebase64sha256(var.package_path)
  memory_size      = var.memory_size
  timeout          = var.timeout_seconds

  environment {
    variables = {
      JWT_SECRET_ARN          = data.aws_secretsmanager_secret.app.arn
      DATABASE_URL_SECRET_ARN = data.aws_secretsmanager_secret.database.arn
      TOKEN_TTL               = var.token_ttl
    }
  }

  # Private subnets: the NAT gateway of infra-k8s gives the function its way to the
  # Secrets Manager endpoint; the security group is the one RDS accepts.
  vpc_config {
    subnet_ids         = local.private_subnet_ids
    security_group_ids = [local.security_group_id]
  }

  depends_on = [aws_cloudwatch_log_group.function]

  lifecycle {
    precondition {
      condition     = length(local.private_subnet_ids) > 0 && local.security_group_id != ""
      error_message = "Set state_bucket (to read infra-k8s/infra-db outputs) or private_subnet_ids and lambda_security_group_id."
    }
  }
}
