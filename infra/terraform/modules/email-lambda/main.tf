# shared shape for our "sqs -> go lambda -> ses" email senders. account-email
# and email-notification both look like this, just with different names,
# sizes, and permissions, so pulling it out here instead of copy-pasting it
# twice (and then a third time whenever we add another one of these).

resource "aws_sqs_queue" "dlq" {
  name                      = var.dlq_name
  message_retention_seconds = var.dlq_message_retention_seconds
  max_message_size          = var.max_message_size

  # email-notification's real queues are stuck at 1048576 from whenever they
  # got created by hand - that's above what the provider will even let us
  # set (1024-262144 is the current valid range), so there's no config value
  # that matches it. ignoring drift here instead of fighting a value we
  # can't actually write.
  lifecycle {
    ignore_changes = [max_message_size]
  }
}

resource "aws_sqs_queue" "queue" {
  name                       = var.queue_name
  visibility_timeout_seconds = var.visibility_timeout_seconds
  message_retention_seconds  = var.message_retention_seconds
  max_message_size           = var.max_message_size

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.dlq.arn
    maxReceiveCount     = var.max_receive_count
  })

  lifecycle {
    ignore_changes = [max_message_size]
  }
}

# terraform zips the binary itself, so there's no separate zip step - just
# make sure the bootstrap binary is already built at lambda_zip_path.
#
# output_path defaults to the caller's own directory (path.root), not this
# module's - account-email overrides it anyway to keep its exact original
# zip path/filename, so moving it into the module doesn't force a pointless
# redeploy just because the file moved.
locals {
  zip_output_path = coalesce(var.lambda_zip_output_path, "${path.root}/build/${var.function_name}.zip")
}

data "archive_file" "lambda" {
  type        = "zip"
  source_file = var.lambda_zip_path
  output_path = local.zip_output_path
}

resource "aws_iam_role" "lambda" {
  name = var.role_name
  path = var.role_path

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "lambda.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy_attachment" "basic_execution" {
  role       = aws_iam_role.lambda.name
  policy_arn = var.basic_execution_policy_arn
}

# only email-notification needs this one (it leans on the aws-managed sqs
# policy instead of a tighter scoped one) - account-email just leaves this
# empty.
resource "aws_iam_role_policy_attachment" "extra" {
  for_each   = toset(var.additional_managed_policy_arns)
  role       = aws_iam_role.lambda.name
  policy_arn = each.value
}

# every one of these lambdas needs to consume its own queue, so that
# statement's built in here instead of making every caller repeat it.
# extra_policy_statements is where the caller bolts on whatever's actually
# different for them (ses send permissions, etc).
resource "aws_iam_role_policy" "inline" {
  name = var.inline_policy_name
  role = aws_iam_role.lambda.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = concat([
      {
        Sid      = var.consume_queue_sid
        Effect   = "Allow"
        Action   = ["sqs:ReceiveMessage", "sqs:DeleteMessage", "sqs:GetQueueAttributes"]
        Resource = aws_sqs_queue.queue.arn
      }
    ], var.extra_policy_statements)
  })
}

resource "aws_lambda_function" "this" {
  function_name = var.function_name
  role          = aws_iam_role.lambda.arn

  filename         = data.archive_file.lambda.output_path
  source_code_hash = data.archive_file.lambda.output_base64sha256

  handler       = "bootstrap"
  runtime       = "provided.al2023"
  architectures = var.architectures
  timeout       = var.lambda_timeout_seconds
  memory_size   = var.lambda_memory_size

  environment {
    variables = var.environment_variables
  }
}

resource "aws_lambda_event_source_mapping" "this" {
  event_source_arn = aws_sqs_queue.queue.arn
  function_name    = aws_lambda_function.this.arn
  batch_size       = var.batch_size
}
