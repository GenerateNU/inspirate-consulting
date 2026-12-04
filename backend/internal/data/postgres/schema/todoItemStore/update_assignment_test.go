package todoItemRepository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/models"
)

// removing a student keeps their task if they already completed it
func TestUpdateTodoAssignment_RemoveKeepsCompleted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID, counselorUserID := createTestCounselor(t, db)
	done := createTestStudentWithCounselor(t, db, counselorID, 2018)
	notDone := createTestStudentWithCounselor(t, db, counselorID, 2018)

	assignmentID, items, err := repo.BulkCreateTodoItems(ctx, models.BulkCreateTodoItemsParams{
		CounselorID: counselorID,
		UserID:      counselorUserID,
		Title:       "Request transcripts",
		StudentIDs:  []uuid.UUID{done, notDone},
	})
	require.NoError(t, err)

	// mark one student's task complete
	for _, item := range items {
		if item.StudentID == done.String() {
			_, err := db.Exec(ctx, `UPDATE public.todo_items SET completed_at = now() WHERE id = $1`, item.ID)
			require.NoError(t, err)
		}
	}

	newTitle := "Request official transcripts"
	updated, err := repo.UpdateTodoAssignment(ctx, models.UpdateTodoAssignmentParams{
		AssignmentID:     assignmentID,
		CounselorID:      counselorID,
		UserID:           counselorUserID,
		Title:            &newTitle,
		RemoveStudentIDs: []uuid.UUID{done, notDone},
	})
	require.NoError(t, err)

	// only the completed task remains, with the new title
	require.Len(t, updated, 1)
	assert.Equal(t, done.String(), updated[0].StudentID)
	assert.Equal(t, newTitle, updated[0].Title)
}

func TestUpdateTodoAssignment_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)

	counselorID, counselorUserID := createTestCounselor(t, db)
	_, err := repo.UpdateTodoAssignment(context.Background(), models.UpdateTodoAssignmentParams{
		AssignmentID: uuid.New(),
		CounselorID:  counselorID,
		UserID:       counselorUserID,
	})
	assert.Error(t, err)
}

// Runs over the simple protocol, like production: adds and removes students on a
// module assignment, which also grants the added student access to the video.
func TestUpdateTodoAssignment_SimpleProtocol(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupSimpleProtocolRepo(t)
	ctx := context.Background()

	counselorID, counselorUserID := createTestCounselor(t, db)
	kept := createTestStudentWithCounselor(t, db, counselorID, 2027)
	removed := createTestStudentWithCounselor(t, db, counselorID, 2027)
	added := createTestStudentWithCounselor(t, db, counselorID, 2027)

	var mediaID string
	require.NoError(t, db.QueryRow(ctx,
		`INSERT INTO public.media (title, description, s3_key) VALUES ('m', 'd', 'media/m.mp4') RETURNING id`,
	).Scan(&mediaID))
	module := models.TodoLinkModule

	assignmentID, _, err := repo.BulkCreateTodoItems(ctx, models.BulkCreateTodoItemsParams{
		CounselorID: counselorID,
		UserID:      counselorUserID,
		Title:       "Watch the essay video",
		LinkType:    &module,
		MediaID:     &mediaID,
		StudentIDs:  []uuid.UUID{kept, removed},
	})
	require.NoError(t, err)

	updated, err := repo.UpdateTodoAssignment(ctx, models.UpdateTodoAssignmentParams{
		AssignmentID:     assignmentID,
		CounselorID:      counselorID,
		UserID:           counselorUserID,
		AddStudentIDs:    []uuid.UUID{added},
		RemoveStudentIDs: []uuid.UUID{removed},
	})
	require.NoError(t, err)

	got := map[string]bool{}
	for _, item := range updated {
		got[item.StudentID] = true
	}
	assert.Equal(t, map[string]bool{kept.String(): true, added.String(): true}, got)

	var granted bool
	require.NoError(t, db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM public.media_access WHERE media_id = $1 AND student_id = $2)`,
		mediaID, added,
	).Scan(&granted))
	assert.True(t, granted, "added student should get access to the video")
}
