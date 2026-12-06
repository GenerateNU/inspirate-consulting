package studentRepository

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"inspirate-consulting/internal/models"
	"inspirate-consulting/internal/pagination"
)

// nameSearchThreshold mirrors the threshold the handler passes for fuzzy name matching.
const nameSearchThreshold = 0.2

// seedStudents inserts students out of alphabetical order so the tests check the query's sort.
func seedStudents(t *testing.T, db *pgxpool.Pool) {
	t.Helper()

	_, counselorID := createNamedTestCounselor(t, db, "List Counselor")
	for _, name := range []string{"Eva Park", "Anna Lee", "Joanna Smith", "Cara Diaz", "Hannah Kim", "Ben Cho", "Dan Wu"} {
		createAssignedTestStudent(t, db, name, counselorID)
	}
}

func TestListStudents_ByCounselor(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	_, mine := createNamedTestCounselor(t, db, "My Counselor")
	_, other := createNamedTestCounselor(t, db, "Other Counselor")
	createAssignedTestStudent(t, db, "Anna Lee", mine)
	createAssignedTestStudent(t, db, "Ben Cho", mine)
	createAssignedTestStudent(t, db, "Anna Lane", other)

	rows, err := repo.ListStudents(ctx, nil, nil, 5, nameSearchThreshold, &mine, nil)
	if err != nil {
		t.Fatalf("ListStudents failed: %v", err)
	}
	equalNames(t, []string{"Anna Lee", "Ben Cho"}, listedNames(rows))

	// the counselor filter combines with the name search
	name := "anna"
	rows, err = repo.ListStudents(ctx, &name, nil, 5, nameSearchThreshold, &mine, nil)
	if err != nil {
		t.Fatalf("ListStudents by name failed: %v", err)
	}
	equalNames(t, []string{"Anna Lee"}, listedNames(rows))
}

func TestListStudents_ByGraduationYear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	createTestStudent(t, db, models.Student{UserID: createTestUser(t, db, "Anna Lee"), GraduationYear: ptr(2027)})
	createTestStudent(t, db, models.Student{UserID: createTestUser(t, db, "Ben Cho"), GraduationYear: ptr(2028)})
	createTestStudent(t, db, models.Student{UserID: createTestUser(t, db, "Cara Diaz"), GraduationYear: ptr(2028)})
	createTestStudent(t, db, models.Student{UserID: createTestUser(t, db, "Dan Wu")})

	year := 2028
	rows, err := repo.ListStudents(ctx, nil, nil, 5, nameSearchThreshold, nil, &year)
	if err != nil {
		t.Fatalf("ListStudents failed: %v", err)
	}
	// only 2028; the student with no graduation year is left out too
	equalNames(t, []string{"Ben Cho", "Cara Diaz"}, listedNames(rows))

	// the year filter combines with the name search
	name := "ben"
	rows, err = repo.ListStudents(ctx, &name, nil, 5, nameSearchThreshold, nil, &year)
	if err != nil {
		t.Fatalf("ListStudents by name failed: %v", err)
	}
	equalNames(t, []string{"Ben Cho"}, listedNames(rows))
}

func listedNames(rows []models.StudentListItem) []string {
	names := make([]string, len(rows))
	for i, row := range rows {
		names[i] = row.Name
	}
	return names
}

func equalNames(t *testing.T, want, got []string) {
	t.Helper()

	if len(want) != len(got) {
		t.Fatalf("expected %v, got %v", want, got)
	}
	for i := range want {
		if want[i] != got[i] {
			t.Fatalf("expected %v, got %v", want, got)
		}
	}
}

func lastKey(rows []models.StudentListItem) *pagination.NameIDKey {
	last := rows[len(rows)-1]
	return &pagination.NameIDKey{Name: last.Name, ID: last.ID}
}

