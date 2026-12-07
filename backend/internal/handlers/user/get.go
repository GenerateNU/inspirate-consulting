package user

import (
	"context"
	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/models"
)

func (h *Handler) FetchUser(ctx context.Context, input *models.FetchUserInput) (*models.FetchUserProfileOutput, error) {
	user, err := h.UserRepository.FetchUser(ctx, *input)
	if err != nil {
		return nil, err
	}

	profile := h.withPfpURL(ctx, user.Body)
	return &models.FetchUserProfileOutput{Body: &profile}, nil
}

// withPfpURL adds a presigned download link for the user's picture
func (h *Handler) withPfpURL(ctx context.Context, user *models.User) models.UserProfile {
	return models.UserProfile{User: *user, PfpURL: storage.PfpURL(ctx, h.PfpRepository, user.PfpKey)}
}
