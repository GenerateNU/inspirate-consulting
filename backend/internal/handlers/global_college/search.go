package globalcollege

import (
	"context"

	"inspirate-consulting/internal/models"
)

// How close part of a name or location must be to the query to count as a typo match,
// from 0.0 (no overlap) to 1.0 (exact). Names that contain the query always match.
// Above 0.5 keeps typos like "Harvrd" -> Harvard (0.57) and drops names that only
// share a couple of letters, like "Har" -> Hamilton (0.5).
const searchThreshold = 0.5

// the maximum number of results to return from a search query
const searchResultLimit = 7

// finds colleges whose name OR location loosely matches the given query, ordered most-relevant first.
func (h *Handler) SearchGlobalColleges(ctx context.Context, query string) ([]models.GlobalCollege, error) {
	results, err := h.GlobalCollegeRepository.SearchGlobalColleges(ctx, query, searchThreshold, searchResultLimit)
	if err != nil {
		return nil, err
	}

	return results, nil
}
