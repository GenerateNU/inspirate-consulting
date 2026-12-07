package student

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

// Unit tests for the GrantReviewBalance handler logic without HTTP or database dependencies.
func TestHandler_GrantReviewBalance(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("non-positive amount is rejected before any database work", func(t *testing.T) {
		t.Parallel()

		mockEssayRepo := mocks.NewEssayReviewRepository(t)
		mockStudentRepo := mocks.NewStudentRepository(t)
		handler := NewHandler(mockEssayRepo, mockStudentRepo, nil, nil)

		res, err := handler.GrantReviewBalance(ctx, uuid.New(), models.GrantStudentReviewBalanceRequestBody{
			Amount: 0,
		})

		assert.Nil(t, res)
		require.Error(t, err)
		assert.Equal(t, 400, err.(errs.HTTPError).Code)
		mockEssayRepo.AssertNotCalled(t, "WithTx", mock.Anything, mock.Anything)
	})

	t.Run("adds the amount and records a matching adjustment", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockEssayRepo := mocks.NewEssayReviewRepository(t)
		mockStudentRepo := mocks.NewStudentRepository(t)
		expectTx(mockEssayRepo)
		mockEssayRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(&models.Student{ID: studentID, ReviewBalance: 3}, nil)
		mockEssayRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, studentID, 2).Return(nil)
		mockEssayRepo.On("InsertAdjustment", mock.Anything, mock.Anything, studentID, 2).Return(nil)

		handler := NewHandler(mockEssayRepo, mockStudentRepo, nil, nil)
		res, err := handler.GrantReviewBalance(ctx, studentID, models.GrantStudentReviewBalanceRequestBody{
			Amount: 2,
		})

		require.NoError(t, err)
		assert.Equal(t, 5, res.ReviewBalance)
		assert.Equal(t, studentID, res.ID)
	})

	t.Run("unknown student propagates the repository error", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockEssayRepo := mocks.NewEssayReviewRepository(t)
		mockStudentRepo := mocks.NewStudentRepository(t)
		expectTx(mockEssayRepo)
		mockEssayRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(nil, errs.NotFound("student", "id", studentID.String()))

		handler := NewHandler(mockEssayRepo, mockStudentRepo, nil, nil)
		res, err := handler.GrantReviewBalance(ctx, studentID, models.GrantStudentReviewBalanceRequestBody{
			Amount: 1,
		})

		assert.Nil(t, res)
		require.Error(t, err)
		assert.Equal(t, 404, err.(errs.HTTPError).Code)
		mockEssayRepo.AssertNotCalled(t, "AdjustStudentBalance", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("ledger failure is returned so the transaction rolls back", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()

		mockEssayRepo := mocks.NewEssayReviewRepository(t)
		mockStudentRepo := mocks.NewStudentRepository(t)
		expectTx(mockEssayRepo)
		mockEssayRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(&models.Student{ID: studentID, ReviewBalance: 1}, nil)
		mockEssayRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, studentID, 4).Return(nil)
		mockEssayRepo.On("InsertAdjustment", mock.Anything, mock.Anything, studentID, 4).Return(errors.New("insert failed"))

		handler := NewHandler(mockEssayRepo, mockStudentRepo, nil, nil)
		res, err := handler.GrantReviewBalance(ctx, studentID, models.GrantStudentReviewBalanceRequestBody{
			Amount: 4,
		})

		assert.Nil(t, res)
		require.Error(t, err)
	})
}
