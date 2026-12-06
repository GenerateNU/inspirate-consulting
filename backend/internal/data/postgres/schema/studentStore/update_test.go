package studentRepository

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

// updating every field changes every field
func TestUpdateStudent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	created := createTestStudent(t, db, models.Student{
		UserID:         createTestUser(t, db, "Updatable Student"),
		GraduationYear: ptr(2030),
		GPA:            ptr(3.0),
		ReviewBalance:  2,
		CounselorID:    &counselorID,
	})

	year := 2029
	gpa := 3.85
	organization := "Robotics"
	interest := "Engineering"
	highSchool := "Brookline High School"
	testScore := "1350"
	major := "Design"
	minor := "Economics"
	geoPrefs := "Northeast"
	campusSetting := "Small college town"

	updated, err := repo.UpdateStudent(ctx, created.ID, models.UpdateStudentBody{
		GraduationYear:        &year,
		GPA:                   &gpa,
		Organization:          &organization,
		Interest:              &interest,
		HighSchool:            &highSchool,
		StandardizedTestScore: &testScore,
		IntendedMajor:         &major,
		IntendedMinor:         &minor,
		GeographicPreferences: &geoPrefs,
		CampusSetting:         &campusSetting,
	})
	if err != nil {
		t.Fatalf("UpdateStudent failed: %v", err)
	}

	if updated.GraduationYear == nil || *updated.GraduationYear != year {
		t.Errorf("expected GraduationYear %d, got %v", year, updated.GraduationYear)
	}
	if updated.GPA == nil || *updated.GPA != gpa {
		t.Errorf("expected GPA %v, got %v", gpa, updated.GPA)
	}
	if updated.Organization == nil || *updated.Organization != organization {
		t.Errorf("expected Organization %q, got %v", organization, updated.Organization)
	}
	if updated.Interest == nil || *updated.Interest != interest {
		t.Errorf("expected Interest %q, got %v", interest, updated.Interest)
	}
	if updated.HighSchool == nil || *updated.HighSchool != highSchool {
		t.Errorf("expected HighSchool %q, got %v", highSchool, updated.HighSchool)
	}
	if updated.StandardizedTestScore == nil || *updated.StandardizedTestScore != testScore {
		t.Errorf("expected StandardizedTestScore %q, got %v", testScore, updated.StandardizedTestScore)
	}
	if updated.IntendedMajor == nil || *updated.IntendedMajor != major {
		t.Errorf("expected IntendedMajor %q, got %v", major, updated.IntendedMajor)
	}
	if updated.IntendedMinor == nil || *updated.IntendedMinor != minor {
		t.Errorf("expected IntendedMinor %q, got %v", minor, updated.IntendedMinor)
	}
	if updated.GeographicPreferences == nil || *updated.GeographicPreferences != geoPrefs {
		t.Errorf("expected GeographicPreferences %q, got %v", geoPrefs, updated.GeographicPreferences)
	}
	if updated.CampusSetting == nil || *updated.CampusSetting != campusSetting {
		t.Errorf("expected CampusSetting %q, got %v", campusSetting, updated.CampusSetting)
	}
	// fields not in the update body are untouched
	if updated.ReviewBalance != created.ReviewBalance {
		t.Errorf("expected ReviewBalance %d, got %d", created.ReviewBalance, updated.ReviewBalance)
	}
	if updated.CounselorID == nil || *updated.CounselorID != counselorID {
		t.Errorf("expected CounselorID %s, got %v", counselorID, updated.CounselorID)
	}
}

// fields left nil keep their current values
func TestUpdateStudent_Partial(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	counselorID := createTestCounselor(t, db)
	organization := "Debate Club"
	created := createTestStudent(t, db, models.Student{
		UserID:         createTestUser(t, db, "Partly Updated Student"),
		GraduationYear: ptr(2028),
		Organization:   &organization,
		GPA:            ptr(3.0),
		ReviewBalance:  0,
		CounselorID:    &counselorID,
	})

	gpa := 3.85
	updated, err := repo.UpdateStudent(ctx, created.ID, models.UpdateStudentBody{GPA: &gpa})
	if err != nil {
		t.Fatalf("UpdateStudent failed: %v", err)
	}

	if updated.GPA == nil || *updated.GPA != gpa {
		t.Errorf("expected GPA %v, got %v", gpa, updated.GPA)
	}
	if updated.GraduationYear == nil || *updated.GraduationYear != *created.GraduationYear {
		t.Errorf("expected Year %d to be unchanged, got %v", *created.GraduationYear, updated.GraduationYear)
	}
	if updated.Organization == nil || *updated.Organization != organization {
		t.Errorf("expected Organization %q to be unchanged, got %v", organization, updated.Organization)
	}
}

func TestUpdateStudent_NotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, _ := setupTestRepo(t)
	ctx := context.Background()

	gpa := 3.85
	_, err := repo.UpdateStudent(ctx, uuid.New(), models.UpdateStudentBody{GPA: &gpa})
	if err == nil {
		t.Fatal("expected error updating non-existent student, got nil")
	}
	httpErr, ok := err.(errs.HTTPError)
	if !ok || httpErr.Code != 404 {
		t.Errorf("expected 404 HTTPError, got %v", err)
	}
}
