variable "aws_region" {
  type    = string
  default = "us-east-1"
}

variable "name_prefix" {
  type    = string
  default = "inspirate"
}

variable "sender_email" {
  type = string
}

variable "app_url" {
  type = string
}

variable "lambda_zip_path" {
  type    = string
  default = "build/bootstrap"
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 10
}

variable "lambda_memory_size" {
  type    = number
  default = 128
}

variable "visibility_timeout_seconds" {
  type    = number
  default = 30
}

variable "message_retention_seconds" {
  type    = number
  default = 345600
}

variable "dlq_message_retention_seconds" {
  type    = number
  default = 345600
}

variable "max_receive_count" {
  type    = number
  default = 3
}

# The IAM role name the Lambda console originally generated for this
# function. Kept as the default so a plain `terraform import` + `plan`
# matches what's already deployed with no accidental rename/recreate.
variable "lambda_role_name" {
  type    = string
  default = "inspirate-email-notification-handler-role-6wz7xs73"
}

# The console-generated clone of AWSLambdaBasicExecutionRole already attached
# to that role (see the comment in main.tf). Kept as a variable, not a
# literal, so it's easy to point at the real managed policy later if wanted.
variable "basic_execution_policy_arn" {
  type    = string
  default = "arn:aws:iam::478867930449:policy/service-role/AWSLambdaBasicExecutionRole-12fdc125-da85-4806-8265-d222aee3592e"
}