func TestListStudents_NoFilters(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()
	seedStudents(t, db)

	// The handler sends an empty name when the name query param is omitted.
	empty := ""
	rows, err := repo.ListStudents(ctx, &empty, nil, 5, nameSearchThreshold, nil, nil)
	if err != nil {
		t.Fatalf("ListStudents failed: %v", err)
	}

	equalNames(t, []string{"Anna Lee", "Ben Cho", "Cara Diaz", "Dan Wu", "Eva Park"}, listedNames(rows))
}

func TestListStudents_CustomLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()
	seedStudents(t, db)

	rows, err := repo.ListStudents(ctx, nil, nil, 2, nameSearchThreshold, nil, nil)
	if err != nil {
		t.Fatalf("ListStudents failed: %v", err)
	}

	equalNames(t, []string{"Anna Lee", "Ben Cho"}, listedNames(rows))
}

func TestListStudents_ByName(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()
	seedStudents(t, db)

	name := "ANN"
	rows, err := repo.ListStudents(ctx, &name, nil, 5, nameSearchThreshold, nil, nil)
	if err != nil {
		t.Fatalf("ListStudents failed: %v", err)
	}

	// Trigram similarity is case-insensitive and only keeps names above the threshold,
	// so "Hannah Kim" and "Joanna Smith" (which merely contain "ann") are excluded.
	equalNames(t, []string{"Anna Lee"}, listedNames(rows))
}

func TestListStudents_NextCursor(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()
	seedStudents(t, db)

	page1, err := repo.ListStudents(ctx, nil, nil, 3, nameSearchThreshold, nil, nil)
	if err != nil {
		t.Fatalf("ListStudents page 1 failed: %v", err)
	}
	equalNames(t, []string{"Anna Lee", "Ben Cho", "Cara Diaz"}, listedNames(page1))

	page2, err := repo.ListStudents(ctx, nil, lastKey(page1), 3, nameSearchThreshold, nil, nil)
	if err != nil {
		t.Fatalf("ListStudents page 2 failed: %v", err)
	}
	equalNames(t, []string{"Dan Wu", "Eva Park", "Hannah Kim"}, listedNames(page2))
}

func TestListStudents_LastPage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()
	seedStudents(t, db)

	page1, err := repo.ListStudents(ctx, nil, nil, 6, nameSearchThreshold, nil, nil)
	if err != nil {
		t.Fatalf("ListStudents page 1 failed: %v", err)
	}

	page2, err := repo.ListStudents(ctx, nil, lastKey(page1), 6, nameSearchThreshold, nil, nil)
	if err != nil {
		t.Fatalf("ListStudents page 2 failed: %v", err)
	}
	if len(page2) >= 6 {
		t.Fatalf("expected fewer rows than the limit on the last page, got %d", len(page2))
	}
	equalNames(t, []string{"Joanna Smith"}, listedNames(page2))
}

// each listed student carries their campus setting, null when they haven't picked one
func TestListStudents_CampusSetting(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	_, counselorID := createNamedTestCounselor(t, db, "Campus Counselor")
	rural := "Rural"
	createTestStudent(t, db, models.Student{
		UserID:         createTestUser(t, db, "Anna Lee"),
		GraduationYear: ptr(2028),
		CounselorID:    &counselorID,
		CampusSetting:  &rural,
	})
	createAssignedTestStudent(t, db, "Ben Cho", counselorID)

	rows, err := repo.ListStudents(ctx, nil, nil, 5, nameSearchThreshold, &counselorID, nil)
	if err != nil {
		t.Fatalf("ListStudents failed: %v", err)
	}
	equalNames(t, []string{"Anna Lee", "Ben Cho"}, listedNames(rows))

	if rows[0].CampusSetting == nil || *rows[0].CampusSetting != rural {
		t.Errorf("expected CampusSetting %q, got %v", rural, rows[0].CampusSetting)
	}
	if rows[1].CampusSetting != nil {
		t.Errorf("expected nil CampusSetting, got %q", *rows[1].CampusSetting)
	}
}
