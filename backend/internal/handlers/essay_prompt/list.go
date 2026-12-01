package essayprompt

import (
	"context"

	"inspirate-consulting/internal/models"
)

// ListEssayPromptsByCollege lists all essay prompts offered by a college.
func (h *Handler) ListEssayPromptsByCollege(ctx context.Context, globalCollegeID int64) ([]models.EssayPrompt, error) {
	return h.EssayPromptRepository.ListEssayPromptsByCollege(ctx, globalCollegeID)
}
