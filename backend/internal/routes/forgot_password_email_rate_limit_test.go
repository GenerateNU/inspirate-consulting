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
		ip := fmt.Sprintf("10.0.0.%d", i)
		assert.Equal(t, http.StatusOK, sendForgotPassword(t, app, "ada@example.com", ip), "request %d", i)
	}

	assert.Equal(t, http.StatusTooManyRequests, sendForgotPassword(t, app, "ada@example.com", "10.0.0.99"))
}

func TestForgotPasswordEmailLimit_IgnoresCaseAndWhitespace(t *testing.T) {
	t.Parallel()

	app := newForgotPasswordApp(t)

	sendForgotPassword(t, app, "ada@example.com", "10.0.0.1")
	sendForgotPassword(t, app, "ADA@example.com", "10.0.0.2")
	sendForgotPassword(t, app, " Ada@Example.com ", "10.0.0.3")

	assert.Equal(t, http.StatusTooManyRequests, sendForgotPassword(t, app, "ada@EXAMPLE.com", "10.0.0.4"))
}

func TestForgotPasswordEmailLimit_OtherEmailsAreNotBlocked(t *testing.T) {
	t.Parallel()

	app := newForgotPasswordApp(t)

	for i := 1; i <= 3; i++ {
		sendForgotPassword(t, app, "ada@example.com", fmt.Sprintf("10.0.0.%d", i))
	}

	assert.Equal(t, http.StatusOK, sendForgotPassword(t, app, "bob@example.com", "10.0.0.99"))
}
