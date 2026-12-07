package chatmessage

import (
	"context"

	storage "inspirate-consulting/internal/data"
	"inspirate-consulting/internal/models"
)

func (h *Handler) ListChats(ctx context.Context) ([]models.ChatSummary, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	chats, err := h.ChatMessageRepository.ListChats(ctx, userID)
	if err != nil {
		return nil, err
	}
	for i := range chats {
		chats[i].OtherUserPfpURL = storage.PfpURL(ctx, h.PfpRepository, chats[i].OtherUserPfpKey)
	}
	return chats, nil
}
