SELECT
    count(*) FILTER (WHERE status = 'not_started') AS not_started,
    count(*) FILTER (WHERE status = 'drafting') AS drafting,
    count(*) FILTER (WHERE status = 'in_review') AS in_review,
    count(*) FILTER (WHERE status = 'completed') AS completed
FROM public.essays
WHERE student_id = $1 AND status <> 'archived'
