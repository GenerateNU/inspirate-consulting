package emailclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultBaseURL       = "https://api.resend.com"
	userAgent            = "go-email-client/1.0"
	maxIdempotencyKeyLen = 256
)

// EmailClient sends transactional email through Resend's REST API
type EmailClient struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

func NewEmailClient(apiKey string) (*EmailClient, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("emailclient: apiKey required")
	}
	return &EmailClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    defaultBaseURL,
		apiKey:     apiKey,
	}, nil
}

// NewEmailClientWithHTTP builds a client against a custom HTTP client and base
// URL, so tests can point it at a fake Resend server.
func NewEmailClientWithHTTP(httpClient *http.Client, baseURL, apiKey string) *EmailClient {
	return &EmailClient{httpClient: httpClient, baseURL: baseURL, apiKey: apiKey}
}

type Email struct {
	From           string   `json:"from"`
	To             []string `json:"to"`
	Subject        string   `json:"subject"`
	HTML           string   `json:"html,omitempty"`
	Text           string   `json:"text,omitempty"`
	ReplyTo        string   `json:"reply_to,omitempty"`
	IdempotencyKey string   `json:"-"`
}

type SendResult struct {
	ID string `json:"id"`
}

// APIError is a non-2xx response from Resend. Name is Resend's error type
// (e.g. "validation_error", "rate_limit_exceeded") and Message is its
// human-readable description.
type APIError struct {
	StatusCode int
	Name       string
	Message    string
}

func (e *APIError) Error() string {
	if e.Name == "" && e.Message == "" {
		return fmt.Sprintf("emailclient: status %d", e.StatusCode)
	}
	return fmt.Sprintf("emailclient: status %d: %s: %s", e.StatusCode, e.Name, e.Message)
}

type errorResponse struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

func (c *EmailClient) Send(ctx context.Context, email Email) (*SendResult, error) {
	if email.From == "" {
		return nil, fmt.Errorf("emailclient: from must not be empty")
	}
	if len(email.To) == 0 {
		return nil, fmt.Errorf("emailclient: at least one recipient required")
	}
	if email.Subject == "" {
		return nil, fmt.Errorf("emailclient: subject must not be empty")
	}
	if email.HTML == "" && email.Text == "" {
		return nil, fmt.Errorf("emailclient: html or text body required")
	}
	if len(email.IdempotencyKey) > maxIdempotencyKeyLen {
		return nil, fmt.Errorf("emailclient: idempotency key longer than %d characters", maxIdempotencyKeyLen)
	}

	body, err := json.Marshal(email)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/emails", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if email.IdempotencyKey != "" {
		req.Header.Set("Idempotency-Key", email.IdempotencyKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("emailclient: request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("emailclient: read response (status %d): %w", resp.StatusCode, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := &APIError{StatusCode: resp.StatusCode}
		var parsed errorResponse
		if json.Unmarshal(raw, &parsed) == nil && (parsed.Name != "" || parsed.Message != "") {
			apiErr.Name = parsed.Name
			apiErr.Message = parsed.Message
		} else {
			apiErr.Message = truncate(strings.TrimSpace(string(raw)), 200)
		}
		return nil, apiErr
	}

	var result SendResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, fmt.Errorf("emailclient: decode response: %w", err)
	}
	if result.ID == "" {
		return nil, fmt.Errorf("emailclient: success response had no id")
	}

	return &result, nil
}

// truncate shortens s to at most n bytes without splitting a UTF-8 character.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "..."
}
