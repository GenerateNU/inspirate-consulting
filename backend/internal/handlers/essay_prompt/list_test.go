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

func TestHandler_ListEssayPromptsByCollege(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	collegeID := int64(1)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := []models.EssayPrompt{{Name: "Why Us"}, {Name: "Community"}}

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("ListEssayPromptsByCollege", mock.Anything, collegeID).Return(expected, nil)

		res, err := NewHandler(mockRepo).ListEssayPromptsByCollege(ctx, collegeID)

		assert.NoError(t, err)
		assert.Equal(t, expected, res)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("ListEssayPromptsByCollege", mock.Anything, collegeID).Return(nil, errors.New("db error"))

		res, err := NewHandler(mockRepo).ListEssayPromptsByCollege(ctx, collegeID)

		assert.Nil(t, res)
		assert.Error(t, err)
	})
}

func TestHandler_ListGeneralEssayPrompts(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := []models.EssayPrompt{{Name: "Common App Personal Statement"}}

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("ListGeneralEssayPrompts", mock.Anything).Return(expected, nil)

		res, err := NewHandler(mockRepo).ListGeneralEssayPrompts(ctx)

		assert.NoError(t, err)
		assert.Equal(t, expected, res)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayPromptRepository(t)
		mockRepo.On("ListGeneralEssayPrompts", mock.Anything).Return(nil, errors.New("db error"))

		res, err := NewHandler(mockRepo).ListGeneralEssayPrompts(ctx)

		assert.Nil(t, res)
		assert.Error(t, err)
	})
}
