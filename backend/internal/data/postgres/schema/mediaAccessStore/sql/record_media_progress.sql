-- $3 is the progress status: started, completed or incomplete.
-- started/completed are idempotent: COALESCE keeps the first timestamp on repeat calls.
-- Completing also marks the media started, in case the started call never happened.
-- incomplete clears completed_at so the student can unmark the module.
WITH access AS (
    UPDATE public.media_access
    SET started_at = COALESCE(started_at, now()),
        completed_at = CASE $3::text
            WHEN 'completed' THEN COALESCE(completed_at, now())
            WHEN 'incomplete' THEN NULL
            ELSE completed_at
        END
    WHERE student_id = $1 AND media_id = $2
    RETURNING id, student_id, media_id, started_at, completed_at
),
-- the student's tasks for this module follow it: completed when it's marked
-- complete, back to not done when it's unmarked
linked_tasks AS (
    UPDATE public.todo_items t
    SET completed_at = CASE WHEN $3::text = 'completed' THEN now() END,
        updated_at = now()
    FROM access
    WHERE t.student_id = access.student_id
      AND t.media_id = access.media_id
      AND (
          ($3::text = 'completed' AND t.completed_at IS NULL)
          OR ($3::text = 'incomplete' AND t.completed_at IS NOT NULL)
      )
)
SELECT id, student_id, media_id, started_at, completed_at FROM access;
