SELECT s.id
FROM public.student AS s
JOIN public.users AS u ON u.id = s.user_id
WHERE s.review_balance_replenished_at <= NOW() - make_interval(days => $1)
AND (u.expires_at IS NULL OR u.expires_at > NOW())
