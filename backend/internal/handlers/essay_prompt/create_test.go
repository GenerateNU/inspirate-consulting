package essayprompt

import (
	"context"
	"errors"
	"testing"

	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandler_CreateEssayPrompt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	collegeID := int64(1)
	body := models.CreateEssayPromptBody{
		Name:        "Why Us",
		Prompt:      "Why do you want to attend?",
		LimitAmount: 250,
		LimitUnit:   "words",
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := &models.EssayPrompt{Name: "Why Us"}

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("CreateEssayPrompt", mock.Anything, collegeID, body).Return(expected, nil)

		res, err := NewHandler(mockRepo).CreateEssayPrompt(ctx, collegeID, body)

		assert.NoError(t, err)
		assert.Equal(t, expected, res)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("CreateEssayPrompt", mock.Anything, collegeID, body).Return(nil, errors.New("db error"))

		res, err := NewHandler(mockRepo).CreateEssayPrompt(ctx, collegeID, body)

		assert.Nil(t, res)
		assert.Error(t, err)
	})
}
