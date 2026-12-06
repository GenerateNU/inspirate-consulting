-- "This week" is the current Monday-to-Sunday week in UTC
WITH week AS (
    SELECT date_trunc('week', now() AT TIME ZONE 'UTC') AT TIME ZONE 'UTC' AS week_start
)
SELECT
    COUNT(*) AS total_count,
    COUNT(*) FILTER (
        WHERE completed_at IS NULL) AS incomplete_count,
    COUNT(*) FILTER (
        WHERE completed_at IS NOT NULL) AS completed_count,
    COUNT(*) FILTER (
        WHERE deadline >= week.week_start
          AND deadline < week.week_start + interval '7 days'
    ) AS due_this_week_count,
    COALESCE(
        COUNT(*) FILTER (WHERE completed_at IS NOT NULL) * 100.0 / NULLIF(COUNT(*), 0),
        0
    )::float8 AS percent_completed
FROM todo_items, week
WHERE student_id = $1
