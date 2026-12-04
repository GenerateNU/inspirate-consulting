INSERT INTO public.essay_prompts (
    global_college_id, name, prompt, limit_amount, limit_unit, due_date, applies_to
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING id, global_college_id, name, prompt, limit_amount, limit_unit, due_date, applies_to, created_at, updated_at
