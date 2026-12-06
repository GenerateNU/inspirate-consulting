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

const testMaxReviewBalance = 5

func newReplenishTestScheduler(t *testing.T) (*JobScheduler, *mocks.EssayReviewRepository) {
	t.Helper()

	mockRepo := mocks.NewEssayReviewRepository(t)
	mockRepo.On("DB").Return(nil)
	// run the callback so the per-student orchestration is exercised
	mockRepo.On("WithTx", mock.Anything, mock.Anything).Maybe().
		Return(func(ctx context.Context, fn func(db dbinterface.QueryInterface) error) error {
			return fn(nil)
		})

	return NewJobScheduler(&data.Repository{EssayReview: mockRepo}, nil, config.Jobs{StaleReviewRefundDays: 7, MaxReviewBalance: testMaxReviewBalance}), mockRepo
}

func expectDue(mockRepo *mocks.EssayReviewRepository, ids []uuid.UUID, err error) {
	mockRepo.On("ListStudentsDueForReplenish", mock.Anything, mock.Anything, models.ReviewReplenishIntervalDays).Return(ids, err)
}

func expectBalance(mockRepo *mocks.EssayReviewRepository, id uuid.UUID, balance int) {
	mockRepo.On("LockStudent", mock.Anything, mock.Anything, id).
		Return(&models.Student{ID: id, ReviewBalance: balance}, nil)
}

func TestReplenishReviewBalancesJob(t *testing.T) {
	t.Parallel()

	t.Run("tops a partially used balance back up to the max", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()
		scheduler, mockRepo := newReplenishTestScheduler(t)
		expectDue(mockRepo, []uuid.UUID{studentID}, nil)
		expectBalance(mockRepo, studentID, testMaxReviewBalance-3)
		mockRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, studentID, 3).Return(nil)
		mockRepo.On("InsertAdjustment", mock.Anything, mock.Anything, studentID, 3).Return(nil)
		mockRepo.On("MarkReplenished", mock.Anything, mock.Anything, studentID).Return(nil)

		scheduler.ReplenishReviewBalancesJob()
	})

	t.Run("a full or above-max balance is left alone but its cycle restarts", func(t *testing.T) {
		t.Parallel()

		full, aboveMax := uuid.New(), uuid.New()
		scheduler, mockRepo := newReplenishTestScheduler(t)
		expectDue(mockRepo, []uuid.UUID{full, aboveMax}, nil)
		expectBalance(mockRepo, full, testMaxReviewBalance)
		expectBalance(mockRepo, aboveMax, testMaxReviewBalance+2)
		mockRepo.On("MarkReplenished", mock.Anything, mock.Anything, full).Return(nil)
		mockRepo.On("MarkReplenished", mock.Anything, mock.Anything, aboveMax).Return(nil)

		scheduler.ReplenishReviewBalancesJob()

		mockRepo.AssertNotCalled(t, "AdjustStudentBalance", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
		mockRepo.AssertNotCalled(t, "InsertAdjustment", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("one student's failure does not stop the rest", func(t *testing.T) {
		t.Parallel()

		failing, ok := uuid.New(), uuid.New()
		scheduler, mockRepo := newReplenishTestScheduler(t)
		expectDue(mockRepo, []uuid.UUID{failing, ok}, nil)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, failing).Return(nil, errors.New("lock failed"))
		expectBalance(mockRepo, ok, 0)
		mockRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, ok, testMaxReviewBalance).Return(nil)
		mockRepo.On("InsertAdjustment", mock.Anything, mock.Anything, ok, testMaxReviewBalance).Return(nil)
		mockRepo.On("MarkReplenished", mock.Anything, mock.Anything, ok).Return(nil)

		scheduler.ReplenishReviewBalancesJob()

		mockRepo.AssertNotCalled(t, "MarkReplenished", mock.Anything, mock.Anything, failing)
	})

	t.Run("a ledger failure skips marking so the student is retried next run", func(t *testing.T) {
		t.Parallel()

		studentID := uuid.New()
		scheduler, mockRepo := newReplenishTestScheduler(t)
		expectDue(mockRepo, []uuid.UUID{studentID}, nil)
		expectBalance(mockRepo, studentID, 1)
		mockRepo.On("AdjustStudentBalance", mock.Anything, mock.Anything, studentID, testMaxReviewBalance-1).Return(nil)
		mockRepo.On("InsertAdjustment", mock.Anything, mock.Anything, studentID, testMaxReviewBalance-1).Return(errors.New("insert failed"))

		scheduler.ReplenishReviewBalancesJob()

		mockRepo.AssertNotCalled(t, "MarkReplenished", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("listing failure stops before any student is touched", func(t *testing.T) {
		t.Parallel()

		scheduler, mockRepo := newReplenishTestScheduler(t)
		expectDue(mockRepo, nil, errors.New("query failed"))

		scheduler.ReplenishReviewBalancesJob()

		mockRepo.AssertNotCalled(t, "WithTx", mock.Anything, mock.Anything)
		mockRepo.AssertNotCalled(t, "LockStudent", mock.Anything, mock.Anything, mock.Anything)
	})
}
