package essayRepository

import (
	"context"
	"errors"
	"net/http"
	"testing"

	testutils "inspirate-consulting/internal/data/postgres/testUtils"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
)

// Regression test: UpdateStatus returns the updated essay via RowToStructByPos, so the
// RETURNING clause must list all 7 columns of models.Essays in order.
func TestUpdateStatus(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	groupID := insertEssayGroup(t, db, studentID, "Common App")

	created := createEssay(t, repo, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
		EssayGroupID:  &groupID,
	})

	updated, err := repo.UpdateStatus(ctx, created.ID, models.Completed)
	if err != nil {
		t.Fatalf("UpdateStatus failed: %v", err)
	}

	if updated.Status != models.Completed {
		t.Errorf("expected Status %q, got %q", models.Completed, updated.Status)
	}
	if updated.ID != created.ID {
		t.Errorf("expected ID %v, got %v", created.ID, updated.ID)
	}
	// Updating the status must not disturb the group membership.
	if updated.EssayGroupID == nil || *updated.EssayGroupID != groupID {
		t.Errorf("expected EssayGroupID %v to be preserved, got %v", groupID, updated.EssayGroupID)
	}
}

// completing an essay completes its tasks; moving it back to being worked on
// reopens them; any other change leaves them alone
func TestUpdateStatus_SyncsLinkedTasks(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	created := createEssay(t, repo, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
	})

	var taskID uuid.UUID
	if err := db.QueryRow(ctx,
		`INSERT INTO public.todo_items (student_id, user_id, title, todo_description, essay_id, link_type)
		 VALUES ($1, $2, 'Finish essay', 'Finish the essay', $3, 'essay') RETURNING id`,
		studentID, uuid.New(), created.ID).Scan(&taskID); err != nil {
		t.Fatalf("setup insert task failed: %v", err)
	}
	taskDone := func() bool {
		t.Helper()
		var done bool
		if err := db.QueryRow(ctx, `SELECT completed_at IS NOT NULL FROM public.todo_items WHERE id = $1`, taskID).Scan(&done); err != nil {
			t.Fatalf("read task failed: %v", err)
		}
		return done
	}

	steps := []struct {
		status   models.Status
		wantDone bool
	}{
		{models.Drafting, false},
		{models.InReview, false},
		{models.Completed, true},
		{models.Archived, true}, // archiving a finished essay keeps its task done
		{models.Completed, true},
		{models.Drafting, false},
	}
	for _, step := range steps {
		if _, err := repo.UpdateStatus(ctx, created.ID, step.status); err != nil {
			t.Fatalf("UpdateStatus(%s) failed: %v", step.status, err)
		}
		if got := taskDone(); got != step.wantDone {
			t.Errorf("after status %s: expected task done=%v, got %v", step.status, step.wantDone, got)
		}
	}
}

