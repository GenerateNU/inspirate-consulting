package essayRepository

import (
	"context"
	"testing"

	"inspirate-consulting/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// insertEssayGroup creates a group directly so the essay store tests do not depend
// on the essay group repository package.
func insertEssayGroup(t *testing.T, db *pgxpool.Pool, studentID uuid.UUID, name string) uuid.UUID {
	t.Helper()

	var groupID uuid.UUID
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO public.essay_groups (name, student_id) VALUES ($1, $2) RETURNING id`,
		name,
		studentID,
	).Scan(&groupID)
	if err != nil {
		t.Fatalf("setup insertEssayGroup(%q) failed: %v", name, err)
	}

	return groupID
}

// createEssay inserts an essay and returns it, since CreateEssay itself returns only an error.
func createEssay(t *testing.T, repo *EssayRepository, studentID uuid.UUID, body models.CreateEssayBody) models.Essays {
	t.Helper()

	ctx := context.Background()
	if err := repo.CreateEssay(ctx, studentID, body); err != nil {
		t.Fatalf("setup CreateEssay failed: %v", err)
	}

	essays, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{})
	if err != nil {
		t.Fatalf("setup GetEssaysFromStudent failed: %v", err)
	}
	if len(essays) != 1 {
		t.Fatalf("setup expected exactly 1 essay for the student, got %d", len(essays))
	}

	return essays[0]
}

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

// insertEssayPrompt creates an essay prompt directly so essay store tests do not
// depend on the essay prompt repository package. A nil collegeID is a general/Common
// App prompt.
func insertEssayPrompt(t *testing.T, db *pgxpool.Pool, collegeID *int64, name string) uuid.UUID {
	t.Helper()

	var id uuid.UUID
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO public.essay_prompts (global_college_id, name, prompt, limit_amount, limit_unit)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		collegeID, name, "Tell us about yourself", 650, "words",
	).Scan(&id)
	if err != nil {
		t.Fatalf("setup insertEssayPrompt(%q) failed: %v", name, err)
	}

	return id
}
