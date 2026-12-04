package essayprompt

import (
	"context"

	"github.com/google/uuid"
)

// DeleteEssayPrompt deletes an essay prompt by ID.
func (h *Handler) DeleteEssayPrompt(ctx context.Context, id uuid.UUID) error {
	return h.EssayPromptRepository.DeleteEssayPrompt(ctx, id)
}
