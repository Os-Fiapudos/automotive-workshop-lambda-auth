# Consumed by automotive-workshop-infra-k8s stacks/edge (the API Gateway route and the
# lambda permission — D5).
output "function_name" {
  value = aws_lambda_function.auth.function_name
}

output "function_arn" {
  value = aws_lambda_function.auth.arn
}

output "invoke_arn" {
  value = aws_lambda_function.auth.invoke_arn
}
