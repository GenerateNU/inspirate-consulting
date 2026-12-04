package chatmessage

import (
	"context"

	"inspirate-consulting/internal/auth"
	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
)

type Handler struct {
	ChatMessageRepository storage.ChatMessageRepository
}

// Handler with reference to ChatMessageRepository
func NewHandler(chatMessageRepository storage.ChatMessageRepository) *Handler {
	return &Handler{
		ChatMessageRepository: chatMessageRepository,
	}
}

func currentUserID(ctx context.Context) (uuid.UUID, error) {
	id, err := auth.GetUserID(ctx)
	if err != nil {
		return uuid.Nil, errs.Unauthorized()
	}
	return id, nil
}

// messagingCounselorID returns the caller's counselor id when they may message anyone; everyone else may only message counselors.
func messagingCounselorID(ctx context.Context) (uuid.UUID, bool) {
	if models.Role(auth.GetRole(ctx)) == models.StudentRole {
		return uuid.Nil, false
	}
	id, err := auth.GetCounselorID(ctx)
	return id, err == nil
}
