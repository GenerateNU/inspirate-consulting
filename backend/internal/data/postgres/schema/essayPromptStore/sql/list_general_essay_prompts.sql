SELECT id, global_college_id, name, prompt, limit_amount, limit_unit, due_date, applies_to, created_at, updated_at
FROM public.essay_prompts
WHERE global_college_id IS NULL
ORDER BY due_date NULLS LAST, name
