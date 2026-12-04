UPDATE public.essays
SET
    name = COALESCE($2, name),
    word_count = COALESCE($3, word_count),
    updated_at = now()
WHERE id = $1
RETURNING id, student_id, type, college_id, link_to_content, status, essay_group_id, prompt_id, name, word_count, updated_at
