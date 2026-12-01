package essayPromptRepository

import (
	"context"

	"github.com/google/uuid"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
)

func (r *EssayPromptRepository) DeleteEssayPrompt(ctx context.Context, id uuid.UUID) error {
	deleteQuery, err := schema.ReadSQLBaseScript("delete_essay_prompt.sql", SqlEssayPromptFiles)
	if err != nil {
		return errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	tag, err := r.db.Exec(ctx, deleteQuery, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errs.NotFound("essay prompt", "id", id.String())
	}

	return nil
}
