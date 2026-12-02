package essayPromptRepository

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	testutils "inspirate-consulting/internal/data/postgres/testUtils"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func insertCollege(t *testing.T, db *pgxpool.Pool) int64 {
	t.Helper()

	var id int64
	err := db.QueryRow(context.Background(),
		`INSERT INTO public.global_colleges (school_name, school_location) VALUES ($1, $2) RETURNING id`,
		"Test College "+uuid.NewString(), "Boston",
	).Scan(&id)
	if err != nil {
		t.Fatalf("insertCollege failed: %v", err)
	}
	return id
}

// CreateEssayPrompt always takes a concrete college id, so a general prompt
// (global_college_id NULL) has to be inserted directly for tests.
func insertGeneralEssayPrompt(t *testing.T, db *pgxpool.Pool, name string) uuid.UUID {
	t.Helper()

	var id uuid.UUID
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO public.essay_prompts (global_college_id, name, prompt, limit_amount, limit_unit)
		 VALUES (NULL, $1, $2, $3, $4) RETURNING id`,
		name, "Tell us about yourself", 650, "words",
	).Scan(&id)
	if err != nil {
		t.Fatalf("setup insertGeneralEssayPrompt(%q) failed: %v", name, err)
	}

	return id
}

func TestCreateEssayPrompt(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)
	dueDate, err := time.Parse(time.RFC3339, "2027-01-01T00:00:00Z")
	if err != nil {
		t.Fatalf("setup time.Parse failed: %v", err)
	}

	created, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name:        "Why Us",
		Prompt:      "Why do you want to attend this school?",
		LimitAmount: 250,
		LimitUnit:   "words",
		DueDate:     &dueDate,
		AppliesTo:   []string{"RD", "EA"},
	})
	if err != nil {
		t.Fatalf("CreateEssayPrompt failed: %v", err)
	}

	if created.GlobalCollegeID == nil || *created.GlobalCollegeID != collegeID {
		t.Errorf("expected GlobalCollegeID %v, got %v", collegeID, created.GlobalCollegeID)
	}
	if created.Name != "Why Us" {
		t.Errorf("expected Name %q, got %q", "Why Us", created.Name)
	}
	if created.LimitAmount != 250 {
		t.Errorf("expected LimitAmount 250, got %d", created.LimitAmount)
	}
	if len(created.AppliesTo) != 2 {
		t.Errorf("expected 2 AppliesTo cycles, got %v", created.AppliesTo)
	}
}

// applies_to defaults to {} (not NULL) when omitted - the column is NOT NULL.
func TestCreateEssayPrompt_NoAppliesTo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)

	created, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name:        "Rolling Admission Prompt",
		Prompt:      "Tell us about yourself.",
		LimitAmount: 650,
		LimitUnit:   "words",
	})
	if err != nil {
		t.Fatalf("CreateEssayPrompt failed: %v", err)
	}

	if created.DueDate != nil {
		t.Errorf("expected nil DueDate, got %v", *created.DueDate)
	}
	if len(created.AppliesTo) != 0 {
		t.Errorf("expected empty AppliesTo, got %v", created.AppliesTo)
	}
}

// the DB's CHECK constraints are the backstop behind Huma's enum validation -
// an invalid limit_unit must surface as an error, not panic
func TestCreateEssayPrompt_InvalidLimitUnit(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)

	_, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name:        "Why Us",
		Prompt:      "Why this school?",
		LimitAmount: 250,
		LimitUnit:   "paragraphs",
	})
	if err == nil {
		t.Fatal("expected an error for an invalid limit_unit, got nil")
	}
}

// essay_prompts_applies_to_valid rejects any cycle outside the known set
func TestCreateEssayPrompt_InvalidAppliesTo(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	collegeID := insertCollege(t, db)

	_, err := repo.CreateEssayPrompt(ctx, collegeID, models.CreateEssayPromptBody{
		Name:        "Why Us",
		Prompt:      "Why this school?",
		LimitAmount: 250,
		LimitUnit:   "words",
		AppliesTo:   []string{"NOT_A_CYCLE"},
	})
	if err == nil {
		t.Fatal("expected an error for an invalid applies_to cycle, got nil")
	}
}

// global_college_id references global_colleges(id), so an unknown college is a 404 not a 500
func TestCreateEssayPrompt_CollegeNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayPromptRepository(db)
	ctx := context.Background()

	_, err := repo.CreateEssayPrompt(ctx, 999999, models.CreateEssayPromptBody{
		Name:        "Why Us",
		Prompt:      "Why do you want to attend this school?",
		LimitAmount: 250,
		LimitUnit:   "words",
	})
	if err == nil {
		t.Fatal("expected an error creating a prompt against a nonexistent college, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}
