package essayPromptRepository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (r *EssayPromptRepository) CreateEssayPrompt(ctx context.Context, globalCollegeID int64, body models.CreateEssayPromptBody) (*models.EssayPrompt, error) {
	insertQuery, err := schema.ReadSQLBaseScript("create_essay_prompt.sql", SqlEssayPromptFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	appliesTo := body.AppliesTo
	if appliesTo == nil {
		appliesTo = []string{}
	}

	rows, err := r.db.Query(ctx, insertQuery,
		globalCollegeID, body.Name, body.Prompt, body.LimitAmount, body.LimitUnit, body.DueDate, appliesTo)
	if err != nil {
		return nil, mapEssayPromptErr(err, globalCollegeID)
	}
	defer rows.Close()

	prompt, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.EssayPrompt])
	if err != nil {
		return nil, mapEssayPromptErr(err, globalCollegeID)
	}

	return &prompt, nil
}

// mapEssayPromptErr turns a dangling global_college_id FK violation into a
// friendly not-found error; everything else is passed through.
func mapEssayPromptErr(err error, globalCollegeID int64) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return errs.NotFound("global college", "id", globalCollegeID)
	}
	return err
}
