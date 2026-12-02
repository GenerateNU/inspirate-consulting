package essayprompt

import (
	"context"
	"errors"
	"testing"

	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandler_UpdateEssayPrompt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	id := uuid.New()
	name := "New Name"
	body := models.UpdateEssayPromptBody{Name: &name}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := &models.EssayPrompt{ID: id, Name: name}

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("UpdateEssayPrompt", mock.Anything, id, body).Return(expected, nil)

		res, err := NewHandler(mockRepo).UpdateEssayPrompt(ctx, id, body)

		assert.NoError(t, err)
		assert.Equal(t, expected, res)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("UpdateEssayPrompt", mock.Anything, id, body).Return(nil, errors.New("not found"))

		res, err := NewHandler(mockRepo).UpdateEssayPrompt(ctx, id, body)

		assert.Nil(t, res)
		assert.Error(t, err)
	})
}

func TestHandler_DeleteEssayPrompt(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	id := uuid.New()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("DeleteEssayPrompt", mock.Anything, id).Return(nil)

		err := NewHandler(mockRepo).DeleteEssayPrompt(ctx, id)

		assert.NoError(t, err)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("DeleteEssayPrompt", mock.Anything, id).Return(errors.New("not found"))

		err := NewHandler(mockRepo).DeleteEssayPrompt(ctx, id)

		assert.Error(t, err)
	})
}
