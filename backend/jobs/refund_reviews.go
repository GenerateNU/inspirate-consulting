package jobs

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	dbinterface "inspirate-consulting/internal/data/db-interface"
	essayreview "inspirate-consulting/internal/handlers/essay_review"
)

// RefundStaleReviewsJob auto-refunds essay reviews that have sat open past
// staleDays, and any whose essay no longer exists. Re-running this is safe:
// a row that gets refunded falls out of the "open" bucket permanently via
// essay_review_transaction's generated status column, so it won't be
// re-selected on a later run.
func (j *JobScheduler) RefundStaleReviewsJob(staleDays int) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("refund stale reviews job panicked", "panic", r)
		}
	}()

	ctx := context.Background()

	ids, err := j.repo.EssayReview.FindStaleOpenReviews(ctx, staleDays)
	if err != nil {
		slog.Error("failed to find stale open reviews", "error", err)
		return
	}

	refunded, failed := 0, 0
	for _, id := range ids {
		if err := j.refundOne(ctx, id); err != nil {
			slog.Error("failed to auto-refund stale review", "transaction_id", id, "error", err)
			failed++
			continue
		}
		refunded++
	}

	slog.Info("stale review refund job complete", "candidates", len(ids), "refunded", refunded, "failed", failed)
}

// refundOne re-locks and re-checks the transaction fresh, right before
// refunding it. If it changed state since FindStaleOpenReviews ran (e.g. a
// counselor just completed it), Refundable catches that and this is treated
// as nothing to do, not a failure.
func (j *JobScheduler) refundOne(ctx context.Context, id uuid.UUID) error {
	return j.repo.EssayReview.WithTx(ctx, func(db dbinterface.QueryInterface) error {
		charge, err := j.repo.EssayReview.LockTransaction(ctx, db, id)
		if err != nil {
			return err
		}

		if err := essayreview.Refundable(charge); err != nil {
			return nil
		}

		if _, err := j.repo.EssayReview.LockStudent(ctx, db, charge.StudentID); err != nil {
			return err
		}

		reversal, err := j.repo.EssayReview.InsertRefund(ctx, db, charge)
		if err != nil {
			return err
		}

		if _, err := j.repo.EssayReview.LinkRefund(ctx, db, charge.ID, reversal.ID); err != nil {
			return err
		}

		return j.repo.EssayReview.AdjustStudentBalance(ctx, db, charge.StudentID, reversal.Subtotal)
	})
}
