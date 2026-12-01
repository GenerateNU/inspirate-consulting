package routes

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestForgotPasswordEmailLimit_BlocksAfterThreeRequestsFromAnyIP(t *testing.T) {
	t.Parallel()

	app := newForgotPasswordApp(t)
	for i := 1; i <= 3; i++ {
		assert.Equal(t, http.StatusOK, sendForgotPassword(t, app, "ada@example.com", fmt.Sprintf("10.0.0.%d", i)))
	}

	assert.Equal(t, http.StatusTooManyRequests, sendForgotPassword(t, app, "ada@example.com", "10.0.0.99"))
	assert.Equal(t, http.StatusOK, sendForgotPassword(t, app, "bob@example.com", "10.0.0.99"), "other emails keep their own limit")
}

func TestForgotPasswordEmailLimit_IsCaseSensitive(t *testing.T) {
	t.Parallel()

	app := newForgotPasswordApp(t)
	for i := 1; i <= 3; i++ {
		sendForgotPassword(t, app, "ada@example.com", fmt.Sprintf("10.0.0.%d", i))
	}

	assert.Equal(t, http.StatusOK, sendForgotPassword(t, app, "ADA@example.com", "10.0.0.4"), "different case is a different email")
	assert.Equal(t, http.StatusTooManyRequests, sendForgotPassword(t, app, " ada@example.com ", "10.0.0.5"), "surrounding spaces are trimmed")
}
