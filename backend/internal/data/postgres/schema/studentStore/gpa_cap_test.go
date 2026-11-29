package studentRepository

import (
	"context"
	"testing"

	"inspirate-consulting/internal/models"
)

func TestUpdateStudent_GPAKeepsTwoDecimals(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{UserID: createTestUser(t, db, "Decimal GPA Student"), CounselorID: &counselorID})

	updated, err := repo.UpdateStudent(context.Background(), created.ID, models.UpdateStudentBody{GPA: ptr(3.85)})
	if err != nil {
		t.Fatalf("UpdateStudent failed: %v", err)
	}
	if updated.GPA == nil || *updated.GPA != 3.85 {
		t.Errorf("expected gpa 3.85, got %v", updated.GPA)
	}
}

func TestUpdateStudent_GPAAboveFourIsRejected(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{UserID: createTestUser(t, db, "Weighted GPA Student"), CounselorID: &counselorID})

	if _, err := repo.UpdateStudent(context.Background(), created.ID, models.UpdateStudentBody{GPA: ptr(4.01)}); err == nil {
		t.Fatal("expected gpa above 4 to be rejected, got nil error")
	}
}
