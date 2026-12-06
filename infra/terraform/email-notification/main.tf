terraform {
  required_version = ">= 1.5"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    archive = {
      source  = "hashicorp/archive"
      version = "~> 2.4"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

module "email_notification" {
  source = "../modules/email-lambda"

  function_name = "${var.name_prefix}-email-notification-handler"
  queue_name    = "${var.name_prefix}-email-notification-queue"
  dlq_name      = "${var.name_prefix}-email-notification-dlq"

  # this one was originally set up by hand through the lambda console, so
  # these three carry over its existing (slightly different) shape instead
  # of the module's defaults - see the readme for exactly what we're
  # importing and why.
  role_name                      = var.lambda_role_name
  role_path                      = "/service-role/"
  basic_execution_policy_arn     = var.basic_execution_policy_arn
  additional_managed_policy_arns = ["arn:aws:iam::aws:policy/service-role/AWSLambdaSQSQueueExecutionRole"]

  inline_policy_name = "AllowSESSendEmail"
  extra_policy_statements = [
    {
      Sid      = "AllowSESSendEmail"
      Effect   = "Allow"
      Action   = ["ses:SendEmail", "ses:SendRawEmail"]
      Resource = "*"
    },
  ]

  lambda_zip_path = var.lambda_zip_path
  architectures   = ["x86_64"]

  environment_variables = {
    SENDER_EMAIL = var.sender_email
    APP_URL      = var.app_url
  }

  lambda_timeout_seconds        = var.lambda_timeout_seconds
  lambda_memory_size            = var.lambda_memory_size
  visibility_timeout_seconds    = var.visibility_timeout_seconds
  message_retention_seconds     = var.message_retention_seconds
  dlq_message_retention_seconds = var.dlq_message_retention_seconds
  max_receive_count             = var.max_receive_count
}
