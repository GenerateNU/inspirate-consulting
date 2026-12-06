WITH preferences AS (
SELECT n.user_id, n.days_before_due
FROM notification_preferences AS n
WHERE n.email_enabled = TRUE
AND n.due_date_notifications_enabled = TRUE
)

SELECT t.id AS task_id, t.deadline, t.todo_description, u.id AS user_id, u.email
FROM todo_items AS t
JOIN student AS s
ON s.id = t.student_id
JOIN users AS u
ON u.id = s.user_id
JOIN preferences AS p
ON p.user_id = u.id
WHERE t.completed_at IS NULL
AND t.deadline::date - now()::date <= p.days_before_due
AND t.deadline::date - now()::date >= 0;