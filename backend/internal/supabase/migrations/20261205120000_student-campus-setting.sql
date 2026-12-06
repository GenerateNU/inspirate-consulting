-- the kind of campus a student would like, such as City or Rural, or their own words
alter table public.student
    add column campus_setting text;
