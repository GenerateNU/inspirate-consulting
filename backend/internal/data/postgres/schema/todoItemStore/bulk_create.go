package todoItemRepository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"inspirate-consulting/internal/data/postgres/schema"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

// BulkCreateTodoItems assigns one task to many of a counselor's students in a single
// transaction. Every row shares one assignment_id, and module tasks also grant media access.
func (r *TodoItemRepository) BulkCreateTodoItems(ctx context.Context, p models.BulkCreateTodoItemsParams) (uuid.UUID, []models.TodoItem, error) {
	resolveQuery, err := schema.ReadSQLBaseScript("resolve_counselor_students.sql", SqlTodoItemFiles)
	if err != nil {
		return uuid.Nil, nil, err
	}
	insertQuery, err := schema.ReadSQLBaseScript("bulk_create_todo_items.sql", SqlTodoItemFiles)
	if err != nil {
		return uuid.Nil, nil, err
	}
	grantQuery, err := schema.ReadSQLBaseScript("grant_media_access_bulk.sql", SqlTodoItemFiles)
	if err != nil {
		return uuid.Nil, nil, err
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return uuid.Nil, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }() // does nothing once committed

	// The pool uses the simple protocol, which can't encode []uuid.UUID, so pass
	// UUID arrays as strings (the SQL casts them to uuid[]).
	studentIDs := uuidStrings(p.StudentIDs)
	years := p.Years
	if years == nil {
		years = []int{}
	}

	// Resolve to only this counselor's students, deduplicated
	rows, err := tx.Query(ctx, resolveQuery, p.CounselorID, p.All, studentIDs, years)
	if err != nil {
		return uuid.Nil, nil, err
	}
	resolvedIDs, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return uuid.Nil, nil, err
	}
	if len(resolvedIDs) == 0 {
		return uuid.Nil, nil, errs.BadRequest("no matching students to assign")
	}
	resolved := uuidStrings(resolvedIDs)

	// One row per student, all sharing assignment_id
	assignmentID := uuid.New()
	rows, err = tx.Query(ctx, insertQuery,
		p.UserID, p.Title, p.Description, p.Deadline, p.LinkType,
		p.CollegeID, p.MediaID, assignmentID, resolved)
	if err != nil {
		return uuid.Nil, nil, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[models.TodoItem])
	if err != nil {
		return uuid.Nil, nil, err
	}

	// Module tasks: grant access to the video, in the same transaction
	if p.MediaID != nil {
		if _, err := tx.Exec(ctx, grantQuery, *p.MediaID, resolved); err != nil {
			return uuid.Nil, nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return uuid.Nil, nil, err
	}
	return assignmentID, items, nil
}

// uuidStrings converts UUIDs to strings for use as a uuid[] query argument.
// Returns an empty slice, never nil, so Postgres gets an empty array rather than NULL.
func uuidStrings(ids []uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}
