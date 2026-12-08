# Account email infra

Provisions the SQS queue + Lambda that deliver account-creation and
password-reset emails (see `backend/cmd/lambda/account-email`). This is
separate from the existing `inspirate-email-notification-queue` /
`email-notification` lambda (task due-date reminders) — different message
shape, different templates, left untouched.

Unlike that existing lambda (manual console upload, see its README), this one
is managed by Terraform end to end.

## Build the Lambda package

Lambda runs on Amazon Linux; the binary must be cross-compiled and named
`bootstrap`, matching the `arm64` architecture set in `main.tf`:

```sh
cd backend
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -o ../infra/terraform/account-email/build/bootstrap ./cmd/lambda/account-email
```

Terraform zips that binary itself (`data.archive_file`), so there's no manual
`zip` step — just make sure the binary exists at `lambda_zip_path`
(`build/bootstrap` by default) before `terraform plan`/`apply`.

## Apply

```sh
cd infra/terraform/account-email
terraform init
export TF_VAR_resend_api_key=re_...
terraform plan \
  -var="sender_email=no-reply@inspirate.org" \
  -var="app_url=https://inspirate.org"
terraform apply # same -var flags
```

Emails go out through Resend's API, not SES (see
`backend/internal/data/resend/emailclient`). Before applying:

- `sender_email`'s domain must be verified in Resend (Domains → Add domain,
  then add the DNS records it shows). Once it is, any recipient can be
  emailed; until it is, sends fail with a 403 `validation_error` and the
  messages retry into the DLQ. `sender_email` can include a display name,
  e.g. `Inspirate <no-reply@inspirate.org>`.
- `resend_api_key` only needs **sending access**, ideally restricted to that
  domain.
- Each send uses the SQS message ID as Resend's `Idempotency-Key`, so a
  message SQS delivers twice within 24 hours is only emailed once.

No remote state backend is configured — this applies with local state until
one is wired up. Treat `terraform.tfstate` as sensitive (it contains the
Lambda's environment variables) and never commit it; the root `.gitignore`
already excludes `*.tfstate*`.

## After applying

Set the backend's `SQS_ACCOUNT_QUEUE_URL` env var (see
`backend/internal/config/sqs.go`) to this module's `queue_url` output, and
redeploy the backend so `CreateUser` and the password-reset endpoint start
enqueueing to it (see PR 3 / PR 4).

## Redeploying after a code change

Rebuild the binary (above), then:

```sh
terraform apply -var="sender_email=..." -var="app_url=..."   # with TF_VAR_resend_api_key set
```

`source_code_hash` picks up the change and updates the function in place.
