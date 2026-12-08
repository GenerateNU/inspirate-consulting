package globalCollegeRepository

import (
	"context"
	"fmt"
	"slices"
	"testing"

	testutils "inspirate-consulting/internal/data/postgres/testUtils"
	"inspirate-consulting/internal/models"
)

const (
	searchThreshold = 0.5
	testSearchLimit = 10
)

// creates colleges with the given names, each with a distinct placeholder location
func createColleges(t *testing.T, repo *GlobalCollegeRepository, names ...string) {
	t.Helper()
	for i, name := range names {
		_, err := repo.CreateGlobalCollege(context.Background(), models.CreateGlobalCollegeRequestBody{
			SchoolName:     name,
			SchoolLocation: fmt.Sprintf("Placeholder %d, ZZ", i),
		})
		if err != nil {
			t.Fatalf("setup create %q failed: %v", name, err)
		}
	}
}

func resultNames(results []models.GlobalCollege) []string {
	names := make([]string, len(results))
	for i, r := range results {
		names[i] = r.SchoolName
	}
	return names
}

// a short prefix scores too low on whole-name similarity, so it has to match as a substring
func TestSearchGlobalColleges_MatchesShortPrefix(t *testing.T) {
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewGlobalCollegeRepository(db)
	createColleges(t, repo, "Harvard University", "Hamilton College")

	results, err := repo.SearchGlobalColleges(context.Background(), "har", searchThreshold, testSearchLimit)
	if err != nil {
		t.Fatalf("SearchGlobalColleges failed: %v", err)
	}

	names := resultNames(results)
	if !slices.Contains(names, "Harvard University") {
		t.Errorf("expected \"har\" to find Harvard University, got %v", names)
	}
	// only shares "ha" with the query
	if slices.Contains(names, "Hamilton College") {
		t.Errorf("expected \"har\" not to match Hamilton College, got %v", names)
	}
}

func TestSearchGlobalColleges_MatchesTypo(t *testing.T) {
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewGlobalCollegeRepository(db)
	createColleges(t, repo, "Harvard University")

	results, err := repo.SearchGlobalColleges(context.Background(), "Harvrd", searchThreshold, testSearchLimit)
	if err != nil {
		t.Fatalf("SearchGlobalColleges failed: %v", err)
	}

	if names := resultNames(results); !slices.Contains(names, "Harvard University") {
		t.Errorf("expected the typo \"Harvrd\" to find Harvard University, got %v", names)
	}
}

// names starting with the query come before names that only contain it
func TestSearchGlobalColleges_PrefixMatchesFirst(t *testing.T) {
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewGlobalCollegeRepository(db)
	createColleges(t, repo, "Dharma College", "Harvard University")

	results, err := repo.SearchGlobalColleges(context.Background(), "Har", searchThreshold, testSearchLimit)
	if err != nil {
		t.Fatalf("SearchGlobalColleges failed: %v", err)
	}

	names := resultNames(results)
	if len(names) != 2 || names[0] != "Harvard University" {
		t.Errorf("expected [Harvard University, Dharma College], got %v", names)
	}
}

func TestSearchGlobalColleges_MatchesByName(t *testing.T) {
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewGlobalCollegeRepository(db)
	ctx := context.Background()

	_, err := repo.CreateGlobalCollege(ctx, models.CreateGlobalCollegeRequestBody{
		SchoolName:     "Searchable Northeastern University",
		SchoolLocation: "Boston, MA",
	})
	if err != nil {
		t.Fatalf("setup create failed: %v", err)
	}

	results, err := repo.SearchGlobalColleges(ctx, "Northeastern", searchThreshold, testSearchLimit)
	if err != nil {
		t.Fatalf("SearchGlobalColleges failed: %v", err)
	}

	found := false
	for _, r := range results {
		if r.SchoolName == "Searchable Northeastern University" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find the college by partial name match")
	}
}

func TestSearchGlobalColleges_MatchesByLocation(t *testing.T) {
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewGlobalCollegeRepository(db)
	ctx := context.Background()

	_, err := repo.CreateGlobalCollege(ctx, models.CreateGlobalCollegeRequestBody{
		SchoolName:     "Some Unrelated College Name",
		SchoolLocation: "Uniquesburgh, UB",
	})
	if err != nil {
		t.Fatalf("setup create failed: %v", err)
	}

	// Query matches the location, not the name, confirming search checks both.
	results, err := repo.SearchGlobalColleges(ctx, "Uniquesburgh", searchThreshold, testSearchLimit)
	if err != nil {
		t.Fatalf("SearchGlobalColleges failed: %v", err)
	}

	found := false
	for _, r := range results {
		if r.SchoolLocation == "Uniquesburgh, UB" {
			found = true
		}
	}
	if !found {
		t.Error("expected to find the college by location match")
	}
}

func TestSearchGlobalColleges_NoMatch(t *testing.T) {
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewGlobalCollegeRepository(db)
	ctx := context.Background()

	results, err := repo.SearchGlobalColleges(ctx, "Completely Unrelated Query", searchThreshold, testSearchLimit)
	if err != nil {
		t.Fatalf("SearchGlobalColleges failed: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected no matches for an unrelated query, got %d", len(results))
	}
}

// more matching colleges than the limit: only `limit` should come back in relevance order
func TestSearchGlobalColleges_RespectsLimit(t *testing.T) {
	t.Parallel()

	db := testutils.SetupTestDB(t)
	repo := NewGlobalCollegeRepository(db)
	ctx := context.Background()

	for i := 1; i <= 5; i++ {
		_, err := repo.CreateGlobalCollege(ctx, models.CreateGlobalCollegeRequestBody{
			SchoolName:     fmt.Sprintf("Harborview College Campus %d", i),
			SchoolLocation: fmt.Sprintf("City %d, ST", i),
		})
		if err != nil {
			t.Fatalf("setup create %d failed: %v", i, err)
		}
	}
	_, err := repo.CreateGlobalCollege(ctx, models.CreateGlobalCollegeRequestBody{
		SchoolName:     "Harborview College",
		SchoolLocation: "Exact City, EC",
	})
	if err != nil {
		t.Fatalf("setup create exact match failed: %v", err)
	}

	const limit = 3
	results, err := repo.SearchGlobalColleges(ctx, "Harborview College", searchThreshold, limit)
	if err != nil {
		t.Fatalf("SearchGlobalColleges failed: %v", err)
	}

	if len(results) != limit {
		t.Fatalf("expected exactly %d results with 6 matching colleges, got %d", limit, len(results))
	}
	if results[0].SchoolName != "Harborview College" {
		t.Errorf("expected the exact match first, got %q", results[0].SchoolName)
	}
}
