output "queue_url" {
  value = module.email_notification.queue_url
}

output "queue_arn" {
  value = module.email_notification.queue_arn
}

output "dead_letter_queue_url" {
  value = module.email_notification.dead_letter_queue_url
}

output "lambda_function_name" {
  value = module.email_notification.lambda_function_name
}

output "lambda_function_arn" {
  value = module.email_notification.lambda_function_arn
}
