package essayprompt

import (
	"context"

	"inspirate-consulting/internal/models"
)

// ListEssayPromptsByCollege lists all essay prompts offered by a college.
func (h *Handler) ListEssayPromptsByCollege(ctx context.Context, globalCollegeID int64) ([]models.EssayPrompt, error) {
	return h.EssayPromptRepository.ListEssayPromptsByCollege(ctx, globalCollegeID)
}

// ListGeneralEssayPrompts lists prompts that aren't scoped to a college, e.g.
// the Common App personal statement.
func (h *Handler) ListGeneralEssayPrompts(ctx context.Context) ([]models.EssayPrompt, error) {
	return h.EssayPromptRepository.ListGeneralEssayPrompts(ctx)
}
