-- all CTEs see the essay as it was before this statement, so previous.status
-- is the status being changed from
WITH previous AS (
    SELECT id, status FROM public.essays WHERE id = $1
),
updated AS (
    UPDATE public.essays
    SET status = $2::public.status, updated_at = now()
    WHERE id = $1
    RETURNING id, student_id, type, college_id, link_to_content, status, essay_group_id, prompt_id, name, word_count, updated_at
),
-- the essay's tasks follow it: completed when the essay is completed, and
-- reopened when a completed essay goes back to being worked on. Archiving
-- leaves them as they are.
linked_tasks AS (
    UPDATE public.todo_items t
    SET completed_at = CASE WHEN $2::public.status = 'completed' THEN now() END,
        updated_at = now()
    FROM updated
    JOIN previous ON previous.id = updated.id
    WHERE t.essay_id = updated.id
      AND t.student_id = updated.student_id
      AND (
          ($2::public.status = 'completed' AND t.completed_at IS NULL)
          OR (
              previous.status = 'completed'
              AND $2::public.status IN ('not_started', 'drafting', 'in_review')
              AND t.completed_at IS NOT NULL
          )
      )
)
SELECT id, student_id, type, college_id, link_to_content, status, essay_group_id, prompt_id, name, word_count, updated_at
FROM updated
