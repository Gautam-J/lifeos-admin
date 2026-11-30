-- +goose Up
set local lock_timeout = '5s';

alter table public.areas add column trashed boolean not null default false;
alter table public.projects add column trashed boolean not null default false;

grant insert, update on public.areas, public.projects to lifeos_admin;
grant usage on sequence public.areas_id_seq, public.projects_id_seq to lifeos_admin;

-- +goose Down
set local lock_timeout = '5s';

revoke usage on sequence public.areas_id_seq, public.projects_id_seq from lifeos_admin;
-- A table-level revoke also takes the column grant of 00005: give it back.
revoke insert, update on public.areas, public.projects from lifeos_admin;
grant update (sort_order) on public.areas, public.projects to lifeos_admin;

alter table public.projects drop column trashed;
alter table public.areas drop column trashed;
