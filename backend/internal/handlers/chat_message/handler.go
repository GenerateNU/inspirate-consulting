package chatmessage

import (
	"context"

	"inspirate-consulting/internal/auth"
	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/realtime"

	"github.com/google/uuid"
)

type Handler struct {
	ChatMessageRepository storage.ChatMessageRepository
	PfpRepository         storage.PfpRepository
	Events                *realtime.Hub
}

func NewHandler(chatMessageRepository storage.ChatMessageRepository, pfpRepository storage.PfpRepository, events *realtime.Hub) *Handler {
	return &Handler{
		ChatMessageRepository: chatMessageRepository,
		PfpRepository:         pfpRepository,
		Events:                events,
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

func (h *Handler) checkCanMessage(ctx context.Context, senderID, recipientID uuid.UUID) error {
	if recipientID == senderID {
		return errs.BadRequest("cannot send a message to yourself")
	}
	if _, ok := messagingCounselorID(ctx); ok {
		return nil
	}
	role, err := h.ChatMessageRepository.GetUserRole(ctx, recipientID)
	if err != nil {
		return err
	}
	if role != models.CounselorRole {
		return errs.Forbidden("students can only message counselors")
	}
	return nil
}
