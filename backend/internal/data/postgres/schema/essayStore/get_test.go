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

// Regression test: models.Essays has 7 fields and pgx.RowToStructByPos requires the
// query to select exactly that many columns in the same order. Dropping essay_group_id
// from the SELECT makes this fail at runtime.
func TestGetEssaysFromStudent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	groupID := insertEssayGroup(t, db, studentID, "Common App")

	err := repo.CreateEssay(ctx, studentID, models.CreateEssayBody{
		Type:          "personal-statement",
		LinkToContent: "https://docs.google.com/document/d/abc123",
		EssayGroupID:  &groupID,
	})
	if err != nil {
		t.Fatalf("setup CreateEssay failed: %v", err)
	}

	essays, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{})
	if err != nil {
		t.Fatalf("GetEssaysFromStudent failed: %v", err)
	}

	if len(essays) != 1 {
		t.Fatalf("expected 1 essay, got %d", len(essays))
	}

	got := essays[0]
	if got.StudentID != studentID {
		t.Errorf("expected StudentID %v, got %v", studentID, got.StudentID)
	}
	if got.Type != "personal-statement" {
		t.Errorf("expected Type %q, got %q", "personal-statement", got.Type)
	}
	if got.Status != models.NotStarted {
		t.Errorf("expected the database default status %q, got %q", models.NotStarted, got.Status)
	}
	if got.EssayGroupID == nil {
		t.Fatal("expected EssayGroupID to be populated")
	}
	if *got.EssayGroupID != groupID {
		t.Errorf("expected EssayGroupID %v, got %v", groupID, *got.EssayGroupID)
	}
}

// essay_group_id is nullable, so an ungrouped essay must scan back as nil
func TestGetEssaysFromStudent_NoGroup(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()

	err := repo.CreateEssay(ctx, studentID, models.CreateEssayBody{
		Type:          "supplemental",
		LinkToContent: "https://docs.google.com/document/d/no-group",
	})
	if err != nil {
		t.Fatalf("setup CreateEssay failed: %v", err)
	}

	essays, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{})
	if err != nil {
		t.Fatalf("GetEssaysFromStudent failed: %v", err)
	}

	if len(essays) != 1 {
		t.Fatalf("expected 1 essay, got %d", len(essays))
	}
	if essays[0].EssayGroupID != nil {
		t.Errorf("expected nil EssayGroupID, got %v", *essays[0].EssayGroupID)
	}
}

func TestGetEssaysFromStudent_FilterByCollege(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()
	collegeID := insertCollege(t, db)
	otherCollegeID := insertCollege(t, db)

	essaysToCreate := []models.CreateEssayBody{
		{Type: "why-us", LinkToContent: "https://example.com/1", CollegeID: &collegeID},
		{Type: "community", LinkToContent: "https://example.com/2", CollegeID: &collegeID},
		{Type: "why-us", LinkToContent: "https://example.com/3", CollegeID: &otherCollegeID},
		{Type: "personal-statement", LinkToContent: "https://example.com/4"},
	}
	for _, essay := range essaysToCreate {
		if err := repo.CreateEssay(ctx, studentID, essay); err != nil {
			t.Fatalf("setup CreateEssay(%q) failed: %v", essay.Type, err)
		}
	}

	essays, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{CollegeID: &collegeID})
	if err != nil {
		t.Fatalf("GetEssaysFromStudent failed: %v", err)
	}

	if len(essays) != 2 {
		t.Fatalf("expected 2 essays for college %d, got %d", collegeID, len(essays))
	}
	for _, e := range essays {
		if e.CollegeID == nil || *e.CollegeID != collegeID {
			t.Errorf("expected every essay to belong to college %d, got %v", collegeID, e.CollegeID)
		}
	}
}

func TestGetEssaysFromStudent_FilterByCollege_NoMatch(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()

	for _, essay := range []models.CreateEssayBody{
		{Type: "personal-statement", LinkToContent: "https://example.com/1"},
		{Type: "activities", LinkToContent: "https://example.com/2"},
	} {
		if err := repo.CreateEssay(ctx, studentID, essay); err != nil {
			t.Fatalf("setup CreateEssay(%q) failed: %v", essay.Type, err)
		}
	}

	all, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{})
	if err != nil {
		t.Fatalf("unfiltered GetEssaysFromStudent failed: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 essays without a filter, got %d", len(all))
	}

	missingCollegeID := int64(999999)
	filtered, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{CollegeID: &missingCollegeID})
	if err != nil {
		t.Fatalf("filtered GetEssaysFromStudent failed: %v", err)
	}
	if len(filtered) != 0 {
		t.Errorf("expected no essays for an unmatched college, got %d", len(filtered))
	}
}

