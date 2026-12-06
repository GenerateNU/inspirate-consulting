SELECT s.id, s.user_id, u.name, u.pfp_key, s.graduation_year, s.organization, s.gpa, s.weighted_gpa, s.review_balance, s.counselor_id, s.campus_setting
FROM public.student AS s
JOIN public.users AS u
ON s.user_id = u.id
WHERE ($1::text IS NULL OR $1 = '' OR similarity(u.name, $1) > $5)
AND ($2::text is NULL OR (u.name, s.id) > ($2, $3))
AND ($6::uuid IS NULL OR s.counselor_id = $6)
AND ($7::int IS NULL OR s.graduation_year = $7)
ORDER BY u.name, s.id
LIMIT $4
