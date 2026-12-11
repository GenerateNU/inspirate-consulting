package emailclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testAPIKey = "re_test_key"

func validEmail() Email {
	return Email{
		From:    "Inspirate <no-reply@example.com>",
		To:      []string{"student@example.com"},
		Subject: "Welcome",
		HTML:    "<p>hi</p>",
	}
}

func errorBody(status int, name, message string) map[string]any {
	return map[string]any{"statusCode": status, "name": name, "message": message}
}

// newTestServer starts a fake Resend API that replies with the given status and JSON body,
// and hands each request it receives to inspect (if non-nil).
func newTestServer(t *testing.T, status int, body any, inspect func(r *http.Request)) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if inspect != nil {
			inspect(r)
		}
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(server.Close)
	return server
}

func newTestClient(server *httptest.Server) *EmailClient {
	return NewEmailClientWithHTTP(server.Client(), server.URL, testAPIKey)
}

func TestNewEmailClient_MissingAPIKey(t *testing.T) {
	client, err := NewEmailClient("")
	assert.Error(t, err)
	assert.Nil(t, client)
}

func TestNewEmailClient_Success(t *testing.T) {
	client, err := NewEmailClient(testAPIKey)
	require.NoError(t, err)
	assert.Equal(t, defaultBaseURL, client.baseURL)
	assert.Equal(t, testAPIKey, client.apiKey)
}

func TestSend_Success(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotContentType, gotUserAgent, gotIdempotencyKey string
	var gotBody map[string]any

	server := newTestServer(t, http.StatusOK, map[string]any{"id": "49a3999c-0ce1-4ea6-ab68-afcd6dc2e794"}, func(r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		gotUserAgent = r.Header.Get("User-Agent")
		gotIdempotencyKey = r.Header.Get("Idempotency-Key")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
	})

	email := validEmail()
	email.IdempotencyKey = "sqs-message-123"
	result, err := newTestClient(server).Send(context.Background(), email)
	require.NoError(t, err)

	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "/emails", gotPath)
	assert.Equal(t, "Bearer "+testAPIKey, gotAuth)
	assert.Equal(t, "application/json", gotContentType)
	assert.NotEmpty(t, gotUserAgent, "resend rejects requests without a User-Agent")
	assert.Equal(t, "sqs-message-123", gotIdempotencyKey)

	assert.Equal(t, "Inspirate <no-reply@example.com>", gotBody["from"])
	assert.Equal(t, []any{"student@example.com"}, gotBody["to"])
	assert.Equal(t, "Welcome", gotBody["subject"])
	assert.Equal(t, "<p>hi</p>", gotBody["html"])
	assert.NotContains(t, gotBody, "text", "empty text should be omitted so resend generates it")
	assert.NotContains(t, gotBody, "reply_to", "empty reply_to should be omitted")
	assert.NotContains(t, gotBody, "IdempotencyKey", "idempotency key belongs in a header, not the body")

	assert.Equal(t, "49a3999c-0ce1-4ea6-ab68-afcd6dc2e794", result.ID)
}

func TestSend_NoIdempotencyKeyHeaderWhenUnset(t *testing.T) {
	var sawHeader bool
	server := newTestServer(t, http.StatusOK, map[string]any{"id": "abc"}, func(r *http.Request) {
		_, sawHeader = r.Header["Idempotency-Key"]
	})

	_, err := newTestClient(server).Send(context.Background(), validEmail())
	require.NoError(t, err)
	assert.False(t, sawHeader)
}

func TestSend_APIError(t *testing.T) {
	cases := []struct {
		name   string
		status int
		errNm  string
		msg    string
	}{
		{"unverified domain", http.StatusForbidden, "validation_error", "The example.com domain is not verified."},
		{"rate limited", http.StatusTooManyRequests, "rate_limit_exceeded", "Too many requests."},
		{"daily quota", http.StatusTooManyRequests, "daily_quota_exceeded", "You have reached your daily email sending quota."},
		{"server error", http.StatusInternalServerError, "application_error", "An unexpected error occurred."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := newTestServer(t, tc.status, errorBody(tc.status, tc.errNm, tc.msg), nil)

			result, err := newTestClient(server).Send(context.Background(), validEmail())
			assert.Nil(t, result)

			var apiErr *APIError
			require.True(t, errors.As(err, &apiErr), "expected *APIError, got %T", err)
			assert.Equal(t, tc.status, apiErr.StatusCode)
			assert.Equal(t, tc.errNm, apiErr.Name)
			assert.Equal(t, tc.msg, apiErr.Message)
		})
	}
}

func TestSend_NonJSONErrorKeepsSnippet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>bad gateway</html>"))
	}))
	t.Cleanup(server.Close)

	_, err := newTestClient(server).Send(context.Background(), validEmail())

	var apiErr *APIError
	require.True(t, errors.As(err, &apiErr))
	assert.Equal(t, http.StatusBadGateway, apiErr.StatusCode)
	assert.Contains(t, apiErr.Message, "bad gateway")
}

func TestSend_SuccessWithoutIDIsAnError(t *testing.T) {
	server := newTestServer(t, http.StatusOK, map[string]any{}, nil)

	_, err := newTestClient(server).Send(context.Background(), validEmail())
	assert.Error(t, err)
}

func TestSend_ValidatesInputWithoutCallingAPI(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(e *Email)
	}{
		{"missing from", func(e *Email) { e.From = "" }},
		{"missing recipients", func(e *Email) { e.To = nil }},
		{"missing subject", func(e *Email) { e.Subject = "" }},
		{"missing body", func(e *Email) { e.HTML = ""; e.Text = "" }},
		{"idempotency key too long", func(e *Email) { e.IdempotencyKey = strings.Repeat("k", maxIdempotencyKeyLen+1) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			server := newTestServer(t, http.StatusOK, map[string]any{"id": "abc"}, func(*http.Request) { called = true })

			email := validEmail()
			tc.mutate(&email)
			_, err := newTestClient(server).Send(context.Background(), email)

			assert.Error(t, err)
			assert.False(t, called, "API should not be called for invalid input")
		})
	}
}

func TestTruncate(t *testing.T) {
	assert.Equal(t, "short", truncate("short", 10))
	assert.Equal(t, "abc...", truncate("abcdef", 3))
	// "é" is two bytes; cutting at byte 2 would split it, so it backs off to byte 1.
	got := truncate("aébc", 2)
	assert.Equal(t, "a...", got)
	assert.True(t, utf8.ValidString(got))
}
