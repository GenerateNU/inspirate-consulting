INSERT INTO public.essays (
    student_id, type, college_id, link_to_content, essay_group_id, prompt_id, name, word_count
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
