package chatmessage

import (
	"context"
	"testing"

	"inspirate-consulting/internal/auth"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/realtime"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandler_ListChats(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	ctx := auth.WithUserID(context.Background(), userID)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := []models.ChatSummary{
			{OtherUserID: uuid.New(), OtherUserName: "Alice", LastMessage: "See you", UnreadCount: 2},
			{OtherUserID: uuid.New(), OtherUserName: "Bob", LastMessage: "Thanks", UnreadCount: 0},
		}
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChats", ctx, userID).Return(expected, nil)

		res, err := NewHandler(mockRepo, nil, realtime.NewHub()).ListChats(ctx)

		require.NoError(t, err)
		assert.Equal(t, expected, res)
	})

	t.Run("adds a picture URL for users with a picture", func(t *testing.T) {
		t.Parallel()

		key := "pfps/alice/a.jpg"
		mockRepo := mocks.NewChatMessageRepository(t)
		mockRepo.On("ListChats", ctx, userID).Return([]models.ChatSummary{
			{OtherUserID: uuid.New(), OtherUserName: "Alice", OtherUserPfpKey: &key},
			{OtherUserID: uuid.New(), OtherUserName: "Bob"},
		}, nil)
		pfpRepo := mocks.NewPfpRepository(t)
		pfpRepo.On("GetDownloadURL", ctx, key).Return("https://bucket/a.jpg", nil)

		res, err := NewHandler(mockRepo, pfpRepo, realtime.NewHub()).ListChats(ctx)

		require.NoError(t, err)
		require.Len(t, res, 2)
		require.NotNil(t, res[0].OtherUserPfpURL)
		assert.Equal(t, "https://bucket/a.jpg", *res[0].OtherUserPfpURL)
		assert.Nil(t, res[1].OtherUserPfpURL)
	})
}
