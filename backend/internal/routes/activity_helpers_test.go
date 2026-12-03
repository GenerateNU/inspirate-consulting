package routes

import (
	"github.com/stretchr/testify/mock"

	mocks "inspirate-consulting/internal/data/repo-mocks"
)

// noopActivityRepo returns an ActivityRepository mock that accepts any
// CreateActivity call, for route tests that don't assert on activity logging.
func noopActivityRepo() *mocks.ActivityRepository {
	repo := &mocks.ActivityRepository{}
	repo.On("CreateActivity", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	return repo
}
