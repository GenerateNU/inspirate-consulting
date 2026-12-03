-- $1 caller user id, $2 caller counselor id (null for students), $3 caller student id,
-- $4 name query ('' for suggestions), $5 similarity threshold, $6 limit
WITH contacts AS (
    SELECT u.id AS user_id, u.name, u.pfp_key, u.expires_at, 'counselor' AS role,
        c.id = (SELECT s.counselor_id FROM public.student s WHERE s.id = $3::uuid) AS is_mine
    FROM public.counselor c
    JOIN public.users u ON u.id = c.user_id
    UNION ALL
    SELECT u.id, u.name, u.pfp_key, u.expires_at, 'student',
        s.counselor_id = $2
    FROM public.student s
    JOIN public.users u ON u.id = s.user_id
    WHERE $2::uuid IS NOT NULL
)
SELECT user_id, name, pfp_key, role
FROM contacts
WHERE user_id <> $1
AND (expires_at IS NULL OR expires_at > now())
AND ($4::text = '' OR strpos(lower(name), lower($4)) > 0 OR similarity(name, $4) > $5)
ORDER BY
    CASE WHEN $4 = '' THEN 0 ELSE similarity(name, $4) END DESC,
    coalesce(is_mine, false) DESC,
    name, user_id
LIMIT $6
