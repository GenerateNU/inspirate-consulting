SELECT id, created_at, updated_at, school_name, school_location
FROM public.global_colleges
WHERE strpos(lower(school_name), lower($1)) > 0
   OR strpos(lower(school_location), lower($1)) > 0
   OR word_similarity($1, school_name) > $2
   OR word_similarity($1, school_location) > $2
ORDER BY
    -- names that start with the query first
    starts_with(lower(school_name), lower($1)) DESC,
    GREATEST(word_similarity($1, school_name), word_similarity($1, school_location)) DESC,
    -- then the closest whole name, so an exact match beats a longer name containing it
    similarity(school_name, $1) DESC,
    school_name
LIMIT $3;
