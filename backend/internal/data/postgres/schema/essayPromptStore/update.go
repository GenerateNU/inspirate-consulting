package essayPromptRepository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (r *EssayPromptRepository) UpdateEssayPrompt(ctx context.Context, id uuid.UUID, body models.UpdateEssayPromptBody) (*models.EssayPrompt, error) {
	updateQuery, err := schema.ReadSQLBaseScript("update_essay_prompt.sql", SqlEssayPromptFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	rows, err := r.db.Query(ctx, updateQuery,
		id, body.Name, body.Prompt, body.LimitAmount, body.LimitUnit, body.DueDate, body.AppliesTo)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	prompt, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[models.EssayPrompt])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.NotFound("essay prompt", "id", id.String())
		}
		return nil, err
	}

	return &prompt, nil
}
