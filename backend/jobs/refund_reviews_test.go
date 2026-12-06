package jobs

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"

	"inspirate-consulting/internal/config"
	"inspirate-consulting/internal/data"
	dbinterface "inspirate-consulting/internal/data/db-interface"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/models"
)

func expectTx(mockRepo *mocks.EssayReviewRepository) {
	mockRepo.On("WithTx", mock.Anything, mock.Anything).
		Return(func(ctx context.Context, fn func(db dbinterface.QueryInterface) error) error {
			return fn(nil)
		})
}

func openCharge(id, studentID uuid.UUID) *models.EssayReviewTransaction {
	open := models.ReviewStatusOpen
	return &models.EssayReviewTransaction{
		ID: id, StudentID: studentID, Subtotal: -1,
		EntryType: models.ReviewEntrySpend, Status: &open,
	}
}

func TestRefundStaleReviewsJob(t *testing.T) {
	t.Parallel()

	t.Run("refunds every candidate and logs the count", func(t *testing.T) {
		t.Parallel()

		idA, idB := uuid.New(), uuid.New()
		studentA, studentB := uuid.New(), uuid.New()

		mockRepo := mocks.NewEssayReviewRepository(t)
		mockRepo.On("FindStaleOpenReviews", mock.Anything, 30).Return([]uuid.UUID{idA, idB}, nil)

		for id, studentID := range map[uuid.UUID]uuid.UUID{idA: studentA, idB: studentB} {
			charge := openCharge(id, studentID)
			reversal := &models.EssayReviewTransaction{ID: uuid.New(), StudentID: studentID, Subtotal: 1, EntryType: models.ReviewEntryRefund}

			expectTx(mockRepo)
			mockRepo.On("LockTransaction", mock.Anything, mock.Anything, id).Return(charge, nil)
			mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).Return(&models.Student{ID: studentID}, nil)
			mockRepo.On("InsertRefund", mock.Anything, mock.Anything, charge).Return(reversal, nil)
			mockRepo.On("LinkRefund", mock.Anything, mock.Anything, id, reversal.ID).Return(charge, nil)
			mockRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, studentID, reversal.Subtotal).Return(nil)
		}

		scheduler := NewJobScheduler(&data.Repository{EssayReview: mockRepo}, nil, config.Jobs{StaleReviewRefundDays: 30, MaxReviewBalance: testMaxReviewBalance})
		scheduler.RefundStaleReviewsJob(30)

		mockRepo.AssertExpectations(t)
	})

	t.Run("a candidate already resolved by something else is skipped, not counted as a failure", func(t *testing.T) {
		t.Parallel()

		id, studentID := uuid.New(), uuid.New()
		completedStatus := models.ReviewStatusCompleted
		alreadyCompleted := &models.EssayReviewTransaction{
			ID: id, StudentID: studentID, EntryType: models.ReviewEntrySpend, Status: &completedStatus,
		}

		mockRepo := mocks.NewEssayReviewRepository(t)
		mockRepo.On("FindStaleOpenReviews", mock.Anything, 30).Return([]uuid.UUID{id}, nil)
		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, id).Return(alreadyCompleted, nil)

		scheduler := NewJobScheduler(&data.Repository{EssayReview: mockRepo}, nil, config.Jobs{StaleReviewRefundDays: 30, MaxReviewBalance: testMaxReviewBalance})
		scheduler.RefundStaleReviewsJob(30)

		mockRepo.AssertNotCalled(t, "InsertRefund", mock.Anything, mock.Anything, mock.Anything)
		mockRepo.AssertExpectations(t)
	})

	t.Run("one candidate failing doesn't stop the rest of the batch", func(t *testing.T) {
		t.Parallel()

		failID, okID := uuid.New(), uuid.New()
		studentID := uuid.New()
		okCharge := openCharge(okID, studentID)
		reversal := &models.EssayReviewTransaction{ID: uuid.New(), StudentID: studentID, Subtotal: 1, EntryType: models.ReviewEntryRefund}

		mockRepo := mocks.NewEssayReviewRepository(t)
		mockRepo.On("FindStaleOpenReviews", mock.Anything, 30).Return([]uuid.UUID{failID, okID}, nil)

		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, failID).
			Return(nil, errors.New("row lookup failed"))

		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, okID).Return(okCharge, nil)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).Return(&models.Student{ID: studentID}, nil)
		mockRepo.On("InsertRefund", mock.Anything, mock.Anything, okCharge).Return(reversal, nil)
		mockRepo.On("LinkRefund", mock.Anything, mock.Anything, okID, reversal.ID).Return(okCharge, nil)
		mockRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, studentID, reversal.Subtotal).Return(nil)

		scheduler := NewJobScheduler(&data.Repository{EssayReview: mockRepo}, nil, config.Jobs{StaleReviewRefundDays: 30, MaxReviewBalance: testMaxReviewBalance})
		scheduler.RefundStaleReviewsJob(30)

		mockRepo.AssertExpectations(t)
	})

	t.Run("a lookup error finding candidates is logged, not a panic", func(t *testing.T) {
		t.Parallel()

		mockRepo := mocks.NewEssayReviewRepository(t)
		mockRepo.On("FindStaleOpenReviews", mock.Anything, 30).Return(nil, errors.New("database error"))

		scheduler := NewJobScheduler(&data.Repository{EssayReview: mockRepo}, nil, config.Jobs{StaleReviewRefundDays: 30, MaxReviewBalance: testMaxReviewBalance})
		scheduler.RefundStaleReviewsJob(30)

		mockRepo.AssertExpectations(t)
	})
}
