package essayRepository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func (r *EssayRepository) CreateEssay(ctx context.Context, studentID uuid.UUID, essay models.CreateEssayBody) error {
	insertQuery, err := schema.ReadSQLBaseScript("create_essay.sql", SqlEssayFiles)
	if err != nil {
		return errs.InternalServerError("Failed to read base query: ", err.Error())
	}

	_, err = r.db.Exec(ctx, insertQuery,
		studentID, essay.Type, essay.CollegeID, essay.LinkToContent, essay.EssayGroupID,
		essay.PromptID, essay.Name, essay.WordCount)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			switch pgErr.ConstraintName {
			case "essays_essay_group_id_fkey":
				return errs.NotFound("essay group", "id", essay.EssayGroupID.String())
			case "essays_prompt_id_fkey":
				return errs.NotFound("essay prompt", "id", essay.PromptID.String())
			}
		}

		return err
	}

	return nil
}
