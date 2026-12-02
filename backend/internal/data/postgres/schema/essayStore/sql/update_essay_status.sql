UPDATE public.essays
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING id, student_id, type, college_id, link_to_content, status, essay_group_id, prompt_id, name, word_count, updated_at
