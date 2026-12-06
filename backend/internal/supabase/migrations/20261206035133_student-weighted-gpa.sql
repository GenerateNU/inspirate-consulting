-- gpa already holds the unweighted GPA (0 to 4); weighted GPA goes in its own column.
-- Weighted scales usually top out at 5, so it allows 0 to 5.
alter table public.student
    add column weighted_gpa numeric(3, 2)
        constraint student_weighted_gpa_range check (weighted_gpa between 0 and 5);
