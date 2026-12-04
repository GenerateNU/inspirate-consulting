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

func TestListGeneralEssayPrompts(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)

	if _, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name: "Why Us", Prompt: "Why this school?", LimitAmount: 250, LimitUnit: "words",
	}); err != nil {
		t.Fatalf("setup CreateEssayPrompt (college-scoped) failed: %v", err)
	}

	// CreateEssayPrompt always takes a concrete college id - PR #4 never built a
	// way to create a general prompt through the repo, so insert one directly.
	generalID := insertGeneralEssayPrompt(t, db, "Common App Personal Statement")

	prompts, err := repo.ListGeneralEssayPrompts(ctx)
	if err != nil {
		t.Fatalf("ListGeneralEssayPrompts failed: %v", err)
	}

	if len(prompts) != 1 {
		t.Fatalf("expected only the general prompt, got %d", len(prompts))
	}
	if prompts[0].ID != generalID {
		t.Errorf("expected prompt %v, got %v", generalID, prompts[0].ID)
	}
	if prompts[0].GlobalCollegeID != nil {
		t.Errorf("expected nil GlobalCollegeID, got %v", *prompts[0].GlobalCollegeID)
	}
}

func TestListGeneralEssayPrompts_NoPrompts(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)
	if _, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name: "Why Us", Prompt: "Why this school?", LimitAmount: 250, LimitUnit: "words",
	}); err != nil {
		t.Fatalf("setup CreateEssayPrompt failed: %v", err)
	}

	prompts, err := repo.ListGeneralEssayPrompts(ctx)
	if err != nil {
		t.Fatalf("ListGeneralEssayPrompts failed: %v", err)
	}
	if len(prompts) != 0 {
		t.Errorf("expected no general prompts, got %d", len(prompts))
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
