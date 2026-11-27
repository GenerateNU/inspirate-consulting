package essayReviewRepository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"inspirate-consulting/internal/errs"
)

func setReplenishedAt(t *testing.T, db *pgxpool.Pool, studentID uuid.UUID, at time.Time) {
	t.Helper()

	if _, err := db.Exec(context.Background(),
		`UPDATE public.student SET review_balance_replenished_at = $2 WHERE id = $1`, studentID, at); err != nil {
		t.Fatalf("failed to set replenished_at: %v", err)
	}
}

func setUserExpiresAt(t *testing.T, db *pgxpool.Pool, studentID uuid.UUID, at time.Time) {
	t.Helper()

	if _, err := db.Exec(context.Background(),
		`UPDATE public.users SET expires_at = $2 WHERE id = (SELECT user_id FROM public.student WHERE id = $1)`,
		studentID, at); err != nil {
		t.Fatalf("failed to set expires_at: %v", err)
	}
}

func readReplenishedAt(t *testing.T, db *pgxpool.Pool, studentID uuid.UUID) time.Time {
	t.Helper()

	var at time.Time
	if err := db.QueryRow(context.Background(),
		`SELECT review_balance_replenished_at FROM public.student WHERE id = $1`, studentID).Scan(&at); err != nil {
		t.Fatalf("failed to read replenished_at: %v", err)
	}
	return at
}

func TestListStudentsDueForReplenish(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()
	now := time.Now()

	due := createTestStudent(t, db, 1)
	setReplenishedAt(t, db, due, now.AddDate(0, 0, -31))

	// a future expiry still counts as an active account
	dueNotYetExpired := createTestStudent(t, db, 1)
	setReplenishedAt(t, db, dueNotYetExpired, now.AddDate(0, 0, -31))
	setUserExpiresAt(t, db, dueNotYetExpired, now.AddDate(0, 1, 0))

	notDue := createTestStudent(t, db, 1)
	setReplenishedAt(t, db, notDue, now.AddDate(0, 0, -29))

	expired := createTestStudent(t, db, 1)
	setReplenishedAt(t, db, expired, now.AddDate(0, 0, -31))
	setUserExpiresAt(t, db, expired, now.AddDate(0, 0, -1))

	// new students default to now, so they are not due on day one
	createTestStudent(t, db, 0)

	ids, err := repo.ListStudentsDueForReplenish(ctx, db, 30)
	if err != nil {
		t.Fatalf("ListStudentsDueForReplenish failed: %v", err)
	}

	got := map[uuid.UUID]bool{}
	for _, id := range ids {
		got[id] = true
	}
	if len(ids) != 2 || !got[due] || !got[dueNotYetExpired] {
		t.Errorf("expected only %s and %s to be due, got %v", due, dueNotYetExpired, ids)
	}
}

func TestListStudentsDueForReplenishEmpty(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)

	createTestStudent(t, db, 3)

	ids, err := repo.ListStudentsDueForReplenish(context.Background(), db, 30)
	if err != nil {
		t.Fatalf("ListStudentsDueForReplenish failed: %v", err)
	}
	if len(ids) != 0 {
		t.Errorf("expected no due students, got %v", ids)
	}
}

func TestMarkReplenished(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 2)
	setReplenishedAt(t, db, studentID, time.Now().AddDate(0, 0, -40))

	if err := repo.MarkReplenished(ctx, db, studentID); err != nil {
		t.Fatalf("MarkReplenished failed: %v", err)
	}

	if at := readReplenishedAt(t, db, studentID); time.Since(at) > time.Minute {
		t.Errorf("expected replenished_at to be reset to now, got %v", at)
	}
	// marking only restarts the cycle; it never touches the balance
	if balance := readBalance(t, db, studentID); balance != 2 {
		t.Errorf("expected balance 2, got %d", balance)
	}

	ids, err := repo.ListStudentsDueForReplenish(ctx, db, 30)
	if err != nil {
		t.Fatalf("ListStudentsDueForReplenish failed: %v", err)
	}
	if len(ids) != 0 {
		t.Errorf("expected student to no longer be due, got %v", ids)
	}
}

func TestMarkReplenishedNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)

	err := repo.MarkReplenished(context.Background(), db, uuid.New())
	if err == nil {
		t.Fatal("expected an error for an unknown student")
	}
	if httpErr, ok := err.(errs.HTTPError); !ok || httpErr.Code != 404 {
		t.Errorf("expected a 404 HTTPError, got %v", err)
	}
}