// test that filtering by group returns only that group's essays
func TestGetEssaysByGroup(t *testing.T) {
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

	essaysToCreate := []models.CreateEssayBody{
		{Type: "personal-statement", LinkToContent: "https://example.com/1", EssayGroupID: &groupID},
		{Type: "why-us", LinkToContent: "https://example.com/2", EssayGroupID: &groupID},
		{Type: "supplemental", LinkToContent: "https://example.com/3", EssayGroupID: &otherGroupID},
		// Ungrouped essays must not appear in any group's result.
		{Type: "orphan", LinkToContent: "https://example.com/4"},
	}

	for _, essay := range essaysToCreate {
		if err := repo.CreateEssay(ctx, studentID, essay); err != nil {
			t.Fatalf("setup CreateEssay(%q) failed: %v", essay.Type, err)
		}
	}

	essays, err := repo.GetEssaysByGroup(ctx, groupID)
	if err != nil {
		t.Fatalf("GetEssaysByGroup failed: %v", err)
	}

	if len(essays) != 2 {
		t.Fatalf("expected 2 essays in the group, got %d", len(essays))
	}

	for _, e := range essays {
		if e.EssayGroupID == nil || *e.EssayGroupID != groupID {
			t.Errorf("expected every essay to belong to group %v, got %v", groupID, e.EssayGroupID)
		}
	}
}

// an unknown group is not an error, it is simply an empty result
func TestGetEssaysByGroup_UnknownGroup(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	essays, err := repo.GetEssaysByGroup(ctx, uuid.New())
	if err != nil {
		t.Fatalf("GetEssaysByGroup failed: %v", err)
	}

	if len(essays) != 0 {
		t.Errorf("expected no essays, got %d", len(essays))
	}
}

func TestGetEssay(t *testing.T) {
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

	got, err := repo.GetEssay(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetEssay failed: %v", err)
	}

	if got.ID != created.ID {
		t.Errorf("expected ID %v, got %v", created.ID, got.ID)
	}
	if got.StudentID != studentID {
		t.Errorf("expected StudentID %v, got %v", studentID, got.StudentID)
	}
	if got.Type != "personal-statement" {
		t.Errorf("expected Type %q, got %q", "personal-statement", got.Type)
	}
}

// counts each status correctly and excludes archived essays
func TestGetEssayStatusSummary(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	studentID := uuid.New()

	statuses := []models.Status{
		models.NotStarted,
		models.Drafting,
		models.Drafting,
		models.InReview,
		models.Completed,
		models.Completed,
		models.Completed,
		models.Archived,
	}
	for _, status := range statuses {
		if err := repo.CreateEssay(ctx, studentID, models.CreateEssayBody{
			Type:          "supplemental",
			LinkToContent: "https://example.com/" + string(status) + "-" + uuid.NewString(),
		}); err != nil {
			t.Fatalf("setup CreateEssay failed: %v", err)
		}
	}

	created, err := repo.GetEssaysFromStudent(ctx, studentID, models.GetEssaysFromStudentFilter{})
	if err != nil {
		t.Fatalf("setup GetEssaysFromStudent failed: %v", err)
	}
	if len(created) != len(statuses) {
		t.Fatalf("setup expected %d essays, got %d", len(statuses), len(created))
	}
	for i, essay := range created {
		if _, err := repo.UpdateStatus(ctx, essay.ID, statuses[i]); err != nil {
			t.Fatalf("setup UpdateStatus(%q) failed: %v", statuses[i], err)
		}
	}

	summary, err := repo.GetEssayStatusSummary(ctx, studentID)
	if err != nil {
		t.Fatalf("GetEssayStatusSummary failed: %v", err)
	}

	if summary.NotStarted != 1 {
		t.Errorf("expected NotStarted=1, got %d", summary.NotStarted)
	}
	if summary.Drafting != 2 {
		t.Errorf("expected Drafting=2, got %d", summary.Drafting)
	}
	if summary.InReview != 1 {
		t.Errorf("expected InReview=1, got %d", summary.InReview)
	}
	if summary.Completed != 3 {
		t.Errorf("expected Completed=3, got %d", summary.Completed)
	}
}

func TestGetEssayStatusSummary_NoEssays(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	summary, err := repo.GetEssayStatusSummary(ctx, uuid.New())
	if err != nil {
		t.Fatalf("GetEssayStatusSummary failed: %v", err)
	}

	if summary.NotStarted != 0 || summary.Drafting != 0 || summary.InReview != 0 || summary.Completed != 0 {
		t.Errorf("expected all-zero summary for a student with no essays, got %+v", summary)
	}
}

func TestGetEssay_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewEssayRepository(db)
	ctx := context.Background()

	_, err := repo.GetEssay(ctx, uuid.New())
	if err == nil {
		t.Fatal("expected an error getting a nonexistent essay, got nil")
	}

	var httpErr errs.HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("expected an errs.HTTPError, got %T: %v", err, err)
	}
	if httpErr.GetStatus() != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, httpErr.GetStatus())
	}
}
