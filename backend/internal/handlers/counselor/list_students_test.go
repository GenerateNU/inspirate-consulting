package counselor

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"inspirate-consulting/internal/auth"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"
)

var (
	testCounselorID = uuid.MustParse("00000000-0000-0000-0000-000000000003")

	aliceID = uuid.MustParse("00000000-0000-0000-0000-00000000000a")
	bobID   = uuid.MustParse("00000000-0000-0000-0000-00000000000b")
	carolID = uuid.MustParse("00000000-0000-0000-0000-00000000000c")
	daveID  = uuid.MustParse("00000000-0000-0000-0000-00000000000d")
)

// roster for testing
// Alice (2028): pending review
// Bob (2027): falling behind
// Carol (2030): neither
// Dave (2029): pending review and falling behind
func testRoster() []models.CounselorStudentRow {
	return []models.CounselorStudentRow{
		{StudentID: daveID, Name: "Dave", GraduationYear: ptr(2029)},
		{StudentID: aliceID, Name: "Alice", GraduationYear: ptr(2028)},
		{StudentID: carolID, Name: "Carol", GraduationYear: ptr(2030)},
		{StudentID: bobID, Name: "Bob", GraduationYear: ptr(2027)},
	}
}

// Alice has two open reviews, to check she is still flagged (and listed) once
func testReviews() []models.PendingReview {
	return []models.PendingReview{
		{TransactionID: uuid.New(), StudentID: aliceID, StudentName: "Alice"},
		{TransactionID: uuid.New(), StudentID: daveID, StudentName: "Dave"},
		{TransactionID: uuid.New(), StudentID: aliceID, StudentName: "Alice"},
	}
}

func testFallingBehindIDs() []uuid.UUID {
	return []uuid.UUID{bobID, daveID}
}

// sets up a mock returning the test roster, reviews, and falling behind ids for testCounselorID
func newTestRepo(t *testing.T, ctx context.Context) *mocks.CounselorRepository {
	mockRepo := mocks.NewCounselorRepository(t)
	mockRepo.On("ListStudents", ctx, testCounselorID).Return(testRoster(), nil)
	mockRepo.On("ListPendingReviews", ctx, testCounselorID).Return(testReviews(), nil)
	mockRepo.On("ListFallingBehindStudentIDs", ctx, testCounselorID).Return(testFallingBehindIDs(), nil)
	return mockRepo
}

func names(students []models.CounselorStudent) []string {
	result := make([]string, 0, len(students))
	for _, student := range students {
		result = append(result, student.Name)
	}
	return result
}

