package essayReviewRepository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	essayRepository "inspirate-consulting/internal/data/postgres/schema/essayStore"
	"inspirate-consulting/internal/errs"
	"inspirate-consulting/internal/models"
)

func TestLockStudent(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 7)

	student, err := repo.LockStudent(ctx, db, studentID)
	if err != nil {
		t.Fatalf("LockStudent failed: %v", err)
	}

	if student.ID != studentID {
		t.Errorf("expected ID %v, got %v", studentID, student.ID)
	}
	if student.ReviewBalance != 7 {
		t.Errorf("expected ReviewBalance 7, got %d", student.ReviewBalance)
	}
	if student.GraduationYear == nil || *student.GraduationYear != 2027 {
		t.Errorf("expected GraduationYear %d, got %v", 2027, student.GraduationYear)
	}
	if student.Organization != nil {
		t.Errorf("expected nil Organization, got %q", *student.Organization)
	}
}

func TestLockStudentNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)

	_, err := repo.LockStudent(context.Background(), db, uuid.New())
	if err == nil {
		t.Fatal("expected an error for an unknown student")
	}
	if httpErr, ok := err.(errs.HTTPError); !ok || httpErr.Code != 404 {
		t.Errorf("expected a 404 HTTPError, got %v", err)
	}
}

func TestLockTransaction(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 5)
	spend := spendFor(t, repo, db, studentID, createTestEssay(t, db, studentID), 1)

	locked, err := repo.LockTransaction(ctx, db, spend.ID)
	if err != nil {
		t.Fatalf("LockTransaction failed: %v", err)
	}

	if locked.ID != spend.ID {
		t.Errorf("expected ID %v, got %v", spend.ID, locked.ID)
	}
	if locked.Subtotal != -1 {
		t.Errorf("expected Subtotal -1, got %d", locked.Subtotal)
	}
	if locked.Status == nil || *locked.Status != models.ReviewStatusOpen {
		t.Errorf("expected status open, got %v", locked.Status)
	}
}

func TestLockTransactionNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)

	_, err := repo.LockTransaction(context.Background(), db, uuid.New())
	if err == nil {
		t.Fatal("expected an error for an unknown transaction")
	}
	if httpErr, ok := err.(errs.HTTPError); !ok || httpErr.Code != 404 {
		t.Errorf("expected a 404 HTTPError, got %v", err)
	}
}

// The open-review lookup drives the one-review-per-essay rule, so it must stop
// matching as soon as a review is resolved.
func TestFindOpenReviewForEssay(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 9)
	essayID := createTestEssay(t, db, studentID)

	found, err := repo.FindOpenReviewForEssay(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindOpenReviewForEssay failed: %v", err)
	}
	if found != nil {
		t.Fatalf("expected no open review for an untouched essay, got %v", *found)
	}

	spend := spendFor(t, repo, db, studentID, essayID, 1)

	found, err = repo.FindOpenReviewForEssay(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindOpenReviewForEssay failed: %v", err)
	}
	if found == nil || *found != spend.ID {
		t.Fatalf("expected the open spend %v, got %v", spend.ID, found)
	}

	if _, err := repo.MarkCompleted(ctx, db, spend.ID, nil); err != nil {
		t.Fatalf("MarkCompleted failed: %v", err)
	}

	found, err = repo.FindOpenReviewForEssay(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindOpenReviewForEssay failed: %v", err)
	}
	if found != nil {
		t.Errorf("expected a completed review to free the essay, got %v", *found)
	}
}

// A reversal row carries the same essay_id, and must never be mistaken for the review.
func TestFindEssayReviewStatusIgnoresReversals(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 9)
	essayID := createTestEssay(t, db, studentID)

	charge := spendFor(t, repo, db, studentID, essayID, 1)
	reversal, err := repo.InsertRefund(ctx, db, charge)
	if err != nil {
		t.Fatalf("InsertRefund failed: %v", err)
	}
	if _, err := repo.LinkRefund(ctx, db, charge.ID, reversal.ID); err != nil {
		t.Fatalf("LinkRefund failed: %v", err)
	}

	status, err := repo.FindEssayReviewStatus(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindEssayReviewStatus failed: %v", err)
	}
	if status.TransactionID != charge.ID {
		t.Errorf("expected the spend %v, got %v", charge.ID, status.TransactionID)
	}
	if status.Status != models.ReviewStatusRefunded {
		t.Errorf("expected status refunded, got %q", status.Status)
	}
	if status.EssayID != essayID || status.StudentID != studentID {
		t.Errorf("unexpected ids: essay=%v student=%v", status.EssayID, status.StudentID)
	}
	if status.RequestedAt.IsZero() {
		t.Error("expected RequestedAt to be set")
	}
}

// An essay reviewed more than once reports the newest attempt.
func TestFindEssayReviewStatusReturnsLatestSpend(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 9)
	essayID := createTestEssay(t, db, studentID)

	first := spendFor(t, repo, db, studentID, essayID, 1)
	if _, err := repo.MarkCompleted(ctx, db, first.ID, nil); err != nil {
		t.Fatalf("MarkCompleted failed: %v", err)
	}
	second := spendFor(t, repo, db, studentID, essayID, 1)

	status, err := repo.FindEssayReviewStatus(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindEssayReviewStatus failed: %v", err)
	}
	if status.TransactionID != second.ID {
		t.Errorf("expected the newest spend %v, got %v", second.ID, status.TransactionID)
	}
	if status.Status != models.ReviewStatusOpen {
		t.Errorf("expected status open, got %q", status.Status)
	}
	if status.CompletedAt != nil {
		t.Errorf("expected nil CompletedAt on an open review, got %v", *status.CompletedAt)
	}
}

