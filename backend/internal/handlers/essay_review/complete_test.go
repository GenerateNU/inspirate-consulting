package essayreview

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/data/aws/sqsclient"
	mocks "inspirate-consulting/internal/data/repo-mocks"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

// fakeSQS records the last message sent, so tests can assert on it without a real queue.
type fakeSQS struct {
	lastInput *awssqs.SendMessageInput
}

func (f *fakeSQS) SendMessage(ctx context.Context, params *awssqs.SendMessageInput, optFns ...func(*awssqs.Options)) (*awssqs.SendMessageOutput, error) {
	f.lastInput = params
	return &awssqs.SendMessageOutput{}, nil
}

// Unit tests for the CompleteEssayReview handler logic without HTTP or database dependencies.
func TestHandler_CompleteEssayReview(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	rejections := []struct {
		name       string
		review     *models.EssayReviewTransaction
		wantStatus int
	}{
		{"a reversal row is not a review", transactionRow(func(row *models.EssayReviewTransaction) {
			row.EntryType = models.ReviewEntryRefund
			row.Subtotal = 1
		}), 400},
		{"an adjustment row is not a review", transactionRow(func(row *models.EssayReviewTransaction) {
			row.EntryType = models.ReviewEntryAdjustment
			row.Subtotal = 5
			row.EssayID = nil
		}), 400},
		{"an already refunded review", transactionRow(func(row *models.EssayReviewTransaction) {
			reversalID := uuid.New()
			row.Refund = &reversalID
		}), 409},
		{"an already completed review", transactionRow(func(row *models.EssayReviewTransaction) {
			row.CompletedAt = &fixedTime
		}), 409},
	}

	for _, tc := range rejections {
		t.Run(tc.name+" is rejected without writing", func(t *testing.T) {
			t.Parallel()

			mockRepo := mocks.NewEssayReviewRepository(t)
			expectTx(mockRepo)
			mockRepo.On("LockTransaction", mock.Anything, mock.Anything, tc.review.ID).Return(tc.review, nil)

			handler := NewHandler(mockRepo, nil, nil, nil)
			res, err := handler.CompleteEssayReview(ctx, tc.review.ID, nil)

			assert.Nil(t, res)
			require.Error(t, err)
			assert.Equal(t, tc.wantStatus, err.(errs.HTTPError).Code)
			mockRepo.AssertNotCalled(t, "MarkCompleted", mock.Anything, mock.Anything, mock.Anything)
		})
	}

	t.Run("success marks the review completed and leaves the balance alone", func(t *testing.T) {
		t.Parallel()

		studentID, essayID := uuid.New(), uuid.New()
		review := transactionRow(func(row *models.EssayReviewTransaction) {
			row.StudentID = studentID
			row.EssayID = &essayID
		})

		completedStatus := models.ReviewStatusCompleted
		completed := &models.EssayReviewTransaction{
			ID: review.ID, StudentID: studentID, EssayID: &essayID, Subtotal: -1,
			EntryType: models.ReviewEntrySpend, Status: &completedStatus,
		}

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, review.ID).Return(review, nil)
		mockRepo.On("MarkCompleted", mock.Anything, mock.Anything, review.ID, (*string)(nil)).Return(completed, nil)
		// notifyStudentReviewCompleted is best-effort; failing the lookup here
		// just logs - this test only asserts the completion itself.
		mockRepo.On("DB").Return(nil)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(nil, errors.New("lookup failed"))

		handler := NewHandler(mockRepo, nil, nil, nil)
		res, err := handler.CompleteEssayReview(ctx, review.ID, nil)

		require.NoError(t, err)
		assert.Equal(t, completed, res)
		// completing spends nothing: the charge was taken at request time
		mockRepo.AssertNotCalled(t, "AdjustStudentBalance", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("feedback is passed through to MarkCompleted", func(t *testing.T) {
		t.Parallel()

		studentID, essayID := uuid.New(), uuid.New()
		review := transactionRow(func(row *models.EssayReviewTransaction) {
			row.StudentID = studentID
			row.EssayID = &essayID
		})
		feedback := "Great work on the intro, tighten up the conclusion."

		completedStatus := models.ReviewStatusCompleted
		completed := &models.EssayReviewTransaction{
			ID: review.ID, StudentID: studentID, EssayID: &essayID, Subtotal: -1,
			EntryType: models.ReviewEntrySpend, Status: &completedStatus, Feedback: &feedback,
		}

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, review.ID).Return(review, nil)
		mockRepo.On("MarkCompleted", mock.Anything, mock.Anything, review.ID, &feedback).Return(completed, nil)
		mockRepo.On("DB").Return(nil)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(nil, errors.New("lookup failed"))

		handler := NewHandler(mockRepo, nil, nil, nil)
		res, err := handler.CompleteEssayReview(ctx, review.ID, &feedback)

		require.NoError(t, err)
		assert.Equal(t, completed, res)
	})

	t.Run("student is notified by email on successful completion", func(t *testing.T) {
		t.Parallel()

		studentID, essayID, userID := uuid.New(), uuid.New(), uuid.New()
		review := transactionRow(func(row *models.EssayReviewTransaction) {
			row.StudentID = studentID
			row.EssayID = &essayID
		})
		feedback := "Nice work."
		completedStatus := models.ReviewStatusCompleted
		completed := &models.EssayReviewTransaction{
			ID: review.ID, StudentID: studentID, EssayID: &essayID, Subtotal: -1,
			EntryType: models.ReviewEntrySpend, Status: &completedStatus, Feedback: &feedback,
		}

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, review.ID).Return(review, nil)
		mockRepo.On("MarkCompleted", mock.Anything, mock.Anything, review.ID, &feedback).Return(completed, nil)
		mockRepo.On("DB").Return(nil)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(&models.Student{ID: studentID, UserID: userID}, nil)

		mockUserRepo := mocks.NewUserRepository(t)
		mockUserRepo.On("FetchUser", mock.Anything, models.FetchUserInput{ID: userID}).
			Return(&models.FetchUserOutput{Body: &models.User{ID: userID, Email: "student@example.com"}}, nil)

		fake := &fakeSQS{}
		sqsClient := sqsclient.NewSQSClientWithAPI(fake, "test-queue-url")

		handler := NewHandler(mockRepo, nil, mockUserRepo, sqsClient)
		res, err := handler.CompleteEssayReview(ctx, review.ID, &feedback)

		require.NoError(t, err)
		assert.Equal(t, completed, res)
		require.NotNil(t, fake.lastInput, "expected a review-completed email to be queued")
		var sent models.QueueEmailNotificationRequestBody
		require.NoError(t, json.Unmarshal([]byte(*fake.lastInput.MessageBody), &sent))
		assert.Equal(t, "student@example.com", sent.UserEmail)
		assert.Equal(t, models.EmailKindReviewCompleted, sent.Kind)
		assert.Equal(t, feedback, sent.Feedback)
	})

	t.Run("notification failure is swallowed, completion still succeeds", func(t *testing.T) {
		t.Parallel()

		studentID, essayID, userID := uuid.New(), uuid.New(), uuid.New()
		review := transactionRow(func(row *models.EssayReviewTransaction) {
			row.StudentID = studentID
			row.EssayID = &essayID
		})
		completedStatus := models.ReviewStatusCompleted
		completed := &models.EssayReviewTransaction{
			ID: review.ID, StudentID: studentID, EssayID: &essayID, Subtotal: -1,
			EntryType: models.ReviewEntrySpend, Status: &completedStatus,
		}

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, review.ID).Return(review, nil)
		mockRepo.On("MarkCompleted", mock.Anything, mock.Anything, review.ID, (*string)(nil)).Return(completed, nil)
		mockRepo.On("DB").Return(nil)
		mockRepo.On("LockStudent", mock.Anything, mock.Anything, studentID).
			Return(&models.Student{ID: studentID, UserID: userID}, nil)

		mockUserRepo := mocks.NewUserRepository(t)
		mockUserRepo.On("FetchUser", mock.Anything, models.FetchUserInput{ID: userID}).
			Return(nil, errors.New("user lookup failed"))

		handler := NewHandler(mockRepo, nil, mockUserRepo, nil)
		res, err := handler.CompleteEssayReview(ctx, review.ID, nil)

		require.NoError(t, err)
		assert.Equal(t, completed, res)
	})

	t.Run("unknown review propagates the repository error", func(t *testing.T) {
		t.Parallel()

		id := uuid.New()

		mockRepo := mocks.NewEssayReviewRepository(t)
		expectTx(mockRepo)
		mockRepo.On("LockTransaction", mock.Anything, mock.Anything, id).
			Return(nil, errs.NotFound("essay review", "id", id.String()))

		handler := NewHandler(mockRepo, nil, nil, nil)
		res, err := handler.CompleteEssayReview(ctx, id, nil)

		assert.Nil(t, res)
		require.Error(t, err)
		assert.Equal(t, 404, err.(errs.HTTPError).Code)
	})
}
