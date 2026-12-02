package essayprompt

import (
	"context"

	"github.com/google/uuid"

	"inspirate-consulting/internal/models"
)

// UpdateEssayPrompt partially updates an essay prompt - only the provided fields are changed.
func (h *Handler) UpdateEssayPrompt(ctx context.Context, id uuid.UUID, body models.UpdateEssayPromptBody) (*models.EssayPrompt, error) {
	return h.EssayPromptRepository.UpdateEssayPrompt(ctx, id, body)
}
