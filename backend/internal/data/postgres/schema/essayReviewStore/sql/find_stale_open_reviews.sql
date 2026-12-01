SELECT ert.id
FROM public.essay_review_transaction ert
LEFT JOIN public.essays e ON e.id = ert.essay_id
WHERE ert.status = 'open'
  AND (ert.created_at < now() - make_interval(days => $1) OR e.id IS NULL)
