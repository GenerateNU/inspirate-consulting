package resetpassword

import (
	"context"
	"errors"
	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/passwordpolicy"
	"inspirate-consulting/internal/supabase"
	"log/slog"

	"github.com/google/uuid"
)

func (h *Handler) ResetPassword(ctx context.Context, input *models.ResetPasswordInput, supabase supabase.SupabaseInterface) (*models.ResetPasswordResponse, error) {
	if err := passwordpolicy.Validate(input.Body.NewPassword); err != nil {
		return nil, errs.InvalidRequestData(map[string]string{"new_password": err.Error()})
	}

	supabaseID, ok := ctx.Value("Supabase-ID").(string)
	slog.Info(supabaseID)
	if !ok {
		return nil, errors.New("could not parse supabase id correctly")
	}

	res, err := supabase.SupabaseResetPassword(auth.Client, input.Body.NewPassword, supabaseID)
	if err != nil {
		return nil, err
	}

	userID, err := uuid.Parse(supabaseID)
	if err != nil {
		return nil, errs.BadRequest("invalid user ID")
	}

	if err := h.ResetPasswordRepository.UpdateResetTime(ctx, userID, nil); err != nil {
		return nil, err
	}

	return &res, nil
}
