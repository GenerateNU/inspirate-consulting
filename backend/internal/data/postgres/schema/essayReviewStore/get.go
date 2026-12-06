package essayReviewRepository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	dbinterface "inspirate-consulting/internal/data/db-interface"
	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

// LockStudent reads a student and holds a row lock until the surrounding
// transaction ends.
func (r *EssayReviewRepository) LockStudent(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID) (*models.Student, error) {
	lockQuery, err := schema.ReadSQLBaseScript("get_essay_review.sql", SqlEssayReviewFiles)
	if err != nil {
		return nil, err
	}

	student := &models.Student{}
	err = db.QueryRow(ctx, lockQuery, id).Scan(
		&student.ID,
		&student.UserID,
		&student.GraduationYear,
		&student.Organization,
		&student.GPA,
		&student.WeightedGPA,
		&student.ReviewBalance,
		&student.CounselorID,
		&student.Interest,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound("student", "id", id.String())
		}
		return nil, err
	}

	return student, nil
}

// LockTransaction reads a transaction row and holds a row lock until the
// surrounding transaction ends.
func (r *EssayReviewRepository) LockTransaction(ctx context.Context, db dbinterface.QueryInterface, id uuid.UUID) (*models.EssayReviewTransaction, error) {
	lockQuery, err := schema.ReadSQLBaseScript("lock_essay_review_transaction.sql", SqlEssayReviewFiles)
	if err != nil {
		return nil, err
	}

	transaction, err := collectOne(ctx, db, lockQuery, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound("essay review", "id", id.String())
		}
		return nil, err
	}

	return transaction, nil
}

// FindOpenReviewForEssay returns nil when the essay has no review in flight.
func (r *EssayReviewRepository) FindOpenReviewForEssay(ctx context.Context, db dbinterface.QueryInterface, essayID uuid.UUID) (*uuid.UUID, error) {
	selectQuery, err := schema.ReadSQLBaseScript("find_open_essay_review.sql", SqlEssayReviewFiles)
	if err != nil {
		return nil, err
	}

	var openReviewID uuid.UUID
	switch err := db.QueryRow(ctx, selectQuery, essayID).Scan(&openReviewID); {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, nil
	case err != nil:
		return nil, err
	}

	return &openReviewID, nil
}

// FindEssayReviewStatus returns the most recent spend for an essay.
func (r *EssayReviewRepository) FindEssayReviewStatus(ctx context.Context, db dbinterface.QueryInterface, essayID uuid.UUID) (*models.EssayReviewStatus, error) {
	selectQuery, err := schema.ReadSQLBaseScript("get_essay_review_status.sql", SqlEssayReviewFiles)
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(ctx, selectQuery, essayID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	status, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[models.EssayReviewStatus])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound("essay review", "essay_id", essayID.String())
		}
		return nil, err
	}

	return &status, nil
}

// FindStaleOpenReviews returns the IDs of open reviews older than staleDays,
// plus any whose essay no longer exists. Returns bare IDs, not locked rows -
// callers re-lock and re-check each one individually right before acting on
// it, so this listing query never holds a lock across a whole batch.
func (r *EssayReviewRepository) FindStaleOpenReviews(ctx context.Context, staleDays int) ([]uuid.UUID, error) {
	selectQuery, err := schema.ReadSQLBaseScript("find_stale_open_reviews.sql", SqlEssayReviewFiles)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, selectQuery, staleDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func (r *EssayReviewRepository) FindEssayStudentID(ctx context.Context, db dbinterface.QueryInterface, essayID uuid.UUID) (uuid.UUID, error) {
	selectQuery, err := schema.ReadSQLBaseScript("get_essay_student_id.sql", SqlEssayReviewFiles)
	if err != nil {
		return uuid.Nil, err
	}

	var studentID uuid.UUID
	if err := db.QueryRow(ctx, selectQuery, essayID).Scan(&studentID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, errs.NotFound("essay", "id", essayID.String())
		}
		return uuid.Nil, err
	}

	return studentID, nil
}
