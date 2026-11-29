package resetpassword

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/supabase"
)

const forgotPasswordMessage = "If an account exists for that email, a temporary password has been sent to it."

// ForgotPassword emails a temporary password to the account with this email.
// It answers the same way whether or not the account exists, so callers can't
// use it to find out which emails have accounts.
func (h *Handler) ForgotPassword(ctx context.Context, input *models.ForgotPasswordInput, sb supabase.SupabaseInterface) (*models.ForgotPasswordOutput, error) {
	email := strings.ToLower(strings.TrimSpace(input.Body.Email))

	// checked before the lookup, so being limited says nothing about the account
	if !h.ForgotPasswordIPLimiter.Allow(input.ClientIP) || !h.ForgotPasswordEmailLimiter.Allow(email) {
		return nil, errs.TooManyRequests("too many password reset requests, try again later")
	}

	output := &models.ForgotPasswordOutput{Body: &models.ForgotPasswordBody{Message: forgotPasswordMessage}}

	user, err := h.ResetPasswordRepository.FetchUserByEmail(ctx, email)
	if err != nil {
		var httpErr errs.HTTPError
		if !errors.As(err, &httpErr) || httpErr.Code != http.StatusNotFound {
			slog.Error("forgot password: failed to look up user", "err", err)
		}
		return output, nil
	}

	// failures are logged, not returned, since an error here would show the account exists
	if err := h.issueTempPassword(ctx, user.Body, sb); err != nil {
		slog.Error("forgot password: failed to issue temp password", "err", err, "user_id", user.Body.ID)
	}

	return output, nil
}
