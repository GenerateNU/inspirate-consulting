package chatMessageRepository

import (
	"context"
	"errors"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// GetUserRole returns "" for a user with neither a student nor a counselor profile.
func (r *ChatMessageRepository) GetUserRole(ctx context.Context, userID uuid.UUID) (models.Role, error) {
	selectQuery, err := schema.ReadSQLBaseScript("get_user_role.sql", SqlChatMessageFiles)
	if err != nil {
		return "", err
	}

	var role *string
	if err := r.db.QueryRow(ctx, selectQuery, userID).Scan(&role); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errs.NotFound("user", "id", userID)
		}
		return "", err
	}
	if role == nil {
		return "", nil
	}
	return models.Role(*role), nil
}
