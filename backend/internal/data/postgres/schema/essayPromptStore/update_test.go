package essayPromptRepository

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

// only the provided fields are changed
func TestUpdateEssayPrompt(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)
	created, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name:        "Why Us",
		Prompt:      "Why this school?",
		LimitAmount: 250,
		LimitUnit:   "words",
		AppliesTo:   []string{"RD"},
	})
	if err != nil {
		t.Fatalf("setup CreateEssayPrompt failed: %v", err)
	}

	newName := "Why This College"
	updated, err := repo.UpdateEssayPrompt(ctx, created.ID, models.UpdateEssayPromptBody{Name: &newName})
	if err != nil {
		t.Fatalf("UpdateEssayPrompt (name only) failed: %v", err)
	}
	if updated.Name != newName {
		t.Errorf("expected Name %q, got %q", newName, updated.Name)
	}
	// Untouched fields must survive the partial update.
	if updated.LimitAmount != 250 {
		t.Errorf("expected LimitAmount to be preserved as 250, got %d", updated.LimitAmount)
	}
	if len(updated.AppliesTo) != 1 || updated.AppliesTo[0] != "RD" {
		t.Errorf("expected AppliesTo to be preserved as [RD], got %v", updated.AppliesTo)
	}

	newLimit := 300
	updated, err = repo.UpdateEssayPrompt(ctx, created.ID, models.UpdateEssayPromptBody{LimitAmount: &newLimit})
	if err != nil {
		t.Fatalf("UpdateEssayPrompt (limit only) failed: %v", err)
	}
	if updated.Name != newName {
		t.Errorf("expected Name %q to be preserved, got %q", newName, updated.Name)
	}
	if updated.LimitAmount != newLimit {
		t.Errorf("expected LimitAmount %d, got %d", newLimit, updated.LimitAmount)
	}
}

func TestUpdateEssayPrompt_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	newName := "Doesn't matter"
	_, err := repo.UpdateEssayPrompt(ctx, uuid.New(), models.UpdateEssayPromptBody{Name: &newName})
	if err == nil {
		t.Fatal("expected an error updating a nonexistent prompt, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}

func TestDeleteEssayPrompt(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)
	created, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name: "Why Us", Prompt: "Why this school?", LimitAmount: 250, LimitUnit: "words",
	})
	if err != nil {
		t.Fatalf("setup CreateEssayPrompt failed: %v", err)
	}

	if err := repo.DeleteEssayPrompt(ctx, created.ID); err != nil {
		t.Fatalf("DeleteEssayPrompt failed: %v", err)
	}

	prompts, err := repo.ListEssayPromptsByCollege(ctx, collegeID)
	if err != nil {
		t.Fatalf("setup ListEssayPromptsByCollege failed: %v", err)
	}
	if len(prompts) != 0 {
		t.Errorf("expected the prompt to be gone, got %d remaining", len(prompts))
	}
}

func TestDeleteEssayPrompt_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	err := repo.DeleteEssayPrompt(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected an error deleting a nonexistent prompt, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}
