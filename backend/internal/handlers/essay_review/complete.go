package essayreview

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	dbinterface "inspirate-consulting/internal/data/db-interface"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (h *Handler) CompleteEssayReview(ctx context.Context, id uuid.UUID, feedback *string) (*models.EssayReviewTransaction, error) {
	var completed *models.EssayReviewTransaction

	err := h.EssayReviewRepository.WithTx(ctx, func(db dbinterface.QueryInterface) error {
		review, err := h.EssayReviewRepository.LockTransaction(ctx, db, id)
		if err != nil {
			return err
		}

		if err := h.Authorizer.CanAccessStudent(ctx, review.StudentID); err != nil {
			return err
		}

		if err := completable(review); err != nil {
			return err
		}

		completed, err = h.EssayReviewRepository.MarkCompleted(ctx, db, id, feedback)
		return err
	})
	if err != nil {
		return nil, err
	}

	h.notifyStudentReviewCompleted(ctx, completed)

	return completed, nil
}

// notifyStudentReviewCompleted is best-effort: the review is already
// completed by the time this runs, so a notification failure is logged and
// swallowed rather than failing a request that already succeeded.
func (h *Handler) notifyStudentReviewCompleted(ctx context.Context, review *models.EssayReviewTransaction) {
	student, err := h.EssayReviewRepository.LockStudent(ctx, h.EssayReviewRepository.DB(), review.StudentID)
	if err != nil {
		slog.Error("failed to look up student for review-completed email", "student_id", review.StudentID, "error", err)
		return
	}

	user, err := h.UserRepository.FetchUser(ctx, models.FetchUserInput{ID: student.UserID})
	if err != nil {
		slog.Error("failed to look up user for review-completed email", "user_id", student.UserID, "error", err)
		return
	}

	feedback := ""
	if review.Feedback != nil {
		feedback = *review.Feedback
	}
	notification := &models.QueueEmailNotificationRequestBody{
		UserEmail: user.Body.Email,
		Kind:      models.EmailKindReviewCompleted,
		Feedback:  feedback,
	}
	if _, err := h.SQSClient.SendEmailNotification(ctx, notification); err != nil {
		slog.Error("failed to queue review-completed email", "error", err, "email", user.Body.Email)
	}
}

func completable(review *models.EssayReviewTransaction) error {
	if review.Status == nil {
		return errs.BadRequest(fmt.Sprintf(
			"only a spend can be completed, this entry_type is %s", review.EntryType,
		))
	}

	switch *review.Status {
	case models.ReviewStatusRefunded:
		return errs.NewHTTPError(http.StatusConflict, errors.New(
			"review has already been refunded and cannot be completed",
		))
	case models.ReviewStatusCompleted:
		return errs.NewHTTPError(http.StatusConflict, errors.New(
			"review has already been completed",
		))
	}

	return nil
}
