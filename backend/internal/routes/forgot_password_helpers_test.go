package routes

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newForgotPasswordApp(t *testing.T) *fiber.App {
	t.Helper()

	repo := mocks.NewUserRepository(t)
	repo.On("FetchUserByEmail", mock.Anything, mock.Anything).
		Return(nil, errs.NotFound("user", "email", "test")).Maybe()

	app, _, err := SetupApp(config.Config{TestMode: true}, &data.Repository{User: repo}, nil, nil)
	require.NoError(t, err)
	return app
}

func sendForgotPassword(t *testing.T, app *fiber.App, email, forwardedFor string) int {
	t.Helper()

	req := httptest.NewRequest("POST", "/user/forgot-password", strings.NewReader(fmt.Sprintf(`{"email":%q}`, email)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", forwardedFor)

	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp.StatusCode
}
