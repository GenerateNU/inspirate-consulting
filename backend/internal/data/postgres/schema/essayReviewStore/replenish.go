package essayReviewRepository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	dbinterface "inspirate-consulting/internal/data/db-interface"
	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
)

// ListStudentsDueForReplenish skips students whose account has expired.
func (r *EssayReviewRepository) ListStudentsDueForReplenish(ctx context.Context, db dbinterface.QueryInterface, intervalDays int) ([]uuid.UUID, error) {
	selectQuery, err := schema.ReadSQLBaseScript("list_students_due_for_replenish.sql", SqlEssayReviewFiles)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(ctx, selectQuery, intervalDays)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func (r *EssayReviewRepository) MarkReplenished(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID) error {
	updateQuery, err := schema.ReadSQLBaseScript("mark_student_replenished.sql", SqlEssayReviewFiles)
	if err != nil {
		return err
	}

	tag, err := db.Exec(ctx, updateQuery, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errs.NotFound("student", "id", id.String())
	}

	return nil
}
