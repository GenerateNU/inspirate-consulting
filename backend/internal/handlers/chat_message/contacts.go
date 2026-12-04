package chatmessage

import (
	"context"
	"strings"

	"inspirate-consulting/internal/auth"
	"inspirate-consulting/internal/models"
)

const nameSearchThreshold = 0.2

func (h *Handler) ListChatContacts(ctx context.Context, input *models.ListChatContactsInput) ([]models.ChatContact, error) {
	userID, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	params := models.ListChatContactsParams{
		UserID:    userID,
		Query:     strings.TrimSpace(input.Query),
		Threshold: nameSearchThreshold,
		Limit:     input.Limit,
	}
	if counselorID, ok := messagingCounselorID(ctx); ok {
		params.CounselorID = &counselorID
	}
	if studentID, err := auth.GetStudentID(ctx); err == nil {
		params.StudentID = &studentID
	}

	return h.ChatMessageRepository.ListChatContacts(ctx, params)
}
