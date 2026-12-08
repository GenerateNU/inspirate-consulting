package counselor

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/auth"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"
)

func essayRows(studentNames ...string) []models.CounselorEssayListItem {
	rows := make([]models.CounselorEssayListItem, len(studentNames))
	for i, name := range studentNames {
		rows[i] = models.CounselorEssayListItem{EssayID: uuid.New(), StudentID: uuid.New(), StudentName: name}
	}
	return rows
}

func essayStudentNames(rows []models.CounselorEssayListItem) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.StudentName
	}
	return names
}

func queryIs(want string) any {
	return mock.MatchedBy(func(q *string) bool { return q != nil && *q == want })
}

func noEssayCursor() any {
	return mock.MatchedBy(func(after *pagination.NameIDKey) bool { return after == nil })
}

// Unit tests for the ListEssaysForCounselor handler logic without HTTP or database dependencies.
func TestHandler_ListEssaysForCounselor(t *testing.T) {
	t.Parallel()

	counselorID := uuid.New()
	ctx := auth.WithCounselorID(context.Background(), counselorID)

	t.Run("no filters returns the first page and a next cursor", func(t *testing.T) {
		t.Parallel()

		rows := essayRows("David Chen", "James Okafor", "Maria Lopez", "Priya Patel", "Sam Rivera", "Tara Singh")

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListEssaysForCounselor", ctx, counselorID, queryIs(""), false, noEssayCursor(), 6, nameSearchThreshold).Return(rows, nil)

		handler := NewHandler(mockRepo, nil)
		page, err := handler.ListEssaysForCounselor(ctx, &models.ListCounselorEssaysInput{Limit: 5})

		require.NoError(t, err)
		assert.Equal(t, []string{"David Chen", "James Okafor", "Maria Lopez", "Priya Patel", "Sam Rivera"}, essayStudentNames(page.Essays))
		require.NotNil(t, page.NextCursor)

		key, err := pagination.Decode[pagination.NameIDKey](*page.NextCursor)
		require.NoError(t, err)
		assert.Equal(t, pagination.NameIDKey{Name: "Sam Rivera", ID: rows[4].EssayID}, key)
	})

	t.Run("a query is passed through to the repository as the search term", func(t *testing.T) {
		t.Parallel()

		rows := essayRows("Priya Patel")

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListEssaysForCounselor", ctx, counselorID, queryIs("pat"), false, noEssayCursor(), 6, nameSearchThreshold).Return(rows, nil)

		handler := NewHandler(mockRepo, nil)
		page, err := handler.ListEssaysForCounselor(ctx, &models.ListCounselorEssaysInput{Query: "pat", Limit: 5})

		require.NoError(t, err)
		assert.Equal(t, []string{"Priya Patel"}, essayStudentNames(page.Essays))
		assert.Nil(t, page.NextCursor)
	})

	t.Run("fewer rows than the limit is the last page", func(t *testing.T) {
		t.Parallel()

		rows := essayRows("Priya Patel", "Sam Rivera")

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListEssaysForCounselor", ctx, counselorID, queryIs(""), false, noEssayCursor(), 6, nameSearchThreshold).Return(rows, nil)

		handler := NewHandler(mockRepo, nil)
		page, err := handler.ListEssaysForCounselor(ctx, &models.ListCounselorEssaysInput{Limit: 5})

		require.NoError(t, err)
		assert.Len(t, page.Essays, 2)
		assert.Nil(t, page.NextCursor)
	})

	t.Run("repository error propagates", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListEssaysForCounselor", ctx, counselorID, queryIs(""), false, noEssayCursor(), 6, nameSearchThreshold).
			Return(nil, errors.New("database error"))

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListEssaysForCounselor(ctx, &models.ListCounselorEssaysInput{Limit: 5})

		assert.Error(t, err)
		assert.Nil(t, res)
	})

	t.Run("missing counselor id returns error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewCounselorRepository(t)
		// ListEssaysForCounselor is not called without a counselor id

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListEssaysForCounselor(context.Background(), &models.ListCounselorEssaysInput{Limit: 5})

		assert.ErrorIs(t, err, auth.ErrNoCounselorID)
		assert.Nil(t, res)
	})
}
