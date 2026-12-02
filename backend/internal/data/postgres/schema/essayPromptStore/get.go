package essayPromptRepository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (r *EssayPromptRepository) ListEssayPromptsByCollege(ctx context.Context, globalCollegeID int64) ([]models.EssayPrompt, error) {
	selectQuery, err := schema.ReadSQLBaseScript("list_essay_prompts_by_college.sql", SqlEssayPromptFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	rows, err := r.db.Query(ctx, selectQuery, globalCollegeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	prompts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.EssayPrompt])
	if err != nil {
		return nil, err
	}

	return prompts, nil
}

// ListGeneralEssayPrompts lists prompts that aren't scoped to a college, e.g.
// the Common App personal statement.
func (r *EssayPromptRepository) ListGeneralEssayPrompts(ctx context.Context) ([]models.EssayPrompt, error) {
	selectQuery, err := schema.ReadSQLBaseScript("list_general_essay_prompts.sql", SqlEssayPromptFiles)
	if err != nil {
		return nil, errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	rows, err := r.db.Query(ctx, selectQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	prompts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.EssayPrompt])
	if err != nil {
		return nil, err
	}

	return prompts, nil
}
