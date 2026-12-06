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

# these just point the existing resources at their new home inside the
# shared module - nothing here actually changes in aws, it's purely a state
# reshuffle so `plan` should come back clean.
moved {
  from = data.archive_file.account_email_lambda
  to   = module.account_email.data.archive_file.lambda
}
moved {
  from = aws_sqs_queue.account_email_dlq
  to   = module.account_email.aws_sqs_queue.dlq
}
moved {
  from = aws_sqs_queue.account_email
  to   = module.account_email.aws_sqs_queue.queue
}
moved {
  from = aws_iam_role.account_email_lambda
  to   = module.account_email.aws_iam_role.lambda
}
moved {
  from = aws_iam_role_policy_attachment.basic_execution
  to   = module.account_email.aws_iam_role_policy_attachment.basic_execution
}
moved {
  from = aws_iam_role_policy.account_email_lambda
  to   = module.account_email.aws_iam_role_policy.inline
}
moved {
  from = aws_lambda_function.account_email
  to   = module.account_email.aws_lambda_function.this
}
moved {
  from = aws_lambda_event_source_mapping.account_email
  to   = module.account_email.aws_lambda_event_source_mapping.this
}

module "account_email" {
  source = "../modules/email-lambda"

  function_name = "${var.name_prefix}-account-email-lambda"
  queue_name    = "${var.name_prefix}-account-email-queue"
  dlq_name      = "${var.name_prefix}-account-email-queue-dlq"
  role_name     = "${var.name_prefix}-account-email-lambda-role"

  inline_policy_name = "${var.name_prefix}-account-email-lambda-policy"
  consume_queue_sid  = "ConsumeAccountEmailQueue"
  extra_policy_statements = [
    {
      Sid      = "SendAccountEmail"
      Effect   = "Allow"
      Action   = ["ses:SendEmail", "ses:SendRawEmail"]
      Resource = "*"
    },
  ]

  # keeps the zip at its original path/filename so moving this into the
  # shared module doesn't force a pointless redeploy of unchanged code.
  lambda_zip_path        = var.lambda_zip_path
  lambda_zip_output_path = "${path.module}/build/account-email.zip"
  architectures          = ["arm64"]

  environment_variables = {
    SENDER_EMAIL = var.sender_email
    APP_URL      = var.app_url
  }

  lambda_timeout_seconds     = var.lambda_timeout_seconds
  visibility_timeout_seconds = var.visibility_timeout_seconds
  message_retention_seconds  = var.message_retention_seconds
}
