SELECT CASE
    WHEN EXISTS (SELECT 1 FROM public.counselor c WHERE c.user_id = u.id) THEN 'counselor'
    WHEN EXISTS (SELECT 1 FROM public.student s WHERE s.user_id = u.id) THEN 'student'
END
FROM public.users u
WHERE u.id = $1
