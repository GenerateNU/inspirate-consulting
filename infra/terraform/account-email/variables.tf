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

# a resend api key with "sending access" is enough. pass it with
# TF_VAR_resend_api_key rather than a tfvars file so it stays out of git.
variable "resend_api_key" {
  type      = string
  sensitive = true
}

variable "lambda_zip_path" {
  type    = string
  default = "build/bootstrap"
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 15
}

variable "visibility_timeout_seconds" {
  type    = number
  default = 90
}

variable "message_retention_seconds" {
  type    = number
  default = 86400
}
