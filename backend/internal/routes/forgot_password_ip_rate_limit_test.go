package routes

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestForgotPasswordIPLimit_BlocksAfterTenRequests(t *testing.T) {
	t.Parallel()

	app := newForgotPasswordApp(t)

	for i := 1; i <= 10; i++ {
		email := fmt.Sprintf("student%d@example.com", i)
		assert.Equal(t, http.StatusOK, sendForgotPassword(t, app, email, "1.1.1.1"), "request %d", i)
	}

	assert.Equal(t, http.StatusTooManyRequests, sendForgotPassword(t, app, "another@example.com", "1.1.1.1"))
}

func TestForgotPasswordIPLimit_OtherIPsAreNotBlocked(t *testing.T) {
	t.Parallel()

	app := newForgotPasswordApp(t)

	for i := 1; i <= 10; i++ {
		sendForgotPassword(t, app, fmt.Sprintf("student%d@example.com", i), "1.1.1.1")
	}

	assert.Equal(t, http.StatusOK, sendForgotPassword(t, app, "another@example.com", "2.2.2.2"))
}

func TestForgotPasswordIPLimit_FakeForwardedForEntryDoesNotBypass(t *testing.T) {
	t.Parallel()

	app := newForgotPasswordApp(t)

	for i := 1; i <= 10; i++ {
		sendForgotPassword(t, app, fmt.Sprintf("student%d@example.com", i), "1.1.1.1")
	}

	assert.Equal(t, http.StatusTooManyRequests, sendForgotPassword(t, app, "another@example.com", "9.9.9.9, 1.1.1.1"))
}
