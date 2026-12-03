package chatMessageRepository

import (
	"context"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/models"

	"github.com/jackc/pgx/v5"
)

// ListChatContacts returns the people the caller may message: everyone for a counselor, only counselors otherwise.
func (r *ChatMessageRepository) ListChatContacts(ctx context.Context, params models.ListChatContactsParams) ([]models.ChatContact, error) {
	selectQuery, err := schema.ReadSQLBaseScript("list_chat_contacts.sql", SqlChatMessageFiles)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, selectQuery, params.UserID, params.CounselorID, params.StudentID, params.Query, params.Threshold, params.Limit)
	if err != nil {
		return nil, err
	}

	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.ChatContact])
}
