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

func TestCreateEssay_WithPromptNameWordCount(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	collegeID := insertCollege(t, db)
	promptID := insertEssayPrompt(t, db, &collegeID, "Why Us")

	name := "My Common App Essay"
	wordCount := 450

	err := repo.CreateEssay(ctx, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		CollegeID:     &collegeID,
		LinkToContent: "https://docs.google.com/document/d/abc123",
		PromptID:      &promptID,
		Name:          &name,
		WordCount:     &wordCount,
	})
	if err != nil {
		t.Fatalf("CreateEssay failed: %v", err)
	}

	essays, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{})
	if err != nil {
		t.Fatalf("setup GetEssaysFromStudent failed: %v", err)
	}
	if len(essays) != 1 {
		t.Fatalf("expected 1 essay, got %d", len(essays))
	}

	got := essays[0]
	if got.PromptID == nil || *got.PromptID != promptID {
		t.Errorf("expected PromptID %v, got %v", promptID, got.PromptID)
	}
	if got.Name == nil || *got.Name != name {
		t.Errorf("expected Name %q, got %v", name, got.Name)
	}
	if got.WordCount == nil || *got.WordCount != wordCount {
		t.Errorf("expected WordCount %d, got %v", wordCount, got.WordCount)
	}
}

// prompt_id, name, and word_count are all optional - omitting them must not fail.
func TestCreateEssay_WithoutPromptNameWordCount(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)

	studentID := uuid.New()
	created := createEssay(t, repo, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
	})

	if created.PromptID != nil {
		t.Errorf("expected nil PromptID, got %v", *created.PromptID)
	}
	if created.Name != nil {
		t.Errorf("expected nil Name, got %v", *created.Name)
	}
	if created.WordCount != nil {
		t.Errorf("expected nil WordCount, got %v", *created.WordCount)
	}
}

// prompt_id references essay_prompts(id), so an unknown prompt is a client error, not a 500
func TestCreateEssay_PromptNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	unknownPromptID := uuid.New()
	err := repo.CreateEssay(ctx, uuid.New(), models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
		PromptID:      &unknownPromptID,
	})
	if err == nil {
		t.Fatal("expected an error creating an essay against a nonexistent prompt, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}
