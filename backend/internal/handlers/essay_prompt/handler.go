package essayprompt

import storage "inspirate-consulting/internal/data"

type Handler struct {
	EssayPromptRepository storage.EssayPromptRepository
}

func NewHandler(essayPromptRepository storage.EssayPromptRepository) *Handler {
	return &Handler{
		EssayPromptRepository: essayPromptRepository,
	}
}
