-- Requesting a review didn't use to move the essay to in_review, so essays
-- with a review still open could sit in another status and be missing from
-- the counselor's Needs Review filter. Flag them, as a request now does.
update public.essays e
set status = 'in_review', updated_at = now()
where e.status not in ('in_review', 'archived')
  and exists (
      select 1
      from public.essay_review_transaction r
      where r.essay_id = e.id
        and r.status = 'open'
  );
