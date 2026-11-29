package studentRepository

import (
	"context"
	"testing"

	"inspirate-consulting/internal/models"
)

func TestUpdateStudent_GPAWithTwoDecimals(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{
		UserID:      createTestUser(t, db, "Decimal GPA Student"),
		CounselorID: &counselorID,
	})

	updated, err := repo.UpdateStudent(ctx, created.ID, models.UpdateStudentBody{GPA: ptr(3.85)})
	if err != nil {
		t.Fatalf("UpdateStudent failed: %v", err)
	}

	if updated.GPA == nil || *updated.GPA != 3.85 {
		t.Errorf("expected gpa 3.85, got %v", updated.GPA)
	}
}

func TestUpdateStudent_GPAOfFourIsAllowed(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{
		UserID:      createTestUser(t, db, "Perfect GPA Student"),
		CounselorID: &counselorID,
	})

	updated, err := repo.UpdateStudent(ctx, created.ID, models.UpdateStudentBody{GPA: ptr(4.00)})
	if err != nil {
		t.Fatalf("UpdateStudent failed: %v", err)
	}

	if updated.GPA == nil || *updated.GPA != 4.00 {
		t.Errorf("expected gpa 4.00, got %v", updated.GPA)
	}
}

func TestUpdateStudent_GPAAboveFourIsRejected(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{
		UserID:      createTestUser(t, db, "Weighted GPA Student"),
		GPA:         ptr(3.2),
		CounselorID: &counselorID,
	})

	if _, err := repo.UpdateStudent(ctx, created.ID, models.UpdateStudentBody{GPA: ptr(4.01)}); err == nil {
		t.Fatal("expected gpa above 4 to be rejected, got nil error")
	}

	fetched, err := repo.GetStudent(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetStudent failed: %v", err)
	}
	if fetched.GPA == nil || *fetched.GPA != 3.2 {
		t.Errorf("expected gpa to stay 3.2, got %v", fetched.GPA)
	}
}
