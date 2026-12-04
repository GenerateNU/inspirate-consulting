package chatMessageRepository

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"inspirate-consulting/internal/models"
)

func contactNames(contacts []models.ChatContact) []string {
	names := make([]string, len(contacts))
	for i, c := range contacts {
		names[i] = c.Name
	}
	return names
}

func TestListChatContacts(t *testing.T) {
	t.Parallel()

	repo, db := setupTestRepo(t)
	meUser, meCounselor := createTestCounselor(t, db, "Morgan Counselor")
	_, otherCounselor := createTestCounselor(t, db, "Avery Counselor")
	createTestStudent(t, db, "Zoe Mine", &meCounselor)
	createTestStudent(t, db, "Ben Theirs", &otherCounselor)
	studentUser, studentID := createTestStudent(t, db, "Casey Mine", &meCounselor)
	expiredUser, _ := createTestCounselor(t, db, "Expired Counselor")
	_, err := db.Exec(context.Background(), `UPDATE public.users SET expires_at = now() - interval '1 day' WHERE id = $1`, expiredUser)
	require.NoError(t, err)

	list := func(p models.ListChatContactsParams) []models.ChatContact {
		t.Helper()
		p.Threshold = 0.2
		if p.Limit == 0 {
			p.Limit = 20
		}
		contacts, err := repo.ListChatContacts(context.Background(), p)
		require.NoError(t, err)
		return contacts
	}

	t.Run("counselor suggestions list own students first and exclude self and expired users", func(t *testing.T) {
		contacts := list(models.ListChatContactsParams{UserID: meUser, CounselorID: &meCounselor})
		assert.Equal(t, []string{"Casey Mine", "Zoe Mine", "Avery Counselor", "Ben Theirs"}, contactNames(contacts))
		assert.Equal(t, models.StudentRole, contacts[0].Role)
		assert.Equal(t, models.CounselorRole, contacts[2].Role)
	})

	t.Run("student suggestions only list counselors, assigned counselor first", func(t *testing.T) {
		contacts := list(models.ListChatContactsParams{UserID: studentUser, StudentID: &studentID})
		assert.Equal(t, []string{"Morgan Counselor", "Avery Counselor"}, contactNames(contacts))
	})

	t.Run("student search never returns students", func(t *testing.T) {
		contacts := list(models.ListChatContactsParams{UserID: studentUser, StudentID: &studentID, Query: "mine"})
		assert.Empty(t, contacts)
	})

	t.Run("search matches short substrings case-insensitively", func(t *testing.T) {
		contacts := list(models.ListChatContactsParams{UserID: meUser, CounselorID: &meCounselor, Query: "be"})
		assert.Equal(t, []string{"Ben Theirs"}, contactNames(contacts))
	})

	t.Run("limit caps results", func(t *testing.T) {
		contacts := list(models.ListChatContactsParams{UserID: meUser, CounselorID: &meCounselor, Limit: 2})
		assert.Len(t, contacts, 2)
	})

	t.Run("unknown caller sees counselors only", func(t *testing.T) {
		contacts := list(models.ListChatContactsParams{UserID: uuid.New()})
		assert.Equal(t, []string{"Avery Counselor", "Morgan Counselor"}, contactNames(contacts))
	})
}
