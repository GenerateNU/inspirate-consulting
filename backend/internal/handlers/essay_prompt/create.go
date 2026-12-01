package essayprompt

import (
	"context"

	"inspirate-consulting/internal/models"
)

// CreateEssayPrompt creates a new essay prompt scoped to a specific college.
func (h *Handler) CreateEssayPrompt(ctx context.Context, globalCollegeID int64, body models.CreateEssayPromptBody) (*models.EssayPrompt, error) {
	return h.EssayPromptRepository.CreateEssayPrompt(ctx, globalCollegeID, body)
}
