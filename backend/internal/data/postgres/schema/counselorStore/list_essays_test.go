package counselorRepository

import (
	"context"
	"testing"
	"time"

	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// inserts an essay with a display name and optional prompt, and returns its id.
func createTestEssayWithDetails(t *testing.T, db *pgxpool.Pool, studentID uuid.UUID, name string, promptID *uuid.UUID, status models.Status) uuid.UUID {
	t.Helper()

	var id uuid.UUID
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO public.essays (student_id, type, link_to_content, name, prompt_id, status)
		VALUES ($1, 'personal-statement', 'https://example.com/essay', $2, $3, $4) RETURNING id`,
		studentID, name, promptID, status,
	).Scan(&id)
	if err != nil {
		t.Fatalf("failed to create test essay: %v", err)
	}

	return id
}

// inserts an essay the way the "Add new essay" form does: only `type` is set,
// `name` is left null.
func createTestEssayTypeOnly(t *testing.T, db *pgxpool.Pool, studentID uuid.UUID, essayType string, status models.Status) uuid.UUID {
	t.Helper()

	var id uuid.UUID
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO public.essays (student_id, type, link_to_content, status)
		VALUES ($1, $2, 'https://example.com/essay', $3) RETURNING id`,
		studentID, essayType, status,
	).Scan(&id)
	if err != nil {
		t.Fatalf("failed to create test essay: %v", err)
	}

	return id
}

