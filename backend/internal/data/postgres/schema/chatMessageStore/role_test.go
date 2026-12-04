package chatMessageRepository

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func TestGetUserRole(t *testing.T) {
	t.Parallel()

	repo, db := setupTestRepo(t)
	counselorUser, counselorID := createTestCounselor(t, db, "counselor")
	studentUser, _ := createTestStudent(t, db, "student", &counselorID)
	bareUser := createTestUser(t, db, "no profile")

	cases := map[string]struct {
		userID uuid.UUID
		want   models.Role
	}{
		"counselor":  {counselorUser, models.CounselorRole},
		"student":    {studentUser, models.StudentRole},
		"no profile": {bareUser, ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			role, err := repo.GetUserRole(context.Background(), tc.userID)
			require.NoError(t, err)
			assert.Equal(t, tc.want, role)
		})
	}

	t.Run("unknown user returns 404", func(t *testing.T) {
		_, err := repo.GetUserRole(context.Background(), uuid.New())
		var httpErr errs.HTTPError
		require.True(t, errors.As(err, &httpErr), "expected errs.HTTPError, got %v", err)
		assert.Equal(t, http.StatusNotFound, httpErr.Code)
	})
}
