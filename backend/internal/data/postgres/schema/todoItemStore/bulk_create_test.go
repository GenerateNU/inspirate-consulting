package todoItemRepository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/models"
)

func TestBulkCreateTodoItems_DedupesAndScopesToCounselor(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorA, counselorAUserID := createTestCounselor(t, db)
	studentA1 := createTestStudentWithCounselor(t, db, counselorA, 2018)
	studentA2 := createTestStudentWithCounselor(t, db, counselorA, 2018)
	counselorB, _ := createTestCounselor(t, db)
	studentB := createTestStudentWithCounselor(t, db, counselorB, 2018)

	assignmentID, items, err := repo.BulkCreateTodoItems(ctx, models.BulkCreateTodoItemsParams{
		CounselorID: counselorA,
		UserID:      counselorAUserID,
		Title:       "Request transcripts",
		// studentA1 is picked individually AND by year: should get one task.
		// studentB belongs to counselor B: should get none.
		StudentIDs: []uuid.UUID{studentA1, studentB},
		Years:      []int{2018},
	})
	require.NoError(t, err)

	require.Len(t, items, 2) // A1 and A2, once each
	got := map[string]bool{}
	for _, item := range items {
		got[item.StudentID] = true
		require.NotNil(t, item.AssignmentID)
		assert.Equal(t, assignmentID, *item.AssignmentID)
	}
	assert.True(t, got[studentA1.String()])
	assert.True(t, got[studentA2.String()])
	assert.False(t, got[studentB.String()])
}

// Runs over the simple protocol, like production.
func TestBulkCreateTodoItems_SimpleProtocol(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupSimpleProtocolRepo(t)
	ctx := context.Background()

	counselor, counselorUserID := createTestCounselor(t, db)
	byID := createTestStudentWithCounselor(t, db, counselor, 2027)
	byYear := createTestStudentWithCounselor(t, db, counselor, 2028)

	var mediaID string
	require.NoError(t, db.QueryRow(ctx,
		`INSERT INTO public.media (title, description, s3_key) VALUES ('m', 'd', 'media/m.mp4') RETURNING id`,
	).Scan(&mediaID))
	module := models.TodoLinkModule

	_, items, err := repo.BulkCreateTodoItems(ctx, models.BulkCreateTodoItemsParams{
		CounselorID: counselor,
		UserID:      counselorUserID,
		Title:       "Watch the essay video",
		LinkType:    &module,
		MediaID:     &mediaID,
		StudentIDs:  []uuid.UUID{byID},
		Years:       []int{2028},
	})
	require.NoError(t, err)
	require.Len(t, items, 2)

	var granted int
	require.NoError(t, db.QueryRow(ctx,
		`SELECT count(*) FROM public.media_access WHERE media_id = $1 AND student_id = ANY($2::uuid[])`,
		mediaID, []string{byID.String(), byYear.String()},
	).Scan(&granted))
	assert.Equal(t, 2, granted)
}
