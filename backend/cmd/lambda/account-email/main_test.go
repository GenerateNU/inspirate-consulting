package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/data/resend/emailclient"
	"inspirate-consulting/internal/models"
)

type sentEmail struct {
	idempotencyKey string
	body           map[string]any
}

// useFakeResend points the package-level client at a fake Resend server that
// replies with status and records every request it gets.
func useFakeResend(t *testing.T, status int) *[]sentEmail {
	t.Helper()
	var sent []sentEmail
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		sent = append(sent, sentEmail{idempotencyKey: r.Header.Get("Idempotency-Key"), body: body})
		w.WriteHeader(status)
		if status == http.StatusOK {
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "resend-id"})
		} else {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": "validation_error", "message": "domain not verified"})
		}
	}))
	t.Cleanup(server.Close)

	prevClient, prevSender, prevURL := emailClient, senderEmail, appURL
	t.Cleanup(func() { emailClient, senderEmail, appURL = prevClient, prevSender, prevURL })
	emailClient = emailclient.NewEmailClientWithHTTP(server.Client(), server.URL, "re_test_key")
	senderEmail = "Inspirate <no-reply@example.com>"
	appURL = "https://app.example.com"

	return &sent
}

func sqsRecord(t *testing.T, messageID string, n models.AccountEmailNotificationRequestBody) events.SQSMessage {
	t.Helper()
	body, err := json.Marshal(n)
	require.NoError(t, err)
	return events.SQSMessage{MessageId: messageID, Body: string(body)}
}

func TestHandler_SendsEachRecordThroughResend(t *testing.T) {
	sent := useFakeResend(t, http.StatusOK)

	err := Handler(context.Background(), events.SQSEvent{Records: []events.SQSMessage{
		sqsRecord(t, "msg-1", models.AccountEmailNotificationRequestBody{
			UserEmail: "ada@example.com", Name: "Ada", TempPassword: "Xk9mPq2Lz", EmailType: models.AccountCreated,
		}),
		sqsRecord(t, "msg-2", models.AccountEmailNotificationRequestBody{
			UserEmail: "grace@example.com", Name: "Grace", TempPassword: "Vb7qRt3Wy", EmailType: models.PasswordReset,
		}),
	}})
	require.NoError(t, err)
	require.Len(t, *sent, 2)

	first := (*sent)[0]
	assert.Equal(t, "msg-1", first.idempotencyKey, "SQS message ID should be the idempotency key")
	assert.Equal(t, "Inspirate <no-reply@example.com>", first.body["from"])
	assert.Equal(t, []any{"ada@example.com"}, first.body["to"])
	assert.Contains(t, first.body["subject"], "Welcome")
	assert.Contains(t, first.body["html"], "Xk9mPq2Lz")
	assert.Contains(t, first.body["html"], "https://app.example.com/login")

	second := (*sent)[1]
	assert.Equal(t, "msg-2", second.idempotencyKey)
	assert.Equal(t, []any{"grace@example.com"}, second.body["to"])
	assert.Contains(t, second.body["subject"], "reset")
}

func TestHandler_ReturnsErrorWhenResendRejects(t *testing.T) {
	useFakeResend(t, http.StatusForbidden)

	err := Handler(context.Background(), events.SQSEvent{Records: []events.SQSMessage{
		sqsRecord(t, "msg-1", models.AccountEmailNotificationRequestBody{
			UserEmail: "ada@example.com", Name: "Ada", TempPassword: "Xk9mPq2Lz", EmailType: models.AccountCreated,
		}),
	}})

	var apiErr *emailclient.APIError
	require.ErrorAs(t, err, &apiErr, "error should surface so SQS retries the message")
	assert.Equal(t, http.StatusForbidden, apiErr.StatusCode)
}

func TestHandler_ReturnsErrorOnMalformedBody(t *testing.T) {
	sent := useFakeResend(t, http.StatusOK)

	err := Handler(context.Background(), events.SQSEvent{Records: []events.SQSMessage{
		{MessageId: "msg-1", Body: "not json"},
	}})

	assert.Error(t, err)
	assert.Empty(t, *sent, "nothing should be sent for an unparseable message")
}
