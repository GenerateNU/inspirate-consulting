SELECT id, global_college_id, name, prompt, limit_amount, limit_unit, due_date, applies_to, created_at, updated_at
FROM public.essay_prompts
WHERE global_college_id = $1
ORDER BY due_date NULLS LAST, name
