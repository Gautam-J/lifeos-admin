-- +goose Up
set local lock_timeout = '5s';

-- +goose StatementBegin
create function lifeos_admin.today() returns date
language sql stable as $$
  select (now() at time zone 'Asia/Kolkata')::date
$$;
-- +goose StatementEnd

-- The rules of docs/superpowers/specs/2026-11-29-lifeos-admin-design.md, "Lists".
-- None shows a repeat template. id is the last sort key everywhere, so that
-- the order is deterministic.

create function lifeos_admin.list_inbox() returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null and t.list = 'inbox'
  order by t.sort_order, t.created_at, t.id
$$;

create function lifeos_admin.list_today(d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and (t.start_on <= d or t.due_on <= d)
  order by t.sort_order, t.created_at, t.id
$$;

create function lifeos_admin.list_upcoming(d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and (t.start_on > d or (t.start_on is null and t.due_on > d))
  order by coalesce(t.start_on, t.due_on), t.sort_order, t.id
$$;

-- By area (a project counts in its area): unlinked first, then each area's
-- own to-dos, then its projects.
create function lifeos_admin.list_anytime(d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  left join public.projects p on p.id = t.project_id
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and t.list = 'anytime' and (t.start_on is null or t.start_on <= d)
  order by coalesce(t.area_id, p.area_id) nulls first, t.project_id nulls first, t.sort_order, t.id
$$;

create function lifeos_admin.list_someday() returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null and t.list = 'someday'
  order by t.sort_order, t.id
$$;

create function lifeos_admin.list_logbook(lim int, off int) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status in ('done', 'canceled') and not t.trashed and t.repeat_rule is null
  order by t.done_at desc nulls last, t.id desc
  limit lim offset off
$$;

create function lifeos_admin.list_trash() returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.trashed and t.repeat_rule is null
  order by t.updated_at desc, t.id desc
$$;

-- The area's own to-dos only: the page adds each project through list_project.
create function lifeos_admin.list_area(area bigint, d date) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and t.area_id = area and t.list = 'anytime' and (t.start_on is null or t.start_on <= d)
  order by t.sort_order, t.id
$$;

-- Any list and any date: Things shows scheduled to-dos on the project page too.
create function lifeos_admin.list_project(project bigint) returns setof public.todos
language sql stable security invoker as $$
  select t.* from public.todos t
  where t.status = 'open' and not t.trashed and t.repeat_rule is null
    and t.project_id = project
  order by t.sort_order, t.id
$$;

create view public.v_inbox with (security_invoker = true) as select * from lifeos_admin.list_inbox();
create view public.v_today with (security_invoker = true) as select * from lifeos_admin.list_today(lifeos_admin.today());
create view public.v_upcoming with (security_invoker = true) as select * from lifeos_admin.list_upcoming(lifeos_admin.today());
create view public.v_anytime with (security_invoker = true) as select * from lifeos_admin.list_anytime(lifeos_admin.today());
create view public.v_someday with (security_invoker = true) as select * from lifeos_admin.list_someday();
create view public.v_logbook with (security_invoker = true) as select * from lifeos_admin.list_logbook(200, 0);
revoke all on public.v_inbox, public.v_today, public.v_upcoming, public.v_anytime, public.v_someday, public.v_logbook
  from anon, authenticated;

-- Supabase grants anon and authenticated everything on new tables; row
-- security alone kept them out of checklist_items, now the grant goes too.
revoke all on public.checklist_items from anon, authenticated;
revoke all on sequence public.checklist_items_id_seq from anon, authenticated;

-- No row data in the payload: the listener reads what it needs.
-- +goose StatementBegin
create function lifeos_admin.notify_change() returns trigger
language plpgsql as $$
begin
  perform pg_notify('lifeos_changes', json_build_object(
    'table', tg_table_name,
    'id', case when tg_op = 'DELETE' then old.id else new.id end,
    'op', tg_op)::text);
  return null;
end $$;
-- +goose StatementEnd

create trigger notify_change after insert or update or delete on public.todos
  for each row execute function lifeos_admin.notify_change();
create trigger notify_change after insert or update or delete on public.checklist_items
  for each row execute function lifeos_admin.notify_change();
create trigger notify_change after insert or update or delete on public.areas
  for each row execute function lifeos_admin.notify_change();
create trigger notify_change after insert or update or delete on public.projects
  for each row execute function lifeos_admin.notify_change();

grant usage on schema public, lifeos_admin to lifeos_admin;
grant select on public.areas, public.projects to lifeos_admin;
grant select, insert, update on public.todos to lifeos_admin;
grant select, insert, update, delete on public.checklist_items to lifeos_admin;
grant usage on sequence public.todos_id_seq, public.checklist_items_id_seq to lifeos_admin;

create policy lifeos_admin_all on public.areas for all to lifeos_admin using (true) with check (true);
create policy lifeos_admin_all on public.projects for all to lifeos_admin using (true) with check (true);
create policy lifeos_admin_all on public.todos for all to lifeos_admin using (true) with check (true);
create policy lifeos_admin_all on public.checklist_items for all to lifeos_admin using (true) with check (true);

-- Functions are executable by public until revoked. Trigger functions need no
-- EXECUTE to fire.
revoke execute on all functions in schema lifeos_admin from public, anon, authenticated;
grant execute on all functions in schema lifeos_admin to lifeos_admin;

-- Claude's SQL connector (role postgres) reads the views. A function in a view
-- is checked against the querying role, so it needs these rights explicitly.
grant usage on schema lifeos_admin to postgres;
grant execute on function lifeos_admin.today(), lifeos_admin.list_inbox(), lifeos_admin.list_today(date),
  lifeos_admin.list_upcoming(date), lifeos_admin.list_anytime(date), lifeos_admin.list_someday(),
  lifeos_admin.list_logbook(int, int), lifeos_admin.list_trash(), lifeos_admin.list_area(bigint, date),
  lifeos_admin.list_project(bigint) to postgres;
grant select on public.v_inbox, public.v_today, public.v_upcoming, public.v_anytime, public.v_someday, public.v_logbook
  to postgres;

-- +goose Down
set local lock_timeout = '5s';

revoke select on public.v_inbox, public.v_today, public.v_upcoming, public.v_anytime, public.v_someday, public.v_logbook
  from postgres;
revoke execute on function lifeos_admin.today(), lifeos_admin.list_inbox(), lifeos_admin.list_today(date),
  lifeos_admin.list_upcoming(date), lifeos_admin.list_anytime(date), lifeos_admin.list_someday(),
  lifeos_admin.list_logbook(int, int), lifeos_admin.list_trash(), lifeos_admin.list_area(bigint, date),
  lifeos_admin.list_project(bigint) from postgres;
revoke usage on schema lifeos_admin from postgres;

drop policy lifeos_admin_all on public.checklist_items;
drop policy lifeos_admin_all on public.todos;
drop policy lifeos_admin_all on public.projects;
drop policy lifeos_admin_all on public.areas;

revoke all on sequence public.todos_id_seq, public.checklist_items_id_seq from lifeos_admin;
revoke all on public.checklist_items, public.todos, public.projects, public.areas from lifeos_admin;
revoke usage on schema public, lifeos_admin from lifeos_admin;

drop trigger notify_change on public.projects;
drop trigger notify_change on public.areas;
drop trigger notify_change on public.checklist_items;
drop trigger notify_change on public.todos;
drop function lifeos_admin.notify_change();

-- Nothing to give back on checklist_items: whether anon and authenticated had
-- rights on it was decided by the server's default privileges, not by us.

drop view public.v_logbook, public.v_someday, public.v_anytime, public.v_upcoming, public.v_today, public.v_inbox;
drop function lifeos_admin.list_project(bigint);
drop function lifeos_admin.list_area(bigint, date);
drop function lifeos_admin.list_trash();
drop function lifeos_admin.list_logbook(int, int);
drop function lifeos_admin.list_someday();
drop function lifeos_admin.list_anytime(date);
drop function lifeos_admin.list_upcoming(date);
drop function lifeos_admin.list_today(date);
drop function lifeos_admin.list_inbox();
drop function lifeos_admin.today();

-- Up took execute from public on the older functions and gave it to
-- lifeos_admin: undo both.
revoke execute on all functions in schema lifeos_admin from lifeos_admin;
grant execute on all functions in schema lifeos_admin to public;
