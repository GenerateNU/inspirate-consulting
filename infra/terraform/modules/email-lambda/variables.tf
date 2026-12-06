variable "function_name" {
  type = string
}

variable "queue_name" {
  type = string
}

variable "dlq_name" {
  type = string
}

variable "role_name" {
  type = string
}

# lambda console creates roles under /service-role/ instead of the default
# "/" - email-notification's role is one of those, so this has to stay
# overridable or importing it would force a replace just to "fix" the path.
variable "role_path" {
  type    = string
  default = "/"
}

# usually just the standard AWSLambdaBasicExecutionRole arn, but
# email-notification's role already had a console-generated clone of it
# attached before this was ever in terraform, so this stays overridable
# instead of hardcoded.
variable "basic_execution_policy_arn" {
  type    = string
  default = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# extra aws-managed policies to bolt on top of basic_execution, beyond what
# the module already grants itself via the inline policy. empty for most of
# these - email-notification is the one exception so far.
variable "additional_managed_policy_arns" {
  type    = list(string)
  default = []
}

variable "inline_policy_name" {
  type = string
}

# whatever this specific lambda needs beyond "consume my own queue" (which
# the module already grants automatically) - e.g. ses:SendEmail. same shape
# as a normal iam policy statement block.
variable "extra_policy_statements" {
  type    = list(any)
  default = []
}

variable "lambda_zip_path" {
  type    = string
  default = "build/bootstrap"
}

# leave this null and it'll default to the calling root module's own
# build/ dir - only set it if you need to match an exact pre-existing path
# (account-email does, so its move into this module doesn't force a
# pointless redeploy).
variable "lambda_zip_output_path" {
  type    = string
  default = null
}

# the Sid on the "consume my own queue" statement in the inline policy.
# purely cosmetic (doesn't change actual permissions), but account-email's
# original policy already had a specific one, so this stays overridable
# instead of forcing every caller onto the same generic name.
variable "consume_queue_sid" {
  type    = string
  default = "ConsumeQueue"
}

variable "architectures" {
  type    = list(string)
  default = ["arm64"]
}

variable "lambda_timeout_seconds" {
  type    = number
  default = 15
}

variable "lambda_memory_size" {
  type    = number
  default = 128
}

variable "environment_variables" {
  type = map(string)
}

variable "visibility_timeout_seconds" {
  type    = number
  default = 90
}

variable "message_retention_seconds" {
  type    = number
  default = 86400
}

variable "dlq_message_retention_seconds" {
  type    = number
  default = 1209600
}

variable "max_receive_count" {
  type    = number
  default = 5
}

# sqs's own default is 262144 (256kb) - email-notification's queues were set
# up by hand with the max 1mb instead, so this stays overridable to match.
variable "max_message_size" {
  type    = number
  default = 262144
}

variable "batch_size" {
  type    = number
  default = 10
}
