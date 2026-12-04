-- activity and notification_logs point at essays, extracurriculars and tasks
-- with no ON DELETE rule, so once any of those rows had an activity or a
-- notification it could no longer be deleted (e.g. removing a school failed
-- on the essays started for it, deleting an extracurricular always failed).
-- The log rows are history, so they keep existing with the reference cleared.

alter table public.activity
    drop constraint activity_essay_id_fkey,
    add constraint activity_essay_id_fkey
        foreign key (essay_id) references public.essays(id) on delete set null,
    drop constraint activity_extracurricular_id_fkey,
    add constraint activity_extracurricular_id_fkey
        foreign key (extracurricular_id) references public.extracurriculars(id) on delete set null,
    drop constraint activity_todo_item_id_fkey,
    add constraint activity_todo_item_id_fkey
        foreign key (todo_item_id) references public.todo_items(id) on delete set null;

alter table public.notification_logs
    drop constraint notification_logs_task_id_fkey,
    add constraint notification_logs_task_id_fkey
        foreign key (task_id) references public.todo_items(id) on delete set null;