// backdate sets a transaction's created_at directly, since spendFor always
// inserts with now().
func backdate(t *testing.T, db *pgxpool.Pool, id uuid.UUID, age time.Duration) {
	t.Helper()

	if _, err := db.Exec(context.Background(),
		`UPDATE public.essay_review_transaction SET created_at = $2 WHERE id = $1`,
		id, time.Now().Add(-age)); err != nil {
		t.Fatalf("failed to backdate transaction: %v", err)
	}
}

// Only a stale, still-open spend is selected - fresh, completed, and already
// refunded reviews are all left alone.
func TestFindStaleOpenReviews(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()
	studentID := createTestStudent(t, db, 9)

	stale := spendFor(t, repo, db, studentID, createTestEssay(t, db, studentID), 1)
	backdate(t, db, stale.ID, 31*24*time.Hour)

	fresh := spendFor(t, repo, db, studentID, createTestEssay(t, db, studentID), 1)
	backdate(t, db, fresh.ID, 2*24*time.Hour)

	completed := spendFor(t, repo, db, studentID, createTestEssay(t, db, studentID), 1)
	backdate(t, db, completed.ID, 31*24*time.Hour)
	if _, err := repo.MarkCompleted(ctx, db, completed.ID, nil); err != nil {
		t.Fatalf("MarkCompleted failed: %v", err)
	}

	alreadyRefunded := spendFor(t, repo, db, studentID, createTestEssay(t, db, studentID), 1)
	backdate(t, db, alreadyRefunded.ID, 31*24*time.Hour)
	reversal, err := repo.InsertRefund(ctx, db, alreadyRefunded)
	if err != nil {
		t.Fatalf("InsertRefund failed: %v", err)
	}
	if _, err := repo.LinkRefund(ctx, db, alreadyRefunded.ID, reversal.ID); err != nil {
		t.Fatalf("LinkRefund failed: %v", err)
	}

	found, err := repo.FindStaleOpenReviews(ctx, 30)
	if err != nil {
		t.Fatalf("FindStaleOpenReviews failed: %v", err)
	}

	if len(found) != 1 || found[0] != stale.ID {
		t.Errorf("expected only the stale open spend %v, got %v", stale.ID, found)
	}
}

// essay_review_transaction.essay_id has no ON DELETE clause, so Postgres
// blocks deleting an essay that still has review history - this documents
// that FindStaleOpenReviews's "essay no longer exists" branch can't actually
// be hit today, not just that it wasn't tested.
func TestEssayWithReviewHistoryCannotBeHardDeleted(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 9)
	essayID := createTestEssay(t, db, studentID)
	spendFor(t, repo, db, studentID, essayID, 1)

	essayRepo := essayRepository.NewEssayRepository(db)
	err := essayRepo.DeleteEssay(ctx, essayID, studentID)
	if err == nil {
		t.Fatal("expected the foreign key to block deleting an essay with review history")
	}
}

// GET /essays/{essay_id}/review-status must surface the counselor's
// feedback once a review is completed with some, not just the status.
func TestFindEssayReviewStatusIncludesFeedback(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 9)
	essayID := createTestEssay(t, db, studentID)
	spend := spendFor(t, repo, db, studentID, essayID, 1)

	status, err := repo.FindEssayReviewStatus(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindEssayReviewStatus failed: %v", err)
	}
	if status.Feedback != nil {
		t.Errorf("expected nil Feedback before completion, got %q", *status.Feedback)
	}

	feedback := "Great hook, but the ending needs more specificity."
	if _, err := repo.MarkCompleted(ctx, db, spend.ID, &feedback); err != nil {
		t.Fatalf("MarkCompleted failed: %v", err)
	}

	status, err = repo.FindEssayReviewStatus(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindEssayReviewStatus failed: %v", err)
	}
	if status.Feedback == nil || *status.Feedback != feedback {
		t.Errorf("expected Feedback %q, got %v", feedback, status.Feedback)
	}
}

// Completing a review without feedback must leave it nil, not an empty string.
func TestFindEssayReviewStatusFeedbackOptional(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)
	ctx := context.Background()

	studentID := createTestStudent(t, db, 9)
	essayID := createTestEssay(t, db, studentID)
	spend := spendFor(t, repo, db, studentID, essayID, 1)

	if _, err := repo.MarkCompleted(ctx, db, spend.ID, nil); err != nil {
		t.Fatalf("MarkCompleted failed: %v", err)
	}

	status, err := repo.FindEssayReviewStatus(ctx, db, essayID)
	if err != nil {
		t.Fatalf("FindEssayReviewStatus failed: %v", err)
	}
	if status.Feedback != nil {
		t.Errorf("expected nil Feedback when none was given, got %q", *status.Feedback)
	}
}

func TestFindEssayReviewStatusNotFound(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Parallel()

	repo, db := setupTestRepo(t)

	_, err := repo.FindEssayReviewStatus(context.Background(), db, uuid.New())
	if err == nil {
		t.Fatal("expected an error for an unreviewed essay")
	}
	if httpErr, ok := err.(errs.HTTPError); !ok || httpErr.Code != 404 {
		t.Errorf("expected a 404 HTTPError, got %v", err)
	}
}
