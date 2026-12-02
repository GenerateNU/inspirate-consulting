-- Essay status enum: not_started/drafting/in_review/completed/archived, replacing
-- Submitted/Draft/Review/Archived. activity.essay_status shares this same type, so
-- both columns go through text before the type is recreated. The existing default
-- has to go first - it still casts to the enum type, which blocks the later DROP TYPE.
alter table public.essays alter column status drop default;
alter table public.essays alter column status type text using status::text;
alter table public.activity alter column essay_status type text using essay_status::text;

drop type status;

create type status as enum ('not_started', 'drafting', 'in_review', 'completed', 'archived');

alter table public.essays
    alter column status type status using case status
        when 'Draft' then 'drafting'
        when 'Review' then 'in_review'
        when 'Submitted' then 'completed'
        when 'Archived' then 'archived'
    end::status,
    alter column status set default 'not_started';

alter table public.activity
    alter column essay_status type status using case essay_status
        when 'Draft' then 'drafting'
        when 'Review' then 'in_review'
        when 'Submitted' then 'completed'
        when 'Archived' then 'archived'
        else null
    end::status;

-- Essay prompts: a counselor-authored prompt on a college (or general/Common App
-- when global_college_id is null) that a student's essay can be tied to.
create table public.essay_prompts (
    id uuid primary key default gen_random_uuid(),
    global_college_id bigint references public.global_colleges(id) on delete cascade,
    name text not null,
    prompt text not null,
    limit_amount int not null,
    limit_unit text not null check (limit_unit in ('words', 'characters')),
    due_date timestamptz,
    applies_to text[] not null default '{}'::text[],
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    constraint essay_prompts_applies_to_valid check (
        applies_to <@ array['ED', 'ED2', 'REA', 'EA', 'RD', 'ROLLING']::text[]
    )
);

create index essay_prompts_global_college_id_idx
    on public.essay_prompts (global_college_id)
    where global_college_id is not null;

-- Essays: link to the prompt they're answering, a display name, a manually-entered
-- word count (Google Docs API integration is a separate spike), and an updated_at
-- column (set explicitly on writes, same convention as todo_items).
alter table public.essays
    add column prompt_id uuid references public.essay_prompts(id) on delete set null,
    add column name text,
    add column word_count int,
    add column updated_at timestamptz not null default now();

create index essays_prompt_id_idx on public.essays (prompt_id) where prompt_id is not null;
