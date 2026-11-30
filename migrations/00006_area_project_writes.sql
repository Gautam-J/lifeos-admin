-- +goose Up
set local lock_timeout = '5s';

alter table public.areas add column trashed boolean not null default false;
alter table public.projects add column trashed boolean not null default false;

grant insert, update on public.areas, public.projects to lifeos_admin;
grant usage on sequence public.areas_id_seq, public.projects_id_seq to lifeos_admin;

-- A sort_order of -Infinity or NaN would leave "new on top" nowhere to go.
alter table public.todos add constraint todos_sort_order_range check (sort_order between -1e15 and 1e15);

-- +goose Down
set local lock_timeout = '5s';

alter table public.todos drop constraint todos_sort_order_range;

revoke usage on sequence public.areas_id_seq, public.projects_id_seq from lifeos_admin;
-- A table-level revoke also takes the column grant of 00005: give it back.
revoke insert, update on public.areas, public.projects from lifeos_admin;
grant update (sort_order) on public.areas, public.projects to lifeos_admin;

alter table public.projects drop column trashed;
alter table public.areas drop column trashed;
