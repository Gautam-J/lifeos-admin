-- +goose Up
set local lock_timeout = '5s';

alter table public.areas add column trashed boolean not null default false;
alter table public.projects add column trashed boolean not null default false;

grant insert, update on public.areas, public.projects to lifeos_admin;
grant usage on sequence public.areas_id_seq, public.projects_id_seq to lifeos_admin;

-- A sort_order of -Infinity or NaN would leave "new on top" nowhere to go.
alter table public.todos add constraint todos_sort_order_range check (sort_order between -1e15 and 1e15);

-- A to-do of a project that is trashed (the app) or deleted (Claude's SQL)
-- moves to the project's area instead of losing it. Before delete: the
-- foreign key would clear project_id first.
-- +goose StatementBegin
create function lifeos_admin.keep_area_of_project() returns trigger
language plpgsql set search_path = '' as $$
declare
  area bigint := case when tg_op = 'DELETE' then old.area_id else new.area_id end;
begin
  if area is not null then
    update public.todos set project_id = null, area_id = area where project_id = old.id;
  end if;
  return case when tg_op = 'DELETE' then old else new end;
end $$;
-- +goose StatementEnd
revoke execute on function lifeos_admin.keep_area_of_project() from public, anon, authenticated;

create trigger projects_keep_area_on_trash before update of trashed on public.projects
  for each row when (new.trashed and not old.trashed) execute function lifeos_admin.keep_area_of_project();
create trigger projects_keep_area_on_delete before delete on public.projects
  for each row execute function lifeos_admin.keep_area_of_project();

-- +goose Down
set local lock_timeout = '5s';

drop trigger projects_keep_area_on_delete on public.projects;
drop trigger projects_keep_area_on_trash on public.projects;
drop function lifeos_admin.keep_area_of_project();
alter table public.todos drop constraint todos_sort_order_range;

revoke usage on sequence public.areas_id_seq, public.projects_id_seq from lifeos_admin;
-- A table-level revoke also takes the column grant of 00005: give it back.
revoke insert, update on public.areas, public.projects from lifeos_admin;
grant update (sort_order) on public.areas, public.projects to lifeos_admin;

alter table public.projects drop column trashed;
alter table public.areas drop column trashed;
