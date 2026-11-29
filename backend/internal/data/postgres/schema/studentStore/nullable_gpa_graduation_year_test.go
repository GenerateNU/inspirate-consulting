package studentRepository

import (
	"context"
	"testing"

	"inspirate-consulting/internal/models"
)

func TestStudent_NullGPAAndGraduationYear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{
		UserID:      createTestUser(t, db, "New Student"),
		CounselorID: &counselorID,
	})

	fetched, err := repo.GetStudent(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetStudent failed: %v", err)
	}

	if fetched.GPA != nil {
		t.Errorf("expected nil gpa, got %v", *fetched.GPA)
	}
	if fetched.GraduationYear != nil {
		t.Errorf("expected nil graduation year, got %v", *fetched.GraduationYear)
	}
}

func TestUpdateStudent_SetsGPAAndGraduationYearAfterNull(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{
		UserID:      createTestUser(t, db, "Student Adding Profile"),
		CounselorID: &counselorID,
	})

	updated, err := repo.UpdateStudent(ctx, created.ID, models.UpdateStudentBody{
		GPA:            ptr(3.5),
		GraduationYear: ptr(2028),
	})
	if err != nil {
		t.Fatalf("UpdateStudent failed: %v", err)
	}

	if updated.GPA == nil || *updated.GPA != 3.5 {
		t.Errorf("expected gpa 3.5, got %v", updated.GPA)
	}
	if updated.GraduationYear == nil || *updated.GraduationYear != 2028 {
		t.Errorf("expected graduation year 2028, got %v", updated.GraduationYear)
	}
}

func TestUpdateStudent_OtherFieldsKeepGPAAndGraduationYearNull(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{
		UserID:      createTestUser(t, db, "Student Editing High School"),
		CounselorID: &counselorID,
	})

	updated, err := repo.UpdateStudent(ctx, created.ID, models.UpdateStudentBody{
		HighSchool: ptr("Brookline High School"),
	})
	if err != nil {
		t.Fatalf("UpdateStudent failed: %v", err)
	}

	if updated.GPA != nil {
		t.Errorf("expected gpa to stay nil, got %v", *updated.GPA)
	}
	if updated.GraduationYear != nil {
		t.Errorf("expected graduation year to stay nil, got %v", *updated.GraduationYear)
	}
}
