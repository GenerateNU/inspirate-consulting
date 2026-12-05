package chatmessage

import (
	"context"
	"strings"
	"time"

	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
)

func (h *Handler) EditChatMessage(ctx context.Context, id uuid.UUID, message string) (*models.ChatMessage, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(message) == "" {
		return nil, errs.BadRequest("message cannot be blank")
	}

	edited, err := h.ChatMessageRepository.EditChatMessage(ctx, id, userID, message)
	if err != nil {
		return nil, err
	}
	h.Events.Publish(*edited, edited.SenderID, edited.RecipientID)
	return edited, nil
}

func (h *Handler) UpdateChatMessageReadAt(ctx context.Context, id uuid.UUID, read bool) (*models.ChatMessage, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	var readAt *time.Time
	if read {
		now := time.Now()
		readAt = &now
	}

	updated, err := h.ChatMessageRepository.UpdateChatMessageReadAt(ctx, id, userID, readAt)
	if err != nil {
		return nil, err
	}
	h.Events.Publish(*updated, updated.SenderID, updated.RecipientID)
	return updated, nil
}

func (h *Handler) MarkChatRead(ctx context.Context, otherUserID uuid.UUID) error {
	userID, err := currentUserID(ctx)
	if err != nil {
		return err
	}

	if err := h.ChatMessageRepository.MarkChatRead(ctx, userID, otherUserID); err != nil {
		return err
	}
	h.Events.Publish(models.ChatReadEvent{ReaderID: userID, OtherUserID: otherUserID}, userID, otherUserID)
	return nil
}
