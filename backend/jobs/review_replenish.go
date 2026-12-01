package jobs

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	dbinterface "inspirate-consulting/internal/data/db-interface"
	"inspirate-consulting/internal/models"
)

// ReplenishReviewBalancesJob tops each due student back up to models.MaxReviewBalance
// and restarts their cycle. Balances already at or above the max are left alone.
func (j *JobScheduler) ReplenishReviewBalancesJob() {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("review replenish job panicked", "panic", r)
		}
	}()

	ctx := context.Background()
	reviews := j.repo.EssayReview

	due, err := reviews.ListStudentsDueForReplenish(ctx, reviews.DB(), models.ReviewReplenishIntervalDays)
	if err != nil {
		slog.Error("failed to fetch students due for replenish", "error", err)
		return
	}

	replenished := 0
	for _, id := range due {
		err := reviews.WithTx(ctx, func(db dbinterface.QueryInterface) error {
			return j.replenishStudent(ctx, db, id, &replenished)
		})
		if err != nil {
			slog.Error("failed to replenish review balance", "student_id", id, "error", err)
		}
	}

	slog.Info("review replenish job finished", "due", len(due), "replenished", replenished)
}

func (j *JobScheduler) replenishStudent(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID, replenished *int) error {
	reviews := j.repo.EssayReview

	student, err := reviews.LockStudent(ctx, db, id)
	if err != nil {
		return err
	}

	if delta := models.MaxReviewBalance - student.ReviewBalance; delta > 0 {
		if err := reviews.AdjustStudentBalance(ctx, db, id, delta); err != nil {
			return err
		}
		if err := reviews.InsertAdjustment(ctx, db, id, delta); err != nil {
			return err
		}
		*replenished++
	}

	return reviews.MarkReplenished(ctx, db, id)
}
