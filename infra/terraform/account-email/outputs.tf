output "queue_url" {
  value = module.account_email.queue_url
}

output "queue_arn" {
  value = module.account_email.queue_arn
}

output "dead_letter_queue_url" {
  value = module.account_email.dead_letter_queue_url
}

output "lambda_function_name" {
  value = module.account_email.lambda_function_name
}

output "lambda_function_arn" {
  value = module.account_email.lambda_function_arn
}
