package essayPromptRepository

import (
	"context"
	"testing"

	testutils "inspirate-consulting/internal/data/postgres/testUtils"
	"inspirate-consulting/internal/models"
)

func TestListEssayPromptsByCollege(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)
	otherCollegeID := insertCollege(t, db)

	for _, body := range []models.CreateEssayPromptBody{
		{Name: "Why Us", Prompt: "Why this school?", LimitAmount: 250, LimitUnit: "words"},
		{Name: "Community", Prompt: "Describe your community.", LimitAmount: 300, LimitUnit: "words"},
	} {
		if _, err := repo.CreateEssayPrompt(ctx, collegeID, body); err != nil {
			t.Fatalf("setup CreateEssayPrompt(%q) failed: %v", body.Name, err)
		}
	}
	if _, err := repo.CreateEssayPrompt(ctx, otherCollegeID, models.CreateEssayPromptBody{
		Name: "Other College Prompt", Prompt: "Tell us.", LimitAmount: 500, LimitUnit: "words",
	}); err != nil {
		t.Fatalf("setup CreateEssayPrompt (other college) failed: %v", err)
	}

	prompts, err := repo.ListEssayPromptsByCollege(ctx, collegeID)
	if err != nil {
		t.Fatalf("ListEssayPromptsByCollege failed: %v", err)
	}

	if len(prompts) != 2 {
		t.Fatalf("expected 2 prompts for the college, got %d", len(prompts))
	}
	for _, p := range prompts {
		if p.GlobalCollegeID == nil || *p.GlobalCollegeID != collegeID {
			t.Errorf("expected every prompt to belong to college %d, got %v", collegeID, p.GlobalCollegeID)
		}
	}
}

func TestListEssayPromptsByCollege_NoPrompts(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)

	prompts, err := repo.ListEssayPromptsByCollege(ctx, collegeID)
	if err != nil {
		t.Fatalf("ListEssayPromptsByCollege failed: %v", err)
	}
	if len(prompts) != 0 {
		t.Errorf("expected no prompts, got %d", len(prompts))
	}
}
