package essayRepository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (r *EssayRepository) GetEssaysFromStudent(ctx context.Context, studentID uuid.UUID, filter models.GetEssaysFromStudentFilter) ([]models.Essays, error) {
	selectQuery, err := schema.ReadSQLBaseScript("get_essays_from_student.sql", SqlEssayFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	rows, err := r.db.Query(ctx, selectQuery, studentID, filter.CollegeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	essays, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Essays])
	if err != nil {
		return nil, fmt.Errorf("failed to collect essays: %w", err)
	}

	return essays, nil
}

func (r *EssayRepository) GetEssaysByGroup(ctx context.Context, essayGroupID uuid.UUID) ([]models.Essays, error) {
	selectQuery, err := schema.ReadSQLBaseScript("get_essays_by_group.sql", SqlEssayFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	rows, err := r.db.Query(ctx, selectQuery, essayGroupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	essays, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.Essays])

	if err != nil {
		return nil, fmt.Errorf("failed to collect essays: %w", err)
	}

	return essays, nil
}

// GetEssayStatusSummary counts a student's non-archived essays per status,
// for the Not Started / Drafting / Needs Review / Completed summary cards.
func (r *EssayRepository) GetEssayStatusSummary(ctx context.Context, studentID uuid.UUID) (*models.EssayStatusSummary, error) {
	selectQuery, err := schema.ReadSQLBaseScript("get_essay_status_summary.sql", SqlEssayFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	rows, err := r.db.Query(ctx, selectQuery, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summary, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.EssayStatusSummary])
	if err != nil {
		return nil, fmt.Errorf("failed to collect essay status summary: %w", err)
	}

	return &summary, nil
}

func (r *EssayRepository) GetEssay(ctx context.Context, essayID uuid.UUID) (*models.Essays, error) {
	selectQuery, err := schema.ReadSQLBaseScript("get_essay.sql", SqlEssayFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	rows, err := r.db.Query(ctx, selectQuery, essayID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	essay, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.Essays])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound("essay", "id", essayID.String())
		}
		return nil, err
	}

	return &essay, nil
}