// Unit tests for the ListStudents handler logic
// The counselor ID is set on the context the same way the auth middleware does
func TestHandler_ListStudents(t *testing.T) {
	t.Parallel()

	counselorID := testCounselorID
	ctx := auth.WithCounselorID(context.Background(), counselorID)

	t.Run("missing counselor id returns error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewCounselorRepository(t)
		// no repository methods are called without a counselor id

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListStudents(context.Background(), models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "asc"})

		assert.ErrorIs(t, err, auth.ErrNoCounselorID)
		assert.Nil(t, res)
	})

	t.Run("adds a picture URL for students with a picture", func(t *testing.T) {
		t.Parallel()

		key := "pfps/alice/a.jpg"
		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListStudents", ctx, counselorID).Return([]models.CounselorStudentRow{
			{StudentID: aliceID, Name: "Alice", PfpKey: &key},
			{StudentID: bobID, Name: "Bob"},
		}, nil)
		mockRepo.On("ListPendingReviews", ctx, counselorID).Return([]models.PendingReview{}, nil)
		mockRepo.On("ListFallingBehindStudentIDs", ctx, counselorID).Return([]uuid.UUID{}, nil)
		pfpRepo := mocks.NewPfpRepository(t)
		pfpRepo.On("GetDownloadURL", ctx, key).Return("https://bucket/a.jpg", nil)

		res, err := NewHandler(mockRepo, pfpRepo).ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Alice", "Bob"}, names(res))
		if assert.NotNil(t, res[0].PfpURL) {
			assert.Equal(t, "https://bucket/a.jpg", *res[0].PfpURL)
		}
		assert.Nil(t, res[1].PfpURL)
	})

	t.Run("success sets flags", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []models.CounselorStudent{
			{CounselorStudentRow: models.CounselorStudentRow{StudentID: aliceID, Name: "Alice", GraduationYear: ptr(2028)}, IsFallingBehind: false, HasPendingReview: true},
			{CounselorStudentRow: models.CounselorStudentRow{StudentID: bobID, Name: "Bob", GraduationYear: ptr(2027)}, IsFallingBehind: true, HasPendingReview: false},
			{CounselorStudentRow: models.CounselorStudentRow{StudentID: carolID, Name: "Carol", GraduationYear: ptr(2030)}, IsFallingBehind: false, HasPendingReview: false},
			{CounselorStudentRow: models.CounselorStudentRow{StudentID: daveID, Name: "Dave", GraduationYear: ptr(2029)}, IsFallingBehind: true, HasPendingReview: true},
		}, res)
	})

	t.Run("filters by graduation year", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{GraduationYear: 2028, SortBy: "name", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Alice"}, names(res))
	})

	t.Run("filters by pending review", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{HasPendingReview: true, SortBy: "name", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Alice", "Dave"}, names(res))
	})

	t.Run("combines filters", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{GraduationYear: 2029, HasPendingReview: true, SortBy: "name", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Dave"}, names(res))
	})

	t.Run("filters with no matches return an empty list", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{GraduationYear: 2027, HasPendingReview: true, SortBy: "name", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.NotNil(t, res)
		assert.Empty(t, res)
	})

	t.Run("sorts by name desc", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "desc"})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Dave", "Carol", "Bob", "Alice"}, names(res))
	})

	t.Run("sorts by graduation year, earliest first", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "graduation_year", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Bob", "Alice", "Dave", "Carol"}, names(res))
	})

	t.Run("sorts by graduation year desc", func(t *testing.T) {
		t.Parallel()

		handler := NewHandler(newTestRepo(t, ctx), nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "graduation_year", SortOrder: "desc"})

		assert.NoError(t, err)
		assert.Equal(t, []string{"Carol", "Dave", "Alice", "Bob"}, names(res))
	})

	t.Run("graduation year ties fall back to name, then student id", func(t *testing.T) {
		t.Parallel()

		sameNameID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
		roster := []models.CounselorStudentRow{
			{StudentID: bobID, Name: "Zoe", GraduationYear: ptr(2028)},
			{StudentID: aliceID, Name: "Amy", GraduationYear: ptr(2028)},
			{StudentID: sameNameID, Name: "Zoe", GraduationYear: ptr(2028)},
		}

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListStudents", ctx, counselorID).Return(roster, nil)
		mockRepo.On("ListPendingReviews", ctx, counselorID).Return([]models.PendingReview{}, nil)
		mockRepo.On("ListFallingBehindStudentIDs", ctx, counselorID).Return([]uuid.UUID{}, nil)

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "graduation_year", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []uuid.UUID{aliceID, sameNameID, bobID}, []uuid.UUID{res[0].StudentID, res[1].StudentID, res[2].StudentID})
	})

	t.Run("no students returns an empty list", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListStudents", ctx, counselorID).Return([]models.CounselorStudentRow{}, nil)
		mockRepo.On("ListPendingReviews", ctx, counselorID).Return([]models.PendingReview{}, nil)
		mockRepo.On("ListFallingBehindStudentIDs", ctx, counselorID).Return([]uuid.UUID{}, nil)

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "asc"})

		assert.NoError(t, err)
		assert.Equal(t, []models.CounselorStudent{}, res)
	})

	t.Run("list students error propagates", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListStudents", ctx, counselorID).Return(nil, errors.New("database error"))
		// ListPendingReviews and ListFallingBehindStudentIDs are not called if listing students fails

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "asc"})

		assert.Nil(t, res)
		assert.EqualError(t, err, "database error")
	})

	t.Run("list pending reviews error propagates", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListStudents", ctx, counselorID).Return(testRoster(), nil)
		mockRepo.On("ListPendingReviews", ctx, counselorID).Return(nil, errors.New("database error"))
		// ListFallingBehindStudentIDs is not called if listing pending reviews fails

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "asc"})

		assert.Nil(t, res)
		assert.EqualError(t, err, "database error")
	})

	t.Run("list falling behind students error propagates", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewCounselorRepository(t)
		mockRepo.On("ListStudents", ctx, counselorID).Return(testRoster(), nil)
		mockRepo.On("ListPendingReviews", ctx, counselorID).Return(testReviews(), nil)
		mockRepo.On("ListFallingBehindStudentIDs", ctx, counselorID).Return(nil, errors.New("database error"))

		handler := NewHandler(mockRepo, nil)
		res, err := handler.ListStudents(ctx, models.ListCounselorStudentsInput{SortBy: "name", SortOrder: "asc"})

		assert.Nil(t, res)
		assert.EqualError(t, err, "database error")
	})
}

func ptr[T any](v T) *T { return &v }
