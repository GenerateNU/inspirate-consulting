package chatmessage

import (
	"context"
	"strings"

	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (h *Handler) CreateChatMessage(ctx context.Context, body models.CreateChatMessageRequestBody) (*models.ChatMessage, error) {
	senderID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Message) == "" {
		return nil, errs.BadRequest("message cannot be blank")
	}
	if err := h.checkCanMessage(ctx, senderID, body.RecipientID); err != nil {
		return nil, err
	}

	created, err := h.ChatMessageRepository.CreateChatMessage(ctx, senderID, body)
	if err != nil {
		return nil, err
	}

	h.Events.Publish(*created, created.SenderID, created.RecipientID)
	return created, nil
}
