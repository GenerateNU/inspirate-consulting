SELECT id, student_id, type, college_id, link_to_content, status, essay_group_id, prompt_id, name, word_count, updated_at
FROM public.essays
WHERE id = $1
