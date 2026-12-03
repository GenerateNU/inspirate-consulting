package personalcollegeapplication

import (
	"testing"

	"github.com/stretchr/testify/mock"

	mocks "inspirate-consulting/internal/data/repo-mocks"
)

// noopActivityRepo returns an ActivityRepository mock that accepts any
// CreateActivity call, for tests that don't assert on activity logging.
func noopActivityRepo(t *testing.T) *mocks.ActivityRepository {
	t.Helper()
	repo := &mocks.ActivityRepository{}
	repo.On("CreateActivity", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	return repo
}
