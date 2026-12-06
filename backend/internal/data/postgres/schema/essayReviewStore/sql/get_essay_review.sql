SELECT id, user_id, graduation_year, organization, gpa, weighted_gpa, review_balance, counselor_id, student_interest
FROM public.student
WHERE id = $1
FOR UPDATE