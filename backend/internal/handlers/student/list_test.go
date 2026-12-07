package student

import (
	"context"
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

func studentRows(names ...string) []models.StudentListItem {
	rows := make([]models.StudentListItem, len(names))
	for i, name := range names {
		rows[i] = models.StudentListItem{ID: uuid.New(), UserID: uuid.New(), Name: name, GraduationYear: ptr(2028)}
	}
	return rows
}

func studentNames(rows []models.StudentListItem) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Name
	}
	return names
}

func nameIs(want string) any {
	return mock.MatchedBy(func(name *string) bool { return name != nil && *name == want })
}

func noCursor() any {
	return mock.MatchedBy(func(after *pagination.NameIDKey) bool { return after == nil })
}

func noCounselor() any {
	return mock.MatchedBy(func(counselorID *uuid.UUID) bool { return counselorID == nil })
}

func counselorIs(want uuid.UUID) any {
	return mock.MatchedBy(func(counselorID *uuid.UUID) bool { return counselorID != nil && *counselorID == want })
}

func noGraduationYear() any {
	return mock.MatchedBy(func(year *int) bool { return year == nil })
}

func graduationYearIs(want int) any {
	return mock.MatchedBy(func(year *int) bool { return year != nil && *year == want })
}

func cursorAt(name string, id uuid.UUID) any {
	return mock.MatchedBy(func(after *pagination.NameIDKey) bool {
		return after != nil && after.Name == name && after.ID == id
	})
}

// Unit tests for the ListStudents handler logic without HTTP or database dependencies.
func TestHandler_ListStudents(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("no filters returns the first page and a next cursor", func(t *testing.T) {
		t.Parallel()

		rows := studentRows("Anna Lee", "Ben Cho", "Cara Diaz", "Dan Wu", "Eva Park", "Finn Ross")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", ctx, nameIs(""), noCursor(), 6, nameSearchThreshold, noCounselor(), noGraduationYear()).Return(rows, nil)

		handler := NewHandler(nil, mockRepo, nil, nil)
		page, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Limit: 5})

		require.NoError(t, err)
		assert.Equal(t, []string{"Anna Lee", "Ben Cho", "Cara Diaz", "Dan Wu", "Eva Park"}, studentNames(page.Students))
		require.NotNil(t, page.NextCursor)

		key, err := pagination.Decode[pagination.NameIDKey](*page.NextCursor)
		require.NoError(t, err)
		assert.Equal(t, pagination.NameIDKey{Name: "Eva Park", ID: rows[4].ID}, key)
	})

	t.Run("a custom limit asks for one extra row and returns limit rows", func(t *testing.T) {
		t.Parallel()

		rows := studentRows("Anna Lee", "Ben Cho", "Cara Diaz", "Dan Wu")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", ctx, nameIs(""), noCursor(), 4, nameSearchThreshold, noCounselor(), noGraduationYear()).Return(rows, nil)

		handler := NewHandler(nil, mockRepo, nil, nil)
		page, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Limit: 3})

		require.NoError(t, err)
		assert.Equal(t, []string{"Anna Lee", "Ben Cho", "Cara Diaz"}, studentNames(page.Students))
		assert.NotNil(t, page.NextCursor)
	})

	t.Run("a name is passed to the repository as the search term", func(t *testing.T) {
		t.Parallel()

		rows := studentRows("Anna Lee", "Hannah Kim")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", ctx, nameIs("ann"), noCursor(), 6, nameSearchThreshold, noCounselor(), noGraduationYear()).Return(rows, nil)

		handler := NewHandler(nil, mockRepo, nil, nil)
		page, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Name: "ann", Limit: 5})

		require.NoError(t, err)
		assert.Equal(t, []string{"Anna Lee", "Hannah Kim"}, studentNames(page.Students))
		assert.Nil(t, page.NextCursor)
	})

	t.Run("the next cursor continues after the last row of the previous page", func(t *testing.T) {
		t.Parallel()

		first := studentRows("Anna Lee", "Ben Cho", "Cara Diaz")
		second := studentRows("Dan Wu", "Eva Park")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", ctx, nameIs(""), noCursor(), 3, nameSearchThreshold, noCounselor(), noGraduationYear()).Return(first, nil).Once()
		mockRepo.On("ListStudents", ctx, nameIs(""), cursorAt("Ben Cho", first[1].ID), 3, nameSearchThreshold, noCounselor(), noGraduationYear()).Return(second, nil).Once()

		handler := NewHandler(nil, mockRepo, nil, nil)

		page1, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Limit: 2})
		require.NoError(t, err)
		assert.Equal(t, []string{"Anna Lee", "Ben Cho"}, studentNames(page1.Students))
		require.NotNil(t, page1.NextCursor)

		page2, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Limit: 2, Cursor: *page1.NextCursor})
		require.NoError(t, err)
		assert.Equal(t, []string{"Dan Wu", "Eva Park"}, studentNames(page2.Students))
	})

	t.Run("fewer rows than the limit is the last page", func(t *testing.T) {
		t.Parallel()

		rows := studentRows("Dan Wu", "Eva Park", "Finn Ross")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", ctx, nameIs(""), noCursor(), 6, nameSearchThreshold, noCounselor(), noGraduationYear()).Return(rows, nil)

		handler := NewHandler(nil, mockRepo, nil, nil)
		page, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Limit: 5})

		require.NoError(t, err)
		assert.Len(t, page.Students, 3)
		assert.Nil(t, page.NextCursor)
	})

	t.Run("only_mine passes the signed-in counselor's id to the repository", func(t *testing.T) {
		t.Parallel()

		counselorID := uuid.New()
		counselorCtx := auth.WithCounselorID(ctx, counselorID)
		rows := studentRows("Anna Lee")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", counselorCtx, nameIs("ann"), noCursor(), 6, nameSearchThreshold, counselorIs(counselorID), noGraduationYear()).Return(rows, nil)

		handler := NewHandler(nil, mockRepo, nil, nil)
		page, err := handler.ListStudents(counselorCtx, &models.FetchStudentsInput{Name: "ann", Limit: 5, OnlyMine: true})

		require.NoError(t, err)
		assert.Equal(t, []string{"Anna Lee"}, studentNames(page.Students))
	})

	t.Run("only_mine without a counselor on the context is an error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewStudentRepository(t)

		handler := NewHandler(nil, mockRepo, nil, nil)
		_, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Limit: 5, OnlyMine: true})

		require.ErrorIs(t, err, auth.ErrNoCounselorID)
		mockRepo.AssertNotCalled(t, "ListStudents")
	})

	t.Run("a graduation year is passed to the repository as a filter", func(t *testing.T) {
		t.Parallel()

		rows := studentRows("Anna Lee")

		mockRepo := mocks.NewStudentRepository(t)
		mockRepo.On("ListStudents", ctx, nameIs(""), noCursor(), 6, nameSearchThreshold, noCounselor(), graduationYearIs(2028)).Return(rows, nil)

		handler := NewHandler(nil, mockRepo, nil, nil)
		page, err := handler.ListStudents(ctx, &models.FetchStudentsInput{Limit: 5, GraduationYear: 2028})

		require.NoError(t, err)
		assert.Equal(t, []string{"Anna Lee"}, studentNames(page.Students))
	})
}

func ptr[T any](v T) *T { return &v }
