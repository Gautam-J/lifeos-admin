-- +goose Up
-- Give up after 5 s instead of queueing every request behind a lock on todos.
set local lock_timeout = '5s';

alter table public.todos
  add column list text not null default 'inbox' constraint todos_list_check check (list in ('inbox', 'anytime', 'someday')),
  add column sort_order double precision,
  add column remind_at timestamptz,
  add column notified_at timestamptz;

-- The ids and areas of the to-dos that have both links, so Down can undo the clear.
create table lifeos_admin.area_fix_20261129 (
  todo_id bigint primary key,
  area_id bigint not null
);
insert into lifeos_admin.area_fix_20261129 (todo_id, area_id)
  select id, area_id from public.todos where area_id is not null and project_id is not null;

-- The fix is not an edit by the user: keep updated_at as it is.
alter table public.todos disable trigger touch;
update public.todos set area_id = null where area_id is not null and project_id is not null;
alter table public.todos enable trigger touch;

alter table public.todos add constraint todos_one_link check (area_id is null or project_id is null);

-- +goose StatementBegin
create function lifeos_admin.clear_area_when_project() returns trigger
language plpgsql as $$
begin
  -- A writer with the old rule may still send both links. The project wins.
  if new.area_id is not null and new.project_id is not null then
    new.area_id := null;
  end if;
  return new;
end $$;
-- +goose StatementEnd

create trigger todos_clear_area before insert or update on public.todos
  for each row execute function lifeos_admin.clear_area_when_project();

-- +goose StatementBegin
create function lifeos_admin.clear_notified_on_remind_change() returns trigger
language plpgsql as $$
begin
  if new.remind_at is distinct from old.remind_at then
    new.notified_at := null;
  end if;
  return new;
end $$;
-- +goose StatementEnd

create trigger todos_clear_notified before update on public.todos
  for each row execute function lifeos_admin.clear_notified_on_remind_change();

alter table public.todos add column search tsvector
  generated always as (to_tsvector('simple', coalesce(title, '') || ' ' || coalesce(notes, ''))) stored;
create index todos_search_idx on public.todos using gin (search);

-- +goose Down
set local lock_timeout = '5s';

drop index public.todos_search_idx;
alter table public.todos drop column search;

drop trigger todos_clear_notified on public.todos;
drop function lifeos_admin.clear_notified_on_remind_change();
drop trigger todos_clear_area on public.todos;
drop function lifeos_admin.clear_area_when_project();
alter table public.todos drop constraint todos_one_link;

-- Only for a to-do still in a project and with no area, and only if the area
-- still exists: a to-do that left its project or got a new area keeps what the
-- user chose, and a deleted area would break the foreign key.
alter table public.todos disable trigger touch;
update public.todos t set area_id = f.area_id
  from lifeos_admin.area_fix_20261129 f
  where t.id = f.todo_id and t.area_id is null and t.project_id is not null
    and exists (select 1 from public.areas a where a.id = f.area_id);
alter table public.todos enable trigger touch;

alter table public.todos
  drop column notified_at,
  drop column remind_at,
  drop column sort_order,
  drop column list;
drop table lifeos_admin.area_fix_20261129;
