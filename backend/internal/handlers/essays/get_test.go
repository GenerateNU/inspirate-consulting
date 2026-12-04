package essays

import (
	"context"
	"errors"
	"net/http"
	"testing"

	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Unit tests for the GetEssaysFromStudent handler logic without HTTP or database dependencies.
func TestHandler_GetEssaysFromStudent(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	studentID := uuid.New()
	collegeID := int64(42)

	input := &models.GetEssaysFromStudentInput{
		StudentID: studentID,
	}
	storedEssays := []models.Essays{
		{
			ID:            uuid.New(),
			StudentID:     studentID,
			Type:          "personal-statement",
			CollegeID:     &collegeID,
			LinkToContent: "https://docs.google.com/document/d/abc123",
			Status:        models.Drafting,
		},
	}
	expectedOutput := &models.GetEssaysFromStudentOutput{
		Body: models.EssayListBody{
			Essays: storedEssays,
		},
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		// Set up mock repository expectation
		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssaysFromStudent", mock.Anything, studentID, models.GetEssaysFromStudentFilter{}).Return(storedEssays, nil)

		// Execute handler
		handler := NewHandler(mockRepo, nil, nil, noopActivityRepo(t))
		res, err := handler.GetEssaysFromStudent(ctx, input)

		// Verify result
		assert.NoError(t, err)
		assert.Equal(t, expectedOutput, res)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		// Simulate database repository failure
		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssaysFromStudent", mock.Anything, studentID, models.GetEssaysFromStudentFilter{}).Return(nil, errors.New("database error"))

		// Execute handler
		handler := NewHandler(mockRepo, nil, nil, noopActivityRepo(t))
		res, err := handler.GetEssaysFromStudent(ctx, input)

		// Verify error propagation
		assert.Error(t, err)
		assert.Nil(t, res)
		assert.EqualError(t, err, "database error")
	})
}

// Unit tests for the GetEssayStatusSummary handler logic without HTTP or database dependencies.
func TestHandler_GetEssayStatusSummary(t *testing.T) {
	t.Parallel()

	studentID := uuid.New()
	input := &models.GetEssayStatusSummaryInput{StudentID: studentID}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		summary := &models.EssayStatusSummary{NotStarted: 1, Drafting: 2, InReview: 3, Completed: 4}

		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssayStatusSummary", mock.Anything, studentID).Return(summary, nil)

		handler := NewHandler(mockRepo, realAuthorizer(), nil, noopActivityRepo(t))
		res, err := handler.GetEssayStatusSummary(studentRoleCtx(studentID), input)

		assert.NoError(t, err)
		assert.Equal(t, &models.GetEssayStatusSummaryOutput{Body: *summary}, res)
	})

	t.Run("student cannot view another student's summary", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)

		handler := NewHandler(mockRepo, realAuthorizer(), nil, noopActivityRepo(t))
		res, err := handler.GetEssayStatusSummary(studentRoleCtx(uuid.New()), input)

		assert.Nil(t, res)
		var httpErr errs.HTTPError
		require.ErrorAs(t, err, &httpErr)
		assert.Equal(t, http.StatusForbidden, httpErr.GetStatus())
		mockRepo.AssertNotCalled(t, "GetEssayStatusSummary", mock.Anything, mock.Anything)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayRepository(t)
		mockRepo.On("GetEssayStatusSummary", mock.Anything, studentID).Return(nil, errors.New("database error"))

		handler := NewHandler(mockRepo, realAuthorizer(), nil, noopActivityRepo(t))
		res, err := handler.GetEssayStatusSummary(studentRoleCtx(studentID), input)

		assert.Error(t, err)
		assert.Nil(t, res)
	})
}
