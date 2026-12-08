UPDATE public.student
SET
    graduation_year = COALESCE($2, graduation_year),
    organization = COALESCE($3, organization),
    gpa = COALESCE($4, gpa),
    -- sent as a (sent boolean, value) pair so NULL clears it
    weighted_gpa = CASE WHEN $12::boolean THEN $13::numeric ELSE weighted_gpa END,
    student_interest = COALESCE($5, student_interest),
    high_school = COALESCE($6, high_school),
    standardized_test_score = COALESCE($7, standardized_test_score),
    intended_major = COALESCE($8, intended_major),
    intended_minor = COALESCE($9, intended_minor),
    geographic_preferences = COALESCE($10, geographic_preferences),
    campus_setting = COALESCE($11, campus_setting),
    updated_at = NOW()
WHERE id = $1
RETURNING id, user_id, graduation_year, organization, gpa, weighted_gpa, review_balance, counselor_id, student_interest,
    high_school, standardized_test_score, intended_major, intended_minor, geographic_preferences, campus_setting
