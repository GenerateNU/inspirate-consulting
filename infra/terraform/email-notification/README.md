# Email notification infra

Provisions the SQS queue + Lambda that deliver task reminders (upcoming
deadline / overdue) and review-completed emails (see
`backend/cmd/lambda/email-notification`). Built on the shared
`../modules/email-lambda` module (also used by `account-email`), so most of
the actual resource definitions live there, not here.

This function and its queue already existed in AWS, created manually via the
console (see `../account-email/README.md`, which calls this one out as the
"left untouched" exception). This brings it under Terraform for the first
time by **importing** the existing resources rather than recreating them -
follow the import steps below before the first `plan`/`apply`, or Terraform
will try to create duplicates with conflicting names.

Unlike `account-email`, this Lambda is built for `x86_64`, not `arm64` -
match that when building the binary below.

## Build the Lambda package

```sh
cd backend
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o ../infra/terraform/email-notification/build/bootstrap ./cmd/lambda/email-notification
```

Terraform zips that binary itself, so there's no manual `zip` step - just
make sure the binary exists at `lambda_zip_path` (`build/bootstrap` by
default) before `terraform plan`/`apply`, including before the very first
import-time plan below.

## First-time setup: import the existing resources

Since everything now lives inside `module.email_notification`, that's the
prefix each import target needs - these aren't bare resource names anymore.

```sh
cd infra/terraform/email-notification
terraform init

terraform import module.email_notification.aws_sqs_queue.dlq \
  https://sqs.us-east-1.amazonaws.com/478867930449/inspirate-email-notification-dlq

terraform import module.email_notification.aws_sqs_queue.queue \
  https://sqs.us-east-1.amazonaws.com/478867930449/inspirate-email-notification-queue

terraform import module.email_notification.aws_iam_role.lambda \
  inspirate-email-notification-handler-role-6wz7xs73

terraform import module.email_notification.aws_iam_role_policy_attachment.basic_execution \
  "inspirate-email-notification-handler-role-6wz7xs73/arn:aws:iam::478867930449:policy/service-role/AWSLambdaBasicExecutionRole-12fdc125-da85-4806-8265-d222aee3592e"

terraform import 'module.email_notification.aws_iam_role_policy_attachment.extra["arn:aws:iam::aws:policy/service-role/AWSLambdaSQSQueueExecutionRole"]' \
  "inspirate-email-notification-handler-role-6wz7xs73/arn:aws:iam::aws:policy/service-role/AWSLambdaSQSQueueExecutionRole"

terraform import module.email_notification.aws_iam_role_policy.inline \
  inspirate-email-notification-handler-role-6wz7xs73:AllowSESSendEmail

terraform import module.email_notification.aws_lambda_function.this \
  inspirate-email-notification-handler

terraform import module.email_notification.aws_lambda_event_source_mapping.this \
  220cc0b5-0a0d-4076-a1b7-0d4d8da916fb
```

(The `extra` attachment uses a `for_each`, so its import address needs the
map key - that's the quoted `[...]` part, matching the ARN passed into
`additional_managed_policy_arns` in `main.tf`.)

After importing all 8, run a plan with the binary already built (above) and
the real sender email:

```sh
terraform plan \
  -var="sender_email=shawnelaq24@gmail.com" \
  -var="app_url=https://inspirateconsulting.netlify.app"
```

This should come back with a small, expected diff - the deployed function
has no `APP_URL` set at all today, so that addition is real, and
`source_code_hash` will differ once you've rebuilt the binary with the
redesigned templates. Everything else (queue settings, IAM role/policies,
timeout, memory, architecture) was pulled straight from the live resources,
so it should otherwise come back clean with no surprise replacements. If
anything else shows up wanting to be destroyed/recreated, stop and dig into
why before applying.

## Apply

```sh
terraform apply \
  -var="sender_email=shawnelaq24@gmail.com" \
  -var="app_url=https://inspirateconsulting.netlify.app"
```

No remote state backend is configured - this applies with local state until
one is wired up, same as `account-email`. Treat `terraform.tfstate` as
sensitive and never commit it; the root `.gitignore` already excludes
`*.tfstate*`.

## Redeploying after a code change

Rebuild the binary (above, remember `GOARCH=amd64`), then re-run `terraform
apply` with the same `-var` flags. `source_code_hash` picks up the change and
updates the function in place.