func TestUpdateStatus_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	_, err := repo.UpdateStatus(ctx, uuid.New(), models.Completed)
	if err == nil {
		t.Fatal("expected an error updating a nonexistent essay, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}

// test adding to a group, moving between groups, and removing from a group
func TestUpdateEssayGroup(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	groupID := insertEssayGroup(t, db, studentID, "Common App")
	otherGroupID := insertEssayGroup(t, db, studentID, "Supplementals")

	// Starts with no group.
	created := createEssay(t, repo, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
	})
	if created.EssayGroupID != nil {
		t.Fatalf("setup expected an ungrouped essay, got group %v", *created.EssayGroupID)
	}

	// Add to a group.
	updated, err := repo.UpdateEssayGroup(ctx, created.ID, &groupID)
	if err != nil {
		t.Fatalf("UpdateEssayGroup (add) failed: %v", err)
	}
	if updated.EssayGroupID == nil || *updated.EssayGroupID != groupID {
		t.Fatalf("expected EssayGroupID %v, got %v", groupID, updated.EssayGroupID)
	}

	// Move to another group.
	updated, err = repo.UpdateEssayGroup(ctx, created.ID, &otherGroupID)
	if err != nil {
		t.Fatalf("UpdateEssayGroup (move) failed: %v", err)
	}
	if updated.EssayGroupID == nil || *updated.EssayGroupID != otherGroupID {
		t.Fatalf("expected EssayGroupID %v, got %v", otherGroupID, updated.EssayGroupID)
	}

	// Remove from its group.
	updated, err = repo.UpdateEssayGroup(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("UpdateEssayGroup (remove) failed: %v", err)
	}
	if updated.EssayGroupID != nil {
		t.Errorf("expected nil EssayGroupID, got %v", *updated.EssayGroupID)
	}

	// The rest of the essay must survive the group changes.
	if updated.Type != "personal-statement" {
		t.Errorf("expected Type to be preserved, got %q", updated.Type)
	}
	if updated.Status != models.NotStarted {
		t.Errorf("expected Status to be preserved, got %q", updated.Status)
	}
}

func TestUpdateEssayGroup_EssayNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	groupID := insertEssayGroup(t, db, studentID, "Common App")

	_, err := repo.UpdateEssayGroup(ctx, uuid.New(), &groupID)
	if err == nil {
		t.Fatal("expected an error updating a nonexistent essay, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}

// only the provided fields are changed - name-only, word_count-only, and both
func TestUpdateEssayDetails(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	created := createEssay(t, repo, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
	})

	name := "My Essay"
	updated, err := repo.UpdateEssayDetails(ctx, created.ID, models.UpdateEssayDetailsBody{Name: &name})
	if err != nil {
		t.Fatalf("UpdateEssayDetails (name only) failed: %v", err)
	}
	if updated.Name == nil || *updated.Name != name {
		t.Errorf("expected Name %q, got %v", name, updated.Name)
	}
	if updated.WordCount != nil {
		t.Errorf("expected WordCount to stay nil, got %v", *updated.WordCount)
	}

	wordCount := 500
	updated, err = repo.UpdateEssayDetails(ctx, created.ID, models.UpdateEssayDetailsBody{WordCount: &wordCount})
	if err != nil {
		t.Fatalf("UpdateEssayDetails (word count only) failed: %v", err)
	}
	// Name must be preserved from the previous update, not reset to nil.
	if updated.Name == nil || *updated.Name != name {
		t.Errorf("expected Name %q to be preserved, got %v", name, updated.Name)
	}
	if updated.WordCount == nil || *updated.WordCount != wordCount {
		t.Errorf("expected WordCount %d, got %v", wordCount, updated.WordCount)
	}

	newName := "Final Draft"
	newWordCount := 650
	updated, err = repo.UpdateEssayDetails(ctx, created.ID, models.UpdateEssayDetailsBody{Name: &newName, WordCount: &newWordCount})
	if err != nil {
		t.Fatalf("UpdateEssayDetails (both) failed: %v", err)
	}
	if updated.Name == nil || *updated.Name != newName {
		t.Errorf("expected Name %q, got %v", newName, updated.Name)
	}
	if updated.WordCount == nil || *updated.WordCount != newWordCount {
		t.Errorf("expected WordCount %d, got %v", newWordCount, updated.WordCount)
	}
}

func TestUpdateEssayDetails_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	name := "Doesn't matter"
	_, err := repo.UpdateEssayDetails(ctx, uuid.New(), models.UpdateEssayDetailsBody{Name: &name})
	if err == nil {
		t.Fatal("expected an error updating a nonexistent essay, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}

// essay_group_id references essay_groups(id), so an unknown group must be a 404 not a 500
func TestUpdateEssayGroup_GroupNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	created := createEssay(t, repo, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
	})

	unknownGroupID := uuid.New()
	_, err := repo.UpdateEssayGroup(ctx, created.ID, &unknownGroupID)
	if err == nil {
		t.Fatal("expected an error moving an essay into a nonexistent group, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}
