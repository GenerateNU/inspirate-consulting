package resetpassword

import (
	"context"
	"log/slog"
	"time"

	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/passwordgen"
	"inspirate-consulting/internal/supabase"
)

func (h *Handler) SendTempPassword(ctx context.Context, input *models.SendTempPasswordInput, sb supabase.SupabaseInterface) (*models.SendTempPasswordOutput, error) {
	user, err := h.ResetPasswordRepository.FetchUser(ctx, models.FetchUserInput{ID: input.ID})
	if err != nil {
		return nil, err
	}

	if err := h.issueTempPassword(ctx, user.Body, sb); err != nil {
		return nil, err
	}

	return &models.SendTempPasswordOutput{
		Body: &models.SendTempPasswordBody{Email: user.Body.Email},
	}, nil
}

// issueTempPassword sets a new temporary password, forces the user through
// Activate again by setting reset_time, and queues the password-reset email
func (h *Handler) issueTempPassword(ctx context.Context, user *models.User, sb supabase.SupabaseInterface) error {
	tempPassword, err := passwordgen.GenerateTempPassword()
	if err != nil {
		return err
	}

	if _, err := sb.SupabaseResetPassword(auth.Client, tempPassword, user.SupabaseID.String()); err != nil {
		return err
	}

	oneSecondAgo := time.Now().Add(-1 * time.Second)
	if err := h.ResetPasswordRepository.UpdateResetTime(ctx, user.SupabaseID, &oneSecondAgo); err != nil {
		return err
	}

	notification := &models.AccountEmailNotificationRequestBody{
		UserEmail:    user.Email,
		Name:         user.Name,
		TempPassword: tempPassword,
		EmailType:    models.PasswordReset,
	}
	if _, err := h.SQSClient.SendAccountEmailNotification(ctx, notification); err != nil {
		slog.Error("failed to queue password-reset email", "err", err, "user_id", user.ID)
	}

	return nil
}
