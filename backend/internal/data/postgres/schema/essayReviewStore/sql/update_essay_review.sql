WITH completed AS (
    UPDATE public.essay_review_transaction
    SET completed_at = NOW(), updated_at = NOW(), feedback = $2
    WHERE id = $1
    RETURNING id, subtotal, student_id, entry_type, essay_id, completed_at, refund, status, actor_id, created_at, updated_at, feedback
),
-- the review is done, so the essay no longer needs one: it goes back to the
-- student to revise. Any other status was set on purpose and is left alone.
reopened_essay AS (
    UPDATE public.essays e
    SET status = 'drafting', updated_at = NOW()
    FROM completed
    WHERE e.id = completed.essay_id
      AND e.status = 'in_review'
)
SELECT id, subtotal, student_id, entry_type, essay_id, completed_at, refund, status, actor_id, created_at, updated_at, feedback
FROM completed
