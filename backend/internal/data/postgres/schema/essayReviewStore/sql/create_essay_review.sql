WITH spend AS (
    INSERT INTO public.essay_review_transaction (
        subtotal, student_id, entry_type, essay_id
    ) VALUES (
        $1, $2, 'spend', $3
    )
    RETURNING id, subtotal, student_id, entry_type, essay_id, completed_at, refund, status, actor_id, created_at, updated_at, feedback
),
-- a requested review is what puts an essay in Needs Review for the counselor;
-- completing the review moves it back to drafting. Archived essays stay archived.
flagged_essay AS (
    UPDATE public.essays e
    SET status = 'in_review', updated_at = NOW()
    FROM spend
    WHERE e.id = spend.essay_id
      AND e.status NOT IN ('in_review', 'archived')
)
SELECT id, subtotal, student_id, entry_type, essay_id, completed_at, refund, status, actor_id, created_at, updated_at, feedback
FROM spend