func createTestGlobalCollege(t *testing.T, db *pgxpool.Pool) int64 {
	t.Helper()

	var id int64
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO public.global_colleges (school_name, school_location) VALUES ($1, 'Boston') RETURNING id`,
		"Test College "+uuid.NewString(),
	).Scan(&id)
	if err != nil {
		t.Fatalf("failed to create test global college: %v", err)
	}

	return id
}

func createTestEssayPrompt(t *testing.T, db *pgxpool.Pool, collegeID *int64, name string, appliesTo []string) uuid.UUID {
	t.Helper()

	if appliesTo == nil {
		appliesTo = []string{}
	}

	var id uuid.UUID
	err := db.QueryRow(
		context.Background(),
		`INSERT INTO public.essay_prompts (global_college_id, name, prompt, limit_amount, limit_unit, applies_to)
		VALUES ($1, $2, 'Tell us about yourself', 650, 'words', $3) RETURNING id`,
		collegeID, name, appliesTo,
	).Scan(&id)
	if err != nil {
		t.Fatalf("failed to create test essay prompt: %v", err)
	}

	return id
}

func createTestApplicationCycle(t *testing.T, db *pgxpool.Pool, collegeID int64, cycle string, deadline *time.Time) {
	t.Helper()

	_, err := db.Exec(
		context.Background(),
		`INSERT INTO public.college_application_cycles (global_college_id, cycle, deadline) VALUES ($1, $2, $3)`,
		collegeID, cycle, deadline,
	)
	if err != nil {
		t.Fatalf("failed to create test application cycle: %v", err)
	}
}

func listedEssayNames(rows []models.CounselorEssayListItem) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		if row.EssayName != nil {
			names[i] = *row.EssayName
		}
	}
	return names
}

func TestListEssaysForCounselor_ScopedToCounselor(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	otherCounselorID := createTestCounselor(t, db)

	studentID := createTestStudent(t, db, counselorID, "Alice Adams", 2027)
	otherStudentID := createTestStudent(t, db, otherCounselorID, "Zed Other", 2027)

	createTestEssayWithDetails(t, db, studentID, "My Essay", nil, models.Drafting)
	createTestEssayWithDetails(t, db, otherStudentID, "Not Mine", nil, models.Drafting)

	rows, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor failed: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected 1 essay scoped to the counselor, got %d", len(rows))
	}
	if rows[0].StudentID != studentID {
		t.Errorf("expected StudentID %v, got %v", studentID, rows[0].StudentID)
	}
}

func TestListEssaysForCounselor_ExcludesArchived(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	studentID := createTestStudent(t, db, counselorID, "Alice Adams", 2027)

	createTestEssayWithDetails(t, db, studentID, "Active Essay", nil, models.Drafting)
	createTestEssayWithDetails(t, db, studentID, "Archived Essay", nil, models.Archived)

	rows, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor failed: %v", err)
	}

	if len(rows) != 1 {
		t.Fatalf("expected only the non-archived essay, got %d", len(rows))
	}
	if rows[0].EssayName == nil || *rows[0].EssayName != "Active Essay" {
		t.Errorf("expected Active Essay, got %v", rows[0].EssayName)
	}
}

// Needs review means flagged in_review or a review request still open,
// filtered in SQL so it holds across pages.
func TestListEssaysForCounselor_NeedsReview(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	studentID := createTestStudent(t, db, counselorID, "Alice Adams", 2027)

	addReview := func(essayID uuid.UUID, completed bool) {
		t.Helper()
		if _, err := db.Exec(ctx,
			`INSERT INTO public.essay_review_transaction (subtotal, student_id, entry_type, essay_id, completed_at)
			 VALUES (-1, $1, 'spend', $2, CASE WHEN $3 THEN NOW() END)`,
			studentID, essayID, completed); err != nil {
			t.Fatalf("failed to create review: %v", err)
		}
	}

	createTestEssayWithDetails(t, db, studentID, "Flagged", nil, models.InReview)
	addReview(createTestEssayWithDetails(t, db, studentID, "Requested", nil, models.Drafting), false)
	addReview(createTestEssayWithDetails(t, db, studentID, "Reviewed", nil, models.Drafting), true)
	createTestEssayWithDetails(t, db, studentID, "Untouched", nil, models.Drafting)

	rows, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, true, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor failed: %v", err)
	}
	names := listedEssayNames(rows)
	if len(names) != 2 || !containsName(names, "Flagged") || !containsName(names, "Requested") {
		t.Errorf("expected Flagged and Requested, got %v", names)
	}

	all, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor failed: %v", err)
	}
	if len(all) != 4 {
		t.Errorf("expected all 4 essays without the filter, got %d", len(all))
	}
}

func containsName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}

func TestListEssaysForCounselor_SearchAcrossStudentEssayPromptName(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)

	studentA := createTestStudent(t, db, counselorID, "Priya Patel", 2027)
	studentB := createTestStudent(t, db, counselorID, "Omar Diaz", 2027)
	studentC := createTestStudent(t, db, counselorID, "Lena Fox", 2027)

	promptID := createTestEssayPrompt(t, db, nil, "Why Us", nil)

	createTestEssayWithDetails(t, db, studentA, "Common App Essay", nil, models.Drafting)
	createTestEssayWithDetails(t, db, studentB, "Supplemental", &promptID, models.Drafting)
	createTestEssayWithDetails(t, db, studentC, "Unrelated", nil, models.Drafting)

	// matches by student name
	byStudent := "Priya Pat"
	rows, err := repo.ListEssaysForCounselor(ctx, counselorID, &byStudent, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor (student name) failed: %v", err)
	}
	if len(rows) != 1 || rows[0].StudentID != studentA {
		t.Fatalf("expected to match student Priya Patel, got %+v", rows)
	}

	// matches by essay name
	byEssay := "Common App"
	rows, err = repo.ListEssaysForCounselor(ctx, counselorID, &byEssay, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor (essay name) failed: %v", err)
	}
	if len(rows) != 1 || rows[0].StudentID != studentA {
		t.Fatalf("expected to match the Common App Essay, got %+v", rows)
	}

	// matches by prompt name
	byPrompt := "Why Us"
	rows, err = repo.ListEssaysForCounselor(ctx, counselorID, &byPrompt, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor (prompt name) failed: %v", err)
	}
	if len(rows) != 1 || rows[0].StudentID != studentB {
		t.Fatalf("expected to match the prompt Why Us, got %+v", rows)
	}
}

// essays created without a name or prompt (e.g. via the "Add new essay" form)
// should show their type instead of falling back to "untitled".
func TestListEssaysForCounselor_FallsBackToTypeWhenNameAndPromptAreNil(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	studentID := createTestStudent(t, db, counselorID, "Alice Adams", 2027)

	createTestEssayTypeOnly(t, db, studentID, "hello", models.Completed)

	rows, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor failed: %v", err)
	}

	if len(rows) != 1 || rows[0].EssayName == nil || *rows[0].EssayName != "hello" {
		t.Fatalf("expected essay_name to fall back to type \"hello\", got %+v", rows)
	}

	// also searchable by type when there's no name or prompt to match against
	byType := "hell"
	rows, err = repo.ListEssaysForCounselor(ctx, counselorID, &byType, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor (type search) failed: %v", err)
	}
	if len(rows) != 1 || rows[0].StudentID != studentID {
		t.Fatalf("expected to match essay by type, got %+v", rows)
	}
}

func TestListEssaysForCounselor_Pagination(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)

	for _, name := range []string{"Uma Reddy", "David Chen", "Maria Lopez"} {
		studentID := createTestStudent(t, db, counselorID, name, 2027)
		createTestEssayWithDetails(t, db, studentID, name+"'s Essay", nil, models.Drafting)
	}

	page1, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, false, nil, 2, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor page 1 failed: %v", err)
	}
	if len(page1) != 2 {
		t.Fatalf("expected 2 rows on page 1, got %d", len(page1))
	}
	if page1[0].StudentName != "David Chen" || page1[1].StudentName != "Maria Lopez" {
		t.Fatalf("expected sorted-by-student-name order, got %+v", listedEssayNames(page1))
	}

	last := page1[len(page1)-1]
	cursor := &pagination.NameIDKey{Name: last.StudentName, ID: last.EssayID}

	page2, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, false, cursor, 2, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor page 2 failed: %v", err)
	}
	if len(page2) != 1 || page2[0].StudentName != "Uma Reddy" {
		t.Fatalf("expected the last student on page 2, got %+v", listedEssayNames(page2))
	}
}

// due_date resolves through the prompt's applicable cycles against college_application_cycles
func TestListEssaysForCounselor_DueDateResolution(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	collegeID := createTestGlobalCollege(t, db)

	rdDeadline := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	eaDeadline := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	createTestApplicationCycle(t, db, collegeID, "RD", &rdDeadline)
	createTestApplicationCycle(t, db, collegeID, "EA", &eaDeadline)
	createTestApplicationCycle(t, db, collegeID, "ROLLING", nil)

	// applies to both EA and RD - earliest deadline should win
	promptWithDeadline := createTestEssayPrompt(t, db, &collegeID, "Why Us", []string{"EA", "RD"})
	// a rolling-only prompt has no fixed deadline to resolve
	rollingOnlyPrompt := createTestEssayPrompt(t, db, &collegeID, "Rolling Supplement", []string{"ROLLING"})
	// a general/Common App prompt (no college) can't match any cycle row
	generalPrompt := createTestEssayPrompt(t, db, nil, "Common App Personal Statement", []string{"RD"})

	studentA := createTestStudent(t, db, counselorID, "Student A", 2027)
	studentB := createTestStudent(t, db, counselorID, "Student B", 2027)
	studentC := createTestStudent(t, db, counselorID, "Student C", 2027)
	studentD := createTestStudent(t, db, counselorID, "Student D", 2027)

	createTestEssayWithDetails(t, db, studentA, "Why Us Essay", &promptWithDeadline, models.Drafting)
	createTestEssayWithDetails(t, db, studentB, "Rolling Essay", &rollingOnlyPrompt, models.Drafting)
	createTestEssayWithDetails(t, db, studentC, "General Essay", &generalPrompt, models.Drafting)
	createTestEssayWithDetails(t, db, studentD, "No Prompt Essay", nil, models.Drafting)

	rows, err := repo.ListEssaysForCounselor(ctx, counselorID, nil, false, nil, 10, nameSearchThreshold)
	if err != nil {
		t.Fatalf("ListEssaysForCounselor failed: %v", err)
	}

	byStudent := map[uuid.UUID]models.CounselorEssayListItem{}
	for _, r := range rows {
		byStudent[r.StudentID] = r
	}

	withDeadline := byStudent[studentA]
	if withDeadline.DueDate == nil || !withDeadline.DueDate.Equal(eaDeadline) {
		t.Errorf("expected due_date %v (earliest of EA/RD), got %v", eaDeadline, withDeadline.DueDate)
	}

	rollingOnly := byStudent[studentB]
	if rollingOnly.DueDate != nil {
		t.Errorf("expected nil due_date for a rolling-only prompt, got %v", *rollingOnly.DueDate)
	}

	general := byStudent[studentC]
	if general.DueDate != nil {
		t.Errorf("expected nil due_date for a general prompt, got %v", *general.DueDate)
	}

	noPrompt := byStudent[studentD]
	if noPrompt.PromptName != nil {
		t.Errorf("expected nil prompt_name for an essay with no prompt, got %v", *noPrompt.PromptName)
	}
	if noPrompt.DueDate != nil {
		t.Errorf("expected nil due_date for an essay with no prompt, got %v", *noPrompt.DueDate)
	}
}
