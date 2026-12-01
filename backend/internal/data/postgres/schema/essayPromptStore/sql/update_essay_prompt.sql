UPDATE public.essay_prompts
SET
    name = COALESCE($2, name),
    prompt = COALESCE($3, prompt),
    limit_amount = COALESCE($4, limit_amount),
    limit_unit = COALESCE($5, limit_unit),
    due_date = COALESCE($6, due_date),
    applies_to = COALESCE($7, applies_to),
    updated_at = now()
WHERE id = $1
RETURNING id, global_college_id, name, prompt, limit_amount, limit_unit, due_date, applies_to, created_at, updated_at
