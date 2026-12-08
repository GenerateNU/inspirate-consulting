SELECT e.id, e.student_id, u.name AS student_name, COALESCE(e.name, e.type) AS essay_name, e.status, e.updated_at,
       ep.name AS prompt_name,
       (SELECT MIN(cac.deadline)
        FROM public.college_application_cycles AS cac
        WHERE cac.global_college_id = ep.global_college_id
        AND cac.cycle = ANY(ep.applies_to)) AS due_date
FROM public.essays AS e
JOIN public.student AS s ON s.id = e.student_id
JOIN public.users AS u ON u.id = s.user_id
LEFT JOIN public.essay_prompts AS ep ON ep.id = e.prompt_id
WHERE s.counselor_id = $1
AND e.status <> 'archived'
AND ($2::text IS NULL OR $2 = ''
     OR similarity(u.name, $2) > $6
     OR similarity(e.name, $2) > $6
     OR similarity(e.type, $2) > $6
     OR similarity(ep.name, $2) > $6)
-- needs review: flagged by hand, or a requested review not yet completed
AND (NOT $7::boolean
     OR e.status = 'in_review'
     OR EXISTS (SELECT 1 FROM public.essay_review_transaction AS r
                WHERE r.essay_id = e.id AND r.status = 'open'))
AND ($3::text IS NULL OR (u.name, e.id) > ($3, $4))
ORDER BY u.name, e.id
LIMIT $5
